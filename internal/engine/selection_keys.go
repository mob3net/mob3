package engine

import "browser/internal/movekeys"

const (
	selectionCaretHint  = "Caret: move · v select · Esc cancel"
	selectionSelectHint = "Selecting: move · y copy · Esc cancel"
)

// startKeyboardSelection enters caret mode at the first text cell currently
// visible. A second v anchors the caret and starts the range.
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
	case "esc":
		b.escapeSelection()
		return false
	case "v", "V":
		b.toggleSelectionRange()
		return false
	case "y":
		if b.Selection.Mode == SelectionSelect && b.Selection.Has() {
			b.copySelection()
		} else {
			b.status = "Nothing selected"
		}
		return false
	case "h", "left":
		b.moveSelectionCaret(-1, 0)
		return false
	case "l", "right":
		b.moveSelectionCaret(1, 0)
		return false
	}
	if m, ok := movekeys.Lookup(k); ok {
		b.moveSelectionMove(m)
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

// escapeSelection steps back one level: a range returns to the caret at its
// moving end, and a caret exits selection mode.
func (b *Session) escapeSelection() {
	if b.Selection.Mode == SelectionSelect {
		b.Selection.Anchor = CellPos{}
		b.Selection.Cursor = CellPos{}
		b.Selection.Mode = SelectionCaret
		b.status = selectionCaretHint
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

// moveSelectionCaret moves the caret by exact viewport cells. It does not snap
// to text fragments, so empty cells and gaps are valid caret positions.
func (b *Session) moveSelectionCaret(dx, dy int) {
	cell := b.Selection.Caret
	cell.X += dx
	cell.Y += dy
	b.setSelectionCaret(cell)
}

// moveSelectionMove applies the same movement table the page uses: line,
// half-page, page and top/bottom steps move the caret instead of the viewport.
func (b *Session) moveSelectionMove(m movekeys.Move) {
	if b.Layout == nil {
		return
	}
	cell := b.Selection.Caret
	switch m {
	case movekeys.Top:
		cell.Y = 0
	case movekeys.Bottom:
		cell.Y = b.Layout.Height - 1
	default:
		if delta, ok := m.Delta(b.viewportHeight()); ok {
			cell.Y += delta
		}
	}
	b.setSelectionCaret(cell)
}

func (b *Session) setSelectionCaret(cell CellPos) {
	if b.Layout == nil {
		return
	}
	maxX := b.Layout.Width - 1
	if maxX < 0 {
		maxX = 0
	}
	if cell.X < 0 {
		cell.X = 0
	} else if cell.X > maxX {
		cell.X = maxX
	}
	maxY := b.Layout.Height - 1
	if maxY < 0 {
		maxY = 0
	}
	if cell.Y < 0 {
		cell.Y = 0
	} else if cell.Y > maxY {
		cell.Y = maxY
	}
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
