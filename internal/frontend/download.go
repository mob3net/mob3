package frontend

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textedit"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

type downloadViewMode uint8

const (
	downloadViewCurl downloadViewMode = iota
	downloadViewPrompt
	downloadViewManager
	downloadViewDir
)

// downloadOverlay is the download prompt, manager and curl-hint modal.
type downloadOverlay struct {
	downloadActive bool
	downloadView   DownloadView
	downloadBase   protocol.State

	mode       downloadViewMode
	request    protocol.Download
	path       string
	cursor     int
	selectAll  bool
	local      bool
	items      []DownloadStatus
	selected   int
	managerTop int
	statusLine string

	dirPath     string
	dirEntries  []string
	dirSelected int
	dirTop      int
	dirStatus   string
}

func (w *downloadOverlay) isOpen() bool       { return w.downloadActive }
func (w *downloadOverlay) layer() windowLayer { return layerDownload }
func (w *downloadOverlay) persistent() bool   { return false }
func (w *downloadOverlay) reset(l *Tab) {
	w.downloadActive = false
	w.local = false
	if l.Presenter != nil {
		l.Presenter.SetDownload(nil)
	}
}

func (w *downloadOverlay) install(l *Tab) bool {
	if l.Presenter != nil && w.downloadActive {
		if w.mode == downloadViewDir {
			w.refreshDir(l)
		} else {
			w.refreshItems(l)
		}
		l.Presenter.SetDownload(&w.downloadView)
	}
	return false
}

// start opens the save-path prompt for a new download, or the curl fallback
// when the app has no download manager.
func (w *downloadOverlay) start(l *Tab, v protocol.Download) {
	l.dismissOverlays()
	w.downloadActive = true
	w.downloadBase = l.State.Page
	w.request = v
	w.statusLine = ""
	w.local = false
	l.setFrontendOverlay(true)
	if l.Actions.Downloads == nil || !l.Actions.Downloads.Enabled() {
		w.mode = downloadViewCurl
		w.downloadView = DownloadView{Mode: downloadViewCurl, Name: v.Name, Command: v.Command}
	} else {
		w.mode = downloadViewPrompt
		w.path = v.Name
		w.cursor = len([]rune(w.path))
		w.selectAll = false
	}
	w.sync(l)
}

// startManager opens the process-wide download list directly.
func (w *downloadOverlay) startManager(l *Tab) {
	if l.Actions.Downloads == nil || !l.Actions.Downloads.Enabled() {
		return
	}
	l.dismissOverlays()
	w.downloadActive = true
	w.downloadBase = l.State.Page
	w.mode = downloadViewManager
	w.statusLine = ""
	w.selected = 0
	w.managerTop = 0
	w.local = true
	l.setFrontendOverlay(true)
	w.refreshItems(l)
	w.sync(l)
}

func (w *downloadOverlay) startDirectory(l *Tab) {
	if l.Actions.Downloads == nil || !l.Actions.Downloads.Enabled() {
		return
	}
	w.mode = downloadViewDir
	w.dirPath = l.Actions.Downloads.HomeDir()
	w.dirSelected = 0
	w.dirTop = 0
	w.dirStatus = ""
	w.refreshDir(l)
	w.sync(l)
}

func (w *downloadOverlay) refreshDir(l *Tab) {
	if l.Actions.Downloads == nil {
		return
	}
	entries, err := l.Actions.Downloads.ListDirs(w.dirPath)
	if err != nil {
		w.dirEntries = []string{""}
		w.dirStatus = err.Error()
	} else {
		w.dirEntries = append([]string{""}, entries...)
		w.dirStatus = ""
	}
	if w.dirSelected >= len(w.dirEntries) {
		w.dirSelected = len(w.dirEntries) - 1
	}
	if w.dirSelected < 0 {
		w.dirSelected = 0
	}
	v := w.view(l)
	w.downloadView = v
}

