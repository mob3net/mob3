package frontend

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

const (
	// Sixel payloads grow with image area and colour count, so the sixel path
	// keeps a smaller working image than the PNG-based protocols.
	maxSixelDim    = 1024
	maxSixelPixels = 1_000_000
	maxSixelBytes  = 8 << 20
	// Crops at the viewport edge are re-encoded during scrolling. Encode small
	// ones inline from the cached scaled image instead of briefly dropping the
	// placement while an async worker prepares it.
	maxSyncSixelPixels = 400_000

	// Palette layout: 216 RGB-cube entries, 39 grays, and 255 as the
	// transparent sentinel. Register 255 is never defined or painted.
	sixelCubeColors  = 6 * 6 * 6
	sixelGrayColors  = 39
	sixelTransparent = 255
)

// sixelPlacementSignature identifies the visible sixel geometry so the
// presenter can tell when old pixels must be cleared by a full text repaint.
func sixelPlacementSignature(placements []protocol.Placement) string {
	if len(placements) == 0 {
		return ""
	}
	var b strings.Builder
	for _, p := range placements {
		fmt.Fprintf(&b, "%s,%d,%d,%d,%d,%d,%d;", p.Key, p.X, p.Y, p.W, p.H, p.RowStart, p.TotalRows)
	}
	return b.String()
}

// placeSixel emits one cached sixel crop at the placement rectangle. Sixel has
// no placement ids, so the sequence is repainted in full and the cursor is
// restored around it.
func (r *GFX) placeSixel(sb *strings.Builder, p protocol.Placement, key gfxKey, sk sixelKey, keep map[gfxKey]struct{}) bool {
	data, ok := r.sixel[sk]
	if !ok || len(data) == 0 {
		return false
	}
	keep[key] = struct{}{}
	r.touchSixel(sk)
	// Position the post-image cursor to the right of the graphic. Terminals
	// that otherwise move it below the image can otherwise scroll when the
	// image sits on the last content row against the footer.
	sb.WriteString("\x1b[?8452h")
	fmt.Fprintf(sb, "\x1b7\x1b[%d;%dH", p.Y+1, p.X+1)
	sb.Write(data)
	sb.WriteString("\x1b8\x1b[?8452l")
	return true
}

// encodeCachedSixelCrop builds a missing sixel crop from the already scaled
// image. It returns nil when the crop is too large or the source is not cached.
func (r *GFX) encodeCachedSixelCrop(key gfxKey, sk sixelKey) []byte {
	scaled := r.scaled[key]
	if scaled == nil {
		return nil
	}
	crop := sixelCrop(scaled, &sk)
	if crop == nil {
		return nil
	}
	b := crop.Bounds()
	if int64(b.Dx())*int64(b.Dy()) > maxSyncSixelPixels {
		return nil
	}
	data := encodeSixel(crop)
	if len(data) == 0 {
		return nil
	}
	if _, ok := r.sixel[sk]; !ok {
		r.sixel[sk] = data
		r.sixelBytes += int64(len(data))
	}
	r.touchSixel(sk)
	return data
}

// encodeSixel converts an NRGBA crop to a bounded sixel stream. It uses a
// fixed cube plus grayscale palette: photographs lose colour precision, but
// the encoder stays small, deterministic and standard-library only.
func encodeSixel(img *image.NRGBA) []byte {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || w*h > maxSixelPixels {
		return nil
	}
	pix := make([]uint8, w*h)
	var used [sixelCubeColors + sixelGrayColors]bool
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			at := y*w + x
			if c.A < 128 {
				pix[at] = sixelTransparent
				continue
			}
			idx := sixelIndex(c)
			pix[at] = idx
			used[idx] = true
		}
	}

	var out bytes.Buffer
	out.Grow(64 + w*h/4)
	fmt.Fprintf(&out, "\x1bP1;1;0q\"1;1;%d;%d", w, h)
	for i := range used {
		if !used[i] {
			continue
		}
		r, g, bl := sixelPalette(uint8(i))
		fmt.Fprintf(&out, "#%d;2;%d;%d;%d", i, int(r)*100/255, int(g)*100/255, int(bl)*100/255)
	}

	for y0 := 0; y0 < h; y0 += 6 {
		var bandUsed [sixelCubeColors + sixelGrayColors]bool
		any := false
		for x := 0; x < w; x++ {
			for dy := 0; dy < 6 && y0+dy < h; dy++ {
				idx := pix[(y0+dy)*w+x]
				if idx == sixelTransparent {
					continue
				}
				bandUsed[idx] = true
				any = true
			}
		}
		if !any {
			if y0+6 < h {
				out.WriteByte('-')
			}
			continue
		}
		first := true
		for c := range bandUsed {
			if !bandUsed[c] {
				continue
			}
			if !first {
				out.WriteByte('$')
			}
			fmt.Fprintf(&out, "#%d", c)
			writeSixelBand(&out, pix, w, h, y0, uint8(c))
			first = false
			if out.Len() > maxSixelBytes {
				return nil
			}
		}
		if y0+6 < h {
			out.WriteByte('-')
		}
	}
	out.WriteString("\x1b\\")
	if out.Len() > maxSixelBytes {
		return nil
	}
	return out.Bytes()
}

// writeSixelBand writes one colour's pixels for a six-pixel band, using sixel
// repeat syntax for equal columns.
func writeSixelBand(out *bytes.Buffer, pix []uint8, w, h, y0 int, index uint8) {
	last := byte(0)
	run := 0
	flush := func() {
		if run == 0 {
			return
		}
		switch {
		case run >= 4:
			fmt.Fprintf(out, "!%d%c", run, last)
		default:
			for i := 0; i < run; i++ {
				out.WriteByte(last)
			}
		}
		run = 0
	}
	for x := 0; x < w; x++ {
		bits := byte(0)
		for dy := 0; dy < 6 && y0+dy < h; dy++ {
			if pix[(y0+dy)*w+x] == index {
				bits |= 1 << uint(dy)
			}
		}
		ch := '?' + bits
		if run > 0 && ch == last {
			run++
			continue
		}
		flush()
		last = ch
		run = 1
	}
	flush()
}

// sixelIndex maps a colour into the fixed cube/grayscale palette.
func sixelIndex(c color.NRGBA) uint8 {
	if c.R == c.G && c.G == c.B {
		gray := (int(c.R)*sixelGrayColors + 127) / 255
		if gray >= sixelGrayColors {
			gray = sixelGrayColors - 1
		}
		return uint8(sixelCubeColors + gray)
	}
	r := (int(c.R)*5 + 127) / 255
	g := (int(c.G)*5 + 127) / 255
	b := (int(c.B)*5 + 127) / 255
	return uint8(r*36 + g*6 + b)
}

func sixelPalette(index uint8) (uint8, uint8, uint8) {
	i := int(index)
	if i < sixelCubeColors {
		r := (i / 36) * 51
		g := ((i / 6) % 6) * 51
		b := (i % 6) * 51
		return uint8(r), uint8(g), uint8(b)
	}
	gray := i - sixelCubeColors
	if gray < 0 {
		gray = 0
	}
	if gray >= sixelGrayColors {
		gray = sixelGrayColors - 1
	}
	v := (gray*255 + (sixelGrayColors-1)/2) / (sixelGrayColors - 1)
	return uint8(v), uint8(v), uint8(v)
}
