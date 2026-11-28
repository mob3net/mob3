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
	pos, cell, ok := firstTextPosition(b.Layout, b.Scroll, bottom-top)
	if !ok {
		b.status = "No text in view"
		return
	}
	b.Selecting = false
	b.clearLinkHints()
	b.clearHintConfirm()
	b.Focus = -1
	b.Forms.ClearControl()
	b.Selection = Selection{Caret: cell, KeyCursor: pos, Mode: SelectionCaret}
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
	b.Selection.KeyAnchor = b.Selection.KeyCursor
	b.Selection.Anchor = b.Selection.Caret
	b.Selection.Cursor = b.Selection.Caret
	b.Selection.Mode = SelectionSelect
	b.status = selectionSelectHint
}

func (b *Session) moveSelectionCaret(dx, dy int) {
	pos, ok := b.selectionPosition()
	if !ok {
		return
	}
	if dx != 0 {
		old := b.Selection.Caret
		for i := 0; i < 4; i++ {
			next := moveCaretHorizontal(b.Layout, pos, dx)
			if next == pos || next.frag < 0 {
				pos = next
				break
			}
			pos = next
			if caretCellAt(&b.Layout.Frags[pos.frag], pos.off) != old {
				break
			}
		}
	} else if dy != 0 {
		pos = moveCaretVertical(b.Layout, pos, dy, b.Selection.Caret.X)
	}
	b.setSelectionCaret(pos)
}

func (b *Session) moveSelectionWord(dir int) {
	pos, ok := b.selectionPosition()
	if !ok {
		return
	}
	b.setSelectionCaret(moveCaretWord(b.Layout, pos, dir))
}

func (b *Session) moveSelectionLineStart() {
	if b.Layout == nil {
		return
	}
	if first, _, ok := lineRun(b.Layout, b.Selection.Caret); ok {
		b.setSelectionCaret(textPos{frag: first, off: 0})
	}
}

func (b *Session) moveSelectionLineEnd() {
	if b.Layout == nil {
		return
	}
	if _, last, ok := lineRun(b.Layout, b.Selection.Caret); ok {
		b.setSelectionCaret(textPos{frag: last, off: len(b.Layout.Frags[last].Text)})
	}
}

func (b *Session) moveSelectionDocStart() {
	if b.Layout == nil {
		return
	}
	if pos, _, ok := firstTextPosition(b.Layout, 0, b.Layout.Height); ok {
		b.setSelectionCaret(pos)
	}
}

func (b *Session) moveSelectionDocEnd() {
	if b.Layout == nil {
		return
	}
	if pos, _, ok := lastTextPosition(b.Layout); ok {
		b.setSelectionCaret(pos)
	}
}

func (b *Session) selectionPosition() (textPos, bool) {
	if b.Layout == nil {
		return textPos{}, false
	}
	pos := b.Selection.KeyCursor
	if pos.frag >= 0 && pos.frag < len(b.Layout.Frags) && b.Layout.Frags[pos.frag].Kind == FragText {
		return pos, true
	}
	p, ok := selectionPoint(b.Layout, b.Selection.Caret)
	if !ok {
		return textPos{}, false
	}
	return textPos{frag: p.frag, off: p.off}, true
}

func (b *Session) setSelectionCaret(pos textPos) {
	if b.Layout == nil || pos.frag < 0 || pos.frag >= len(b.Layout.Frags) {
		return
	}
	b.Selection.KeyCursor = pos
	b.Selection.Caret = caretCellAt(&b.Layout.Frags[pos.frag], pos.off)
	if b.Width > 0 && b.Selection.Caret.X >= b.Width {
		b.Selection.Caret.X = b.Width - 1
	}
	if b.Selection.Mode == SelectionSelect {
		b.Selection.Cursor = b.Selection.Caret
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

func firstTextPosition(layout *Layout, scroll, height int) (textPos, CellPos, bool) {
	if layout == nil || height < 1 {
		return textPos{}, CellPos{}, false
	}
	best := -1
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 {
			continue
		}
		if f.Y < scroll || f.Y >= scroll+height {
			continue
		}
		if best < 0 || f.Y < layout.Frags[best].Y ||
			(f.Y == layout.Frags[best].Y && f.X < layout.Frags[best].X) {
			best = i
		}
	}
	if best < 0 {
		return textPos{}, CellPos{}, false
	}
	f := &layout.Frags[best]
	return textPos{frag: best}, CellPos{X: f.X, Y: f.Y}, true
}

func lastTextPosition(layout *Layout) (textPos, CellPos, bool) {
	if layout == nil {
		return textPos{}, CellPos{}, false
	}
	best := -1
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 {
			continue
		}
		if best < 0 || f.Y > layout.Frags[best].Y ||
			(f.Y == layout.Frags[best].Y && f.X >= layout.Frags[best].X) {
			best = i
		}
	}
	if best < 0 {
		return textPos{}, CellPos{}, false
	}
	f := &layout.Frags[best]
	pos := textPos{frag: best, off: len(f.Text)}
	return pos, caretCellAt(f, pos.off), true
}