func (w *downloadOverlay) refreshItems(l *Tab) {
	if l.Actions.Downloads == nil || w.mode != downloadViewManager {
		return
	}
	w.items = l.Actions.Downloads.Snapshot()
	if len(w.items) == 0 {
		w.selected = 0
	} else if w.selected >= len(w.items) {
		w.selected = len(w.items) - 1
	}
	w.downloadView = w.view(l)
}

func (w *downloadOverlay) view(l *Tab) DownloadView {
	v := DownloadView{
		Mode: w.mode, Name: w.request.Name, Command: w.request.Command,
		Source: downloadSourceLabel(w.request.Initiator),
		Path:   w.path, Cursor: w.cursor, SelectAll: w.selectAll,
		Items: w.items, Selected: w.selected, Top: w.managerTop, Status: w.statusLine,
		DirPath: w.dirPath, DirEntries: w.dirEntries,
		DirSelected: w.dirSelected, DirTop: w.dirTop, DirStatus: w.dirStatus,
	}
	if l != nil && l.Actions.Downloads != nil {
		v.Directory = l.Actions.Downloads.Directory()
	}
	return v
}

func (w *downloadOverlay) sync(l *Tab) {
	w.downloadView = w.view(l)
	st := l.State.Page
	st.FrontendChrome = true
	st.KeysEngine = true
	st.Menu = protocol.MenuNone
	st.PromptActive = false
	st.FindActive = false
	l.State.Page = st
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		l.Presenter.SetDownload(&w.downloadView)
		_ = l.Presenter.Refresh()
	}
}

func (w *downloadOverlay) close(l *Tab) { w.closeWith(l, false, 0) }

func (w *downloadOverlay) closeWith(l *Tab, copied bool, chars int) {
	if !w.downloadActive {
		return
	}
	w.downloadActive = false
	w.local = false
	l.setFrontendOverlay(false)
	l.State.Page = w.downloadBase
	if l.Presenter != nil {
		l.Presenter.SetDownload(nil)
		l.Presenter.SetState(w.downloadBase)
		_ = l.Presenter.Refresh()
	}
	_ = l.Session.Send(protocol.Command{Body: protocol.ModalClose{
		Kind: protocol.ModalDownload, Copied: copied, Chars: chars,
	}})
}

func (w *downloadOverlay) applyState(l *Tab, st protocol.State) bool {
	w.downloadBase = st
	if w.local {
		// The manager opened from the shell has no engine modal behind it, so a
		// page state with no engine keys must not close it. A real engine modal
		// (dialog, prompt, page form) still takes over.
		if st.KeysEngine {
			w.closeWith(l, false, 0)
			return true
		}
		nextPageState(l, st)
		w.sync(l)
		return true
	}
	if !st.KeysEngine {
		w.closeWith(l, false, 0)
		return true
	}
	nextPageState(l, st)
	w.sync(l)
	return true
}

func (w *downloadOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	switch w.mode {
	case downloadViewPrompt:
		return w.handlePromptKey(l, k)
	case downloadViewManager:
		return w.handleManagerKey(l, k)
	case downloadViewDir:
		return w.handleDirKey(l, k)
	default:
		return w.handleCurlKey(l, k)
	}
}

func (w *downloadOverlay) handleCurlKey(l *Tab, k string) (handled, quit bool) {
	switch k {
	case "y", "Y":
		chars := 0
		copied := false
		if l.State.Clipboard != nil {
			chars = len([]rune(w.downloadView.Command))
			if _, err := l.State.Clipboard.Write([]byte(OSC52(w.downloadView.Command))); err == nil {
				copied = true
			}
		}
		w.closeWith(l, copied, chars)
		if !copied {
			l.clipboardUnavailable()
		}
	case "esc", "enter", "q", "ctrl-c":
		w.closeWith(l, false, 0)
	}
	return true, false
}

