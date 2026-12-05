package frontend

import (
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// menuOverlay is the view/zoom choice window over the page.
type menuOverlay struct {
	menuKind  protocol.MenuKind
	menuIndex int
	menuTop   int
	menuBase  protocol.State
}

func (w *menuOverlay) isOpen() bool       { return w.menuKind != protocol.MenuNone }
func (w *menuOverlay) layer() windowLayer { return layerMenu }
func (w *menuOverlay) persistent() bool   { return false }

func (w *menuOverlay) reset(l *Tab) { w.menuKind = protocol.MenuNone }

// install is a no-op: the menu travels in protocol.State, so SetState already
// carries it after a tab switch.
func (w *menuOverlay) install(l *Tab) bool { return false }

func (w *menuOverlay) start(l *Tab, kind protocol.MenuKind) {
	if w.menuKind != protocol.MenuNone {
		return
	}
	w.menuKind = kind
	w.menuBase = l.State.Page
	w.menuIndex = 0
	switch kind {
	case protocol.MenuZoom:
		w.menuIndex = zoomPresetIndex(l.State.Page.ZoomPercent)
	case protocol.MenuGraphics:
		w.menuIndex = graphicsMenuIndex(l.State.Page)
	}
	w.menuTop = menuStartTop(l.State.Page, w.menuIndex)
	w.sync(l)
}

// sync tells the engine whether a front-end window covers the page, then
// republishes the menu state.
func (w *menuOverlay) sync(l *Tab) {
	l.setFrontendOverlay(true)
	st := l.State.Page
	st.Menu = w.menuKind
	st.MenuIndex = w.menuIndex
	st.MenuTop = w.menuTop
	st.KeysEngine = true
	st.FrontendChrome = true
	l.State.Page = st
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		_ = l.Presenter.Refresh()
	}
}

func (w *menuOverlay) close(l *Tab) {
	if w.menuKind == protocol.MenuNone {
		return
	}
	w.menuKind = protocol.MenuNone
	l.setFrontendOverlay(false)
	l.State.Page = w.menuBase
	if l.Presenter != nil {
		l.Presenter.SetState(w.menuBase)
		_ = l.Presenter.Refresh()
	}
}

func (w *menuOverlay) applyState(l *Tab, st protocol.State) bool {
	w.menuBase = st
	if st.KeysEngine {
		w.close(l)
		return true
	}
	nextPageState(l, st)
	w.sync(l)
	return true
}

func (w *menuOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	if k == "ctrl-c" {
		l.Session.Abort()
	}
	switch k {
	case "esc", "q", "ctrl-c":
		w.close(l)
		return true, false
	case "X":
		if w.menuKind == protocol.MenuView {
			w.close(l)
			return true, false
		}
	case "i":
		if w.menuKind == protocol.MenuGraphics {
			w.close(l)
			if l.Actions.CycleGraphics != nil {
				l.Actions.CycleGraphics()
			}
			return true, false
		}
	case "I":
		if w.menuKind == protocol.MenuGraphics {
			w.close(l)
			return true, false
		}
	case " ", "enter":
		w.activate(l)
		return true, false
	}
	if next, ok := moveList(k, w.menuIndex, menuRowCount(l.State.Page)); ok {
		w.menuIndex = next
		w.menuTop = listEnsureVisible(w.menuIndex, w.menuTop, menuVisibleRows(l.State.Page), menuRowCount(l.State.Page))
		w.sync(l)
	}
	return true, false
}

