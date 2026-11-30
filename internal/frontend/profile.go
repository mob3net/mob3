package frontend

import (
	"fmt"
	"strings"

	"browser/internal/protocol"
	"browser/internal/textedit"
	"browser/internal/textwidth"
)

// ProfileState is the browser-wide profile status shown by the header action.
type ProfileState uint8

const (
	ProfileOff ProfileState = iota
	ProfileUnprotected
	ProfileUnlocked
	ProfileLocked
	ProfileBusy
	ProfileUnavailable
)

// ProfileInfo is presentation data for the window.
type ProfileInfo struct {
	Path    string
	Size    int64
	Saved   string
	Message string
}

// ProfileControl is the app-owned profile surface. The front end never touches
// the file, the crypto or the clock; it renders this interface and forwards
// user actions.
type ProfileControl interface {
	State() ProfileState
	Info() ProfileInfo
	Create(password []byte) error
	SaveNow() error
	ClearCookies() error
	ClearStorage() error
	Delete() error
	SetPassword(current, next []byte) error
	RemovePassword(current []byte) error
}

// minProfilePassword mirrors the store's minimum for early feedback. The store
// still enforces it.
const minProfilePassword = 4

type profileAction uint8

const (
	profileActionNone profileAction = iota
	profileActionCreatePlain
	profileActionCreateProtected
	profileActionSaveNow
	profileActionClearHistory
	profileActionClearCookies
	profileActionClearStorage
	profileActionDeleteProfile
	profileActionSetPassword
	profileActionChangePassword
	profileActionRemovePassword
)

type profileRow struct {
	Label  string
	Action profileAction
}

// ProfileView is the painted state of the profile window.
type ProfileView struct {
	Title  string
	Info   string
	Rows   []profileRow
	Index  int
	Status string
	Err    string

	Editing       bool
	EditLabel     string
	EditValue     string
	EditCursor    int
	EditSelectAll bool

	Confirm     bool
	ConfirmText string
}

type profileMode uint8

const (
	profileModeMenu profileMode = iota
	profileModeInput
	profileModeConfirm
)

type profileOverlay struct {
	active bool
	base   protocol.State
	mode   profileMode

	index int
	rows  []profileRow

	inputAction    profileAction
	inputStep      int
	inputLabel     string
	inputValue     string
	inputCursor    int
	inputSelectAll bool
	pendingCurrent []byte
	pendingNext    []byte

	confirmAction profileAction
	confirmText   string

	status string
	err    string
	view   ProfileView
}

func (w *profileOverlay) isOpen() bool       { return w.active }
func (w *profileOverlay) layer() windowLayer { return layerProfile }
func (w *profileOverlay) persistent() bool   { return false }

func (w *profileOverlay) reset(l *Tab) {
	w.active = false
	w.mode = profileModeMenu
	w.clearPending()
	if l.Presenter != nil {
		l.Presenter.SetProfile(nil)
	}
}

func (w *profileOverlay) install(l *Tab) bool {
	if l.Presenter != nil && w.active {
		l.Presenter.SetProfile(&w.view)
		l.Presenter.SetProfileStatus(w.state(l))
	}
	return false
}

func (w *profileOverlay) start(l *Tab) {
	if l.Profile == nil {
		l.showStatus("Profile disabled for this run")
		return
	}
	switch l.Profile.State() {
	case ProfileBusy:
		l.noticeOverlay.startLocal(l, "Profile",
			"The profile is in use by another MOB3. This session will not be saved.")
		return
	case ProfileLocked:
		l.noticeOverlay.startLocal(l, "Profile",
			"The profile is locked for this run. Restart MOB3 to unlock it.")
		return
	}
	if w.active || l.dialogOverlay.isOpen() {
		return
	}
	l.dismissOverlays()
	w.active = true
	w.base = l.State.Page
	w.mode = profileModeMenu
	w.index = 0
	w.status = ""
	w.err = ""
	w.clearPending()
	w.sync(l)
	l.setFrontendOverlay(true)
}