func (w *downloadOverlay) handlePromptKey(l *Tab, k string) (handled, quit bool) {
	switch k {
	case "enter":
		name := strings.TrimSpace(w.path)
		if name == "" {
			w.statusLine = "Enter a file name"
			w.sync(l)
			return true, false
		}
		if l.Actions.Downloads == nil {
			w.statusLine = "Downloads are unavailable"
			w.sync(l)
			return true, false
		}
		_, err := l.Actions.Downloads.Start(DownloadRequest{
			URL: w.request.URL, Name: name, Command: w.request.Command,
			Initiator: w.request.Initiator, PageLocal: w.request.PageLocal,
		})
		if err != nil {
			w.statusLine = err.Error()
			w.sync(l)
			return true, false
		}
		w.mode = downloadViewManager
		w.selected = 0
		w.managerTop = 0
		w.statusLine = "Download started"
		w.refreshItems(l)
		w.sync(l)
		return true, false
	case "tab", "backtab":
		w.startDirectory(l)
		return true, false
	case "esc", "ctrl-c":
		w.closeWith(l, false, 0)
		return true, false
	}
	text, cur, _ := textedit.EditLineKey(w.path, w.cursor, k, textedit.EditConfig{
		SelAll:            &w.selectAll,
		CollapseSelection: true,
	})
	w.path = text
	if cur > len([]rune(text)) {
		cur = len([]rune(text))
	}
	w.cursor = cur
	w.sync(l)
	return true, false
}

func (w *downloadOverlay) handleDirKey(l *Tab, k string) (handled, quit bool) {
	switch k {
	case "esc", "ctrl-c":
		w.mode = downloadViewPrompt
		w.sync(l)
	case "enter", "right", "l":
		w.activateDir(l, w.dirSelected)
	case " ", "s":
		w.chooseDir(l)
	case "left", "h", "backspace":
		parent := filepath.Dir(w.dirPath)
		if parent != w.dirPath {
			w.dirPath = parent
			w.dirSelected = 0
			w.dirTop = 0
			w.refreshDir(l)
			w.sync(l)
		}
	case "g", "home":
		w.dirPath = l.Actions.Downloads.HomeDir()
		w.dirSelected = 0
		w.dirTop = 0
		w.refreshDir(l)
		w.sync(l)
	case "r":
		w.refreshDir(l)
		w.sync(l)
	}
	if next, ok := moveList(k, w.dirSelected, len(w.dirEntries)); ok {
		w.dirSelected = next
		layout := downloadLayout(l.State.Page, &w.downloadView)
		rows := layout.BoxH - 7
		if rows < 1 {
			rows = 1
		}
		w.dirTop = listEnsureVisible(w.dirSelected, w.dirTop, rows, len(w.dirEntries))
		w.sync(l)
	}
	return true, false
}

func (w *downloadOverlay) chooseDir(l *Tab) {
	if err := l.Actions.Downloads.SetDirectory(w.dirPath); err != nil {
		w.dirStatus = err.Error()
		w.sync(l)
		return
	}
	w.mode = downloadViewPrompt
	w.statusLine = ""
	w.sync(l)
}

func (w *downloadOverlay) activateDir(l *Tab, index int) {
	if index < 0 || index >= len(w.dirEntries) {
		return
	}
	if w.dirEntries[index] == "" {
		w.chooseDir(l)
		return
	}
	w.dirPath = w.dirEntries[index]
	w.dirSelected = 0
	w.dirTop = 0
	w.refreshDir(l)
	w.sync(l)
}

func (w *downloadOverlay) handleManagerKey(l *Tab, k string) (handled, quit bool) {
	if next, ok := moveList(k, w.selected, len(w.items)); ok {
		w.selected = next
		layout := downloadLayout(l.State.Page, &w.downloadView)
		rows := layout.BoxH - 4
		if rows < 1 {
			rows = 1
		}
		w.managerTop = listEnsureVisible(w.selected, w.managerTop, rows, len(w.items))
		w.sync(l)
		return true, false
	}
	switch k {
	case "esc", "q", "ctrl-c":
		w.closeWith(l, false, 0)
	case "x", "delete", "backspace":
		if w.selected >= 0 && w.selected < len(w.items) && w.items[w.selected].State == "active" {
			l.Actions.Downloads.Cancel(w.items[w.selected].ID)
			w.statusLine = "Download interrupted"
			w.refreshItems(l)
			w.sync(l)
		}
	case "r":
		w.refreshItems(l)
		w.sync(l)
	case "d":
		w.closeWith(l, false, 0)
		_ = l.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppDownload}})
	}
	return true, false
}