func moveCaretHorizontal(layout *Layout, pos textPos, dir int) textPos {
	f := &layout.Frags[pos.frag]
	if dir > 0 {
		if pos.off < len(f.Text) {
			_, size := utf8.DecodeRuneInString(f.Text[pos.off:])
			pos.off += size
		} else {
			pos = adjacentText(layout, pos.frag, 1)
		}
	} else {
		if pos.off > 0 {
			_, size := utf8.DecodeLastRuneInString(f.Text[:pos.off])
			pos.off -= size
		} else {
			pos = adjacentText(layout, pos.frag, -1)
		}
	}
	if pos.frag < 0 {
		return textPos{frag: -1}
	}
	for blankText(&layout.Frags[pos.frag]) {
		next := adjacentText(layout, pos.frag, dir)
		if next.frag < 0 {
			break
		}
		pos = next
	}
	return pos
}

// adjacentText returns the first/last boundary of the next non-empty text
// fragment in layout order. It skips non-text fragments but not blank text;
// the caller skips whitespace-only fragments so a wheel of space does not need
// an extra key press.
func adjacentText(layout *Layout, frag, dir int) textPos {
	for i := frag + dir; i >= 0 && i < len(layout.Frags); i += dir {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || f.W < 1 {
			continue
		}
		if dir > 0 {
			return textPos{frag: i, off: 0}
		}
		return textPos{frag: i, off: len(f.Text)}
	}
	return textPos{frag: -1}
}

func blankText(f *Frag) bool {
	for _, r := range f.Text {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}

func moveCaretVertical(layout *Layout, pos textPos, dy, x int) textPos {
	if dy == 0 || layout == nil {
		return pos
	}
	step := 1
	if dy < 0 {
		step = -1
	}
	targetY := layout.Frags[pos.frag].Y + dy
	if targetY < 0 {
		targetY = 0
		step = 1
	} else if targetY >= layout.Height {
		targetY = layout.Height - 1
		step = -1
	}
	for targetY >= 0 && targetY < layout.Height {
		if p, ok := selectionPoint(layout, CellPos{X: x, Y: targetY}); ok {
			return textPos{frag: p.frag, off: p.off}
		}
		targetY += step
	}
	return pos
}

func moveCaretWord(layout *Layout, pos textPos, dir int) textPos {
	for i := pos.frag; i >= 0 && i < len(layout.Frags); i += dir {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || blankText(f) {
			continue
		}
		if i == pos.frag {
			if dir > 0 {
				if off := nextWordStart(f.Text, pos.off); off < len(f.Text) {
					return textPos{frag: i, off: off}
				}
			} else if off := prevWordStart(f.Text, pos.off); off < pos.off {
				return textPos{frag: i, off: off}
			}
			continue
		}
		if dir > 0 {
			if off := firstWordStart(f.Text); off < len(f.Text) {
				return textPos{frag: i, off: off}
			}
		} else if off := lastWordStart(f.Text); off < len(f.Text) {
			return textPos{frag: i, off: off}
		}
	}
	return pos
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
		// A boundary after the last rune sits one cell past the text, so the
		// caret visibly leaves the word instead of sitting on its last cell.
		x = f.X + f.W
	} else if x >= f.X+f.W {
		x = f.X + f.W - 1
	}
	if x < f.X {
		x = f.X
	}
	return CellPos{X: x, Y: f.Y}
}

// lineRun returns the first and last text fragment indexes of the visual line
// around c. Whitespace-only fragments join their neighbours so Home/End reach
// the whole line rather than one word fragment.
func lineRun(layout *Layout, c CellPos) (int, int, bool) {
	var idxs []int
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind == FragText && f.Text != "" && f.W > 0 && f.Y == c.Y {
			idxs = append(idxs, i)
		}
	}
	if len(idxs) == 0 {
		return 0, 0, false
	}
	sort.Slice(idxs, func(a, b int) bool { return layout.Frags[idxs[a]].X < layout.Frags[idxs[b]].X })
	at := 0
	for i, idx := range idxs {
		f := &layout.Frags[idx]
		if c.X < f.X+f.W {
			at = i
			break
		}
		at = i
	}
	lo, hi := at, at
	for lo > 0 {
		prev := &layout.Frags[idxs[lo-1]]
		cur := &layout.Frags[idxs[lo]]
		if cur.X-(prev.X+prev.W) > 1 {
			break
		}
		lo--
	}
	for hi+1 < len(idxs) {
		cur := &layout.Frags[idxs[hi]]
		next := &layout.Frags[idxs[hi+1]]
		if next.X-(cur.X+cur.W) > 1 {
			break
		}
		hi++
	}
	return idxs[lo], idxs[hi], true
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
