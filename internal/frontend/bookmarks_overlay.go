package frontend

import (
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textedit"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

type bookmarkMode uint8

const (
	bookmarkList bookmarkMode = iota
	bookmarkEdit
)

// bookmarkOverlay is the browser-wide bookmark manager.
type bookmarkOverlay struct {
	bookmarkActive bool
	bookmarkView   bookmarkView
	bookmarkBase   protocol.State
}

func (w *bookmarkOverlay) isOpen() bool       { return w.bookmarkActive }
func (w *bookmarkOverlay) layer() windowLayer { return layerBookmarks }
func (w *bookmarkOverlay) persistent() bool   { return false }
func (w *bookmarkOverlay) reset(l *Tab) {
	w.bookmarkActive = false
	if l.Presenter != nil {
		l.Presenter.SetBookmarks(nil)
	}
}

func (w *bookmarkOverlay) install(l *Tab) bool {
	if l.Presenter != nil && w.bookmarkActive {
		l.Presenter.SetBookmarks(&w.bookmarkView)
	}
	return false
}

func (w *bookmarkOverlay) start(l *Tab) {
	l.dismissOverlays()
	l.hintOverlay.cancel(l)
	l.ensureBookmarks()
	w.bookmarkActive = true
	w.bookmarkBase = l.State.Page
	w.bookmarkView = bookmarkView{
		Mode:    bookmarkList,
		Entries: l.bookmarks.Entries(),
		Index:   0,
	}
	if current := l.bookmarks.IndexOf(l.State.Page.URL); current >= 0 {
		w.bookmarkView.Index = current
	}
	l.setFrontendOverlay(true)
	w.sync(l)
}

func (w *bookmarkOverlay) close(l *Tab) {
	if !w.bookmarkActive {
		return
	}
	w.bookmarkActive = false
	l.State.Page = w.bookmarkBase
	l.setFrontendOverlay(false)
	if l.Presenter != nil {
		l.Presenter.SetBookmarks(nil)
		l.Presenter.SetState(w.bookmarkBase)
		_ = l.Presenter.Refresh()
	}
}

func (w *bookmarkOverlay) applyState(l *Tab, st protocol.State) bool {
	w.bookmarkBase = st
	if st.KeysEngine {
		w.close(l)
		return true
	}
	nextPageState(l, st)
	w.sync(l)
	return true
}

func (w *bookmarkOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	if !w.bookmarkActive {
		return false, false
	}
	if w.bookmarkView.Mode == bookmarkEdit {
		return w.handleEditKey(l, k), false
	}
	n := len(w.bookmarkView.Entries)
	switch k {
	case "esc", "q", "ctrl-c":
		w.close(l)
		return true, false
	case "enter", " ":
		if n > 0 {
			w.choose(l, w.bookmarkView.Index)
		}
		return true, false
	case "a":
		w.startEdit(l, -1)
		return true, false
	case "e":
		if n > 0 {
			w.startEdit(l, w.bookmarkView.Index)
		}
		return true, false
	case "x", "d", "delete":
		if n > 0 {
			next, ok := l.bookmarks.Delete(w.bookmarkView.Index)
			if ok {
				w.bookmarkView.Index = next
				w.refresh(l)
			}
		}
		return true, false
	case "J":
		w.bookmarkView.Index = l.bookmarks.Move(w.bookmarkView.Index, 1)
		w.refresh(l)
		return true, false
	case "K":
		w.bookmarkView.Index = l.bookmarks.Move(w.bookmarkView.Index, -1)
		w.refresh(l)
		return true, false
	}
	if next, ok := moveList(k, w.bookmarkView.Index, n); ok {
		w.bookmarkView.Index = next
		rows := listRows(l.State.Page.Height)
		w.bookmarkView.Top = listEnsureVisible(w.bookmarkView.Index, w.bookmarkView.Top, rows, n)
	}
	w.sync(l)
	return true, false
}

func (w *bookmarkOverlay) handleEditKey(l *Tab, k string) bool {
	switch k {
	case "esc", "ctrl-c":
		w.bookmarkView.Mode = bookmarkList
		w.bookmarkView.Status = ""
		w.sync(l)
		return true
	case "tab", "backtab":
		if w.bookmarkView.Field == 0 {
			w.bookmarkView.Field = 1
		} else {
			w.bookmarkView.Field = 0
		}
		w.bookmarkView.SelectAll = true
		w.bookmarkView.Cursor = len(w.bookmarkField())
		w.bookmarkView.Status = ""
		w.sync(l)
		return true
	case "enter":
		w.saveEdit(l)
		return true
	}
	value := w.bookmarkField()
	maxRunes := maxBookmarkURL
	if w.bookmarkView.Field == 1 {
		maxRunes = maxBookmarkTitle
	}
	next, cur, handled := textedit.EditLineKey(value, w.bookmarkView.Cursor, k, textedit.EditConfig{
		SelAll:            &w.bookmarkView.SelectAll,
		CollapseSelection: true,
		MaxRunes:          maxRunes,
	})
	if handled {
		if w.bookmarkView.Field == 0 {
			w.bookmarkView.URL = next
		} else {
			w.bookmarkView.Title = next
		}
		w.bookmarkView.Cursor = cur
		w.sync(l)
	}
	return true
}

func (w *bookmarkOverlay) bookmarkField() string {
	if w.bookmarkView.Field == 1 {
		return w.bookmarkView.Title
	}
	return w.bookmarkView.URL
}

func (w *bookmarkOverlay) startEdit(l *Tab, index int) {
	l.ensureBookmarks()
	w.bookmarkView.Mode = bookmarkEdit
	w.bookmarkView.EditIndex = index
	w.bookmarkView.Field = 0
	w.bookmarkView.SelectAll = true
	w.bookmarkView.Status = ""
	if index >= 0 && index < len(w.bookmarkView.Entries) {
		entry := w.bookmarkView.Entries[index]
		w.bookmarkView.URL = entry.URL
		w.bookmarkView.Title = entry.Title
	} else {
		w.bookmarkView.URL = l.State.Page.URL
		w.bookmarkView.Title = l.State.Page.Title
		if w.bookmarkView.Title == "" {
			w.bookmarkView.Title = w.bookmarkView.URL
		}
	}
	w.bookmarkView.Cursor = len(w.bookmarkView.URL)
	w.sync(l)
}

func (w *bookmarkOverlay) saveEdit(l *Tab) {
	entry := Bookmark{URL: w.bookmarkView.URL, Title: w.bookmarkView.Title}
	if w.bookmarkView.EditIndex >= 0 {
		if !l.bookmarks.Update(w.bookmarkView.EditIndex, entry) {
			w.bookmarkView.Status = "Invalid URL or duplicate bookmark"
			w.sync(l)
			return
		}
		w.bookmarkView.Index = w.bookmarkView.EditIndex
	} else {
		index, added := l.bookmarks.Add(entry)
		if index < 0 {
			w.bookmarkView.Status = "Enter a valid http, https or about URL"
			w.sync(l)
			return
		}
		w.bookmarkView.Index = index
		if !added {
			w.bookmarkView.Status = "Bookmark updated"
		}
	}
	w.bookmarkView.Mode = bookmarkList
	w.bookmarkView.Status = ""
	w.refresh(l)
}

func (w *bookmarkOverlay) refresh(l *Tab) {
	w.bookmarkView.Entries = l.bookmarks.Entries()
	w.bookmarkView.Index = clampBookmarkIndex(w.bookmarkView.Index, len(w.bookmarkView.Entries))
	rows := listRows(l.State.Page.Height)
	w.bookmarkView.Top = listEnsureVisible(w.bookmarkView.Index, w.bookmarkView.Top, rows, len(w.bookmarkView.Entries))
	w.sync(l)
}

func (w *bookmarkOverlay) sync(l *Tab) {
	st := l.State.Page
	st.FrontendChrome = true
	st.KeysEngine = true
	st.Menu = protocol.MenuNone
	st.PromptActive = false
	st.FindActive = false
	l.State.Page = st
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		l.Presenter.SetBookmarks(&w.bookmarkView)
		_ = l.Presenter.Refresh()
	}
}

