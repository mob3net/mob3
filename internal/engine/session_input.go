package engine

import (
	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/movekeys"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"strings"
)

// linkAt returns the index of the link covering document cell (x, y), or -1.
func (b *Session) linkAt(x, y int) int { return b.LinkAt(x, y) }

func (b *Session) submitInput() {
	n := b.Forms.InputFocus
	if n == nil {
		return
	}
	form := NearestForm(n)
	b.setInputFocus(nil)
	if form != nil {
		b.submitForm(form)
	}
}

// nodeAt returns the nearest element under a document cell, or nil.
func (b *Session) nodeAt(x, y int) *Node { return b.NodeAt(x, y) }

// liveNode reports whether n belongs to the current page document. Reader mode
// lays out a detached extraction, so synthetic events must not be dispatched on
// those clones.
func (b *Session) liveNode(n *Node) bool {
	if b.Page == nil || n == nil {
		return false
	}
	for p := n; p != nil; p = p.Parent {
		if p == b.Page.Root {
			return true
		}
	}
	return false
}

// emitOpenTab asks the front end to open a link in a new tab. Foreground tabs
// are selected; middle-click and hint requests stay in the background. It
// reports whether a front end took the request; headless automation has no
// tab UI, so a new-tab link there cannot be followed.
func (b *Session) emitOpenTab(url string, foreground bool) bool {
	if b == nil || b.sessionOut == nil || url == "" {
		return false
	}
	_ = b.sessionOut.Send(protocol.Event{Body: protocol.OpenTab{URL: url, Foreground: foreground}})
	return true
}

// newTabUnavailable is the status shown when a new-tab link cannot be
// followed because no front end can open a tab. The automation snapshot
// reports it so a caller does not mistake the click for a navigation.
const newTabUnavailable = "New-tab link not followed: no tabs in this mode"

// emitLinkPreview asks the front end to show a link destination.
func (b *Session) emitLinkPreview(url string, target int) {
	if b == nil || b.sessionOut == nil || url == "" {
		return
	}
	_ = b.sessionOut.Send(protocol.Event{Body: protocol.LinkPreview{URL: url, Target: target}})
}

// clickContent follows a link under the pointer, or clears link focus.
// JavaScript click handlers run first and may prevent navigation.
func (b *Session) clickContent(x, docY int) {
	if b.JS != nil {
		b.JS.NoteUserActivation()
	}
	// Clicking away from a text field leaves it, like a browser. A click on the
	// field itself keeps the focus that the press already installed.
	if n := b.nodeAt(x, docY); n == nil || !IsTextInput(n) {
		b.Forms.ClearInputFocus()
	}
	b.clearControlFocus()
	if idx := b.linkAt(x, docY); idx >= 0 {
		li := b.Layout.Links[idx]
		if b.JS != nil && b.liveNode(li.Node) {
			if b.JS.DispatchClick(li.Node) {
				if b.JS.EventErr() && linkFallbackOK(li.Href) {
					b.Focus = idx
					b.followLink(li)
					return
				}
				if b.JS.ConsumeDirty() {
					b.rebuild()
				}
				b.consumePendingJS()
				return
			}
		}
		if b.consumePendingJS() {
			return
		}
		b.Focus = idx
		// The click handlers already ran above; following must not dispatch the
		// same click a second time (a link whose handler returns true would run
		// twice, so dialogs would reopen).
		b.followLink(li)
		return
	}
	n := b.nodeAt(x, docY)
	if target := b.resolveLabelTarget(n); target != nil {
		n = target
	}
	if n != nil && IsDisabledControl(n) {
		b.Focus = -1
		b.status = ""
		return
	}
	prevented := false
	if b.JS != nil && b.liveNode(n) {
		prevented = b.JS.DispatchClick(n)
		if b.JS.ConsumeDirty() {
			b.rebuild()
		}
	}
	if b.consumePendingJS() {
		return
	}
	// Submit-style controls act on release so click handlers on the button run
	// first, and type=button/reset controls are not mistaken for submits.
	if n != nil && isSubmitControl(n) && !prevented {
		b.submitNode(n)
		return
	}
	b.Focus = -1
	b.status = ""
}

