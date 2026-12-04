package frontend

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"sort"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

type GraphicsMode = protocol.GraphicsMode

const (
	GraphicsAuto   = protocol.GraphicsAuto
	GraphicsNone   = protocol.GraphicsNone
	GraphicsBlocks = protocol.GraphicsBlocks
	GraphicsKitty  = protocol.GraphicsKitty
	GraphicsITerm  = protocol.GraphicsITerm
	GraphicsSixel  = protocol.GraphicsSixel
)

// ParseGraphicsMode turns a -graphics flag value into a mode.
func ParseGraphicsMode(s string) GraphicsMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return GraphicsAuto
	case "none", "off", "no", "disabled":
		return GraphicsNone
	case "blocks", "block", "terminal", "text":
		return GraphicsBlocks
	case "kitty":
		return GraphicsKitty
	case "iterm", "iterm2", "iterm-2":
		return GraphicsITerm
	case "sixel":
		return GraphicsSixel
	}
	return GraphicsAuto
}

// DetectGraphics resolves an auto mode to a concrete protocol.
func DetectGraphics(mode GraphicsMode) GraphicsMode {
	if mode != GraphicsAuto {
		return mode
	}
	if inMultiplexer() {
		// Escapes would be consumed by the multiplexer unless explicit
		// passthrough is configured, so prefer the always-safe fallback.
		return GraphicsBlocks
	}
	if kittyTerminal() {
		return GraphicsKitty
	}
	if itermTerminal() {
		return GraphicsITerm
	}
	// Sixel is opt-in except for foot, which supports no other image protocol
	// and identifies itself reliably through TERM.
	if footTerminal() {
		return GraphicsSixel
	}
	return GraphicsBlocks
}

// gfxKey identifies a scaled image. key is the engine's stable placement key;
// the box and pixel dimensions keep different crops of one image apart.
type gfxKey struct {
	key  string
	cols int
	rows int
	pxW  int
	pxH  int
}

type itermKey struct {
	gfxKey
	rowStart int
	cropRows int
}

// sixelKey identifies one cropped sixel image. Sixel has no placement crop
// parameters, so a partially visible image needs its own encoded crop.
type sixelKey struct {
	gfxKey
	rowStart int
	cropRows int
}

type kittyImage struct {
	id   int
	w, h int
	used uint64
}

// GFX writes images with a terminal graphics protocol.
type GFX struct {
	mode         GraphicsMode
	cellW, cellH int
	nextID       int
	decoded      map[string]image.Image
	kitty        map[gfxKey]*kittyImage
	scaled       map[gfxKey]*image.NRGBA
	encoded      map[gfxKey][]byte
	iterm        map[itermKey]string
	sixel        map[sixelKey][]byte

	// Byte budget and recency for the image caches. Visible frame entries are
	// always retained; non-visible entries are evicted oldest-first.
	maxBytes     int64
	clock        uint64
	decodedBytes int64
	scaledBytes  int64
	encodedBytes int64
	itermBytes   int64
	sixelBytes   int64
	usedSrc      map[string]uint64
	usedGfx      map[gfxKey]uint64
	usedIterm    map[itermKey]uint64
	usedSixel    map[sixelKey]uint64

	// Async image preparation. In async mode PlaceAll only submits missing
	// images and emits ones the worker has finished; the presenter wakes and
	// refreshes when a result arrives.
	async      bool
	generation uint64
	requests   chan imageRequest
	results    chan imageResult
	pending    map[gfxKey]struct{}
	failed     map[gfxKey]struct{}
	missing    map[string]struct{}
	wake       chan struct{}
	stop       chan struct{}
	done       chan struct{}
}

// maxCachedImageBytes bounds the client-side decoded, scaled, encoded and
// iTerm2 payload caches. The frame currently on screen is always retained.
const maxCachedImageBytes = int64(64) << 20

