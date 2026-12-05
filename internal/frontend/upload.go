package frontend

import (
	"path/filepath"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// uploadOverlay is the local-file selector opened by a page file input. It
// browses from the user's home directory and sends only the selected file
// token back to the engine.
type uploadOverlay struct {
	active   bool
	id       uint32
	accept   string
	path     string
	entries  []UploadEntry
	selected int
	top      int
	status   string
	base     protocol.State
}

func (w *uploadOverlay) isOpen() bool       { return w.active }
func (w *uploadOverlay) layer() windowLayer { return layerDownload }
func (w *uploadOverlay) persistent() bool   { return false }

func (w *uploadOverlay) reset(l *Tab) {
	w.active = false
	if l.Presenter != nil {
		l.Presenter.SetUpload(nil)
	}
}

func (w *uploadOverlay) install(l *Tab) bool {
	if l.Presenter != nil && w.active {
		view := w.view(l)
		l.Presenter.SetUpload(&view)
	}
	return false
}

func (w *uploadOverlay) start(l *Tab, v protocol.FileRequest) {
	if l.Actions.Uploads == nil || !l.Actions.Uploads.Enabled() {
		_ = l.Session.Send(protocol.Command{Body: protocol.FileSelection{
			ID: v.ID, Err: "File uploads are disabled",
		}})
		return
	}
	l.dismissOverlays()
	w.active = true
	w.id = v.ID
	w.accept = v.Accept
	w.path = l.Actions.Uploads.Directory()
	if w.path == "" {
		w.path = l.Actions.Uploads.HomeDir()
	}
	w.entries = nil
	w.selected = 0
	w.top = 0
	w.status = ""
	w.base = l.State.Page
	l.setFrontendOverlay(true)
	w.refresh(l)
	w.sync(l)
}

func (w *uploadOverlay) view(l *Tab) UploadView {
	return UploadView{
		ID: w.id, Accept: w.accept, Path: w.path, Entries: w.entries,
		Selected: w.selected, Top: w.top, Status: w.status,
	}
}

func (w *uploadOverlay) refresh(l *Tab) {
	if l.Actions.Uploads == nil {
		w.entries = nil
		return
	}
	entries, err := l.Actions.Uploads.List(w.path)
	if err != nil {
		w.entries = nil
		w.status = err.Error()
	} else {
		w.entries = entries
		w.status = ""
	}
	if w.selected >= len(w.entries) {
		w.selected = len(w.entries) - 1
	}
	if w.selected < 0 {
		w.selected = 0
	}
}

func (w *uploadOverlay) sync(l *Tab) {
	st := l.State.Page
	st.FrontendChrome = true
	st.KeysEngine = true
	st.Menu = protocol.MenuNone
	st.PromptActive = false
	st.FindActive = false
	l.State.Page = st
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		view := w.view(l)
		l.Presenter.SetUpload(&view)
		_ = l.Presenter.Refresh()
	}
}

func (w *uploadOverlay) close(l *Tab) {
	if !w.active {
		return
	}
	w.active = false
	l.setFrontendOverlay(false)
	l.State.Page = w.base
	if l.Presenter != nil {
		l.Presenter.SetUpload(nil)
		l.Presenter.SetState(w.base)
		_ = l.Presenter.Refresh()
	}
}

func (w *uploadOverlay) cancel(l *Tab) {
	id := w.id
	w.close(l)
	_ = l.Session.Send(protocol.Command{Body: protocol.FileSelection{ID: id}})
}

func (w *uploadOverlay) choose(l *Tab, index int) {
	if index < 0 || index >= len(w.entries) {
		return
	}
	entry := w.entries[index]
	if entry.Dir {
		w.path = entry.Path
		w.selected = 0
		w.top = 0
		w.refresh(l)
		w.sync(l)
		return
	}
	file, err := l.Actions.Uploads.Select(entry.Path)
	if err != nil {
		w.status = err.Error()
		w.sync(l)
		return
	}
	id := w.id
	w.close(l)
	if err := l.Session.Send(protocol.Command{Body: protocol.FileSelection{
		ID: id, Token: file.Token, Name: file.Name, ContentType: file.ContentType, Size: file.Size,
	}}); err != nil {
		l.Actions.Uploads.Release(file.Token)
	}
}

func (w *uploadOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	switch k {
	case "esc", "ctrl-c":
		w.cancel(l)
		return true, false
	case "enter", "right", "l":
		w.choose(l, w.selected)
		return true, false
	case "left", "h", "backspace":
		parent := filepath.Dir(w.path)
		if parent != w.path {
			w.path = parent
			w.selected = 0
			w.top = 0
			w.refresh(l)
			w.sync(l)
		}
		return true, false
	case "g", "home":
		w.path = l.Actions.Uploads.HomeDir()
		w.selected = 0
		w.top = 0
		w.refresh(l)
		w.sync(l)
		return true, false
	case "r":
		w.refresh(l)
		w.sync(l)
		return true, false
	}
	if next, ok := moveList(k, w.selected, len(w.entries)); ok {
		w.selected = next
		layout := uploadLayout(l.State.Page, &UploadView{Entries: w.entries})
		rows := layout.BoxH - 7
		if rows < 1 {
			rows = 1
		}
		w.top = listEnsureVisible(w.selected, w.top, rows, len(w.entries))
		w.sync(l)
	}
	return true, false
}