func (w *profileOverlay) close(l *Tab) {
	if !w.active {
		return
	}
	w.active = false
	w.mode = profileModeMenu
	w.clearPending()
	l.State.Page = w.base
	if l.Presenter != nil {
		l.Presenter.SetProfile(nil)
		l.Presenter.SetState(w.base)
		_ = l.Presenter.Refresh()
	}
	l.setFrontendOverlay(false)
}

func (w *profileOverlay) applyState(l *Tab, st protocol.State) bool {
	w.base = st
	if st.KeysEngine {
		w.close(l)
		return true
	}
	nextPageState(l, st)
	w.sync(l)
	return true
}

func (w *profileOverlay) state(l *Tab) ProfileState {
	if l.Profile == nil {
		return ProfileOff
	}
	return l.Profile.State()
}

func (w *profileOverlay) sync(l *Tab) {
	w.rows = w.buildRows(l)
	if len(w.rows) == 0 {
		w.index = 0
	} else if w.index < 0 {
		w.index = 0
	} else if w.index >= len(w.rows) {
		w.index = len(w.rows) - 1
	}
	w.view = ProfileView{
		Title:       profileTitle(w.state(l)),
		Info:        profileInfoLine(l),
		Rows:        append([]profileRow(nil), w.rows...),
		Index:       w.index,
		Status:      w.viewStatus(),
		Err:         w.err,
		Editing:     w.mode == profileModeInput,
		EditLabel:   w.inputLabel,
		EditValue:   w.inputValue,
		EditCursor:  w.inputCursor,
		Confirm:     w.mode == profileModeConfirm,
		ConfirmText: w.confirmText,
	}
	if w.mode == profileModeInput {
		w.view.EditSelectAll = w.inputSelectAll
	}
	st := l.State.Page
	st.FrontendChrome = true
	st.KeysEngine = true
	st.Menu = protocol.MenuNone
	st.PromptActive = false
	st.FindActive = false
	l.State.Page = st
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		l.Presenter.SetProfileStatus(w.state(l))
		l.Presenter.SetProfile(&w.view)
		_ = l.Presenter.Refresh()
	}
}

// viewStatus adds the non-blocking short-password warning while editing.
func (w *profileOverlay) viewStatus() string {
	if w.mode == profileModeInput && w.editingNewPassword() {
		if n := len([]rune(w.inputValue)); n > 0 && n < 12 {
			return "Short password is easy to guess offline"
		}
	}
	return w.status
}

func (w *profileOverlay) editingNewPassword() bool {
	switch w.inputAction {
	case profileActionCreateProtected, profileActionSetPassword:
		return w.inputStep == 0
	case profileActionChangePassword:
		return w.inputStep == 1
	}
	return false
}

func (w *profileOverlay) buildRows(l *Tab) []profileRow {
	if l.Profile == nil {
		return nil
	}
	state := l.Profile.State()
	var rows []profileRow
	switch state {
	case ProfileOff:
		rows = append(rows,
			profileRow{Label: "Create profile", Action: profileActionCreatePlain},
			profileRow{Label: "Create with password", Action: profileActionCreateProtected},
		)
	case ProfileUnprotected:
		rows = append(rows,
			profileRow{Label: "Save now", Action: profileActionSaveNow},
			profileRow{Label: "Clear history", Action: profileActionClearHistory},
			profileRow{Label: "Clear cookies", Action: profileActionClearCookies},
			profileRow{Label: "Clear storage", Action: profileActionClearStorage},
			profileRow{Label: "Set password", Action: profileActionSetPassword},
			profileRow{Label: "Delete profile", Action: profileActionDeleteProfile},
		)
	case ProfileUnlocked:
		rows = append(rows,
			profileRow{Label: "Save now", Action: profileActionSaveNow},
			profileRow{Label: "Clear history", Action: profileActionClearHistory},
			profileRow{Label: "Clear cookies", Action: profileActionClearCookies},
			profileRow{Label: "Clear storage", Action: profileActionClearStorage},
			profileRow{Label: "Change password", Action: profileActionChangePassword},
			profileRow{Label: "Remove password", Action: profileActionRemovePassword},
			profileRow{Label: "Delete profile", Action: profileActionDeleteProfile},
		)
	}
	switch state {
	case ProfileLocked:
		rows = append(rows, profileRow{Label: "Restart MOB3 to unlock"})
	case ProfileBusy:
		rows = append(rows, profileRow{Label: "In use by another MOB3"})
	case ProfileUnavailable:
		rows = append(rows, profileRow{Label: "Unavailable; see the startup message"})
	}
	return rows
}