// NewGFXRenderer creates a renderer for the given mode. It returns nil when
// half-block art should be used.
func NewGFXRenderer(mode GraphicsMode, cellW, cellH int) *GFX {
	mode = DetectGraphics(mode)
	if mode != GraphicsKitty && mode != GraphicsITerm && mode != GraphicsSixel {
		return nil
	}
	if cellW <= 0 {
		cellW = 8
	}
	if cellH <= 0 {
		cellH = 16
	}
	return &GFX{
		mode:      mode,
		cellW:     cellW,
		cellH:     cellH,
		nextID:    1,
		decoded:   make(map[string]image.Image),
		kitty:     make(map[gfxKey]*kittyImage),
		scaled:    make(map[gfxKey]*image.NRGBA),
		encoded:   make(map[gfxKey][]byte),
		iterm:     make(map[itermKey]string),
		sixel:     make(map[sixelKey][]byte),
		maxBytes:  maxCachedImageBytes,
		usedSrc:   make(map[string]uint64),
		usedGfx:   make(map[gfxKey]uint64),
		usedIterm: make(map[itermKey]uint64),
		usedSixel: make(map[sixelKey]uint64),
		pending:   make(map[gfxKey]struct{}),
		failed:    make(map[gfxKey]struct{}),
		missing:   make(map[string]struct{}),
	}
}

// imageRequest is one image prepared off the presentation path.
type imageRequest struct {
	gen   uint64
	key   gfxKey
	data  []byte
	pxW   int
	pxH   int
	iterm *itermKey
	sixel *sixelKey
}

// imageResult is the worker's prepared image. decoded/scaled/encoded are
// shared by the kitty and iTerm2 paths; payload is the iTerm2 crop and
// sixelData the sixel crop.
type imageResult struct {
	gen       uint64
	key       gfxKey
	decoded   image.Image
	scaled    *image.NRGBA
	encoded   []byte
	iterm     *itermKey
	payload   string
	sixel     *sixelKey
	sixelData []byte
	ok        bool
}

// EnableAsync starts the image preparation worker. Presenter calls this for
// interactive sessions; tests keep the synchronous renderer unless they opt in.
func (r *GFX) EnableAsync() {
	if r == nil || r.async {
		return
	}
	r.async = true
	r.requests = make(chan imageRequest, 128)
	r.results = make(chan imageResult, 128)
	r.wake = make(chan struct{}, 1)
	r.stop = make(chan struct{})
	r.done = make(chan struct{})
	go r.worker()
}

// Stop ends the image worker. The renderer must not be reused afterwards.
func (r *GFX) Stop() {
	if r == nil || !r.async {
		return
	}
	close(r.stop)
	<-r.done
	r.async = false
	r.wake = nil
}

// ImageWake reports that the worker has a prepared image for the next frame.
func (r *GFX) ImageWake() <-chan struct{} {
	if r == nil || !r.async {
		return nil
	}
	return r.wake
}

func (r *GFX) worker() {
	defer close(r.done)
	for {
		select {
		case req := <-r.requests:
			res := buildImage(req)
			select {
			case r.results <- res:
			case <-r.stop:
				return
			}
			select {
			case r.wake <- struct{}{}:
			default:
			}
		case <-r.stop:
			return
		}
	}
}

func buildImage(req imageRequest) imageResult {
	res := imageResult{gen: req.gen, key: req.key}
	src := decodeImageData(req.data)
	if src == nil {
		return res
	}
	scaled := scaleImage(src, req.pxW, req.pxH)
	res.decoded = src
	res.scaled = scaled
	if req.sixel != nil {
		crop := sixelCrop(scaled, req.sixel)
		res.sixel = req.sixel
		res.sixelData = encodeSixel(crop)
		res.ok = len(res.sixelData) > 0
		return res
	}
	data, err := encodePNG(scaled)
	if err != nil {
		return res
	}
	res.encoded = data
	res.ok = true
	if req.iterm != nil {
		crop := cropScaled(scaled, req.iterm.rowStart, req.iterm.cropRows, req.iterm.gfxKey.rows)
		cropData, err := encodePNG(crop)
		if err != nil {
			return imageResult{gen: req.gen, key: req.key}
		}
		res.iterm = req.iterm
		res.payload = base64.StdEncoding.EncodeToString(cropData)
	}
	return res
}