func (w *downloadOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	layout := downloadLayout(l.State.Page, &w.downloadView)
	if layout.BoxW <= 0 {
		return true
	}
	x, y := mouseCell(ev)
	if x < layout.BoxX || x >= layout.BoxX+layout.BoxW || y < layout.BoxY || y >= layout.BoxY+layout.BoxH {
		if ev.Press && !ev.Motion && ev.Button == MouseButtonLeft {
			w.closeWith(l, false, 0)
		}
		return true
	}
	if mouseCloseHit(layout, ev) {
		w.closeWith(l, false, 0)
		return true
	}
	if ev.Wheel != 0 {
		switch w.mode {
		case downloadViewManager:
			rows := layout.BoxH - 4
			if rows < 1 {
				rows = 1
			}
			w.managerTop = listWheelTop(w.managerTop, ev.Wheel, rows, len(w.items))
			w.sync(l)
		case downloadViewDir:
			rows := layout.BoxH - 7
			if rows < 1 {
				rows = 1
			}
			w.dirTop = listWheelTop(w.dirTop, ev.Wheel, rows, len(w.dirEntries))
			w.sync(l)
		}
		return true
	}
	switch w.mode {
	case downloadViewManager:
		rows := layout.BoxH - 4
		if rows < 1 {
			rows = 1
		}
		start := listClampTop(w.managerTop, rows, len(w.items))
		index := start + (y - (layout.BoxY + 3))
		if y >= layout.BoxY+3 && y < layout.BoxY+layout.BoxH-2 && index >= 0 && index < len(w.items) {
			if ev.Motion {
				next, top := listHoverWindow(w.selected, w.managerTop, rows, len(w.items), index)
				if next != w.selected || top != w.managerTop {
					w.selected, w.managerTop = next, top
					w.sync(l)
				}
			} else if ev.Press && ev.Button == MouseButtonLeft {
				w.selected = index
				w.sync(l)
			}
			return true
		}
	case downloadViewDir:
		rows := layout.BoxH - 7
		if rows < 1 {
			rows = 1
		}
		start := listClampTop(w.dirTop, rows, len(w.dirEntries))
		index := start + (y - (layout.BoxY + 5))
		if y >= layout.BoxY+5 && y < layout.BoxY+layout.BoxH-2 && index >= 0 && index < len(w.dirEntries) {
			if ev.Motion {
				next, top := listHoverWindow(w.dirSelected, w.dirTop, rows, len(w.dirEntries), index)
				if next != w.dirSelected || top != w.dirTop {
					w.dirSelected, w.dirTop = next, top
					w.sync(l)
				}
			} else if ev.Press && ev.Button == MouseButtonLeft {
				w.activateDir(l, index)
			}
			return true
		}
	}
	return true
}

// DownloadView is the front-end state of the download prompt, manager or curl
// hint.
type DownloadView struct {
	Mode      downloadViewMode
	Name      string
	Command   string
	Source    string
	Path      string
	Cursor    int
	SelectAll bool
	Items     []DownloadStatus
	Selected  int
	Top       int
	Status    string

	Directory   string
	DirPath     string
	DirEntries  []string
	DirSelected int
	DirTop      int
	DirStatus   string
}