func profileTitle(state ProfileState) string {
	switch state {
	case ProfileUnprotected:
		return "Profile — unprotected"
	case ProfileUnlocked:
		return "Profile — protected"
	case ProfileLocked:
		return "Profile — locked"
	case ProfileBusy:
		return "Profile — in use"
	case ProfileUnavailable:
		return "Profile — unavailable"
	}
	return "Profile — not created"
}

func profileInfoLine(l *Tab) string {
	if l.Profile == nil {
		return ""
	}
	info := l.Profile.Info()
	parts := make([]string, 0, 3)
	if info.Path != "" {
		parts = append(parts, protocol.StripControls(info.Path))
	}
	if info.Size > 0 {
		parts = append(parts, formatSize(info.Size))
	}
	if info.Saved != "" {
		parts = append(parts, "saved "+protocol.StripControls(info.Saved))
	}
	if info.Message != "" {
		parts = append(parts, protocol.StripControls(info.Message))
	}
	return strings.Join(parts, " · ")
}

func formatSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func (w *profileOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	switch w.mode {
	case profileModeInput:
		return w.handleInputKey(l, k), false
	case profileModeConfirm:
		return w.handleConfirmKey(l, k), false
	}
	if k == "ctrl-c" {
		if l.Session != nil {
			l.Session.Abort()
		}
	}
	switch k {
	case "esc", "q", "ctrl-c":
		w.close(l)
		return true, false
	case "enter", " ":
		w.activate(l)
		return true, false
	}
	if next, ok := moveList(k, w.index, len(w.rows)); ok {
		w.index = next
		w.sync(l)
	}
	return true, false
}

func (w *profileOverlay) handleInputKey(l *Tab, k string) (handled bool) {
	switch k {
	case "enter":
		w.commitInput(l)
		return true
	case "esc", "ctrl-c":
		w.mode = profileModeMenu
		w.clearPending()
		w.err = ""
		w.sync(l)
		return true
	}
	text, cur, _ := textedit.EditLineKey(w.inputValue, w.inputCursor, k, textedit.EditConfig{
		SelAll:            &w.inputSelectAll,
		CollapseSelection: true,
		MaxRunes:          1024,
	})
	w.inputValue = text
	if cur > len(text) {
		cur = len(text)
	}
	w.inputCursor = cur
	w.err = ""
	w.sync(l)
	return true
}

func (w *profileOverlay) handleConfirmKey(l *Tab, k string) (handled bool) {
	switch k {
	case "y", "Y":
		w.applyConfirm(l)
		return true
	case "n", "N", "enter", "esc", "q", "ctrl-c":
		w.mode = profileModeMenu
		w.confirmText = ""
		w.confirmAction = profileActionNone
		w.clearPending()
		w.err = ""
		w.sync(l)
		return true
	}
	return true
}