// cropScaled returns the visible row band of a scaled image. Sixel and iTerm2
// both need an encoded crop because their placement protocols cannot crop.
func cropScaled(scaled *image.NRGBA, rowStart, cropRows, totalRows int) *image.NRGBA {
	b := scaled.Bounds()
	y0 := rowStart * b.Dy() / totalRows
	y1 := (rowStart + cropRows) * b.Dy() / totalRows
	if y1 <= y0 {
		y1 = y0 + 1
	}
	if y1 > b.Dy() {
		y1 = b.Dy()
	}
	return scaled.SubImage(image.Rect(0, y0, b.Dx(), y1)).(*image.NRGBA)
}

func sixelCrop(scaled *image.NRGBA, key *sixelKey) *image.NRGBA {
	return cropScaled(scaled, key.rowStart, key.cropRows, key.gfxKey.rows)
}

func decodeImageData(data []byte) image.Image {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 ||
		int64(cfg.Width)*int64(cfg.Height) > maxPlacementPixels {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return img
}

func (r *GFX) pollImages() {
	if r == nil || !r.async {
		return
	}
	for {
		select {
		case res := <-r.results:
			r.applyImageResult(res)
		default:
			return
		}
	}
}

func (r *GFX) applyImageResult(res imageResult) {
	if res.gen != r.generation {
		return
	}
	delete(r.pending, res.key)
	if !res.ok {
		r.failed[res.key] = struct{}{}
		return
	}
	if res.decoded != nil {
		if _, ok := r.decoded[res.key.key]; !ok {
			r.decoded[res.key.key] = res.decoded
			r.decodedBytes += imageBytes(res.decoded)
		}
		r.touchSrc(res.key.key)
	}
	if res.scaled != nil {
		if _, ok := r.scaled[res.key]; !ok {
			r.scaled[res.key] = res.scaled
			r.scaledBytes += imageBytes(res.scaled)
		}
		r.touchGfx(res.key)
	}
	if len(res.encoded) > 0 {
		if _, ok := r.encoded[res.key]; !ok {
			r.encoded[res.key] = res.encoded
			r.encodedBytes += int64(len(res.encoded))
		}
		r.touchGfx(res.key)
	}
	if res.iterm != nil && res.payload != "" {
		if _, ok := r.iterm[*res.iterm]; !ok {
			r.iterm[*res.iterm] = res.payload
			r.itermBytes += int64(len(res.payload))
		}
		r.touchITerm(*res.iterm)
	}
	if res.sixel != nil && len(res.sixelData) > 0 {
		if _, ok := r.sixel[*res.sixel]; !ok {
			r.sixel[*res.sixel] = res.sixelData
			r.sixelBytes += int64(len(res.sixelData))
		}
		r.touchSixel(*res.sixel)
	}
}

func (r *GFX) imagePendingOrFailed(key gfxKey) bool {
	if _, ok := r.pending[key]; ok {
		return true
	}
	_, ok := r.failed[key]
	return ok
}

func (r *GFX) requestImage(p protocol.Placement, key gfxKey, pxW, pxH int, iterm *itermKey, sixel *sixelKey) {
	if r == nil {
		return
	}
	if _, ok := r.failed[key]; ok {
		return
	}
	if _, ok := r.pending[key]; ok {
		return
	}
	req := imageRequest{
		gen: r.generation, key: key, data: p.Data,
		pxW: pxW, pxH: pxH, iterm: iterm, sixel: sixel,
	}
	if !r.async {
		r.applyImageResult(buildImage(req))
		return
	}
	select {
	case r.requests <- req:
		r.pending[key] = struct{}{}
	default:
	}
}

func (r *GFX) Mode() GraphicsMode {
	if r == nil {
		return GraphicsBlocks
	}
	return r.mode
}

// TextSizing reports whether kitty's scaled-text protocol can be used. It is
// limited to real kitty because other kitty-graphics terminals do not
// implement OSC 66.
func (r *GFX) TextSizing() bool {
	if r == nil || r.mode != GraphicsKitty {
		return false
	}
	return kittyTerminal()
}

// BeginFrame emits protocol bookkeeping before the text frame is written.
func (r *GFX) BeginFrame(sb *strings.Builder) {
	if r == nil || r.mode != GraphicsKitty {
		return
	}
	// Delete every visible placement but keep the transmitted image data so
	// the next frame can re-place images without re-uploading them.
	sb.WriteString("\x1b_Ga=d,q=2\x1b\\")
}

// ClearScreen clears screen text for a full repaint while preserving what can
// be reused. Kitty keeps transmitted image data across ED 1/0 (only ED 2/3
// frees it), so using those instead of ED 2 lets the next frame re-place cached
// images by id instead of re-scaling, re-encoding and re-uploading them after
// every scroll-triggered clear.
func (r *GFX) ClearScreen(sb *strings.Builder) {
	if sb == nil {
		return
	}
	if r == nil {
		sb.WriteString("\x1b[2J")
		return
	}
	if r.mode == GraphicsKitty {
		sb.WriteString("\x1b[1J\x1b[0J")
		return
	}
	r.Reset(sb)
	sb.WriteString("\x1b[2J")
}

// Reset frees terminal image storage and forgets cached transmissions. Use it
// when image data really becomes invalid (for example an explicit 2J clear);
// scroll-triggered repaints use ClearScreen, which keeps kitty data.
func (r *GFX) Reset(sb *strings.Builder) {
	if r == nil {
		return
	}
	if r.mode == GraphicsKitty && sb != nil {
		sb.WriteString("\x1b_Ga=d,d=A,q=2\x1b\\")
	}
	r.kitty = make(map[gfxKey]*kittyImage)
	r.iterm = make(map[itermKey]string)
	r.itermBytes = 0
	r.usedIterm = make(map[itermKey]uint64)
}

// Clear removes any images this renderer placed.
func (r *GFX) Clear(sb *strings.Builder) {
	if r == nil {
		return
	}
	switch r.mode {
	case GraphicsKitty:
		sb.WriteString("\x1b_Ga=d,d=A,q=2\x1b\\")
		// d=A removes the terminal-side image data as well as placements, so
		// the id cache is no longer valid. Encoded/scaled/decoded images stay
		// cached and are re-transmitted on the next native frame.
		r.kitty = make(map[gfxKey]*kittyImage)
	case GraphicsITerm:
		// Inline images are ordinary screen content and are cleared by the
		// caller's screen reset / alternate-screen switch.
	}
}

// ResetForTab drops every placement and pixel cache before another tab draws.
// Placement keys are scoped to one engine session, so reusing the cache across
// tabs can show images from the previous tab.
func (r *GFX) ResetForTab(sb *strings.Builder) {
	if r == nil {
		return
	}
	r.Clear(sb)
	if r.mode == GraphicsITerm {
		sb.WriteString("\x1b[2J")
	}
	r.kitty = make(map[gfxKey]*kittyImage)
	r.iterm = make(map[itermKey]string)
	r.sixel = make(map[sixelKey][]byte)
	r.decoded = make(map[string]image.Image)
	r.scaled = make(map[gfxKey]*image.NRGBA)
	r.encoded = make(map[gfxKey][]byte)
	r.decodedBytes = 0
	r.scaledBytes = 0
	r.encodedBytes = 0
	r.itermBytes = 0
	r.sixelBytes = 0
	r.usedSrc = make(map[string]uint64)
	r.usedGfx = make(map[gfxKey]uint64)
	r.usedIterm = make(map[itermKey]uint64)
	r.usedSixel = make(map[sixelKey]uint64)
	r.pending = make(map[gfxKey]struct{})
	r.failed = make(map[gfxKey]struct{})
	r.missing = make(map[string]struct{})
	r.generation++
	r.nextID = 1
}

func (r *GFX) keyFor(p protocol.Placement) (gfxKey, int, int) {
	pxW, pxH := r.targetPixels(p.W, p.TotalRows)
	return gfxKey{key: p.Key, cols: p.W, rows: p.TotalRows, pxW: pxW, pxH: pxH}, pxW, pxH
}

// PlaceAll emits every image placement that is ready for the current frame.
// In async mode missing images are submitted to the worker and appear on a
// later refresh; in sync mode they are prepared inline for tests and direct
// callers.
func (r *GFX) PlaceAll(sb *strings.Builder, placements []protocol.Placement) {
	if r == nil || len(placements) == 0 {
		return
	}
	if r.async {
		r.pollImages()
	}
	keep := make(map[gfxKey]struct{}, len(placements))
	keepSrc := make(map[string]struct{}, len(placements))
	for _, p := range placements {
		if p.Key == "" || p.W <= 0 || p.H <= 0 || p.TotalRows <= 0 || p.Format != protocol.PlacementPNG {
			continue
		}
		keepSrc[p.Key] = struct{}{}
		key, pxW, pxH := r.keyFor(p)
		switch r.mode {
		case GraphicsKitty:
			if !r.placeKitty(sb, p, key, keep) {
				if len(p.Data) == 0 {
					if !r.imagePendingOrFailed(key) {
						r.missing[p.Key] = struct{}{}
					}
					continue
				}
				r.requestImage(p, key, pxW, pxH, nil, nil)
				r.placeKitty(sb, p, key, keep)
			}
		case GraphicsITerm:
			ik := itermKey{gfxKey: key, rowStart: p.RowStart, cropRows: p.H}
			if !r.placeITerm(sb, p, key, ik, keep) {
				if len(p.Data) == 0 {
					if !r.imagePendingOrFailed(key) {
						r.missing[p.Key] = struct{}{}
					}
					continue
				}
				r.requestImage(p, key, pxW, pxH, &ik, nil)
				r.placeITerm(sb, p, key, ik, keep)
			}
		case GraphicsSixel:
			sk := sixelKey{gfxKey: key, rowStart: p.RowStart, cropRows: p.H}
			if !r.placeSixel(sb, p, key, sk, keep) {
				// An image entering or leaving the viewport gets a new crop
				// every scroll step. Re-encode small crops from the cached
				// scaled image immediately so the edge does not blank while
				// the async worker would normally answer.
				if data := r.encodeCachedSixelCrop(key, sk); len(data) > 0 {
					r.placeSixel(sb, p, key, sk, keep)
					continue
				}
				if len(p.Data) == 0 {
					if !r.imagePendingOrFailed(key) {
						r.missing[p.Key] = struct{}{}
					}
					continue
				}
				r.requestImage(p, key, pxW, pxH, nil, &sk)
				r.placeSixel(sb, p, key, sk, keep)
			}
		}
	}
	r.prune(sb, keep, keepSrc)
}

// TakeMissing returns the placement keys whose image bytes the front end no
// longer has and clears the set. The presenter asks the engine to resend them.
func (r *GFX) TakeMissing() []string {
	if r == nil || len(r.missing) == 0 {
		return nil
	}
	keys := make([]string, 0, len(r.missing))
	for key := range r.missing {
		keys = append(keys, key)
	}
	r.missing = make(map[string]struct{})
	return keys
}

type pruneKind uint8

const (
	pruneDecoded pruneKind = iota + 1
	pruneScaled
	pruneEncoded
	pruneKitty
	pruneITerm
	pruneSixel
)

type pruneCandidate struct {
	kind  pruneKind
	src   string
	gfx   gfxKey
	iterm itermKey
	sixel sixelKey
	used  uint64
	size  int64
}

func imageBytes(img image.Image) int64 {
	if img == nil {
		return 0
	}
	b := img.Bounds()
	return int64(b.Dx()) * int64(b.Dy()) * 4
}

func (r *GFX) touchSrc(key string) uint64 {
	r.clock++
	r.usedSrc[key] = r.clock
	return r.clock
}

func (r *GFX) touchGfx(key gfxKey) uint64 {
	r.clock++
	r.usedGfx[key] = r.clock
	return r.clock
}

func (r *GFX) touchITerm(key itermKey) uint64 {
	r.clock++
	r.usedIterm[key] = r.clock
	return r.clock
}

func (r *GFX) touchSixel(key sixelKey) uint64 {
	r.clock++
	r.usedSixel[key] = r.clock
	return r.clock
}

// prune evicts the oldest non-visible image cache entries until the byte
// budget is met. The current frame is never evicted, even if it is over the
// soft budget, so a large viewport does not thrash the caches.
func (r *GFX) prune(sb *strings.Builder, keep map[gfxKey]struct{}, keepSrc map[string]struct{}) {
	if r.decodedBytes+r.scaledBytes+r.encodedBytes+r.itermBytes+r.sixelBytes <= r.maxBytes {
		return
	}
	candidates := make([]pruneCandidate, 0, len(r.decoded)+len(r.scaled)+len(r.encoded)+len(r.kitty)+len(r.iterm)+len(r.sixel))
	for key, img := range r.decoded {
		if _, ok := keepSrc[key]; ok {
			continue
		}
		candidates = append(candidates, pruneCandidate{
			kind: pruneDecoded, src: key, used: r.usedSrc[key], size: imageBytes(img),
		})
	}
	for key, img := range r.scaled {
		if _, ok := keep[key]; ok {
			continue
		}
		candidates = append(candidates, pruneCandidate{
			kind: pruneScaled, gfx: key, used: r.usedGfx[key], size: imageBytes(img),
		})
	}
	for key, data := range r.encoded {
		if _, ok := keep[key]; ok {
			continue
		}
		candidates = append(candidates, pruneCandidate{
			kind: pruneEncoded, gfx: key, used: r.usedGfx[key], size: int64(len(data)),
		})
	}
	for key, entry := range r.kitty {
		if _, ok := keep[key]; ok {
			continue
		}
		candidates = append(candidates, pruneCandidate{
			kind: pruneKitty, gfx: key, used: entry.used,
		})
	}
	for key, payload := range r.iterm {
		if _, ok := keep[key.gfxKey]; ok {
			continue
		}
		candidates = append(candidates, pruneCandidate{
			kind: pruneITerm, iterm: key, used: r.usedIterm[key], size: int64(len(payload)),
		})
	}
	for key, payload := range r.sixel {
		if _, ok := keep[key.gfxKey]; ok {
			continue
		}
		candidates = append(candidates, pruneCandidate{
			kind: pruneSixel, sixel: key, used: r.usedSixel[key], size: int64(len(payload)),
		})
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].used < candidates[j].used
	})
	for _, c := range candidates {
		if r.decodedBytes+r.scaledBytes+r.encodedBytes+r.itermBytes+r.sixelBytes <= r.maxBytes {
			return
		}
		switch c.kind {
		case pruneDecoded:
			if _, ok := r.decoded[c.src]; !ok {
				continue
			}
			delete(r.decoded, c.src)
			delete(r.usedSrc, c.src)
			r.decodedBytes -= c.size
		case pruneScaled:
			img, ok := r.scaled[c.gfx]
			if !ok {
				continue
			}
			delete(r.scaled, c.gfx)
			r.scaledBytes -= imageBytes(img)
		case pruneEncoded:
			data, ok := r.encoded[c.gfx]
			if !ok {
				continue
			}
			delete(r.encoded, c.gfx)
			r.encodedBytes -= int64(len(data))
		case pruneKitty:
			entry, ok := r.kitty[c.gfx]
			if !ok {
				continue
			}
			if r.mode == GraphicsKitty && sb != nil {
				fmt.Fprintf(sb, "\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", entry.id)
			}
			delete(r.kitty, c.gfx)
		case pruneITerm:
			payload, ok := r.iterm[c.iterm]
			if !ok {
				continue
			}
			delete(r.iterm, c.iterm)
			delete(r.usedIterm, c.iterm)
			r.itermBytes -= int64(len(payload))
		case pruneSixel:
			payload, ok := r.sixel[c.sixel]
			if !ok {
				continue
			}
			delete(r.sixel, c.sixel)
			delete(r.usedSixel, c.sixel)
			r.sixelBytes -= int64(len(payload))
		}
		if c.kind == pruneScaled || c.kind == pruneEncoded || c.kind == pruneKitty {
			if _, scaled := r.scaled[c.gfx]; !scaled {
				if _, encoded := r.encoded[c.gfx]; !encoded {
					if _, kitty := r.kitty[c.gfx]; !kitty {
						delete(r.usedGfx, c.gfx)
					}
				}
			}
		}
	}
}