func (w *menuOverlay) activate(l *Tab) {
	if w.menuKind == protocol.MenuView {
		switch w.menuIndex {
		case 0:
			_ = l.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppToggleFixed}})
		case 1:
			_ = l.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppToggleSticky}})
		case 2:
			_ = l.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppToggleBackgrounds}})
		}
		return
	}
	if w.menuKind == protocol.MenuZoom && w.menuIndex >= 0 && w.menuIndex < len(zoomPresets) {
		pct := zoomPresets[w.menuIndex]
		w.close(l)
		_ = l.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppZoomSet, Arg: pct}})
		return
	}
	if w.menuKind == protocol.MenuGraphics {
		modes := graphicsMenuModes(l.State.Page)
		if w.menuIndex >= 0 && w.menuIndex < len(modes) {
			mode := modes[w.menuIndex]
			w.close(l)
			if l.Actions.SetGraphics != nil {
				l.Actions.SetGraphics(mode)
			} else if l.Session != nil {
				_ = l.Session.Send(protocol.Command{Body: protocol.Graphics{Mode: mode}})
			}
		}
	}
}

func (w *menuOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	if ev.Wheel != 0 {
		w.menuTop = listWheelTop(w.menuTop, ev.Wheel, menuVisibleRows(l.State.Page), menuRowCount(l.State.Page))
		w.sync(l)
		return true
	}
	layout := LayoutMenu(l.State.Page)
	if ev.Motion {
		x, y := mouseCell(ev)
		if index, ok := listRowAt(layout.Rects, layout.Top, x, y); ok {
			next, top := listHoverWindow(w.menuIndex, w.menuTop, menuVisibleRows(l.State.Page), menuRowCount(l.State.Page), index)
			if next != w.menuIndex || top != w.menuTop {
				w.menuIndex, w.menuTop = next, top
				w.sync(l)
			}
		}
		return true
	}
	if ev.Motion {
		return true
	}
	if mouseCloseHit(layout, ev) || mouseOutside(layout, ev) {
		w.close(l)
		return true
	}
	if index, ok := listClick(layout.Rects, layout.Top, ev); ok {
		w.menuIndex = index
		w.activate(l)
	}
	return true
}

func menuRowCount(st protocol.State) int {
	switch st.Menu {
	case protocol.MenuZoom:
		return len(zoomPresets)
	case protocol.MenuGraphics:
		return len(graphicsMenuModes(st))
	}
	return 3
}

func menuVisibleRows(st protocol.State) int {
	rows := st.Height - 4
	if rows < 1 {
		rows = 1
	}
	if rows > menuRowCount(st) {
		rows = menuRowCount(st)
	}
	return rows
}

func menuStartTop(st protocol.State, index int) int {
	return listEnsureVisible(index, 0, menuVisibleRows(st), menuRowCount(st))
}

// graphicsMenuOrder fixes the row order shared by layout, movement and
// activation. Only modes in the session's availability mask are shown.
var graphicsMenuOrder = []GraphicsMode{
	GraphicsKitty, GraphicsITerm, GraphicsSixel, GraphicsBlocks, GraphicsNone,
}

func graphicsMenuModes(st protocol.State) []GraphicsMode {
	modes := make([]GraphicsMode, 0, len(graphicsMenuOrder))
	for _, mode := range graphicsMenuOrder {
		if st.GraphicsAvailable&(1<<uint(mode)) != 0 {
			modes = append(modes, mode)
		}
	}
	return modes
}

func graphicsMenuIndex(st protocol.State) int {
	for i, mode := range graphicsMenuModes(st) {
		if mode == st.GraphicsMode {
			return i
		}
	}
	return 0
}

func graphicsModeLabel(mode GraphicsMode) string {
	switch mode {
	case GraphicsKitty:
		return "kitty"
	case GraphicsITerm:
		return "iterm"
	case GraphicsSixel:
		return "sixel"
	case GraphicsBlocks:
		return "blocks"
	case GraphicsNone:
		return "none"
	}
	return "auto"
}

func zoomPresetIndex(percent int) int {
	best, idx := 0, 0
	for i, pct := range zoomPresets {
		d := pct - percent
		if d < 0 {
			d = -d
		}
		if i == 0 || d < best {
			best, idx = d, i
		}
	}
	return idx
}

