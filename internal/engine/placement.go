package engine

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"sort"
	"strconv"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// placementState caches native-image placements between frames. Encoded blobs
// stay stable so a repaint does not re-encode every picture.
type placementState struct {
	placementCache  map[placementKey]*placementEntry
	placementBytes  int64
	placementClock  uint64
	placementBudget int64 // test override; zero derives from the image budget
	sentPlacements  map[string]struct{}
	nextPlacementID int
}

// placementKey and placementEntry are the bounded encode cache used by native
// image placement.
type placementKey struct {
	ptr  uintptr
	src  string
	w, h int
	tw   int
	th   int
}

type placementEntry struct {
	id   int
	data []byte
	used uint64
}

// EncodePNG encodes an image for a protocol placement or an iTerm2 payload.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// imagePointer returns a stable identity for a decoded image value. It is only
// used as a cache key; pointer reuse is paired with the source discriminator.
func imagePointer(img image.Image) uintptr {
	if img == nil {
		return 0
	}
	v := reflect.ValueOf(img)
	switch v.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		return v.Pointer()
	}
	return 0
}

// ScaleImage resizes src to w x h with area sampling. The result is always
// straight-alpha NRGBA so it can be encoded as PNG.
func ScaleImage(src image.Image, w, h int) *image.NRGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return dst
	}
	for dy := 0; dy < h; dy++ {
		y0 := b.Min.Y + dy*sh/h
		y1 := b.Min.Y + (dy+1)*sh/h
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for dx := 0; dx < w; dx++ {
			x0 := b.Min.X + dx*sw/w
			x1 := b.Min.X + (dx+1)*sw/w
			if x1 <= x0 {
				x1 = x0 + 1
			}
			sx := MaxInt(1, (x1-x0)/4)
			sy := MaxInt(1, (y1-y0)/4)
			var sr, sg, sb, sa uint64
			var n uint64
			for yy := y0; yy < y1; yy += sy {
				for xx := x0; xx < x1; xx += sx {
					r, g, bl, a := src.At(xx, yy).RGBA()
					sr += uint64(r)
					sg += uint64(g)
					sb += uint64(bl)
					sa += uint64(a)
					n++
				}
			}
			if n == 0 {
				continue
			}
			alpha := uint8(sa / n / 257)
			if alpha == 0 {
				continue
			}
			unpremul := func(v uint64) uint8 {
				x := v / n / 257
				y := x * 255 / uint64(alpha)
				if y > 255 {
					y = 255
				}
				return uint8(y)
			}
			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: unpremul(sr),
				G: unpremul(sg),
				B: unpremul(sb),
				A: alpha,
			})
		}
	}
	return dst
}

// Placement cache sizing. Encoded PNGs are a speed aid, not page storage, so
// the cache is bounded by bytes and the visible frame is always retained.
// Derive the budget from the same image pool as decoded images, with a floor
// for small -mem-limit values and a ceiling so one tab cannot pin a lot of
// encoded copies.
const (
	minPlacementCacheBytes = int64(8) << 20
	maxPlacementCacheBytes = int64(64) << 20
)

// placementCacheBudget returns the encoded-image budget for this session.
func (s *Session) placementCacheBudget() int64 {
	if s.placementBudget > 0 {
		return s.placementBudget
	}
	budget := imageByteBudget(s.memLimitBytes) / 4
	if budget < minPlacementCacheBytes {
		budget = minPlacementCacheBytes
	}
	if budget > maxPlacementCacheBytes {
		budget = maxPlacementCacheBytes
	}
	return budget
}

// placementTargetPixels chooses a bounded pixel size for one placement box,
// matching the front end's target size. Encoding the downscaled image keeps
// the expensive PNG pass proportional to terminal cells rather than the
// original photo size.
func (s *Session) placementTargetPixels(cols, rows int) (int, int) {
	const maxDim = 2048
	cw, ch := s.CellW, s.CellH
	if cw <= 0 {
		cw = 8
	}
	if ch <= 0 {
		ch = 16
	}
	w := cols * cw
	h := rows * ch
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	scale := 1.0
	if w > maxDim {
		scale = float64(maxDim) / float64(w)
	}
	if h > maxDim {
		if s := float64(maxDim) / float64(h); s < scale {
			scale = s
		}
	}
	if scale < 1 {
		w = MaxInt(1, int(float64(w)*scale))
		h = MaxInt(1, int(float64(h)*scale))
	}
	return w, h
}

// placementKeyFor returns the cache key and target pixel size for one image
// placement.
func (s *Session) placementKeyFor(p ImagePlacement) (placementKey, int, int, bool) {
	if p.Img == nil {
		return placementKey{}, 0, 0, false
	}
	tw, th := s.placementTargetPixels(p.W, p.TotalRows)
	bounds := p.Img.Bounds()
	return placementKey{
		ptr: imagePointer(p.Img),
		src: p.Src,
		w:   bounds.Dx(),
		h:   bounds.Dy(),
		tw:  tw,
		th:  th,
	}, tw, th, true
}