func (r *GFX) placeKitty(sb *strings.Builder, p protocol.Placement, key gfxKey, keep map[gfxKey]struct{}) bool {
	entry := r.kitty[key]
	if entry == nil {
		img := r.scaled[key]
		data := r.encoded[key]
		if img == nil || data == nil {
			return false
		}
		entry = &kittyImage{id: r.nextID, w: img.Bounds().Dx(), h: img.Bounds().Dy()}
		r.nextID++
		r.kittyTransmit(sb, entry.id, data)
		r.kitty[key] = entry
	}
	entry.used = r.touchGfx(key)
	keep[key] = struct{}{}
	if entry.h <= 0 || p.TotalRows <= 0 {
		return true
	}
	y0 := p.RowStart * entry.h / p.TotalRows
	y1 := (p.RowStart + p.H) * entry.h / p.TotalRows
	if y1 <= y0 {
		y1 = y0 + 1
	}
	if y1 > entry.h {
		y1 = entry.h
	}
	fmt.Fprintf(sb, "\x1b[%d;%dH", p.Y+1, p.X+1)
	fmt.Fprintf(sb, "\x1b_Ga=p,i=%d,q=2,c=%d,r=%d,x=0,y=%d,w=%d,h=%d,C=1\x1b\\",
		entry.id, p.W, p.H, y0, entry.w, y1-y0)
	return true
}