// MenuRow is one option in a front-end-owned choice window.
type MenuRow struct {
	Label  string
	Marker string
	On     bool
}

// MenuLayout describes the view or zoom window in terminal cells.
type MenuLayout struct {
	Title, Hint string
	Rows        []MenuRow
	Active      int
	Top         int
	BoxX, BoxY  int
	BoxW, BoxH  int
	Rects       []protocol.Rect
	Close       protocol.Rect
}

var zoomPresets = []int{25, 50, 67, 80, 100, 125, 150, 175, 200}

// ChoiceView is the common data for a centered choice window.
type ChoiceView struct {
	Title, Hint string
	Rows        []MenuRow
	Active      int
	Top         int
	TopSet      bool
	MinW        int
}

// LayoutMenu computes the view/zoom window geometry without drawing it.
func LayoutMenu(st protocol.State) MenuLayout {
	var view ChoiceView
	switch st.Menu {
	case protocol.MenuView:
		view = ChoiceView{
			Title: "View options",
			Hint:  " ↑↓ choose · Space toggle · Esc close ",
			Rows: []MenuRow{
				{Label: "Fixed elements", Marker: marker(st.ViewFlags&protocol.ViewFlagFixed != 0), On: st.ViewFlags&protocol.ViewFlagFixed != 0},
				{Label: "Sticky elements", Marker: marker(st.ViewFlags&protocol.ViewFlagSticky != 0), On: st.ViewFlags&protocol.ViewFlagSticky != 0},
				{Label: "Background images", Marker: marker(st.ViewFlags&protocol.ViewFlagBackgrounds != 0), On: st.ViewFlags&protocol.ViewFlagBackgrounds != 0},
			},
			Active: st.MenuIndex,
			Top:    st.MenuTop,
			TopSet: true,
			MinW:   40,
		}
	case protocol.MenuZoom:
		view = ChoiceView{
			Title:  "Zoom",
			Hint:   " ↑↓ choose · Enter apply · Esc close ",
			Active: st.MenuIndex,
			Top:    st.MenuTop,
			TopSet: true,
			MinW:   32,
		}
		for _, pct := range zoomPresets {
			m := "  "
			if pct == st.ZoomPercent {
				m = "● "
			}
			view.Rows = append(view.Rows, MenuRow{Label: itoa(pct) + "%", Marker: m, On: pct == st.ZoomPercent})
		}
	case protocol.MenuGraphics:
		view = ChoiceView{
			Title:  "Graphics",
			Hint:   " ↑↓ choose · Enter apply · Esc close ",
			Active: st.MenuIndex,
			Top:    st.MenuTop,
			TopSet: true,
			MinW:   36,
		}
		for _, mode := range graphicsMenuModes(st) {
			m := "  "
			if mode == st.GraphicsMode {
				m = "● "
			}
			view.Rows = append(view.Rows, MenuRow{Label: graphicsModeLabel(mode), Marker: m, On: mode == st.GraphicsMode})
		}
	default:
		return MenuLayout{}
	}
	return layoutChoice(st, view)
}