func (w *bookmarkOverlay) choose(l *Tab, index int) {
	if !w.bookmarkActive || index < 0 || index >= len(w.bookmarkView.Entries) {
		return
	}
	target := w.bookmarkView.Entries[index].URL
	w.close(l)
	l.navigate(target)
}

func (w *bookmarkOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	layout := LayoutBookmarks(l.State.Page, &w.bookmarkView)
	if layout.BoxW <= 0 {
		return true
	}
	if ev.Wheel != 0 {
		if w.bookmarkView.Mode == bookmarkList {
			rows := listRows(l.State.Page.Height)
			n := len(w.bookmarkView.Entries)
			w.bookmarkView.Top = listWheelTop(w.bookmarkView.Top, ev.Wheel, rows, n)
			w.sync(l)
		}
		return true
	}
	if ev.Motion {
		if w.bookmarkView.Mode == bookmarkList {
			x, y := mouseCell(ev)
			if index, ok := listRowAt(layout.Rects, layout.Top, x, y); ok {
				w.bookmarkView.Index = clampBookmarkIndex(index, len(w.bookmarkView.Entries))
				w.sync(l)
			}
		}
		return true
	}
	if !ev.Press || ev.Button != MouseButtonLeft {
		return true
	}
	if mouseCloseHit(layout, ev) || mouseOutside(layout, ev) {
		w.close(l)
		return true
	}
	if w.bookmarkView.Mode == bookmarkList {
		if index, ok := listClick(layout.Rects, layout.Top, ev); ok {
			w.choose(l, index)
		}
	}
	return true
}

