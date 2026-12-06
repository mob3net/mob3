package engine

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// CellPos is a cell in document coordinates: row 0 is the top of the page.
type CellPos struct{ X, Y int }

// Selection is the page's drag-selection range. The browser keeps the drag
// state and clipboard policy; the engine owns ordering, text extraction and
// painting.
type Selection struct {
	Anchor CellPos
	Cursor CellPos
	// Caret is the keyboard selection cursor. It is used when Mode is not
	// SelectionOff. Keyboard ranges end before the cell under Caret; Anchor and
	// Cursor remain the mouse range.
	Caret CellPos
	Mode  SelectionMode
}

// SelectionMode is the keyboard selection state.
type SelectionMode uint8

const (
	SelectionOff SelectionMode = iota
	// SelectionCaret shows the caret and moves it without selecting.
	SelectionCaret
	// SelectionSelect extends a range from Anchor to Cursor.
	SelectionSelect
)

// Order returns the endpoints in reading order.
func (s Selection) Order() (CellPos, CellPos) {
	a, c := s.Anchor, s.Cursor
	if a.Y > c.Y || (a.Y == c.Y && a.X > c.X) {
		a, c = c, a
	}
	return a, c
}

// Has reports whether the range covers at least one cell.
func (s Selection) Has() bool { return s.Anchor != s.Cursor }

// Clear resets the range.
func (s *Selection) Clear() { *s = Selection{} }

// SetCursor moves the range end.
func (s *Selection) SetCursor(p CellPos) { s.Cursor = p }

// selectionFragPoint is a selection endpoint inside one text fragment. off is
// a byte offset into f.Text and runeLen is the width of the rune under the
// endpoint, so the endpoint can be made inclusive after ordering.
type selectionFragPoint struct {
	frag    int
	off     int
	runeLen int
}

// span resolves the two cells to a range in layout order. Resolving through
// fragments keeps a drag inside one column from sweeping in an unrelated
// fragment that happens to share the same rows.
func (s Selection) span(layout *Layout) (selectionFragPoint, selectionFragPoint, bool) {
	if s.Mode == SelectionSelect {
		a, aok := selectionPoint(layout, s.Anchor)
		c, cok := selectionPoint(layout, s.Cursor)
		if !aok || !cok {
			return selectionFragPoint{}, selectionFragPoint{}, false
		}
		if a.frag > c.frag || (a.frag == c.frag && a.off > c.off) {
			a, c = c, a
		}
		return a, c, true
	}
	a, aok := selectionPoint(layout, s.Anchor)
	c, cok := selectionPoint(layout, s.Cursor)
	if !aok || !cok {
		return selectionFragPoint{}, selectionFragPoint{}, false
	}
	if a.frag > c.frag || (a.frag == c.frag && a.off > c.off) {
		a, c = c, a
	}
	if c.runeLen > 0 {
		c.off += c.runeLen
	}
	return a, c, true
}

// selectionPoint maps a document cell to the text fragment under it, or to the
// nearest fragment on that row when the cell is in a margin.
func selectionPoint(layout *Layout, p CellPos) (selectionFragPoint, bool) {
	best, bestDist := -1, 0
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 || f.Y != p.Y {
			continue
		}
		if p.X >= f.X && p.X < f.X+f.W {
			off, runeLen := fragmentPoint(f, p.X)
			return selectionFragPoint{frag: i, off: off, runeLen: runeLen}, true
		}
		dist := 0
		if p.X < f.X {
			dist = f.X - p.X
		} else {
			dist = p.X - (f.X + f.W - 1)
		}
		if best < 0 || dist < bestDist {
			best, bestDist = i, dist
		}
	}
	if best < 0 {
		return selectionFragPoint{}, false
	}
	f := &layout.Frags[best]
	off := 0
	if p.X >= f.X+f.W {
		off = len(f.Text)
	}
	return selectionFragPoint{frag: best, off: off}, true
}

// fragmentPoint returns the byte offset of the rune at cell x and that rune's
// encoded length. A cell in a wide rune's trailing column maps to its start.
func fragmentPoint(f *Frag, x int) (off, runeLen int) {
	cx := f.X
	for i, r := range f.Text {
		rw := textwidth.RuneWidth(r)
		if rw == 0 {
			continue
		}
		if cx <= x && x < cx+rw {
			return i, utf8.RuneLen(r)
		}
		cx += rw
	}
	return len(f.Text), 0
}

// OverlayRects returns the document cell under the keyboard caret so a native
// image placement that would hide it can fall back to half-block art. The
// caret is painted in both caret and range mode.
func (s Selection) OverlayRects() []Rect {
	if s.Mode == SelectionOff {
		return nil
	}
	return []Rect{{X: s.Caret.X, Y: s.Caret.Y, W: 1, H: 1}}
}

// Text reconstructs the text covered by the selection.
func (s Selection) Text(layout *Layout) string {
	if layout == nil || !s.Has() {
		return ""
	}
	a, c, ok := s.span(layout)
	if !ok {
		return s.textRect(layout)
	}
	var sb strings.Builder
	lastY := -1
	var lastFrag *Frag
	lastText := ""
	for i := a.frag; i <= c.frag; i++ {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" {
			continue
		}
		start, end := 0, len(f.Text)
		if i == a.frag {
			start = a.off
		}
		if i == c.frag {
			end = c.off
		}
		if start >= end {
			continue
		}
		part := f.Text[start:end]
		if lastFrag != nil && f.Y != lastY {
			if lastFrag.SoftWrap {
				if lastFrag.WrapSpace && !strings.HasSuffix(lastText, " ") && !strings.HasPrefix(part, " ") {
					sb.WriteByte(' ')
				}
			} else {
				sb.WriteByte('\n')
			}
		}
		lastY = f.Y
		lastFrag = f
		lastText = part
		sb.WriteString(part)
	}
	return strings.TrimRight(sb.String(), "\n")
}