func layoutChoice(st protocol.State, view ChoiceView) MenuLayout {
	w, h := st.Width, st.Height
	if w < 8 || h < 4 || len(view.Rows) == 0 {
		return MenuLayout{}
	}
	maxLabel := 0
	for _, row := range view.Rows {
		if n := textwidth.StringWidth(row.Marker + row.Label); n > maxLabel {
			maxLabel = n
		}
	}
	boxW := maxLabel + 6
	if n := textwidth.StringWidth(view.Hint) + 4; n > boxW {
		boxW = n
	}
	if boxW < view.MinW {
		boxW = view.MinW
	}
	if boxW > w {
		boxW = w
	}
	if boxW < 8 {
		return MenuLayout{}
	}
	maxRows := h - 4
	if maxRows < 1 {
		maxRows = 1
	}
	visible := len(view.Rows)
	if visible > maxRows {
		visible = maxRows
	}
	top := listStart(view.Active, visible, len(view.Rows))
	if view.TopSet {
		top = listClampTop(view.Top, visible, len(view.Rows))
	}
	boxH := visible + 4
	if boxH > h {
		boxH = h
	}
	x := (w - boxW) / 2
	y := (h - boxH) / 2
	rects := make([]protocol.Rect, 0, visible)
	for i := 0; i < visible; i++ {
		rects = append(rects, protocol.Rect{X: x + 1, Y: y + 2 + i, W: boxW - 2, H: 1})
	}
	return MenuLayout{
		Title: view.Title, Hint: view.Hint, Rows: view.Rows, Active: view.Active, Top: top,
		BoxX: x, BoxY: y, BoxW: boxW, BoxH: boxH, Rects: rects,
		Close: protocol.Rect{X: x + boxW - 3, Y: y, W: 3, H: 1},
	}
}

func marker(on bool) string {
	if on {
		return "☑ "
	}
	return "☐ "
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [4]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// DrawMenu paints the view/zoom window on a full-screen canvas.
func DrawMenu(c *chromeCanvas, st protocol.State) MenuLayout {
	layout := LayoutMenu(st)
	if layout.BoxW <= 0 {
		return layout
	}
	drawChoiceLayout(c, layout, modalPaletteFor(st))
	return layout
}

// DrawSelect paints the page select popup on a full-screen canvas.
func DrawSelect(c *chromeCanvas, st protocol.State, view *SelectView) MenuLayout {
	layout := LayoutSelect(st, view)
	if layout.BoxW <= 0 {
		return layout
	}
	drawChoiceLayout(c, layout, modalPaletteFor(st))
	return layout
}

// choiceCursor marks the active row in every choice window. It sits in the
// left padding so it costs no layout width and stays visible without color.
const choiceCursor = "›"

func drawChoiceLayout(c *chromeCanvas, layout MenuLayout, pal modalPalette) {
	if layout.BoxW <= 0 || layout.BoxH <= 0 {
		return
	}
	modalFrame(c, layout, pal)
	inner := layout.BoxW - 4
	for i := 0; i < len(layout.Rects); i++ {
		idx := layout.Top + i
		if idx >= len(layout.Rows) {
			break
		}
		row := layout.Rows[idx]
		rowBG, rowFG := pal.bg, pal.fg
		if idx == layout.Active {
			rowBG, rowFG = pal.activeBG, pal.activeFG
		}
		y := layout.BoxY + 2 + i
		c.fill(layout.BoxX+1, y, layout.BoxW-2, 1, rowBG)
		if idx == layout.Active {
			c.text(layout.BoxX+1, y, choiceCursor, rowFG, protocol.AttrBold)
		}
		c.text(layout.BoxX+2, y, textwidth.Pad(textwidth.Truncate(row.Marker+row.Label, inner), inner), rowFG, protocol.AttrBold)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(layout.Hint, layout.BoxW-4), layout.BoxW-4), pal.fg, protocol.AttrBold)
	modalDim(c, layout, pal)
}

// modalPalette is the surface palette for a centred front-end window. Dark
// mode uses a dark body, a near-black backdrop and lighter status colours so a
// window opened over a dark page does not glare.
type modalPalette struct {
	bg, fg, border, titleFG     protocol.Color
	dimBG, dimFG                protocol.Color
	activeBG, activeFG          protocol.Color
	inputBG, caretFG            protocol.Color
	infoFG, warnFG, errFG, okFG protocol.Color
}