// activateDefault runs the default action of a scripted element.click() after
// its click event was not prevented. Links, submit and reset controls, toggles,
// file notices and focus behave like a real pointer activation; selects keep
// their popup a user-interface action.
func (b *Session) activateDefault(n *Node) {
	if n == nil || IsDisabledControl(n) {
		return
	}
	if target := b.resolveLabelTarget(n); target != nil {
		n = target
		if IsDisabledControl(n) {
			return
		}
	}
	if a := NearestAnchor(n); a != nil {
		b.followLink(&LinkInfo{Node: a, Href: a.Attr("href")})
		return
	}
	switch {
	case IsFileInput(n):
		b.requestFile(n)
	case isSubmitControl(n):
		b.submitNode(n)
	case isResetControl(n):
		if form := NearestForm(n); form != nil {
			b.resetForm(form, true)
		}
	case n.Tag == "select":
		// The select popup is a user-interface action, not a scripted one.
	case isToggleControl(n):
		b.toggleControl(n)
	case IsTextInput(n), IsRangeInput(n):
		b.setInputFocus(n)
	}
}

// pressControlAt applies the mouse-press action for a form control under a
// document cell: file uploads show the notice, checkboxes/radios/selects
// toggle or open, and text/range inputs take focus and place the cursor. It
// reports whether a control consumed the press.
func (b *Session) pressControlAt(x, docY int) bool {
	n := b.nodeAt(x, docY)
	if n == nil {
		return false
	}
	if target := b.resolveLabelTarget(n); target != nil {
		n = target
	}
	if IsFileInput(n) {
		b.Selecting = false
		b.requestFile(n)
		return true
	}
	if isToggleControl(n) {
		b.Selecting = false
		b.toggleControl(n)
		return true
	}
	if IsTextInput(n) {
		b.Selecting = false
		cursor, ok := formClickOffset(b.Layout, n, x, docY)
		b.setInputFocus(n)
		b.Forms.BreakInputRun(n)
		if ok {
			n.InputCursor = cursor
			b.Forms.InputSelectAll = false
			b.refreshInputCursor(n)
		}
		return true
	}
	if IsRangeInput(n) {
		b.Selecting = false
		if dir := b.rangeSideAt(n, x, docY); dir != 0 {
			if b.Forms.InputFocus != n {
				b.setInputFocus(n)
			}
			b.adjustRange(n, float64(dir))
		} else {
			b.setInputFocus(n)
		}
		return true
	}
	return false
}