func (w *uploadOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	layout := uploadLayout(l.State.Page, &UploadView{Entries: w.entries})
	if layout.BoxW <= 0 {
		return true
	}
	x, y := mouseCell(ev)
	if x < layout.BoxX || x >= layout.BoxX+layout.BoxW || y < layout.BoxY || y >= layout.BoxY+layout.BoxH {
		if ev.Press && !ev.Motion && ev.Button == MouseButtonLeft {
			w.cancel(l)
		}
		return true
	}
	if mouseCloseHit(layout, ev) {
		w.cancel(l)
		return true
	}
	if ev.Wheel != 0 {
		rows := layout.BoxH - 7
		if rows < 1 {
			rows = 1
		}
		w.top = listWheelTop(w.top, ev.Wheel, rows, len(w.entries))
		w.sync(l)
		return true
	}
	rows := layout.BoxH - 7
	if rows < 1 {
		rows = 1
	}
	start := listClampTop(w.top, rows, len(w.entries))
	index := start + (y - (layout.BoxY + 5))
	if y >= layout.BoxY+5 && y < layout.BoxY+layout.BoxH-2 && index >= 0 && index < len(w.entries) {
		if ev.Motion {
			next, top := listHoverWindow(w.selected, w.top, rows, len(w.entries), index)
			if next != w.selected || top != w.top {
				w.selected, w.top = next, top
				w.sync(l)
			}
		} else if ev.Press && ev.Button == MouseButtonLeft {
			w.choose(l, index)
		}
	}
	return true
}

func (w *uploadOverlay) applyState(l *Tab, st protocol.State) bool {
	w.base = st
	if st.KeysEngine {
		w.close(l)
		return true
	}
	nextPageState(l, st)
	w.sync(l)
	return true
}

// UploadView is the front-end state of the local-file selector.
type UploadView struct {
	ID       uint32
	Accept   string
	Path     string
	Entries  []UploadEntry
	Selected int
	Top      int
	Status   string
}

func uploadLayout(st protocol.State, v *UploadView) MenuLayout {
	if v == nil || st.Width < 8 {
		return MenuLayout{}
	}
	boxW := minInt(st.Width-4, 100)
	if boxW >= st.Width {
		boxW = st.Width
	}
	if boxW < 8 {
		return MenuLayout{}
	}
	boxH := len(v.Entries) + 7
	if boxH < 8 {
		boxH = 8
	}
	if boxH > st.Height {
		boxH = st.Height
	}
	x := (st.Width - boxW) / 2
	y := (st.Height - boxH) / 2
	title := "Choose upload file"
	if accept := protocol.StripControls(v.Accept); accept != "" {
		title += " (" + accept + ")"
	}
	return MenuLayout{
		Title: title, Hint: "",
		BoxX: x, BoxY: y, BoxW: boxW, BoxH: boxH,
		Close: protocol.Rect{X: x + boxW - 3, Y: y, W: 3, H: 1},
	}
}

func DrawUpload(c *chromeCanvas, st protocol.State, v *UploadView) MenuLayout {
	layout := uploadLayout(st, v)
	if layout.BoxW <= 0 {
		return layout
	}
	pal := modalPaletteFor(st)
	modalFrame(c, layout, pal)
	inner := layout.BoxW - 4
	c.text(layout.BoxX+2, layout.BoxY+3,
		textwidth.Pad(textwidth.Truncate("Folder: "+protocol.StripControls(v.Path), inner), inner),
		pal.fg, protocol.AttrBold)
	rows := layout.BoxH - 7
	if rows < 1 {
		rows = 1
	}
	start := listClampTop(v.Top, rows, len(v.Entries))
	for i := 0; i < rows && start+i < len(v.Entries); i++ {
		entry := v.Entries[start+i]
		mark := "  "
		if start+i == v.Selected {
			mark = "> "
		}
		label := entry.Name
		if entry.Dir {
			label += "/"
		}
		attrs := uint8(0)
		if start+i == v.Selected {
			attrs = protocol.AttrReverse | protocol.AttrBold
		}
		c.text(layout.BoxX+2, layout.BoxY+5+i,
			textwidth.Pad(textwidth.Truncate(mark+label, inner), inner),
			pal.fg, attrs)
	}
	if len(v.Entries) == 0 {
		c.text(layout.BoxX+2, layout.BoxY+5,
			textwidth.Pad("(empty folder)", inner), pal.fg, 0)
	}
	hint := " Enter: open/choose · h: parent · g: home · Esc: cancel "
	if v.Status != "" {
		hint = " " + protocol.StripControls(v.Status) + " · " + strings.TrimSpace(hint)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(hint, inner), inner),
		pal.fg, protocol.AttrBold)
	modalDim(c, layout, pal)
	return layout
}