func (w *profileOverlay) activate(l *Tab) {
	if l.Profile == nil || len(w.rows) == 0 {
		return
	}
	row := w.rows[w.index]
	w.err = ""
	switch row.Action {
	case profileActionCreatePlain:
		w.create(l, nil)
	case profileActionCreateProtected:
		w.beginInput(profileActionCreateProtected, 0, "New password: ")
	case profileActionSaveNow:
		if err := l.Profile.SaveNow(); err != nil {
			w.err = profileErrorText(err)
		} else {
			w.status = "Saved."
		}
		w.sync(l)
	case profileActionClearHistory:
		w.mode = profileModeConfirm
		w.confirmAction = profileActionClearHistory
		w.confirmText = "Clear browsing history? The saved list is cleared too."
		w.sync(l)
	case profileActionClearCookies:
		w.mode = profileModeConfirm
		w.confirmAction = profileActionClearCookies
		w.confirmText = "Clear all cookies? The saved cookies are cleared too."
		w.sync(l)
	case profileActionClearStorage:
		w.mode = profileModeConfirm
		w.confirmAction = profileActionClearStorage
		w.confirmText = "Clear localStorage? The saved copy is cleared too."
		w.sync(l)
	case profileActionDeleteProfile:
		w.mode = profileModeConfirm
		w.confirmAction = profileActionDeleteProfile
		w.confirmText = "Delete the profile file? This cannot be undone."
		w.sync(l)
	case profileActionSetPassword:
		w.beginInput(profileActionSetPassword, 0, "New password: ")
	case profileActionChangePassword:
		w.beginInput(profileActionChangePassword, 0, "Current password: ")
	case profileActionRemovePassword:
		w.beginInput(profileActionRemovePassword, 0, "Current password: ")
	}
	w.sync(l)
}

func (w *profileOverlay) beginInput(action profileAction, step int, label string) {
	w.mode = profileModeInput
	w.inputAction = action
	w.inputStep = step
	w.inputLabel = label
	w.inputValue = ""
	w.inputCursor = 0
	w.inputSelectAll = false
	w.err = ""
}

func (w *profileOverlay) commitInput(l *Tab) {
	value := []byte(w.inputValue)
	switch w.inputAction {
	case profileActionCreateProtected, profileActionSetPassword, profileActionChangePassword:
		w.commitNewPassword(l, value)
	case profileActionRemovePassword:
		if len(value) == 0 {
			w.err = "Password required"
			w.sync(l)
			return
		}
		w.pendingCurrent = append([]byte(nil), value...)
		zeroBytes(value)
		w.mode = profileModeConfirm
		w.confirmAction = profileActionRemovePassword
		w.confirmText = "Remove the password? The profile becomes readable."
		w.sync(l)
	}
	w.sync(l)
}

func (w *profileOverlay) commitNewPassword(l *Tab, value []byte) {
	if w.inputAction == profileActionChangePassword && w.inputStep == 0 {
		if len(value) == 0 {
			w.err = "Password required"
			w.sync(l)
			return
		}
		w.pendingCurrent = append([]byte(nil), value...)
		zeroBytes(value)
		w.inputStep = 1
		w.beginInput(profileActionChangePassword, 1, "New password: ")
		return
	}
	if w.inputStep == 0 {
		if len(value) < minProfilePassword {
			w.err = "Password must be at least 4 characters"
			w.sync(l)
			return
		}
		w.pendingNext = append([]byte(nil), value...)
		zeroBytes(value)
		w.inputStep = 1
		w.beginInput(w.inputAction, 1, "Confirm password: ")
		return
	}
	if w.inputAction == profileActionChangePassword && w.inputStep == 1 {
		if len(value) < minProfilePassword {
			w.err = "Password must be at least 4 characters"
			w.sync(l)
			return
		}
		w.pendingNext = append([]byte(nil), value...)
		zeroBytes(value)
		w.inputStep = 2
		w.beginInput(profileActionChangePassword, 2, "Confirm password: ")
		return
	}
	if len(w.pendingNext) == 0 || string(value) != string(w.pendingNext) {
		zeroBytes(value)
		w.pendingNext = nil
		if w.inputAction == profileActionChangePassword {
			w.beginInput(profileActionChangePassword, 1, "New password: ")
		} else {
			w.beginInput(w.inputAction, 0, "New password: ")
		}
		w.err = "Passwords do not match"
		w.sync(l)
		return
	}
	zeroBytes(value)
	w.finishPassword(l)
}

