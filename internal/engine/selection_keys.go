package engine

import (
	"unicode"
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

const (
	selectionCaretHint  = "Caret: move · v select · f/F link · y link"
	selectionSelectHint = "Selecting: move · y copy"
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
	b.setPageHover(nil)
	b.status = b.selectionStatus(selectionCaretHint)
}

func (b *Session) handleSelectionKey(k string) bool {
	action, ok := b.selectionAction(k)
	if !ok {
		return false
	}
	switch action {
	case keymap.ActionSelectionCancel:
		b.escapeSelection()
	case keymap.ActionSelectionToggle:
		b.toggleSelectionRange()
	case keymap.ActionSelectionCopy:
		switch {
		case b.Selection.Mode == SelectionSelect && b.Selection.Has():
			b.copySelection()
		case b.Selection.Mode == SelectionCaret:
			b.copyCaretLink()
		default:
			b.status = "Nothing selected"
		}
	case keymap.ActionSelectionHintFollow:
		if b.Selection.Mode == SelectionCaret {
			b.followCaretLink(false)
		}
	case keymap.ActionSelectionHintBackground:
		if b.Selection.Mode == SelectionCaret {
			b.followCaretLink(true)
		}
	case keymap.ActionSelectionLinkPreview:
		if b.Selection.Mode == SelectionCaret {
			b.previewCaretLink()
		}
	case keymap.ActionSelectionOpen:
		if b.Selection.Mode == SelectionCaret {
			b.activateCaretCell()
		}
	case keymap.ActionSelectionLeft:
		b.moveSelectionCaret(-1, 0)
	case keymap.ActionSelectionRight:
		b.moveSelectionCaret(1, 0)
	case keymap.ActionSelectionUp:
		b.moveSelectionCaret(0, -1)
	case keymap.ActionSelectionDown:
		b.moveSelectionCaret(0, 1)
	case keymap.ActionSelectionWordLeft:
		b.moveSelectionWord(-1)
	case keymap.ActionSelectionWordRight:
		b.moveSelectionWord(1)
	case keymap.ActionSelectionLineStart:
		b.moveSelectionLineStart()
	case keymap.ActionSelectionLineEnd:
		b.moveSelectionLineEnd()
	case keymap.ActionSelectionDocStart:
		b.moveSelectionDocStart()
	case keymap.ActionSelectionDocEnd:
		b.moveSelectionDocEnd()
	case keymap.ActionSelectionHalfUp:
		b.moveSelectionCaret(0, -b.viewportHeight()/2)
	case keymap.ActionSelectionHalfDown:
		b.moveSelectionCaret(0, b.viewportHeight()/2)
	case keymap.ActionSelectionPageUp:
		b.moveSelectionCaret(0, -b.pageSelectionStep())
	case keymap.ActionSelectionPageDown:
		b.moveSelectionCaret(0, b.pageSelectionStep())
	}
	return false
}

func (b *Session) pageSelectionStep() int {
	n := b.viewportHeight() - 1
	if n < 1 {
		n = 1
	}
	return n
}

// followCaretLink follows the link under the caret, or opens it in a
// background tab for F. Following in the current tab clears the range because
// navigation leaves the text behind; a background tab keeps the caret intact.
// copyCaretLink copies the destination of the link under the caret. With no
// link there it keeps the existing caret-mode behavior and copies the page URL.
func (b *Session) copyCaretLink() {
	if b.Layout == nil {
		b.copySelection()
		return
	}
	idx := b.linkAt(b.Selection.Caret.X, b.Selection.Caret.Y)
	if idx < 0 || idx >= len(b.Layout.Links) {
		b.copySelection()
		return
	}
	href := b.resolveHref(b.Layout.Links[idx].Href)
	if href == "" {
		b.status = "Link has no address"
		return
	}
	if b.copyText(href) {
		b.status = "Copied link"
	}
}

// previewPointerLink resolves hover at the pointer and opens the same link
// preview as ctrl+right-click. It is the keyboard fallback when a terminal
// consumes ctrl+left for its own context menu.
func (b *Session) previewPointerLink() {
	if b.Layout == nil {
		return
	}
	if !b.pointerSet {
		b.status = "No link here"
		return
	}
	b.dispatchHover()
	b.previewLinkIndex(b.Hover)
}

// previewCaretLink previews the link under the keyboard caret.
func (b *Session) previewCaretLink() {
	if b.Layout == nil {
		return
	}
	b.dispatchHover()
	b.previewLinkIndex(b.linkAt(b.Selection.Caret.X, b.Selection.Caret.Y))
}

// previewLinkIndex opens the destination overlay for a resolved link, or keeps
// the existing no-link status.
func (b *Session) previewLinkIndex(idx int) {
	if idx < 0 || b.Layout == nil || idx >= len(b.Layout.Links) {
		b.status = "No link here"
		return
	}
	href := b.resolveHref(b.Layout.Links[idx].Href)
	if href == "" {
		b.status = "Link has no address"
		return
	}
	b.emitLinkPreview(href, idx)
}

func (b *Session) followCaretLink(newTab bool) {
	if b.Layout == nil {
		return
	}
	idx := b.linkAt(b.Selection.Caret.X, b.Selection.Caret.Y)
	if idx < 0 || idx >= len(b.Layout.Links) {
		b.status = "No link here"
		return
	}
	li := b.Layout.Links[idx]
	if newTab {
		href := b.resolveHref(li.Href)
		if href == "" {
			b.status = "Link has no address"
			return
		}
		b.emitOpenTab(href, false)
		b.status = b.selectionStatus("Opened link in a new tab")
		return
	}
	b.clearSelection()
	b.FollowLink(idx)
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
		b.updateCaretHover()
		b.status = b.selectionStatus(selectionCaretHint)
		return
	}
	b.clearSelection()
	b.status = "Selection cancelled"
}