// bookmarkView is the front-end state of the bookmark manager.
type bookmarkView struct {
	Mode      bookmarkMode
	Entries   []Bookmark
	Index     int
	Top       int
	EditIndex int
	URL       string
	Title     string
	Field     int
	Cursor    int
	SelectAll bool
	Status    string
}

// LayoutBookmarks computes the bookmark manager geometry without drawing it.
func LayoutBookmarks(st protocol.State, view *bookmarkView) MenuLayout {
	if view == nil {
		return MenuLayout{}
	}
	if view.Mode == bookmarkEdit {
		return bookmarkEditLayout(st, view)
	}
	rows := make([]MenuRow, 0, len(view.Entries))
	for i, entry := range view.Entries {
		rows = append(rows, MenuRow{Label: bookmarkLabel(entry), Marker: "  "})
		if i == view.Index {
			rows[i].On = true
		}
	}
	if len(rows) == 0 {
		rows = []MenuRow{{Label: "No bookmarks yet — press a to add this page", Marker: "  "}}
	}
	return layoutChoice(st, ChoiceView{
		Title:  "Bookmarks",
		Hint:   " ↑↓ choose · Enter open · a add · e edit · x delete · J/K move · Esc close ",
		Rows:   rows,
		Active: view.Index,
		Top:    view.Top,
		TopSet: true,
		MinW:   56,
	})
}

func bookmarkLabel(entry Bookmark) string {
	title := protocol.StripControls(entry.Title)
	url := protocol.StripControls(entry.URL)
	if title == "" || title == url {
		return url
	}
	return title + "  " + url
}