// HandleMouse processes a decoded mouse event. It returns true when the
// browser should quit.
func (b *Session) HandleMouse(ev MouseEvent) bool {
	if ev.Shift && ev.Button != MouseButtonRight {
		// Most terminals handle Shift+drag themselves and never send this. If
		// one does forward it, leave the event alone and write nothing so a
		// terminal-native selection is not cleared by a redraw.
		return false
	}
	// The copy confirmation holds the footer line until the pointer moves or
	// the page scrolls, then normal hover/status reporting resumes.
	if (ev.Motion || ev.Wheel != 0) && b.status == "Copied URL" {
		b.status = ""
	}
	if b.LinkHints && (ev.Press || ev.Wheel != 0) {
		b.clearLinkHints()
	}
	if b.HintConfirm && (ev.Press || ev.Wheel != 0) {
		b.clearHintConfirm()
	}
	if ev.Press && !ev.Motion && b.Selection.Mode != SelectionOff {
		b.clearSelection()
		b.status = ""
	}
	x := ev.X - 1
	y := ev.Y - 1
	if x >= 0 && y >= 0 {
		b.pointerX, b.pointerY = x, y
		b.pointerSet = true
	}
	if x < 0 || y < 0 || x >= b.Width || y >= b.Height {
		b.setPageHover(nil)
		return false
	}
	if !ev.Press && b.Selecting {
		top, bottom := b.viewport()
		if y < top || y >= bottom {
			b.Selecting = false
			if b.hasSelection() {
				b.status = b.selectionSummary()
			}
		}
	}
	if ev.Wheel != 0 {
		if b.scrollTextareaAt(x, y, movekeys.WheelDelta(ev.Wheel)) {
			return false
		}
		b.scrollBy(movekeys.WheelDelta(ev.Wheel))
		return false
	}
	top, bottom := b.viewport()
	if y < top || y >= bottom {
		if ev.Motion {
			b.Hover = -1
			b.setPageHover(nil)
		}
		return false
	}
	if ev.Motion && !b.Selecting {
		return false
	}
	if ev.Motion && ev.Press {
		b.updateSelection(x, y, top, bottom)
		return false
	}
	if ev.Press {
		switch ev.Button {
		case MouseButtonMiddle:
			docY := b.Scroll + (y - top)
			if n := b.nodeAt(x, docY); n != nil {
				if a := NearestAnchor(n); a != nil {
					if href := strings.TrimSpace(a.Attr("href")); href != "" {
						b.emitOpenTab(b.resolveHref(href), false)
					}
				}
			}
			return false
		case MouseButtonRight:
			docY := b.Scroll + (y - top)
			if ev.Ctrl {
				// Ctrl+right-click is the browser override: show the link
				// destination before following or copying it. Alt remains an
				// alias for terminals that send it.
				if idx := b.linkAt(x, docY); idx >= 0 && b.Layout != nil && idx < len(b.Layout.Links) {
					b.emitLinkPreview(b.resolveHref(b.Layout.Links[idx].Href), idx)
				}
				return false
			}
			if b.JS != nil {
				n := b.nodeAt(x, docY)
				b.JS.DispatchMouse(n, "mousedown", x, y-top, docY, 2, ev.Shift)
				b.JS.DispatchMouse(n, "contextmenu", x, y-top, docY, 2, ev.Shift)
			}
			return false
		case MouseButtonLeft:
			if ev.Ctrl {
				// Ctrl+left-click resolves page hover at the pointer without
				// following a link or starting a drag selection.
				b.dispatchHover()
				return false
			}
			docY := b.Scroll + (y - top)
			if b.pressControlAt(x, docY) {
				return false
			}
			b.setInputFocus(nil)
			b.startSelection(CellPos{X: x, Y: docY})
			b.status = ""
		}
		return false
	}
	if ev.Button == MouseButtonRight {
		if !ev.Press && b.JS != nil {
			docY := b.Scroll + (y - top)
			b.JS.DispatchMouse(b.nodeAt(x, docY), "mouseup", x, y-top, docY, 2, ev.Shift)
		}
		return false
	}
	// Button release: a drag keeps the selection, a plain click acts.
	if b.Selecting {
		moved := b.hasSelection()
		b.Selecting = false
		if moved {
			b.status = b.selectionSummary()
		} else if y >= top && y < bottom {
			b.clickContent(x, b.Scroll+(y-top))
		}
	}
	// Do not restore the hovered-link line while the copy confirmation is
	// showing: releasing the right button would otherwise hide it at once.
	// Pointer motion has already cleared the message, so hover resumes then.
	return false
}

// scrollTextareaAt scrolls an overflowing textarea under the pointer instead of
// the page. It reports whether the wheel was consumed.
func (b *Session) scrollTextareaAt(x, y, delta int) bool {
	if b.Layout == nil || delta == 0 {
		return false
	}
	top, bottom := b.viewport()
	if y < top || y >= bottom {
		return false
	}
	n := b.nodeAt(x, b.Scroll+(y-top))
	for n != nil && n.Tag != "textarea" {
		n = n.Parent
	}
	if n == nil {
		return false
	}
	boxW := 0
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Node == n && f.Kind == FragText {
			boxW = f.W
			break
		}
	}
	inner := boxW - 3
	if inner < 1 {
		return false
	}
	lines, _, _, _ := textareaLinesCursor(n, inner)
	height := textareaVisibleRows(n, len(lines))
	maxScroll := len(lines) - height
	if maxScroll <= 0 {
		return false
	}
	scroll := n.TextareaScroll
	if scroll < 0 {
		scroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	next := scroll + delta
	if next < 0 {
		next = 0
	}
	if next > maxScroll {
		next = maxScroll
	}
	if next != scroll {
		n.TextareaScroll = next
		if !b.updateInputFragments(n) {
			b.rebuild()
		}
	}
	return true
}

// exitHint is shown after Escape so users can find the quit and help keys.
const exitHint = "q Quit / ? Help"

// quitConfirmText is shown before quitting; only y/Y confirms.
const quitConfirmText = "Are you sure you want to quit? (y)"

// HandleKey processes one content key. Shell keys are front-end-owned; this
// path keeps page movement, forms, find navigation, hints and selection.
func (b *Session) HandleKey(k string) bool {
	b.resetAutoNavigationBudget()
	if ev, ok := ParseMouseToken(k); ok {
		return b.HandleMouse(ev)
	}
	if k == "alt-h" {
		b.dispatchHover()
		return false
	}
	return b.handlePageKey(k)
}