func (b *Session) startSelectionRange() {
	b.Selection.Anchor = b.Selection.Caret
	b.Selection.Cursor = b.Selection.Caret
	b.Selection.Mode = SelectionSelect
	b.updateCaretHover()
	b.status = b.selectionStatus(selectionSelectHint)
}

// moveSelectionCaret moves the caret by exact viewport cells. It does not snap
// to text fragments, so empty cells and gaps are valid caret positions.
func (b *Session) moveSelectionCaret(dx, dy int) {
	cell := b.Selection.Caret
	cell.X += dx
	cell.Y += dy
	b.setSelectionCaret(cell)
}

// moveSelectionWord moves the caret to the next or previous word boundary. It
// is the one text-aware move in an otherwise cell-based caret.
func (b *Session) moveSelectionWord(dir int) {
	if b.Layout == nil {
		return
	}
	b.setSelectionCaret(moveCaretWord(b.Layout, b.Selection.Caret, dir))
}

func (b *Session) moveSelectionLineStart() {
	cell := b.Selection.Caret
	cell.X = 0
	b.setSelectionCaret(cell)
}

func (b *Session) moveSelectionLineEnd() {
	if b.Layout == nil {
		return
	}
	cell := b.Selection.Caret
	cell.X = b.Layout.Width - 1
	b.setSelectionCaret(cell)
}

func (b *Session) moveSelectionDocStart() {
	cell := b.Selection.Caret
	cell.Y = 0
	b.setSelectionCaret(cell)
}

func (b *Session) moveSelectionDocEnd() {
	if b.Layout == nil {
		return
	}
	cell := b.Selection.Caret
	cell.Y = b.Layout.Height - 1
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
	b.updateCaretHover()
	if b.Selection.Mode == SelectionSelect {
		if b.Selection.Has() {
			b.status = b.selectionStatus(b.Selection.Summary(b.Layout))
		} else {
			b.status = b.selectionStatus(selectionSelectHint)
		}
	} else {
		b.status = b.selectionStatus(selectionCaretHint)
	}
}

// activateCaretCell acts on the page under the caret like a left click. Form
// controls run the mouse-press path: text and range inputs take focus and leave
// caret mode so their own cursor is visible, while toggles, select menus and
// upload notices keep the caret in place for further keyboard movement. A link
// follows in the current tab; anything else receives the same click a mouse
// would send, which lets scripted elements and buttons respond.
func (b *Session) activateCaretCell() {
	if b.Layout == nil {
		return
	}
	x, y := b.Selection.Caret.X, b.Selection.Caret.Y
	if n := b.nodeAt(x, y); n != nil {
		target := n
		if t := b.resolveLabelTarget(n); t != nil {
			target = t
		}
		if IsTextInput(target) || IsRangeInput(target) {
			// Input mode owns the caret; the yellow selection caret would paint
			// over the field cursor and go stale while typing.
			b.clearSelection()
			b.pressControlAt(x, y)
			return
		}
	}
	if b.pressControlAt(x, y) {
		return
	}
	if b.linkAt(x, y) >= 0 {
		b.followCaretLink(false)
		return
	}
	b.clickContent(x, y)
	if b.Selection.Mode != SelectionOff && b.status == "" &&
		b.dialog == nil && b.download == nil && b.notice == nil && b.selectMenu == nil {
		b.status = "No link here"
	}
}

// updateCaretHover clears a mouse hover when the caret is not active. Hover
// inside caret mode only changes when the user presses Alt-h.
func (b *Session) updateCaretHover() {
	if b.Selection.Mode != SelectionCaret || b.Layout == nil {
		b.setPageHover(nil)
	}
}

// selectionStatus appends the resolved target when the caret is on a link.
// Range mode is only for selecting and copying, so it never shows a link.
func (b *Session) selectionStatus(base string) string {
	if b.Selection.Mode != SelectionCaret {
		return base
	}
	if href := b.caretLinkURL(); href != "" {
		return base + " · " + href
	}
	return base
}

func (b *Session) caretLinkURL() string {
	if b.Layout == nil {
		return ""
	}
	idx := b.linkAt(b.Selection.Caret.X, b.Selection.Caret.Y)
	if idx < 0 || idx >= len(b.Layout.Links) {
		return ""
	}
	li := b.Layout.Links[idx]
	if href := b.resolveHref(li.Href); href != "" {
		return href
	}
	return li.Href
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

func moveCaretWord(layout *Layout, c CellPos, dir int) CellPos {
	p, ok := selectionPoint(layout, c)
	if !ok {
		return c
	}
	for i := p.frag; i >= 0 && i < len(layout.Frags); i += dir {
		f := &layout.Frags[i]
		if f.Kind != FragText || f.Text == "" || blankText(f) {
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
		x = f.X + f.W
	} else if x >= f.X+f.W {
		x = f.X + f.W - 1
	}
	if x < f.X {
		x = f.X
	}
	return CellPos{X: x, Y: f.Y}
}

func blankText(f *Frag) bool {
	for _, r := range f.Text {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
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