func (w *profileOverlay) finishPassword(l *Tab) {
	var err error
	switch w.inputAction {
	case profileActionCreateProtected:
		err = l.Profile.Create(w.pendingNext)
	case profileActionSetPassword:
		err = l.Profile.SetPassword(nil, w.pendingNext)
	case profileActionChangePassword:
		err = l.Profile.SetPassword(w.pendingCurrent, w.pendingNext)
	}
	w.clearPending()
	w.mode = profileModeMenu
	if err != nil {
		w.err = profileErrorText(err)
	} else {
		w.err = ""
		if w.inputAction == profileActionCreateProtected {
			w.status = "Profile created."
		} else {
			w.status = "Password updated."
		}
	}
	w.sync(l)
}

func (w *profileOverlay) create(l *Tab, password []byte) {
	if err := l.Profile.Create(password); err != nil {
		w.err = profileErrorText(err)
	} else {
		w.status = "Profile created."
	}
	w.sync(l)
}

func (w *profileOverlay) applyConfirm(l *Tab) {
	switch w.confirmAction {
	case profileActionRemovePassword:
		err := l.Profile.RemovePassword(w.pendingCurrent)
		w.mode = profileModeMenu
		w.confirmAction = profileActionNone
		w.clearPending()
		if err != nil {
			w.err = profileErrorText(err)
		} else {
			w.err = ""
			w.status = "Password removed."
		}
	case profileActionClearHistory:
		l.clearHistory()
		w.mode = profileModeMenu
		w.confirmAction = profileActionNone
		if err := l.Profile.SaveNow(); err != nil {
			w.err = profileErrorText(err)
		} else {
			w.err = ""
			w.status = "History cleared."
		}
	case profileActionClearCookies:
		w.mode = profileModeMenu
		w.confirmAction = profileActionNone
		if err := l.Profile.ClearCookies(); err != nil {
			w.err = profileErrorText(err)
		} else {
			w.err = ""
			w.status = "Cookies cleared."
		}
	case profileActionClearStorage:
		w.mode = profileModeMenu
		w.confirmAction = profileActionNone
		if err := l.Profile.ClearStorage(); err != nil {
			w.err = profileErrorText(err)
		} else {
			w.err = ""
			w.status = "Storage cleared."
		}
	case profileActionDeleteProfile:
		w.mode = profileModeMenu
		w.confirmAction = profileActionNone
		if err := l.Profile.Delete(); err != nil {
			w.err = profileErrorText(err)
		} else {
			w.err = ""
			w.status = "Profile deleted."
		}
	}
	w.confirmText = ""
	w.sync(l)
}

func (w *profileOverlay) clearPending() {
	zeroBytes(w.pendingCurrent)
	zeroBytes(w.pendingNext)
	w.pendingCurrent = nil
	w.pendingNext = nil
	w.inputValue = ""
	w.inputCursor = 0
	w.inputSelectAll = false
}

func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func (w *profileOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	if ev.Wheel != 0 {
		delta := 1
		if ev.Wheel < 0 {
			delta = -1
		}
		w.index = moveChoice(w.index, delta, len(w.rows))
		w.sync(l)
		return true
	}
	layout := LayoutProfile(l.State.Page, &w.view)
	if layout.BoxW <= 0 {
		return true
	}
	x, y := ev.X-1, ev.Y-1
	if ev.Motion {
		if w.mode != profileModeMenu {
			return true
		}
		if index, ok := profileRowAt(layout, x, y); ok && index != w.index {
			w.index = index
			w.sync(l)
		}
		return true
	}
	if !ev.Press || ev.Button != MouseButtonLeft {
		return true
	}
	if x >= layout.Close.X && x < layout.Close.X+layout.Close.W &&
		y >= layout.Close.Y && y < layout.Close.Y+layout.Close.H {
		w.close(l)
		return true
	}
	if w.mode == profileModeMenu {
		if index, ok := profileRowAt(layout, x, y); ok {
			w.index = index
			w.activate(l)
			return true
		}
	}
	w.close(l)
	return true
}