// handlePageKey routes keys that belong to page content, forms, links, find
// navigation and viewport movement.
func (b *Session) handlePageKey(k string) bool {
	if b.JS != nil {
		b.JS.NoteUserActivation()
	}
	if b.Forms.InputFocus != nil {
		return b.handleInputKey(k)
	}
	if b.Forms.ControlFocus != nil {
		return b.handleControlKey(k)
	}
	if b.LinkHints {
		return b.handleLinkHintKey(k)
	}
	if b.HintConfirm {
		return b.handleHintConfirmKey(k)
	}
	if b.Selection.Mode != SelectionOff {
		return b.handleSelectionKey(k)
	}
	if k == "esc" && (b.Loading || b.DeferredImages) {
		b.stopLoading()
		return false
	}
	if action, ok := b.pageAction(k); ok {
		switch action {
		case keymap.ActionPageScrollLineUp:
			b.applyMove(movekeys.LineUp)
		case keymap.ActionPageScrollLineDown:
			b.applyMove(movekeys.LineDown)
		case keymap.ActionPageScrollHalfUp:
			b.applyMove(movekeys.HalfUp)
		case keymap.ActionPageScrollHalfDown:
			b.applyMove(movekeys.HalfDown)
		case keymap.ActionPageScrollPageUp:
			b.applyMove(movekeys.PageUp)
		case keymap.ActionPageScrollPageDown:
			b.applyMove(movekeys.PageDown)
		case keymap.ActionPageScrollTop:
			b.applyMove(movekeys.Top)
		case keymap.ActionPageScrollBottom:
			b.applyMove(movekeys.Bottom)
		case keymap.ActionPageFocusNext:
			b.tabStep(1)
		case keymap.ActionPageFocusPrevious:
			b.tabStep(-1)
		case keymap.ActionPageFocusFollow:
			b.followFocused()
		case keymap.ActionPageSelectionStart:
			b.startKeyboardSelection()
		case keymap.ActionPageHintFollow:
			b.openLinkHints(protocol.HintFollow)
		case keymap.ActionPageHintBackground:
			b.openLinkHints(protocol.HintNewTab)
		case keymap.ActionPageHintPreview:
			b.openLinkHints(protocol.HintPreview)
		case keymap.ActionPageLinkPreview:
			b.previewPointerLink()
		case keymap.ActionPageHintDismiss:
			b.openDismissHints()
		case keymap.ActionPageFindNext:
			if b.FindText != "" && b.FindScope == findScopePage {
				b.findNext(1)
			}
		case keymap.ActionPageFindPrevious:
			if b.FindText != "" && b.FindScope == findScopePage {
				b.findNext(-1)
			}
		case keymap.ActionPageCopySelection:
			b.copySelection()
		case keymap.ActionPageCopyPage:
			b.copyPageText()
		case keymap.ActionPageCopyViewport:
			b.copyViewportText()
		case keymap.ActionPageEscape:
			if b.FindText != "" {
				b.clearFind()
			}
			b.Focus = -1
			b.clearControlFocus()
			b.clearSelection()
			if b.pageStopped {
				b.status = "Page stopped"
			} else {
				b.status = exitHint
			}
		}
	}
	return false
}

// Mouse types live in the frontend; these aliases keep session call sites and
// tests on the existing API during the migration.
type MouseEvent = protocol.MouseEvent

const (
	MouseButtonLeft    = protocol.MouseButtonLeft
	MouseButtonMiddle  = protocol.MouseButtonMiddle
	MouseButtonRight   = protocol.MouseButtonRight
	MouseButtonBack    = protocol.MouseButtonBack
	MouseButtonForward = protocol.MouseButtonForward
)

func ParseMouseToken(tok string) (MouseEvent, bool) { return protocol.ParseMouseToken(tok) }

func mouseToken(ev MouseEvent) string { return protocol.MouseToken(ev) }

func parseSGRMouse(params string, release bool) (MouseEvent, bool) {
	return protocol.ParseSGRMouse(params, release)
}

func parseX10Mouse(b, x, y byte) (MouseEvent, bool) {
	return protocol.ParseX10Mouse(b, x, y)
}