func downloadLayout(st protocol.State, v *DownloadView) MenuLayout {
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
	boxH := 7
	title := "Download " + protocol.StripControls(v.Name)
	switch v.Mode {
	case downloadViewPrompt:
		title = "Save " + protocol.StripControls(v.Name)
		// One row for the error status above the footer hint; at 10 rows the
		// hint was drawn over the status, so a refused overwrite looked like
		// Enter doing nothing.
		boxH = 11
	case downloadViewManager:
		title = "Downloads"
		boxH = len(v.Items) + 5
		if boxH < 8 {
			boxH = 8
		}
	case downloadViewDir:
		title = "Choose download folder"
		boxH = len(v.DirEntries) + 7
		if boxH < 8 {
			boxH = 8
		}
	}
	if boxH > st.Height {
		boxH = st.Height
	}
	x := (st.Width - boxW) / 2
	y := (st.Height - boxH) / 2
	return MenuLayout{
		Title: title, Hint: "",
		BoxX: x, BoxY: y, BoxW: boxW, BoxH: boxH,
		Close: protocol.Rect{X: x + boxW - 3, Y: y, W: 3, H: 1},
	}
}

// DrawDownload paints the download modal on a full-screen canvas.
func DrawDownload(c *chromeCanvas, st protocol.State, v *DownloadView) MenuLayout {
	layout := downloadLayout(st, v)
	if layout.BoxW <= 0 {
		return layout
	}
	pal := modalPaletteFor(st)
	modalFrame(c, layout, pal)
	switch v.Mode {
	case downloadViewPrompt:
		drawDownloadPrompt(c, layout, v, pal)
	case downloadViewManager:
		drawDownloadManager(c, layout, v, pal)
	case downloadViewDir:
		drawDownloadDirectory(c, layout, v, pal)
	default:
		drawDownloadCurl(c, layout, v, pal)
	}
	modalDim(c, layout, pal)
	return layout
}

func drawDownloadCurl(c *chromeCanvas, layout MenuLayout, v *DownloadView, pal modalPalette) {
	inner := layout.BoxW - 4
	lines := textwidth.Wrap(protocol.StripControls(v.Command), inner)
	maxLines := layout.BoxH - 4
	if maxLines < 1 {
		maxLines = 1
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	for i, line := range lines {
		c.text(layout.BoxX+2, layout.BoxY+3+i,
			textwidth.Pad(textwidth.Truncate(line, inner), inner), pal.fg, protocol.AttrBold)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(" y: copy curl command · Esc: close ", inner), inner), pal.fg, protocol.AttrBold)
}

func drawDownloadPrompt(c *chromeCanvas, layout MenuLayout, v *DownloadView, pal modalPalette) {
	inner := layout.BoxW - 4
	y := layout.BoxY + 3
	c.text(layout.BoxX+2, y, "Folder:", pal.fg, protocol.AttrBold)
	c.text(layout.BoxX+2, y+1, textwidth.Pad(textwidth.Truncate(protocol.StripControls(v.Directory), inner), inner), pal.fg, 0)
	c.text(layout.BoxX+2, y+2, "File name:", pal.fg, protocol.AttrBold)
	line := textwidth.Truncate(protocol.StripControls(v.Path), inner)
	c.text(layout.BoxX+2, y+3, textwidth.Pad(line, inner), pal.fg, 0)
	if v.Cursor >= 0 {
		cursor := textwidth.StringWidth(string([]rune(v.Path)[:minInt(v.Cursor, len([]rune(v.Path)))]))
		if cursor < inner {
			cell := &c.cells[(y+3)*c.w+layout.BoxX+2+cursor]
			cell.Attrs |= protocol.AttrReverse
		}
	}
	if v.Source != "" {
		c.text(layout.BoxX+2, y+4,
			textwidth.Pad(textwidth.Truncate("Source: "+protocol.StripControls(v.Source), inner), inner), pal.fg, 0)
	}
	if v.Status != "" {
		c.text(layout.BoxX+2, y+5, textwidth.Pad(textwidth.Truncate(protocol.StripControls(v.Status), inner), inner), pal.fg, 0)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(" Enter: save · Tab: folder · Esc: cancel ", inner), inner), pal.fg, protocol.AttrBold)
}