func (r *GFX) placeITerm(sb *strings.Builder, p protocol.Placement, key gfxKey, ik itermKey, keep map[gfxKey]struct{}) bool {
	payload, ok := r.iterm[ik]
	if !ok {
		return false
	}
	keep[key] = struct{}{}
	r.touchITerm(ik)
	fmt.Fprintf(sb, "\x1b7\x1b[%d;%dH\x1b]1337;File=inline=1;width=%d;height=%d;preserveAspectRatio=0;doNotMoveCursor=1:%s\x07\x1b8",
		p.Y+1, p.X+1, p.W, p.H, payload)
	return true
}

// maxPlacementPixels bounds a single decoded placement image. The engine's
// image loader uses the same ceiling; applying it here keeps a hostile or
// buggy engine from turning a small PNG into a huge bitmap in the front end.
const maxPlacementPixels = 25_000_000

// targetPixels chooses a bounded pixel size for a cell box while preserving its
// aspect ratio, so cropping stays proportional.
func (r *GFX) targetPixels(cols, rows int) (int, int) {
	maxDim := 2048
	maxPixels := 0
	if r.mode == GraphicsSixel {
		// Sixel data grows with every pixel and colour pass, so keep its
		// working set smaller than the PNG-based protocols.
		maxDim = maxSixelDim
		maxPixels = maxSixelPixels
	}
	w := cols * r.cellW
	h := rows * r.cellH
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
	if maxPixels > 0 {
		if pixels := w * h; pixels > maxPixels {
			if s := math.Sqrt(float64(maxPixels) / float64(pixels)); s < scale {
				scale = s
			}
		}
	}
	if scale < 1 {
		w = maxInt(1, int(float64(w)*scale))
		h = maxInt(1, int(float64(h)*scale))
	}
	return w, h
}