// ProfileLayout describes the profile window in terminal cells.
type ProfileLayout struct {
	Title, Info string
	Index, Top  int
	BoxX, BoxY  int
	BoxW, BoxH  int
	LabelW      int
	ValueX      int
	ValueW      int
	Rects       []protocol.Rect
	Close       protocol.Rect
}

func LayoutProfile(st protocol.State, v *ProfileView) ProfileLayout {
	if v == nil || len(v.Rows) == 0 || st.Width < 8 || st.Height < 6 {
		return ProfileLayout{}
	}
	boxW := minInt(st.Width-4, 84)
	if boxW < 44 {
		boxW = st.Width
	}
	if boxW < 8 {
		return ProfileLayout{}
	}
	inner := boxW - 4
	labelW := 0
	for _, row := range v.Rows {
		if n := textwidth.StringWidth(row.Label); n > labelW {
			labelW = n
		}
	}
	if v.Editing {
		if n := textwidth.StringWidth(v.EditLabel); n > labelW {
			labelW = n
		}
	}
	if max := inner - 8; labelW > max {
		labelW = max
	}
	if labelW < 1 {
		labelW = 1
	}
	valueW := inner - labelW - 2
	if valueW < 1 {
		valueW = 1
		labelW = inner - 3
		if labelW < 1 {
			labelW = 1
		}
	}
	active := v.Index
	if active < 0 {
		active = 0
	}
	if active >= len(v.Rows) {
		active = len(v.Rows) - 1
	}
	maxRows := st.Height - 7
	if maxRows < 1 {
		maxRows = 1
	}
	visible := len(v.Rows)
	if visible > maxRows {
		visible = maxRows
	}
	top := active
	if top+visible > len(v.Rows) {
		top = len(v.Rows) - visible
	}
	if top < 0 {
		top = 0
	}
	boxH := visible + 5
	if boxH > st.Height {
		boxH = st.Height
	}
	x := (st.Width - boxW) / 2
	y := (st.Height - boxH) / 2
	rects := make([]protocol.Rect, 0, visible)
	for i := 0; i < visible; i++ {
		rects = append(rects, protocol.Rect{X: x + 1, Y: y + 3 + i, W: boxW - 2, H: 1})
	}
	return ProfileLayout{
		Title: v.Title, Info: v.Info, Index: active, Top: top,
		BoxX: x, BoxY: y, BoxW: boxW, BoxH: boxH,
		LabelW: labelW, ValueX: x + 2 + labelW + 2, ValueW: valueW,
		Rects: rects,
		Close: protocol.Rect{X: x + boxW - 3, Y: y, W: 3, H: 1},
	}
}

func profileRowAt(layout ProfileLayout, x, y int) (int, bool) {
	for i, r := range layout.Rects {
		if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
			return layout.Top + i, true
		}
	}
	return 0, false
}