var (
	colModalBG    = rgb(0xff, 0xff, 0xff)
	colModalDimBG = rgb(0xdf, 0xe4, 0xea)
	colModalDimFG = rgb(0xb2, 0xbc, 0xc8)

	modalLight = modalPalette{
		bg: colModalBG, fg: rgb(0x1f, 0x23, 0x28),
		border: rgb(0x2f, 0x6f, 0xbf), titleFG: rgb(0xff, 0xff, 0xff),
		dimBG: colModalDimBG, dimFG: colModalDimFG,
		activeBG: rgb(0x1f, 0x4f, 0x9f), activeFG: rgb(0xff, 0xff, 0xff),
		inputBG: rgb(0xe8, 0xf0, 0xfe), caretFG: rgb(0xff, 0xff, 0xff),
		infoFG: rgb(0x5b, 0x66, 0x73), warnFG: rgb(0x9a, 0x5b, 0x00),
		errFG: rgb(0xb3, 0x1d, 0x1d), okFG: rgb(0x17, 0x6b, 0x35),
	}
	modalDark = modalPalette{
		bg: rgb(0x1b, 0x20, 0x27), fg: rgb(0xe6, 0xed, 0xf3),
		border: rgb(0x2f, 0x6f, 0xbf), titleFG: rgb(0xff, 0xff, 0xff),
		dimBG: rgb(0x0d, 0x11, 0x17), dimFG: rgb(0x3b, 0x44, 0x4f),
		activeBG: rgb(0x1f, 0x4f, 0x9f), activeFG: rgb(0xff, 0xff, 0xff),
		inputBG: rgb(0x11, 0x16, 0x1c), caretFG: rgb(0xff, 0xff, 0xff),
		infoFG: rgb(0x9a, 0xa4, 0xb2), warnFG: rgb(0xf2, 0xc0, 0x4d),
		errFG: rgb(0xff, 0x7a, 0x7a), okFG: rgb(0x74, 0xd6, 0x8f),
	}
)

// modalPaletteFor selects the window palette from the engine's dark-mode state.
func modalPaletteFor(st protocol.State) modalPalette {
	if st.Flags&protocol.StateDark != 0 {
		return modalDark
	}
	return modalLight
}

// modalFrame fills a solid box, title bar and close button.
func modalFrame(c *chromeCanvas, l MenuLayout, pal modalPalette) {
	c.fill(l.BoxX, l.BoxY, l.BoxW, l.BoxH, pal.bg)
	x0, y0 := maxInt(l.BoxX, 0), maxInt(l.BoxY, 0)
	x1, y1 := minInt(l.BoxX+l.BoxW, c.w), minInt(l.BoxY+l.BoxH, c.h)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cell := &c.cells[y*c.w+x]
			cell.R = 0
			cell.FG = pal.fg
			cell.Attrs = 0
			cell.Flags &^= protocol.CellCont | protocol.CellSkip
			cell.Run = 0
		}
	}
	c.fill(l.BoxX, l.BoxY, l.BoxW, 1, pal.border)
	c.fill(l.BoxX, l.BoxY+l.BoxH-1, l.BoxW, 1, pal.border)
	c.fill(l.BoxX, l.BoxY, 1, l.BoxH, pal.border)
	c.fill(l.BoxX+l.BoxW-1, l.BoxY, 1, l.BoxH, pal.border)
	c.fill(l.BoxX+1, l.BoxY+1, l.BoxW-2, 1, pal.border)
	c.text(l.BoxX+2, l.BoxY+1, textwidth.Truncate(" "+l.Title+" ", l.BoxW-8), pal.titleFG, protocol.AttrBold)
	c.put(l.BoxX+l.BoxW-2, l.BoxY, '×', pal.titleFG, protocol.AttrBold)
}

// modalDim mutes everything outside the modal box.
func modalDim(c *chromeCanvas, l MenuLayout, pal modalPalette) {
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			if x >= l.BoxX && x < l.BoxX+l.BoxW && y >= l.BoxY && y < l.BoxY+l.BoxH {
				continue
			}
			cell := &c.cells[y*c.w+x]
			cell.BG = pal.dimBG
			cell.FG = pal.dimFG
			cell.Attrs &^= protocol.AttrUnderline | protocol.AttrStrike
		}
	}
}