func bookmarkEditLayout(st protocol.State, view *bookmarkView) MenuLayout {
	w, h := st.Width, st.Height
	if w < 8 || h < 6 {
		return MenuLayout{}
	}
	boxW := minInt(w-4, 90)
	if boxW < 40 {
		boxW = minInt(w, 40)
	}
	if boxW < 8 {
		return MenuLayout{}
	}
	boxH := 9
	if boxH > h {
		boxH = h
	}
	x := (w - boxW) / 2
	y := (h - boxH) / 2
	title := "Add bookmark"
	if view.EditIndex >= 0 {
		title = "Edit bookmark"
	}
	return MenuLayout{
		Title: title, Hint: " Tab next field · Enter save · Esc cancel ",
		BoxX: x, BoxY: y, BoxW: boxW, BoxH: boxH,
		Close: protocol.Rect{X: x + boxW - 3, Y: y, W: 3, H: 1},
	}
}

// DrawBookmarks paints the bookmark manager on a full-screen canvas.
func DrawBookmarks(c *chromeCanvas, st protocol.State, view *bookmarkView) MenuLayout {
	layout := LayoutBookmarks(st, view)
	if layout.BoxW <= 0 {
		return layout
	}
	if view.Mode == bookmarkList {
		drawChoiceLayout(c, layout, modalPaletteFor(st))
		return layout
	}
	pal := modalPaletteFor(st)
	modalFrame(c, layout, pal)
	inner := layout.BoxW - 4
	y := layout.BoxY + 2
	drawBookmarkField(c, layout, pal, y, "URL", view.URL, view.Field == 0, view.Cursor, inner)
	drawBookmarkField(c, layout, pal, y+2, "Title", view.Title, view.Field == 1, view.Cursor, inner)
	if view.Status != "" {
		c.text(layout.BoxX+2, y+5,
			textwidth.Pad(textwidth.Truncate(protocol.StripControls(view.Status), inner), inner), pal.warnFG, 0)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(layout.Hint, inner), inner), pal.fg, protocol.AttrBold)
	modalDim(c, layout, pal)
	return layout
}

func drawBookmarkField(c *chromeCanvas, layout MenuLayout, pal modalPalette, y int, label, value string, active bool, cursor int, inner int) {
	attrs := uint8(0)
	if active {
		attrs = protocol.AttrBold
	}
	c.text(layout.BoxX+2, y, label, pal.fg, attrs)
	c.fill(layout.BoxX+2, y+1, inner, 1, pal.inputBG)
	line := textwidth.Pad(textwidth.Truncate(protocol.StripControls(value), inner), inner)
	c.text(layout.BoxX+2, y+1, line, pal.fg, 0)
	if !active || inner < 1 {
		return
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(value) {
		cursor = len(value)
	}
	for cursor > 0 && cursor < len(value) && !utf8.RuneStart(value[cursor]) {
		cursor--
	}
	col := textwidth.StringWidth(protocol.StripControls(value[:cursor]))
	if col >= inner {
		col = inner - 1
	}
	x, row := layout.BoxX+2+col, y+1
	if x < 0 || x >= c.w || row < 0 || row >= c.h || row*c.w+x >= len(c.cells) {
		return
	}
	cell := &c.cells[row*c.w+x]
	cell.Attrs |= protocol.AttrReverse
}

func listRows(height int) int {
	rows := height - 4
	if rows < 1 {
		rows = 1
	}
	return rows
}

func (w *bookmarkOverlay) pasteText(l *Tab, text string) bool {
	if !w.bookmarkActive || w.bookmarkView.Mode != bookmarkEdit {
		return false
	}
	maxRunes := maxBookmarkURL
	if w.bookmarkView.Field == 1 {
		maxRunes = maxBookmarkTitle
	}
	value := w.bookmarkField()
	if w.bookmarkView.SelectAll {
		value = ""
		w.bookmarkView.Cursor = 0
		w.bookmarkView.SelectAll = false
	}
	value, cur := insertPasteText(value, w.bookmarkView.Cursor, nil, pasteLineText(text, maxRunes), maxRunes)
	if w.bookmarkView.Field == 0 {
		w.bookmarkView.URL = value
	} else {
		w.bookmarkView.Title = value
	}
	w.bookmarkView.Cursor = cur
	w.sync(l)
	return true
}