// placementImage returns the stable id and encoded bytes for one image,
// encoding it once and caching the result across frames.
func (s *Session) placementImage(p ImagePlacement) *placementEntry {
	if p.Img == nil || p.W <= 0 || p.H <= 0 || p.TotalRows <= 0 {
		return nil
	}
	key, tw, th, ok := s.placementKeyFor(p)
	if !ok {
		return nil
	}
	if s.placementCache == nil {
		s.placementCache = make(map[placementKey]*placementEntry)
	}
	if e := s.placementCache[key]; e != nil {
		s.placementClock++
		e.used = s.placementClock
		return e
	}
	img := p.Img
	if b := img.Bounds(); b.Dx() != tw || b.Dy() != th {
		img = ScaleImage(img, tw, th)
	}
	data, err := EncodePNG(img)
	if err != nil || len(data) > protocol.DefaultLimits.MaxImageBytes {
		// An image that cannot fit one placement is omitted rather than
		// failing the whole frame.
		return nil
	}
	if s.nextPlacementID == 0 {
		s.nextPlacementID = 1
	}
	e := &placementEntry{id: s.nextPlacementID, data: data}
	s.nextPlacementID++
	if int64(len(data)) > s.placementCacheBudget() {
		return e
	}
	s.placementClock++
	e.used = s.placementClock
	s.placementCache[key] = e
	s.placementBytes += int64(len(data))
	return e
}

// evictPlacements drops the oldest non-live encoded images until the cache
// fits its byte budget. The live keys are the images in the frame being drawn;
// they are never evicted, even if the frame alone exceeds the soft budget.
func (s *Session) evictPlacements(live map[placementKey]struct{}) {
	budget := s.placementCacheBudget()
	if s.placementBytes <= budget {
		return
	}
	type candidate struct {
		key  placementKey
		used uint64
	}
	candidates := make([]candidate, 0, len(s.placementCache))
	for key, e := range s.placementCache {
		if _, ok := live[key]; ok {
			continue
		}
		candidates = append(candidates, candidate{key: key, used: e.used})
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].used < candidates[j].used
	})
	for _, c := range candidates {
		if s.placementBytes <= budget {
			return
		}
		e := s.placementCache[c.key]
		if e == nil {
			continue
		}
		delete(s.placementCache, c.key)
		s.placementBytes -= int64(len(e.data))
	}
}

// ProtocolPlacements maps engine image fragments to wire placements and clips
// them to the frame. Layout can place an image partly outside the viewport
// (negative offsets or a box wider than the terminal); the wire contract
// requires every placement to be inside the frame.
func (s *Session) InvalidateImages(v protocol.ImageData) {
	if s.sentPlacements == nil {
		return
	}
	if v.All {
		s.sentPlacements = nil
		return
	}
	for _, key := range v.Keys {
		delete(s.sentPlacements, key)
	}
}

// ProtocolPlacements maps engine image fragments to wire placements and clips
// them to the frame. Layout can place an image partly outside the viewport
// (negative offsets or a box wider than the terminal); the wire contract
// requires every placement to be inside the frame.
func (s *Session) ProtocolPlacements(dst []protocol.Placement, placements []ImagePlacement, w, h int) []protocol.Placement {
	dst = dst[:0]
	live := make(map[placementKey]struct{}, len(placements))
	if s.sentPlacements == nil {
		s.sentPlacements = make(map[string]struct{})
	}
	for _, p := range placements {
		if p.W <= 0 || p.H <= 0 || p.TotalRows <= 0 {
			continue
		}
		x0, y0 := p.X, p.Y
		x1, y1 := p.X+p.W, p.Y+p.H
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x1 > w {
			x1 = w
		}
		if y1 > h {
			y1 = h
		}
		if x1 <= x0 || y1 <= y0 {
			continue
		}
		e := s.placementImage(p)
		if e == nil {
			continue
		}
		if key, _, _, ok := s.placementKeyFor(p); ok {
			live[key] = struct{}{}
		}
		key := strconv.Itoa(e.id)
		data := e.data
		if _, sent := s.sentPlacements[key]; sent {
			data = nil
		} else {
			s.sentPlacements[key] = struct{}{}
		}
		rowStart := p.RowStart
		if p.Y < 0 {
			rowStart += -p.Y
		}
		if rowStart < 0 || rowStart >= p.TotalRows {
			continue
		}
		dst = append(dst, protocol.Placement{
			Key:       strconv.Itoa(e.id),
			X:         x0,
			Y:         y0,
			W:         x1 - x0,
			H:         y1 - y0,
			RowStart:  rowStart,
			TotalRows: p.TotalRows,
			Format:    protocol.PlacementPNG,
			Data:      data,
		})
	}
	s.evictPlacements(live)
	return dst
}