// textRect is the old whole-row fallback for a drag that does not start and
// end on text fragments.
func (s Selection) textRect(layout *Layout) string {
	a, c := s.Order()
	var sb strings.Builder
	lastY := -1
	var lastFrag *Frag
	lastText := ""
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" {
			continue
		}
		if f.Y < a.Y || f.Y > c.Y {
			continue
		}
		x0, x1 := f.X, f.X+f.W-1
		if f.Y == a.Y && a.X > x0 {
			x0 = a.X
		}
		if f.Y == c.Y && c.X < x1 {
			x1 = c.X
		}
		if x1 < x0 {
			continue
		}
		var part strings.Builder
		cx := f.X
		for _, r := range f.Text {
			rw := textwidth.RuneWidth(r)
			if rw == 0 {
				continue
			}
			if cx >= x0 && cx <= x1 {
				part.WriteRune(r)
			}
			cx += rw
		}
		if part.Len() == 0 {
			continue
		}
		text := part.String()
		if lastFrag != nil && f.Y != lastY {
			if lastFrag.SoftWrap {
				if lastFrag.WrapSpace && !strings.HasSuffix(lastText, " ") && !strings.HasPrefix(text, " ") {
					sb.WriteByte(' ')
				}
			} else {
				sb.WriteByte('\n')
			}
		}
		lastY = f.Y
		lastFrag = f
		lastText = text
		sb.WriteString(text)
	}
	return strings.TrimRight(sb.String(), "\n")
}

// Summary describes the selection length for the footer.
func (s Selection) Summary(layout *Layout) string {
	n := utf8.RuneCountInString(s.Text(layout))
	if n == 0 {
		return "Selection"
	}
	return "Selected " + strconv.Itoa(n) + " chars (y copies)"
}

// Paint highlights selected cells in the content viewport. Only cells covered
// by rendered text fragments are tinted, so selecting across several lines does
// not paint empty margins or unrelated columns.
func (s Selection) Paint(g *Grid, layout *Layout, scroll, top, bottom int) {
	if g == nil || layout == nil {
		return
	}
	if s.Mode == SelectionCaret {
		s.paintCaret(g, scroll, top, bottom)
		return
	}
	if s.Mode == SelectionSelect {
		if s.Has() {
			if a, c, ok := s.span(layout); ok {
				s.paintSpan(g, layout, a, c, scroll, top, bottom)
			}
		}
		s.paintCaret(g, scroll, top, bottom)
		return
	}
	if !s.Has() {
		return
	}
	a, c, ok := s.span(layout)
	if !ok {
		s.paintRect(g, layout, scroll, top, bottom)
		return
	}
	s.paintSpan(g, layout, a, c, scroll, top, bottom)
}

func (s Selection) paintSpan(g *Grid, layout *Layout, a, c selectionFragPoint, scroll, top, bottom int) {
	for i := a.frag; i <= c.frag; i++ {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 {
			continue
		}
		start, end := 0, len(f.Text)
		if i == a.frag {
			start = a.off
		}
		if i == c.frag {
			end = c.off
		}
		if start >= end {
			continue
		}
		x0 := f.X + textwidth.StringWidth(f.Text[:start])
		x1 := f.X + textwidth.StringWidth(f.Text[:end]) - 1
		s.paintCells(g, f, scroll, top, bottom, x0, x1)
	}
}

// paintRect is the old whole-row fallback for a drag that does not start and
// end on text fragments.
func (s Selection) paintRect(g *Grid, layout *Layout, scroll, top, bottom int) {
	a, c := s.Order()
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 {
			continue
		}
		if f.Y < a.Y || f.Y > c.Y {
			continue
		}
		x0, x1 := f.X, f.X+f.W-1
		if f.Y == a.Y && a.X > x0 {
			x0 = a.X
		}
		if f.Y == c.Y && c.X < x1 {
			x1 = c.X
		}
		s.paintCells(g, f, scroll, top, bottom, x0, x1)
	}
}

// paintCells tints the part of one text fragment between x0 and x1.
var (
	selectionBG = activePalette.SelectionBG
	selectionFG = activePalette.SelectionFG
	caretBG     = activePalette.CaretBG
	caretFG     = activePalette.CaretFG
)

func (s Selection) paintCells(g *Grid, f *Frag, scroll, top, bottom, x0, x1 int) {
	y := f.Y - scroll + top
	if y < top || y >= bottom || y >= g.H {
		return
	}
	if x0 < f.X {
		x0 = f.X
	}
	if x1 >= f.X+f.W {
		x1 = f.X + f.W - 1
	}
	if x0 < 0 {
		x0 = 0
	}
	if x1 >= g.W {
		x1 = g.W - 1
	}
	if x1 < x0 {
		return
	}
	for x := x0; x <= x1; x++ {
		cell := &g.Cells[y*g.W+x]
		if cell.Img {
			continue
		}
		cell.BG = selectionBG
		if cell.R != ' ' && cell.R != 0 {
			cell.FG = selectionFG
		}
	}
}

// paintCaret draws the keyboard selection caret as a distinct solid block.
func (s Selection) paintCaret(g *Grid, scroll, top, bottom int) {
	y := s.Caret.Y - scroll + top
	x := s.Caret.X
	if y < top || y >= bottom || y >= g.H || x < 0 || x >= g.W {
		return
	}
	cell := &g.Cells[y*g.W+x]
	cell.BG = caretBG
	cell.FG = caretFG
}
