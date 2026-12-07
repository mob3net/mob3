package frontend

import (
	"strings"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/movekeys"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textedit"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// Console sections, ordered as they are stacked in the console view. The
// values match the engine's section order.
const (
	consolePaneLogs = iota
	consolePaneRequests
	consolePaneStorage
	consolePaneHTML
	consolePaneTools
	consolePaneCount
)

const (
	consoleFooter    = " Click/Tab/h/l: section · : input · j/k d/u: scroll · y: copy all · q: quit · Esc: close "
	clearCacheText   = " Clear the resource cache? y/N "
	clearStorageText = " Clear this site's cookies and storage? y/N "
	consoleHint      = "JavaScript input"
	toolsHint        = "Tools: help · form · links · requests · logs · source · snapshot"
	requestsHint     = "Enter: details · X to clear cache"
	storageHint      = "X to clear site data"
	htmlHint         = "/ to search"
	consoleCloseIcon = " × "
)

// consoleLoadingTabs labels the five sections until the first engine view
// arrives. The engine supplies the canonical labels with their counts.
var consoleLoadingTabs = [...]string{" JS logs ", " Requests ", " Storage ", " HTML ", " Tools "}

const consoleLoadingLine = "(opening console…)"

// consoleOverlay is the full-screen JavaScript console and tools view. It owns
// the active section, scroll, input, history and quit state; the engine only
// supplies the requested section window.
type consoleOverlay struct {
	consoleActive        bool
	consoleView          protocol.ConsoleView
	consoleViewURL       string
	consolePane          int
	consoleStart         [consolePaneCount]int
	consoleTotal         [consolePaneCount]int
	consoleFollow        [consolePaneCount]bool
	consoleEdit          bool
	consoleText          string
	consoleCursor        int
	consoleRequestDetail bool
	consoleHist          [consolePaneCount]lineHistory
	consoleQuit          bool
	consoleConfirmClear  bool
	consoleClearOp       protocol.ConsoleOp
	consoleClearText     string
	consoleFindActive    bool
	consoleFind          findBar
	consoleFindLine      int
	consoleFindSet       bool
}

func (w *consoleOverlay) isOpen() bool { return w.consoleActive }

func (w *consoleOverlay) reset(l *Tab) {
	w.consoleActive = false
	w.consoleEdit = false
	w.consoleRequestDetail = false
	w.consoleQuit = false
	w.consoleConfirmClear = false
	w.consoleClearOp = 0
	w.consoleClearText = ""
	w.consoleFindActive = false
	w.consoleFindSet = false
}

// install reports that the console owns the whole screen; the caller presents
// it after every other window has republished its view.
func (w *consoleOverlay) install(l *Tab) bool {
	return true
}

func (w *consoleOverlay) close(l *Tab) {
	if !w.consoleActive {
		return
	}
	w.deactivate()
	if l.Presenter != nil {
		// Repaint the page kept from before the console so closing has the same
		// immediate feedback as opening. The engine's post-console frame
		// replaces it when the engine catches up.
		_ = l.Presenter.CloseConsole()
	}
	_ = l.Session.Send(protocol.Command{Body: protocol.ConsoleAction{Op: protocol.ConsoleClose}})
}

// deactivate drops the local window state without sending a command.
func (w *consoleOverlay) deactivate() {
	w.consoleActive = false
	w.consoleEdit = false
	w.consoleRequestDetail = false
	w.consoleQuit = false
	w.consoleConfirmClear = false
	w.consoleClearOp = 0
	w.consoleClearText = ""
	w.consoleFindActive = false
	w.consoleFindSet = false
	w.consoleFind.reset()
}

// toggle opens or closes the console from the shell key or the footer icon.
func (w *consoleOverlay) toggle(l *Tab) {
	if w.consoleActive {
		w.close(l)
		return
	}
	w.open(l)
}

func (w *consoleOverlay) open(l *Tab) {
	if w.consoleActive {
		return
	}
	w.consoleActive = true
	for i := range w.consoleStart {
		w.consoleStart[i] = -1
		w.consoleFollow[i] = true
	}
	if w.consolePane == consolePaneHTML {
		// HTML enters at its first line, like switching to it.
		w.consoleStart[consolePaneHTML] = 0
		w.consoleFollow[consolePaneHTML] = false
	}
	w.consoleEdit = false
	w.consoleRequestDetail = false
	w.consoleText = ""
	w.consoleCursor = 0
	w.consoleQuit = false
	w.consoleConfirmClear = false
	w.consoleClearOp = 0
	w.consoleClearText = ""
	w.consoleFindActive = false
	w.consoleFindSet = false
	w.consoleFind.reset()
	// Paint the window before the engine answers. The console content belongs
	// to the engine, which may be busy applying a load or an image batch, so
	// waiting for its first view would leave the key without visible feedback.
	w.prepareView(l)
	w.present(l)
	_ = l.Session.Send(protocol.Command{Body: protocol.ConsoleAction{Op: protocol.ConsoleOpen}})
	w.request(l, true)
}

// prepareView installs what the first frame can show without the engine. The
// last view is reused only for the same page, section and terminal size, so a
// navigation never flashes the previous document's logs, HTML or storage.
func (w *consoleOverlay) prepareView(l *Tab) {
	width, height := l.State.Page.Width, l.State.Page.Height
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	if w.consoleView.Width == width && w.consoleView.Height == height &&
		w.consoleView.Pane == w.consolePane && w.consoleView.Tabs != nil &&
		w.consoleViewURL == l.State.Page.URL {
		return
	}
	w.consoleView = protocol.ConsoleView{
		Width: width, Height: height, Pane: w.consolePane,
		Tabs:  append([]string(nil), consoleLoadingTabs[:]...),
		Lines: []string{consoleLoadingLine},
	}
	w.consoleTotal = [consolePaneCount]int{}
}

// applyState reports false: console state arrives as its own event, so page
// state updates keep flowing to the page underneath.
func (w *consoleOverlay) applyState(l *Tab, st protocol.State) bool { return false }

// applyView stores a content window and scrolls to a new find match when one
// arrives. It ignores a window for a section the front end has already left.
func (w *consoleOverlay) applyView(l *Tab, v protocol.ConsoleView) {
	if !w.consoleActive || v.Pane != w.consolePane {
		return
	}
	w.consoleView = v
	w.consoleViewURL = l.State.Page.URL
	w.consoleTotal[w.consolePane] = v.Total
	if w.consoleFollow[w.consolePane] && v.Total > 0 {
		want := w.maxStart()
		w.consoleStart[w.consolePane] = want
		if v.Start != want {
			w.present(l)
			w.request(l, false)
			return
		}
	} else {
		w.consoleStart[w.consolePane] = v.Start
	}
	if w.consoleFind.text != "" && v.FindLineValid && (!w.consoleFindSet || v.FindLine != w.consoleFindLine) {
		w.consoleFindLine = v.FindLine
		w.consoleFindSet = true
		if !w.lineVisible(v.FindLine) {
			start := v.FindLine
			if max := w.maxStart(); start > max {
				start = max
			}
			if start < 0 {
				start = 0
			}
			w.consoleStart[w.consolePane] = start
			w.consoleFollow[w.consolePane] = false
			w.present(l)
			w.request(l, false)
			return
		}
	}
	w.present(l)
}

func (w *consoleOverlay) lineVisible(line int) bool {
	rows := w.contentRows(w.consoleView.Height)
	start := w.consoleStart[w.consolePane]
	return rows > 0 && line >= start && line < start+rows
}

func (w *consoleOverlay) present(l *Tab) {
	if l.Presenter == nil {
		return
	}
	w.consoleView.Pane = w.consolePane
	_ = l.Presenter.PresentConsole(&w.consoleView, w.ui())
}

// ui snapshots the front-end-owned console chrome for the frame renderer.
func (w *consoleOverlay) ui() ConsoleUI {
	hint := consoleHint
	switch w.consolePane {
	case consolePaneTools:
		hint = toolsHint
	case consolePaneRequests:
		hint = requestsHint
	case consolePaneStorage:
		hint = storageHint
	case consolePaneHTML:
		hint = htmlHint
	}
	footer := consoleFooter
	if w.consoleConfirmClear && w.consoleClearText != "" {
		footer = w.consoleClearText
	}
	if w.consoleQuit {
		footer = " " + quitPrompt
	}
	if w.consoleFindActive {
		hint = ""
	}
	return ConsoleUI{
		Pane: w.consolePane, Input: w.consoleText, Cursor: w.consoleCursor,
		Edit: w.consoleEdit, Hint: hint, Footer: footer, Quit: w.consoleQuit,
		FindActive: w.consoleFindActive, FindText: w.consoleFind.text,
		FindCursor: w.consoleFind.cursor,
	}
}

// size returns the terminal dimensions the console fills.
func (w *consoleOverlay) size(l *Tab) (int, int) {
	width, height := w.consoleView.Width, w.consoleView.Height
	if width <= 0 {
		width = l.State.Page.Width
	}
	if height <= 0 {
		height = l.State.Page.Height
	}
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	return width, height
}

// contentRows returns the section body rows requested from the engine,
// excluding the status row above the footer.
func (w *consoleOverlay) contentRows(height int) int {
	return w.contentRowsFor(consoleLayoutFor(height, w.consolePane))
}

func (w *consoleOverlay) contentRowsFor(l consoleLayout) int {
	rows := l.bodyRows
	if rows <= 0 {
		return 0
	}
	if l.inputY >= 0 {
		rows = l.inputY - l.bodyY
	}
	if rows < 0 {
		rows = 0
	}
	if rows < 0 {
		return 0
	}
	return rows
}

func (w *consoleOverlay) request(l *Tab, enter bool) {
	if !w.consoleActive {
		return
	}
	width, height := w.size(l)
	start := w.consoleStart[w.consolePane]
	if w.consoleFollow[w.consolePane] {
		start = -1
	}
	_ = l.Session.Send(protocol.Command{Body: protocol.ConsoleAction{
		Op: protocol.ConsoleWindow, Pane: w.consolePane, Start: start,
		Rows: w.contentRows(height), Width: width, Enter: enter,
		Detail: w.consoleRequestDetail,
	}})
}

// resize updates the console dimensions and requests a fresh window. The
// engine invalidates its cached request on resize, so this request is required
// to repaint the open console.
func (w *consoleOverlay) resize(l *Tab, width, height int) {
	if !w.consoleActive {
		return
	}
	w.consoleView.Width = width
	w.consoleView.Height = height
	if start := w.consoleStart[w.consolePane]; start >= 0 && !w.consoleFollow[w.consolePane] {
		if max := w.maxStart(); start > max {
			w.consoleStart[w.consolePane] = max
		}
	}
	w.request(l, false)
}

// maxStart is the largest first-line index that still fills the body.
func (w *consoleOverlay) maxStart() int {
	rows := w.contentRows(w.consoleView.Height)
	total := w.consoleTotal[w.consolePane]
	if rows < 1 || total <= rows {
		return 0
	}
	return total - rows
}

// scroll moves the active section by delta lines. Following the bottom keeps
// new output visible; scrolling up leaves follow mode.
func (w *consoleOverlay) scroll(l *Tab, delta int) {
	if delta == 0 {
		return
	}
	pane := w.consolePane
	if w.consoleFollow[pane] {
		if delta > 0 {
			return
		}
		w.consoleStart[pane] = w.maxStart()
		w.consoleFollow[pane] = false
	}
	start := w.consoleStart[pane]
	if start < 0 {
		start = w.maxStart()
	}
	start += delta
	if start < 0 {
		start = 0
	}
	if max := w.maxStart(); start >= max {
		start = max
		w.consoleFollow[pane] = true
	}
	w.consoleStart[pane] = start
	w.present(l)
	w.request(l, false)
}

func (w *consoleOverlay) jump(l *Tab, top bool) {
	w.consoleFollow[w.consolePane] = !top
	if top {
		w.consoleStart[w.consolePane] = 0
	} else {
		w.consoleStart[w.consolePane] = -1
	}
	w.present(l)
	w.request(l, false)
}

// move applies one shared viewport movement command to the active section.
func (w *consoleOverlay) move(l *Tab, m movekeys.Move) {
	switch m {
	case movekeys.Top:
		w.jump(l, true)
	case movekeys.Bottom:
		w.jump(l, false)
	default:
		_, height := w.size(l)
		if delta, ok := m.Delta(w.contentRows(height)); ok {
			w.scroll(l, delta)
		}
	}
}

// selectPane switches the active section. HTML enters at its first line; the
// other sections keep their own position. Leaving HTML closes its find bar.
func (w *consoleOverlay) selectPane(l *Tab, pane int, enter bool) {
	if pane < 0 || pane >= consolePaneCount {
		pane = consolePaneLogs
	}
	if pane != w.consolePane {
		if pane == consolePaneHTML {
			w.consoleStart[pane] = 0
			w.consoleFollow[pane] = false
		}
		if pane != consolePaneHTML {
			w.closeFind(l)
		}
		w.consolePane = pane
		w.consoleEdit = false
		enter = true
	}
	w.present(l)
	w.request(l, enter)
}

func (w *consoleOverlay) cycle(l *Tab, dir int) {
	pane := (w.consolePane + dir + consolePaneCount) % consolePaneCount
	w.selectPane(l, pane, true)
}

func (w *consoleOverlay) focusInput(l *Tab) {
	if w.consolePane != consolePaneTools && w.consolePane != consolePaneLogs {
		w.selectPane(l, consolePaneLogs, true)
	}
	w.consoleEdit = true
	w.consoleCursor = len(w.consoleText)
	w.present(l)
}

// confirmClear arms a y/N prompt for the active section's clear action.
func (w *consoleOverlay) confirmClear(l *Tab, op protocol.ConsoleOp, text string) {
	w.consoleConfirmClear = true
	w.consoleClearOp = op
	w.consoleClearText = text
	w.present(l)
}

// hideFind hides the find bar but keeps the query, match state and last line so
// n/N can continue after Esc without yanking the section.
func (w *consoleOverlay) hideFind() {
	w.consoleFindActive = false
}

// closeFind hides the find bar and clears the engine's HTML find, used when the
// user leaves the HTML section.
func (w *consoleOverlay) closeFind(l *Tab) {
	if !w.consoleFindActive && w.consoleFind.text == "" {
		return
	}
	w.hideFind()
	w.consoleFindSet = false
	w.consoleFind.reset()
	_ = l.Session.Send(protocol.Command{Body: protocol.Find{Scope: protocol.FindHTML, Close: true}})
}

func (w *consoleOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	if w.consoleFindActive {
		return w.handleFindKey(l, k)
	}
	if w.consoleQuit {
		switch k {
		case "y", "Y", "enter":
			return true, true
		default:
			w.consoleQuit = false
			w.present(l)
			return true, false
		}
	}
	if w.consoleConfirmClear {
		switch k {
		case "y", "Y":
			op := w.consoleClearOp
			w.consoleConfirmClear = false
			w.consoleClearOp = 0
			w.consoleClearText = ""
			w.present(l)
			if l.Session != nil && op != 0 {
				_ = l.Session.Send(protocol.Command{Body: protocol.ConsoleAction{
					Op: op, Pane: w.consolePane,
				}})
			}
			w.request(l, false)
		default:
			w.consoleConfirmClear = false
			w.consoleClearOp = 0
			w.consoleClearText = ""
			w.present(l)
		}
		return true, false
	}
	if w.consoleEdit {
		switch k {
		case "esc":
			w.consoleEdit = false
			w.present(l)
			return true, false
		case "ctrl-c":
			return true, false
		case "tab":
			w.consoleEdit = false
			w.cycle(l, 1)
			return true, false
		case "backtab":
			w.consoleEdit = false
			w.cycle(l, -1)
			return true, false
		case "enter":
			text := strings.TrimSpace(w.consoleText)
			if text != "" {
				w.consoleHist[w.consolePane].record(text)
				_ = l.Session.Send(protocol.Command{Body: protocol.ConsoleAction{
					Op: protocol.ConsoleInput, Pane: w.consolePane, Text: text,
				}})
			}
			w.consoleText = ""
			w.consoleCursor = 0
			w.consoleStart[w.consolePane] = -1
			w.consoleFollow[w.consolePane] = true
			w.present(l)
			w.request(l, false)
			return true, false
		case "up", "ctrl-p":
			if prev, ok := w.consoleHist[w.consolePane].up(w.consoleText); ok {
				w.consoleText = prev
				w.consoleCursor = len(prev)
			}
			w.present(l)
			return true, false
		case "down", "ctrl-n":
			if next, ok := w.consoleHist[w.consolePane].down(w.consoleText); ok {
				w.consoleText = next
				w.consoleCursor = len(next)
			}
			w.present(l)
			return true, false
		}
		if k == "ctrl-a" {
			k = "home"
		}
		text, cur, _ := textedit.EditLineKey(w.consoleText, w.consoleCursor, k, textedit.EditConfig{MaxRunes: 8192})
		w.consoleText = text
		if cur > len(text) {
			cur = len(text)
		}
		w.consoleCursor = cur
		w.present(l)
		return true, false
	}
	action, ok := currentKeymap().LookupIn(keymap.ContextConsole, k)
	if !ok {
		return true, false
	}
	switch action {
	case keymap.ActionConsoleScrollLineUp:
		w.move(l, movekeys.LineUp)
	case keymap.ActionConsoleScrollLineDown:
		w.move(l, movekeys.LineDown)
	case keymap.ActionConsoleScrollHalfUp:
		w.move(l, movekeys.HalfUp)
	case keymap.ActionConsoleScrollHalfDown:
		w.move(l, movekeys.HalfDown)
	case keymap.ActionConsoleScrollPageUp:
		w.move(l, movekeys.PageUp)
	case keymap.ActionConsoleScrollPageDown:
		w.move(l, movekeys.PageDown)
	case keymap.ActionConsoleScrollTop:
		w.move(l, movekeys.Top)
	case keymap.ActionConsoleScrollBottom:
		w.move(l, movekeys.Bottom)
	case keymap.ActionConsoleClose:
		w.close(l)
	case keymap.ActionConsoleQuit:
		w.consoleQuit = true
		w.present(l)
	case keymap.ActionConsoleNext:
		w.cycle(l, 1)
	case keymap.ActionConsolePrevious:
		w.cycle(l, -1)
	case keymap.ActionConsoleOpen:
		if w.consolePane == consolePaneRequests {
			w.consoleRequestDetail = !w.consoleRequestDetail
			w.consoleStart[w.consolePane] = -1
			w.consoleFollow[w.consolePane] = true
			w.present(l)
			w.request(l, false)
			return true, false
		}
		w.focusInput(l)
	case keymap.ActionConsoleInput:
		w.focusInput(l)
	case keymap.ActionConsoleCopy:
		l.expectClipboard()
		_ = l.Session.Send(protocol.Command{Body: protocol.ConsoleAction{Op: protocol.ConsoleCopy, Pane: w.consolePane}})
	case keymap.ActionConsoleClear:
		switch w.consolePane {
		case consolePaneRequests:
			w.confirmClear(l, protocol.ConsoleClearCache, clearCacheText)
		case consolePaneStorage:
			w.confirmClear(l, protocol.ConsoleClearSiteData, clearStorageText)
		}
	case keymap.ActionConsoleFind:
		if w.consolePane == consolePaneHTML {
			w.consoleFindActive = true
			w.consoleFindSet = false
			w.consoleFind.open(l, protocol.FindHTML)
			w.present(l)
		}
	case keymap.ActionConsoleFindNext:
		if w.consolePane == consolePaneHTML && w.consoleFind.text != "" {
			w.consoleFind.step(l, protocol.FindHTML, true)
		}
	case keymap.ActionConsoleFindPrevious:
		if w.consolePane == consolePaneHTML && w.consoleFind.text != "" {
			w.consoleFind.step(l, protocol.FindHTML, false)
		}
	}
	return true, false
}

// handleMouse owns pointer reports on the console screen. Tabs switch sections,
// the input row focuses the JS/Tools prompt, the footer >_ icon closes the
// console, and the wheel scrolls the active section. Every report is consumed
// so a click cannot reach the page underneath.
func (w *consoleOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	v := w.consoleView
	if v.Width <= 0 || v.Height <= 0 || w.consoleQuit || w.consoleConfirmClear || w.consoleFindActive {
		return true
	}
	if ev.Wheel != 0 {
		w.scroll(l, movekeys.WheelDelta(ev.Wheel))
		return true
	}
	if ev.Motion || !ev.Press || ev.Button != MouseButtonLeft {
		return true
	}
	x, y := ev.X-1, ev.Y-1
	if x < 0 || y < 0 || x >= v.Width || y >= v.Height {
		return true
	}
	layout := consoleLayoutFor(v.Height, w.consolePane)
	switch {
	case y == layout.tabsY:
		if iconW := textwidth.StringWidth(consoleCloseIcon); iconW > 0 && x >= v.Width-iconW {
			w.close(l)
		} else if pane := consoleTabAt(v.Tabs, v.Width, x); pane >= 0 {
			w.consoleEdit = false
			w.selectPane(l, pane, true)
		}
	case layout.inputY >= 0 && y == layout.inputY && (w.consolePane == consolePaneLogs || w.consolePane == consolePaneTools):
		w.focusInput(l)
	}
	return true
}

func (w *consoleOverlay) handleFindKey(l *Tab, k string) (handled, quit bool) {
	action, changed := w.consoleFind.handleKey(l, k, protocol.FindHTML)
	switch action {
	case findKeyClose:
		w.hideFind()
		w.present(l)
		return true, false
	case findKeyNext, findKeyPrev:
		return true, false
	}
	if changed {
		w.consoleFindSet = false
	}
	w.present(l)
	return true, false
}

type consoleLayout struct {
	tabsY, bodyY, bodyRows, inputY, footerY int
}

func consoleLayoutFor(h, pane int) consoleLayout {
	l := consoleLayout{tabsY: -1, bodyY: -1, inputY: -1, footerY: -1}
	if pane < 0 || pane >= consolePaneCount {
		pane = consolePaneLogs
	}
	if h <= 0 {
		return l
	}
	if h >= 2 {
		l.footerY = h - 1
	}
	avail := h
	if l.footerY >= 0 {
		avail = h - 1
	}
	if avail <= 0 {
		return l
	}
	l.tabsY = 0
	l.bodyY = 1
	l.bodyRows = avail - 1
	if l.bodyRows < 0 {
		l.bodyRows = 0
	}
	if l.bodyRows > 0 {
		l.inputY = l.bodyY + l.bodyRows - 1
	}
	return l
}

// consoleTabAt returns the tab under console-menu column x, or -1. It uses the
// same width walk as BuildConsoleFrame so clicks land on the drawn labels.
func consoleTabAt(tabs []string, w, x int) int {
	pos := 0
	for i, title := range tabs {
		if pos >= w {
			break
		}
		title = protocol.StripControls(title)
		tw := textwidth.StringWidth(title)
		if tw > w-pos {
			tw = w - pos
		}
		if x >= pos && x < pos+tw {
			return i
		}
		pos += tw
	}
	return -1
}

// ConsoleUI is the front-end-owned console chrome drawn around a section
// window: pane, status/input row, footer and find bar.
type ConsoleUI struct {
	Pane       int
	Input      string
	Cursor     int
	Edit       bool
	Hint       string
	Footer     string
	Quit       bool
	NoUnicode  bool
	FindActive bool
	FindText   string
	FindCursor int
}

// BuildConsoleFrame renders one console window and its local chrome into a
// full-screen frame.
func BuildConsoleFrame(v *protocol.ConsoleView, ui ConsoleUI) protocol.Frame {
	w, h := v.Width, v.Height
	if w < 1 || h < 1 {
		return protocol.Frame{}
	}
	fg := activePalette.Console.FG
	bg := activePalette.Console.BG
	f := protocol.Frame{W: w, H: h, Cells: make([]protocol.Cell, w*h)}
	for i := range f.Cells {
		f.Cells[i] = protocol.Cell{R: ' ', FG: fg, BG: bg}
	}
	c := &chromeCanvas{w: w, h: h, cells: f.Cells}
	c.noUnicode = ui.NoUnicode
	hdrBG := activePalette.Console.HeaderBG
	ftrBG := activePalette.Console.FooterBG
	activeBG := activePalette.Console.ActiveBG
	activeFG := activePalette.Console.ActiveFG
	l := consoleLayoutFor(h, ui.Pane)
	if l.footerY >= 0 {
		c.fill(0, l.footerY, w, 1, ftrBG)
	}
	if l.tabsY >= 0 {
		x := 0
		for pane, title := range v.Tabs {
			if x >= w {
				break
			}
			title = protocol.StripControls(title)
			tw := textwidth.StringWidth(title)
			if tw > w-x {
				tw = w - x
			}
			tabBG := hdrBG
			tabFG := fg
			if pane == ui.Pane {
				tabBG = activeBG
				tabFG = activeFG
			}
			c.fill(x, l.tabsY, tw, 1, tabBG)
			c.text(x, l.tabsY, textwidth.Truncate(title, tw), tabFG, protocol.AttrBold)
			x += tw
		}
		if x < w {
			c.fill(x, l.tabsY, w-x, 1, hdrBG)
		}
		if iconW := textwidth.StringWidth(consoleCloseIcon); w >= iconW {
			c.fill(w-iconW, l.tabsY, iconW, 1, hdrBG)
			c.text(w-iconW, l.tabsY, consoleCloseIcon, fg, protocol.AttrBold)
		}
	}
	if l.bodyY >= 0 && l.bodyRows > 0 {
		for i, line := range v.Lines {
			if i >= l.bodyRows {
				break
			}
			c.text(1, l.bodyY+i, textwidth.Truncate(protocol.StripControls(line), w-2), fg, 0)
		}
		matchBG, currentBG := activePalette.Console.MatchBG, activePalette.Console.CurrentMatchBG
		matchFG := activePalette.Console.MatchFG
		for _, h := range v.Highlights {
			y := l.bodyY + h.Line
			if y < l.bodyY || y >= l.bodyY+l.bodyRows {
				continue
			}
			bg := matchBG
			if h.Current {
				bg = currentBG
			}
			for x := h.X; x < h.X+h.W && x < w; x++ {
				if x < 0 {
					continue
				}
				cell := &c.cells[y*w+x]
				cell.BG = bg
				cell.FG = matchFG
			}
		}
		if l.inputY >= 0 {
			y := l.inputY
			c.fill(0, y, w, 1, ftrBG)
			statusOnly := ui.Pane == consolePaneRequests || ui.Pane == consolePaneStorage || ui.Pane == consolePaneHTML
			x0 := 2
			if statusOnly {
				x0 = 0
				line := protocol.StripControls(ui.Hint)
				if ui.Pane == consolePaneRequests {
					summary := strings.TrimRight(protocol.StripControls(v.Summary), " ")
					if summary == "" {
						line = " " + line
					} else {
						line = " " + summary + " · " + line
					}
				} else {
					line = " " + line
				}
				c.text(0, y, textwidth.Truncate(line, w), activePalette.Console.DimFG, 0)
			} else {
				c.text(0, y, "> ", fg, 0)
			}
			contentW := w - x0
			if statusOnly {
				contentW = 0
			}
			if contentW > 0 {
				input := protocol.StripControls(ui.Input)
				hint := protocol.StripControls(ui.Hint)
				if ui.Edit {
					runes, start, end, cur := promptWindow(input, ui.Cursor, contentW, false)
					xx := x0
					for i := start; i < end; i++ {
						if i == cur {
							if xx < w {
								c.put(xx, y, ' ', activePalette.Console.CaretFG, protocol.AttrBold)
								c.cells[y*w+xx].BG = activePalette.Console.CaretBG
							}
							xx++
							continue
						}
						c.put(xx, y, runes[i], fg, 0)
						xx += textwidth.RuneWidth(runes[i])
					}
					if cur == len(runes) && cur >= start && xx < w {
						c.put(xx, y, ' ', activePalette.Console.CaretFG, protocol.AttrBold)
						c.cells[y*w+xx].BG = activePalette.Console.CaretBG
					}
				} else if input == "" {
					c.text(x0, y, textwidth.Truncate(hint, contentW), activePalette.Console.DimFG, 0)
				} else {
					c.text(x0, y, textwidth.Truncate(input, contentW), fg, 0)
				}
			}
		}
	}
	if l.footerY >= 0 {
		if ui.FindActive {
			drawFindBarAt(c, l.footerY, protocol.State{
				FindActive: true, FindText: ui.FindText, FindCursor: ui.FindCursor,
				FindCurrent: v.FindCurrent, FindTotal: v.FindTotal,
			})
			return f
		}
		footer := protocol.StripControls(ui.Footer)
		footerFG := fg
		if ui.Quit {
			footerFG = activePalette.Status.Warn
		}
		c.text(0, l.footerY, textwidth.Pad(textwidth.Truncate(footer, w), w), footerFG, 0)
	}
	return f
}

// CloseConsole drops the console snapshot and repaints the page frame cached
// from before the console opened, so closing a console does not wait for the
// engine to send a fresh page frame.
func (p *Presenter) CloseConsole() error {
	if p == nil || !p.consoleActive {
		return nil
	}
	p.consoleActive = false
	p.console = nil
	p.consoleUI = ConsoleUI{}
	p.prev = nil
	return p.Refresh()
}

// PresentConsole composes the full-screen console surface and paints the open
// windows over it. It stores the snapshot for chrome-only refreshes.
func (p *Presenter) PresentConsole(v *protocol.ConsoleView, ui ConsoleUI) error {
	if p == nil || p.out == nil || v == nil {
		return nil
	}
	if !p.consoleActive {
		p.prev = nil
	}
	p.console = v
	ui.NoUnicode = p.state.NoUnicode
	p.consoleUI = ui
	p.consoleActive = true
	f := BuildConsoleFrame(v, ui)
	st := p.state
	st.Width, st.Height, st.HeaderRows = f.W, f.H, 0
	if f.W > 0 && f.H > 0 {
		p.paintWindows(&f, st)
	}
	// A console surface clears visible page images so they cannot composite
	// above it. ClearScreen below keeps the transmitted kitty data, so the page
	// images return when the console closes.
	return p.presentSurface(surfaceFrame{
		frame: f, state: st, clearGraphics: true,
	})
}
