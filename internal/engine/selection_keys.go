package engine

import (
	"sort"
	"unicode"
	"unicode/utf8"

	"browser/internal/textwidth"
)

const (
	selectionCaretHint  = "Caret: move · v select · Esc cancel"
	selectionSelectHint = "Selecting: move · y copy · Esc cancel"
)

// startKeyboardSelection enters caret mode at the first text cell currently
// visible. A second v (or Space) anchors the caret and starts the range.
func (b *Session) startKeyboardSelection() {
	if b.Layout == nil || b.Page == nil {
		b.status = "No page to select"
		return
	}
	top, bottom := b.viewport()
	cell, ok := firstTextCell(b.Layout, b.Scroll, bottom-top)
	if !ok {
		b.status = "No text in view"
		return
	}
	b.Selecting = false
	b.clearLinkHints()
	b.clearHintConfirm()
	b.Focus = -1
	b.Forms.ClearControl()
	b.Selection = Selection{Caret: cell, Mode: SelectionCaret}
	b.status = selectionCaretHint
}

func (b *Session) handleSelectionKey(k string) bool {
	switch k {
	case "esc", "q", "ctrl-c":
		b.clearSelection()
		b.status = "Selection cancelled"
	case "v":
		b.toggleSelectionRange()
	case " ", "space":
		if b.Selection.Mode == SelectionCaret {
			b.startSelectionRange()
		}
	case "y":
		if b.Selection.Mode == SelectionSelect && b.Selection.Has() {
			b.copySelection()
		} else {
			b.status = "Nothing selected"
		}
	case "h", "left", "ctrl-b":
		b.moveSelectionCaret(-1, 0)
	case "l", "right", "ctrl-f":
		b.moveSelectionCaret(1, 0)
	case "j", "down", "ctrl-n":
		b.moveSelectionCaret(0, 1)
	case "k", "up", "ctrl-p":
		b.moveSelectionCaret(0, -1)
	case "w":
		b.moveSelectionWord(1)
	case "b":
		b.moveSelectionWord(-1)
	case "0", "home":
		b.moveSelectionLineStart()
	case "$", "end":
		b.moveSelectionLineEnd()
	case "g":
		b.moveSelectionDocStart()
	case "G":
		b.moveSelectionDocEnd()
	case "ctrl-d", "pgdn":
		b.moveSelectionCaret(0, b.viewportHeight())
	case "ctrl-u", "pgup":
		b.moveSelectionCaret(0, -b.viewportHeight())
	}
	return false
}

func (b *Session) toggleSelectionRange() {
	if b.Selection.Mode == SelectionCaret {
		b.startSelectionRange()
		return
	}
	b.clearSelection()
	b.status = "Selection cancelled"
}

func (b *Session) startSelectionRange() {
	b.Selection.Anchor = b.Selection.Caret
	b.Selection.Cursor = b.Selection.Caret
	b.Selection.Mode = SelectionSelect
	b.status = selectionSelectHint
}

func (b *Session) moveSelectionCaret(dx, dy int) {
	if b.Layout == nil {
		return
	}
	caret := b.Selection.Caret
	if dx != 0 {
		caret = moveCaretHorizontal(b.Layout, caret, dx)
	} else if dy != 0 {
		caret = moveCaretVertical(b.Layout, caret, dy)
	}
	b.setSelectionCaret(caret)
}

func (b *Session) moveSelectionWord(dir int) {
	if b.Layout == nil {
		return
	}
	b.setSelectionCaret(moveCaretWord(b.Layout, b.Selection.Caret, dir))
}

func (b *Session) moveSelectionLineStart() {
	if b.Layout == nil {
		return
	}
	if x, _, ok := lineRunBounds(b.Layout, b.Selection.Caret); ok {
		b.setSelectionCaret(CellPos{X: x, Y: b.Selection.Caret.Y})
	}
}