func drawDownloadDirectory(c *chromeCanvas, layout MenuLayout, v *DownloadView, pal modalPalette) {
	inner := layout.BoxW - 4
	y := layout.BoxY + 3
	c.text(layout.BoxX+2, y, textwidth.Pad(textwidth.Truncate("Folder: "+protocol.StripControls(v.DirPath), inner), inner), pal.fg, protocol.AttrBold)
	rows := layout.BoxH - 7
	if rows < 1 {
		rows = 1
	}
	start := listClampTop(v.DirTop, rows, len(v.DirEntries))
	for i := 0; i < rows && start+i < len(v.DirEntries); i++ {
		mark := "  "
		if start+i == v.DirSelected {
			mark = "> "
		}
		label := "Use this folder"
		if entry := v.DirEntries[start+i]; entry != "" {
			label = filepath.Base(entry) + "/"
		}
		attrs := uint8(0)
		if start+i == v.DirSelected {
			attrs = protocol.AttrReverse | protocol.AttrBold
		}
		c.text(layout.BoxX+2, y+2+i, textwidth.Pad(textwidth.Truncate(mark+label, inner), inner), pal.fg, attrs)
	}
	hint := " Enter: open/use · Space: use folder · h: parent · g: home · Esc: back "
	if v.DirStatus != "" {
		hint = " " + protocol.StripControls(v.DirStatus) + " · " + strings.TrimSpace(hint)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(hint, inner), inner), pal.fg, protocol.AttrBold)
}

func drawDownloadManager(c *chromeCanvas, layout MenuLayout, v *DownloadView, pal modalPalette) {
	inner := layout.BoxW - 4
	rows := layout.BoxH - 4
	if rows < 1 {
		rows = 1
	}
	start := listClampTop(v.Top, rows, len(v.Items))
	for i := 0; i < rows && start+i < len(v.Items); i++ {
		item := v.Items[start+i]
		mark := "  "
		if start+i == v.Selected {
			mark = "> "
		}
		line := downloadRow(item)
		attrs := uint8(0)
		if start+i == v.Selected {
			attrs = protocol.AttrReverse | protocol.AttrBold
		}
		c.text(layout.BoxX+2, layout.BoxY+3+i, textwidth.Pad(textwidth.Truncate(mark+line, inner), inner), pal.fg, attrs)
	}
	if len(v.Items) == 0 {
		c.text(layout.BoxX+2, layout.BoxY+3, textwidth.Pad("(no downloads)", inner), pal.fg, 0)
	}
	hint := " j/k: select · x: stop · Esc: close "
	if v.Status != "" {
		hint = " " + protocol.StripControls(v.Status) + " · " + strings.TrimSpace(hint)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(hint, inner), inner), pal.fg, protocol.AttrBold)
}

func downloadSourceLabel(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return protocol.StripControls(raw)
	}
	switch u.Scheme {
	case "http", "https":
		if u.Host != "" {
			return protocol.StripControls(u.Scheme + "://" + u.Host)
		}
	case "about":
		if u.Opaque != "" {
			return protocol.StripControls("about:" + u.Opaque)
		}
	}
	if u.Scheme != "" {
		return protocol.StripControls(u.Scheme + ":" + u.Opaque)
	}
	return protocol.StripControls(raw)
}

func downloadRow(item DownloadStatus) string {
	line := item.Name
	switch item.State {
	case "active":
		line = fmt.Sprintf("%s  %s", item.Name, downloadProgress(item))
	case "done":
		line = fmt.Sprintf("%s  done", item.Name)
	case "cancelled":
		line = fmt.Sprintf("%s  cancelled", item.Name)
	case "failed":
		line = fmt.Sprintf("%s  failed: %s", item.Name, item.Error)
	}
	if item.Destination != "" {
		line += " -> " + item.Destination
	}
	if src := downloadSourceLabel(item.Source); src != "" {
		line += " from " + src
	}
	return line
}

func downloadProgress(item DownloadStatus) string {
	if item.Total > 0 {
		return fmt.Sprintf("%d%%  %s/%s", item.Received*100/item.Total, downloadBytes(item.Received), downloadBytes(item.Total))
	}
	return downloadBytes(item.Received)
}

func downloadBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%dB", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1fK", float64(n)/1024)
	}
	return fmt.Sprintf("%.1fM", float64(n)/(1024*1024))
}