// DrawProfile paints the profile window on a full-screen canvas.
func DrawProfile(c *chromeCanvas, st protocol.State, v *ProfileView) ProfileLayout {
	layout := LayoutProfile(st, v)
	if layout.BoxW <= 0 {
		return layout
	}
	modalFrame(c, MenuLayout{
		Title: layout.Title, BoxX: layout.BoxX, BoxY: layout.BoxY,
		BoxW: layout.BoxW, BoxH: layout.BoxH, Close: layout.Close,
	})
	fg := rgb(0x1f, 0x23, 0x28)
	activeBG := rgb(0x1f, 0x4f, 0x9f)
	activeFG := rgb(0xff, 0xff, 0xff)
	infoFG := rgb(0x5b, 0x66, 0x73)
	c.text(layout.BoxX+2, layout.BoxY+2,
		textwidth.Pad(textwidth.Truncate(layout.Info, layout.BoxW-4), layout.BoxW-4), infoFG, 0)

	for i := 0; i < len(layout.Rects); i++ {
		idx := layout.Top + i
		if idx >= len(v.Rows) {
			break
		}
		row := v.Rows[idx]
		y := layout.BoxY + 3 + i
		rowBG, rowFG := colModalBG, fg
		if idx == layout.Index {
			rowBG, rowFG = activeBG, activeFG
		}
		c.fill(layout.BoxX+1, y, layout.BoxW-2, 1, rowBG)
		if idx == layout.Index {
			c.text(layout.BoxX+1, y, choiceCursor, rowFG, protocol.AttrBold)
		}
		if idx == layout.Index && v.Editing {
			c.text(layout.BoxX+2, y,
				textwidth.Pad(textwidth.Truncate(v.EditLabel, layout.LabelW), layout.LabelW),
				rowFG, protocol.AttrBold)
			paintProfileInput(c, layout, y, v.EditValue, v.EditCursor, rowFG)
			continue
		}
		c.text(layout.BoxX+2, y,
			textwidth.Pad(textwidth.Truncate(row.Label, layout.BoxW-4), layout.BoxW-4),
			rowFG, protocol.AttrBold)
	}

	inner := layout.BoxW - 4
	hint := " ↑↓ move · Enter select · Esc close "
	if inner < 36 {
		hint = " ↑↓ · Enter · Esc "
	}
	hintFG := fg
	switch {
	case v.Confirm:
		suffix := " [y/N] "
		room := inner - 1 - textwidth.StringWidth(suffix)
		if room < 0 {
			room = 0
		}
		hint = " " + textwidth.Truncate(v.ConfirmText, room) + suffix
		hintFG = rgb(0x9a, 0x5b, 0x00)
	case v.Editing:
		hint = " Enter accept · Esc cancel "
		if inner < 28 {
			hint = " Enter · Esc "
		}
		if v.Status != "" {
			hint += "· " + v.Status + " "
		}
	case v.Err != "":
		hint = " ! " + v.Err
		hintFG = rgb(0xb3, 0x1d, 0x1d)
	case v.Status != "":
		hint = " " + v.Status
		hintFG = rgb(0x17, 0x6b, 0x35)
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(hint, layout.BoxW-4), layout.BoxW-4), hintFG, protocol.AttrBold)
	modalDim(c, MenuLayout{
		BoxX: layout.BoxX, BoxY: layout.BoxY, BoxW: layout.BoxW, BoxH: layout.BoxH,
	})
	return layout
}

// paintProfileInput draws a masked field with a caret cell.
func paintProfileInput(c *chromeCanvas, layout ProfileLayout, y int, value string, cursor int, fg protocol.Color) {
	masked := strings.Repeat("*", len([]rune(value)))
	c.fill(layout.ValueX, y, layout.ValueW, 1, rgb(0xe8, 0xf0, 0xfe))
	c.text(layout.ValueX, y, textwidth.Truncate(masked, layout.ValueW), fg, protocol.AttrBold)
	if cursor < 0 {
		cursor = 0
	}
	if cursor > layout.ValueW-1 {
		cursor = layout.ValueW - 1
	}
	cx := layout.ValueX + cursor
	if cx >= 0 && cx < c.w && y >= 0 && y < c.h {
		c.cells[y*c.w+cx].BG = colSelectedBG
	}
}

// profileErrorText turns an app-owned error into one clean line.
func profileErrorText(err error) string {
	if err == nil {
		return ""
	}
	msg := protocol.StripControls(err.Error())
	msg = strings.TrimPrefix(msg, "profile: ")
	return msg
}

// profileColor maps the header action state to its foreground color. An active
// profile without a password is blue, an unlocked protected one is green, a
// locked or unavailable one is red, and an unused one is gray.
func profileColor(state ProfileState) protocol.Color {
	switch state {
	case ProfileUnprotected:
		return colHeaderBlue
	case ProfileUnlocked:
		return colHeaderGreen
	case ProfileLocked, ProfileUnavailable:
		return colHeaderRed
	case ProfileBusy:
		return colHeaderAmber
	}
	return colHeaderGray
}