func (b *Session) moveSelectionLineEnd() {
	if b.Layout == nil {
		return
	}
	if _, x, ok := lineRunBounds(b.Layout, b.Selection.Caret); ok {
		b.setSelectionCaret(CellPos{X: x, Y: b.Selection.Caret.Y})
	}
}

func (b *Session) moveSelectionDocStart() {
	if b.Layout == nil {
		return
	}
	if cell, ok := firstTextCell(b.Layout, 0, b.Layout.Height); ok {
		b.setSelectionCaret(cell)
	}
}

func (b *Session) moveSelectionDocEnd() {
	if b.Layout == nil {
		return
	}
	if cell, ok := lastTextCell(b.Layout); ok {
		b.setSelectionCaret(cell)
	}
}

func (b *Session) setSelectionCaret(cell CellPos) {
	b.Selection.Caret = cell
	if b.Selection.Mode == SelectionSelect {
		b.Selection.Cursor = cell
	}
	b.autoScrollSelection()
	if b.Selection.Mode == SelectionSelect {
		if b.Selection.Has() {
			b.status = b.Selection.Summary(b.Layout)
		} else {
			b.status = selectionSelectHint
		}
	} else {
		b.status = selectionCaretHint
	}
}

func (b *Session) autoScrollSelection() {
	height := b.viewportHeight()
	if height < 1 {
		return
	}
	y := b.Selection.Caret.Y
	if y < b.Scroll {
		b.Scroll = y
	} else if y >= b.Scroll+height {
		b.Scroll = y - height + 1
	}
	b.clampScroll()
}

func firstTextCell(layout *Layout, scroll, height int) (CellPos, bool) {
	if layout == nil || height < 1 {
		return CellPos{}, false
	}
	bestY, bestX := -1, 0
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 {
			continue
		}
		if f.Y < scroll || f.Y >= scroll+height {
			continue
		}
		if bestY < 0 || f.Y < bestY || (f.Y == bestY && f.X < bestX) {
			bestY, bestX = f.Y, f.X
		}
	}
	if bestY < 0 {
		return CellPos{}, false
	}
	return CellPos{X: bestX, Y: bestY}, true
}

func lastTextCell(layout *Layout) (CellPos, bool) {
	if layout == nil {
		return CellPos{}, false
	}
	bestY, bestX := -1, 0
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 {
			continue
		}
		if bestY < 0 || f.Y > bestY || (f.Y == bestY && f.X < bestX) {
			bestY, bestX = f.Y, f.X
		}
	}
	if bestY < 0 {
		return CellPos{}, false
	}
	return CellPos{X: bestX, Y: bestY}, true
}

func moveCaretHorizontal(layout *Layout, c CellPos, dir int) CellPos {
	p, ok := selectionPoint(layout, c)
	if !ok {
		return c
	}
	f := &layout.Frags[p.frag]
	if dir > 0 {
		if p.off < len(f.Text) {
			_, size := utf8.DecodeRuneInString(f.Text[p.off:])
			return caretCellAt(f, p.off+size)
		}
		for i := p.frag + 1; i < len(layout.Frags); i++ {
			if next := &layout.Frags[i]; next.Kind == FragText && next.Text != "" {
				return caretCellAt(next, 0)
			}
		}
		return c
	}
	if p.off > 0 {
		_, size := utf8.DecodeLastRuneInString(f.Text[:p.off])
		return caretCellAt(f, p.off-size)
	}
	for i := p.frag - 1; i >= 0; i-- {
		prev := &layout.Frags[i]
		if prev.Kind != FragText || prev.Text == "" {
			continue
		}
		_, size := utf8.DecodeLastRuneInString(prev.Text)
		return caretCellAt(prev, len(prev.Text)-size)
	}
	return c
}