func (r *GFX) kittyTransmit(sb *strings.Builder, id int, data []byte) {
	const chunk = 4096
	encoded := base64.StdEncoding.EncodeToString(data)
	first := true
	for len(encoded) > 0 {
		n := chunk
		if n > len(encoded) {
			n = len(encoded)
		}
		part := encoded[:n]
		encoded = encoded[n:]
		more := 0
		if len(encoded) > 0 {
			more = 1
		}
		if first {
			fmt.Fprintf(sb, "\x1b_Ga=t,f=100,q=2,i=%d,m=%d;%s\x1b\\", id, more, part)
			first = false
		} else {
			fmt.Fprintf(sb, "\x1b_Gm=%d;%s\x1b\\", more, part)
		}
	}
	if first {
		fmt.Fprintf(sb, "\x1b_Ga=t,f=100,q=2,i=%d,m=0;\x1b\\", id)
	}
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// scaleImage resizes src to w x h with area sampling. The result is always
// straight-alpha NRGBA so it can be encoded as PNG.
func scaleImage(src image.Image, w, h int) *image.NRGBA {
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
			sx := maxInt(1, (x1-x0)/4)
			sy := maxInt(1, (y1-y0)/4)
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

// inMultiplexer reports whether a terminal multiplexer sits between MOB3 and
// the terminal. Escapes may be consumed unless explicit passthrough is set.