func moveCaretVertical(layout *Layout, c CellPos, dy int) CellPos {
	if dy == 0 || layout == nil {
		return c
	}
	step := 1
	if dy < 0 {
		step = -1
	}
	targetY := c.Y + dy
	if targetY < 0 {
		targetY = 0
		step = 1
	} else if targetY >= layout.Height {
		targetY = layout.Height - 1
		step = -1
	}
	for targetY >= 0 && targetY < layout.Height {
		if p, ok := selectionPoint(layout, CellPos{X: c.X, Y: targetY}); ok {
			return caretCellAt(&layout.Frags[p.frag], p.off)
		}
		targetY += step
	}
	return c
}

func moveCaretWord(layout *Layout, c CellPos, dir int) CellPos {
	p, ok := selectionPoint(layout, c)
	if !ok {
		return c
	}
	for i := p.frag; i >= 0 && i < len(layout.Frags); i += dir {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" {
			continue
		}
		if i == p.frag {
			if dir > 0 {
				if off := nextWordStart(f.Text, p.off); off < len(f.Text) {
					return caretCellAt(f, off)
				}
			} else if off := prevWordStart(f.Text, p.off); off < p.off {
				return caretCellAt(f, off)
			}
			continue
		}
		if dir > 0 {
			if off := firstWordStart(f.Text); off < len(f.Text) {
				return caretCellAt(f, off)
			}
		} else if off := lastWordStart(f.Text); off < len(f.Text) {
			return caretCellAt(f, off)
		}
	}
	return c
}

func caretCellAt(f *Frag, off int) CellPos {
	if off < 0 {
		off = 0
	}
	if off > len(f.Text) {
		off = len(f.Text)
	}
	x := f.X + textwidth.StringWidth(f.Text[:off])
	if off >= len(f.Text) {
		x = f.X + f.W - 1
	}
	if x >= f.X+f.W {
		x = f.X + f.W - 1
	}
	if x < f.X {
		x = f.X
	}
	return CellPos{X: x, Y: f.Y}
}

func lineRunBounds(layout *Layout, c CellPos) (int, int, bool) {
	var frags []*Frag
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind == FragText && f.Text != "" && f.W > 0 && f.Y == c.Y {
			frags = append(frags, f)
		}
	}
	if len(frags) == 0 {
		return 0, 0, false
	}
	sort.Slice(frags, func(i, j int) bool { return frags[i].X < frags[j].X })
	idx := -1
	for i, f := range frags {
		if c.X < f.X+f.W {
			idx = i
			break
		}
	}
	if idx < 0 {
		idx = len(frags) - 1
	}
	lo, hi := idx, idx
	for lo > 0 && frags[lo].X-(frags[lo-1].X+frags[lo-1].W) <= 1 {
		lo--
	}
	for hi+1 < len(frags) && frags[hi+1].X-(frags[hi].X+frags[hi].W) <= 1 {
		hi++
	}
	return frags[lo].X, frags[hi].X + frags[hi].W - 1, true
}

func isSelectionWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func nextWordStart(s string, off int) int {
	for off < len(s) {
		r, size := utf8.DecodeRuneInString(s[off:])
		if !isSelectionWord(r) {
			break
		}
		off += size
	}
	for off < len(s) {
		r, size := utf8.DecodeRuneInString(s[off:])
		if isSelectionWord(r) {
			break
		}
		off += size
	}
	return off
}

func prevWordStart(s string, off int) int {
	for off > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:off])
		if isSelectionWord(r) {
			break
		}
		off -= size
	}
	for off > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:off])
		if !isSelectionWord(r) {
			break
		}
		off -= size
	}
	return off
}

func firstWordStart(s string) int {
	off := 0
	for off < len(s) {
		r, size := utf8.DecodeRuneInString(s[off:])
		if isSelectionWord(r) {
			return off
		}
		off += size
	}
	return len(s)
}

func lastWordStart(s string) int {
	off := len(s)
	for off > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:off])
		if isSelectionWord(r) {
			break
		}
		off -= size
	}
	for off > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:off])
		if !isSelectionWord(r) {
			break
		}
		off -= size
	}
	return off
}
