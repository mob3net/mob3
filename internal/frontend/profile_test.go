package frontend

import (
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

type fakeProfileControl struct {
	state      ProfileState
	pass       []byte
	saves      int
	cookiesOut int
	storageOut int
	deleted    bool
}

func (f *fakeProfileControl) State() ProfileState { return f.state }
func (f *fakeProfileControl) Info() ProfileInfo {
	return ProfileInfo{Path: "/tmp/example/profile.bin", Size: 2048, Saved: "10:00"}
}
func (f *fakeProfileControl) Create(pass []byte) error {
	f.pass = append([]byte(nil), pass...)
	if len(pass) > 0 {
		f.state = ProfileUnlocked
	} else {
		f.state = ProfileUnprotected
	}
	return nil
}
func (f *fakeProfileControl) SaveNow() error { f.saves++; return nil }
func (f *fakeProfileControl) ClearCookies() error {
	f.cookiesOut++
	return nil
}
func (f *fakeProfileControl) ClearStorage() error {
	f.storageOut++
	return nil
}
func (f *fakeProfileControl) Delete() error {
	f.deleted = true
	f.state = ProfileOff
	return nil
}
func (f *fakeProfileControl) SetPassword(current, next []byte) error {
	f.state = ProfileUnlocked
	return nil
}
func (f *fakeProfileControl) RemovePassword(current []byte) error {
	f.state = ProfileUnprotected
	return nil
}

func newFakeProfile(state ProfileState) *fakeProfileControl {
	return &fakeProfileControl{state: state}
}

func profileTestTab(ctrl ProfileControl) *Tab {
	tab := &Tab{Profile: ctrl}
	tab.State.Page = protocol.State{Width: 100, Height: 30}
	return tab
}

func TestProfileWindowCreatePlain(t *testing.T) {
	ctrl := newFakeProfile(ProfileOff)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	if !tab.profileOverlay.isOpen() {
		t.Fatal("profile window did not open")
	}
	if got := len(tab.profileOverlay.rows); got != 2 {
		t.Fatalf("rows = %d", got)
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if ctrl.state != ProfileUnprotected {
		t.Fatalf("state = %v", ctrl.state)
	}
	if len(ctrl.pass) != 0 {
		t.Fatalf("password = %q", ctrl.pass)
	}
}

func TestProfileWindowCreateProtected(t *testing.T) {
	ctrl := newFakeProfile(ProfileOff)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	tab.profileOverlay.handleKey(tab, "down")
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Editing {
		t.Fatal("password field did not open until a keystroke")
	}
	if tab.profileOverlay.view.EditLabel != "New password: " {
		t.Fatalf("label = %q", tab.profileOverlay.view.EditLabel)
	}
	for _, k := range []string{"a", "b", "c", "d"} {
		tab.profileOverlay.handleKey(tab, k)
	}
	if !strings.Contains(tab.profileOverlay.view.Status, "Short password") {
		t.Fatalf("short-password warning missing: %q", tab.profileOverlay.view.Status)
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Editing {
		t.Fatal("expected the confirm step")
	}
	if tab.profileOverlay.view.EditLabel != "Confirm password: " {
		t.Fatalf("confirm label = %q", tab.profileOverlay.view.EditLabel)
	}
	for _, k := range []string{"a", "b", "c", "d"} {
		tab.profileOverlay.handleKey(tab, k)
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if string(ctrl.pass) != "abcd" {
		t.Fatalf("password = %q", ctrl.pass)
	}
	if ctrl.state != ProfileUnlocked {
		t.Fatalf("state = %v", ctrl.state)
	}
}

func TestProfileWindowMismatchRewinds(t *testing.T) {
	ctrl := newFakeProfile(ProfileOff)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	tab.profileOverlay.handleKey(tab, "down")
	tab.profileOverlay.handleKey(tab, "enter")
	for _, k := range []string{"a", "b", "c", "d"} {
		tab.profileOverlay.handleKey(tab, k)
	}
	tab.profileOverlay.handleKey(tab, "enter")
	for _, k := range []string{"a", "b", "c", "e"} {
		tab.profileOverlay.handleKey(tab, k)
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if ctrl.state != ProfileOff {
		t.Fatalf("mismatch created a profile: %v", ctrl.state)
	}
	if tab.profileOverlay.inputStep != 0 {
		t.Fatalf("step = %d, want 0", tab.profileOverlay.inputStep)
	}
	if tab.profileOverlay.err == "" {
		t.Fatal("expected an error message")
	}
}

func TestProfileWindowSaveNow(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnprotected)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	tab.profileOverlay.handleKey(tab, "enter") // Save now
	if ctrl.saves != 1 {
		t.Fatalf("saves = %d", ctrl.saves)
	}
	if tab.profileOverlay.status != "Saved." {
		t.Fatalf("status = %q", tab.profileOverlay.status)
	}
}

func TestProfileWindowClearHistory(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnprotected)
	tab := profileTestTab(ctrl)
	tab.historyLog = newHistoryLog()
	tab.historyLog.Seed([]string{"https://example.com/"})
	tab.profileOverlay.start(tab)
	// Save now, Clear history, Set password.
	tab.profileOverlay.handleKey(tab, "down")
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Confirm {
		t.Fatal("expected a confirmation")
	}
	tab.profileOverlay.handleKey(tab, "y")
	if got := len(tab.historyLog.Entries()); got != 0 {
		t.Fatalf("history entries = %d", got)
	}
	if ctrl.saves != 1 {
		t.Fatalf("saves = %d", ctrl.saves)
	}
	if tab.profileOverlay.status != "History cleared." {
		t.Fatalf("status = %q", tab.profileOverlay.status)
	}
}

func TestProfileWindowClearCookies(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnprotected)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	// Save now, Clear history, Clear cookies.
	for i := 0; i < 2; i++ {
		tab.profileOverlay.handleKey(tab, "down")
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Confirm {
		t.Fatal("expected a confirmation")
	}
	tab.profileOverlay.handleKey(tab, "y")
	if ctrl.cookiesOut != 1 {
		t.Fatalf("clear calls = %d", ctrl.cookiesOut)
	}
	if tab.profileOverlay.status != "Cookies cleared." {
		t.Fatalf("status = %q", tab.profileOverlay.status)
	}
}

func TestProfileWindowClearStorage(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnprotected)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	// Save now, Clear history, Clear cookies, Clear storage.
	for i := 0; i < 3; i++ {
		tab.profileOverlay.handleKey(tab, "down")
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Confirm {
		t.Fatal("expected a confirmation")
	}
	tab.profileOverlay.handleKey(tab, "y")
	if ctrl.storageOut != 1 {
		t.Fatalf("clear calls = %d", ctrl.storageOut)
	}
	if tab.profileOverlay.status != "Storage cleared." {
		t.Fatalf("status = %q", tab.profileOverlay.status)
	}
}

func TestProfileWindowDeleteProfileCancelOnEnter(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnprotected)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	for i := 0; i < 5; i++ {
		tab.profileOverlay.handleKey(tab, "down")
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Confirm {
		t.Fatal("expected a confirmation")
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if ctrl.deleted {
		t.Fatal("Enter deleted the profile")
	}
	if tab.profileOverlay.view.Confirm {
		t.Fatal("confirmation stayed open")
	}
	if len(tab.profileOverlay.rows) != 6 {
		t.Fatalf("rows = %d", len(tab.profileOverlay.rows))
	}
}

func TestProfileWindowDeleteProfile(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnprotected)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	// Save now, Clear history, Clear cookies, Clear storage, Set password,
	// Delete.
	for i := 0; i < 5; i++ {
		tab.profileOverlay.handleKey(tab, "down")
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Confirm {
		t.Fatal("expected a confirmation")
	}
	tab.profileOverlay.handleKey(tab, "y")
	if !ctrl.deleted || ctrl.state != ProfileOff {
		t.Fatalf("deleted=%v state=%v", ctrl.deleted, ctrl.state)
	}
	if tab.profileOverlay.status != "Profile deleted." {
		t.Fatalf("status = %q", tab.profileOverlay.status)
	}
	if len(tab.profileOverlay.rows) != 2 {
		t.Fatalf("rows after delete = %d", len(tab.profileOverlay.rows))
	}
}

func TestProfileEditLabelFits(t *testing.T) {
	view := &ProfileView{
		Rows:      []profileRow{{Label: "Change password"}},
		Editing:   true,
		EditLabel: "Confirm password: ",
		EditValue: "abcd",
	}
	for _, width := range []int{80, 40, 30} {
		layout := LayoutProfile(protocol.State{Width: width, Height: 24}, view)
		if layout.BoxW <= 0 {
			t.Fatalf("width %d: no layout", width)
		}
		if want := textwidth.StringWidth("Confirm password: "); layout.LabelW < want {
			t.Fatalf("width %d: labelW = %d, want %d", width, layout.LabelW, want)
		}
	}
}

func TestProfileRemovePasswordClearsStaleError(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnlocked)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	// Save now, Clear history, Clear cookies, Clear storage, Change password,
	// Remove password.
	for i := 0; i < 5; i++ {
		tab.profileOverlay.handleKey(tab, "down")
	}
	tab.profileOverlay.handleKey(tab, "enter")
	tab.profileOverlay.handleKey(tab, "enter") // empty current password
	if tab.profileOverlay.err != "Password required" {
		t.Fatalf("err = %q", tab.profileOverlay.err)
	}
	for _, k := range []string{"a", "b", "c", "d"} {
		tab.profileOverlay.handleKey(tab, k)
	}
	if tab.profileOverlay.err != "" {
		t.Fatalf("stale error after typing: %q", tab.profileOverlay.err)
	}
	tab.profileOverlay.handleKey(tab, "enter")
	if !tab.profileOverlay.view.Confirm {
		t.Fatal("expected a confirmation")
	}
	tab.profileOverlay.handleKey(tab, "y")
	if ctrl.state != ProfileUnprotected {
		t.Fatalf("state = %v", ctrl.state)
	}
	if tab.profileOverlay.err != "" {
		t.Fatalf("stale error after removal: %q", tab.profileOverlay.err)
	}
	if tab.profileOverlay.status != "Password removed." {
		t.Fatalf("status = %q", tab.profileOverlay.status)
	}
}

func TestProfileHintsStayBounded(t *testing.T) {
	view := &ProfileView{
		Rows:        []profileRow{{Label: "Delete profile"}},
		Confirm:     true,
		ConfirmText: "Delete the profile file? This cannot be undone.",
	}
	st := protocol.State{Width: 30, Height: 20}
	cells := make([]protocol.Cell, st.Width*st.Height)
	canvas := &chromeCanvas{w: st.Width, h: st.Height, cells: cells}
	layout := DrawProfile(canvas, st, view)
	if layout.BoxW <= 0 {
		t.Fatal("no layout")
	}
	hintRow := func() string {
		y := layout.BoxY + layout.BoxH - 2
		var b strings.Builder
		for x := layout.BoxX + 1; x < layout.BoxX+layout.BoxW-1; x++ {
			b.WriteRune(cells[y*st.Width+x].R)
		}
		return b.String()
	}
	if got := hintRow(); !strings.Contains(got, "[y/N]") ||
		!strings.HasSuffix(strings.TrimRight(got, "\x00 "), "[y/N]") {
		t.Fatalf("confirm hint = %q", got)
	}

	view = &ProfileView{
		Rows:      []profileRow{{Label: "Set password"}},
		Editing:   true,
		EditLabel: "New password: ",
		Status:    "Short password is easy to guess offline",
	}
	st.Width = 40
	cells = make([]protocol.Cell, st.Width*st.Height)
	canvas = &chromeCanvas{w: st.Width, h: st.Height, cells: cells}
	layout = DrawProfile(canvas, st, view)
	if got := hintRow(); !strings.Contains(got, "Enter accept") || !strings.Contains(got, "Esc cancel") {
		t.Fatalf("edit hint lost the keys: %q", got)
	}

	view = &ProfileView{Rows: []profileRow{{Label: "Save now"}}}
	st.Width = 30
	cells = make([]protocol.Cell, st.Width*st.Height)
	canvas = &chromeCanvas{w: st.Width, h: st.Height, cells: cells}
	layout = DrawProfile(canvas, st, view)
	if got := hintRow(); !strings.Contains(got, "Esc") {
		t.Fatalf("narrow hint lost the close key: %q", got)
	}
}

func TestProfileWindowBusyShowsNotice(t *testing.T) {
	ctrl := newFakeProfile(ProfileBusy)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	if tab.profileOverlay.isOpen() {
		t.Fatal("busy profile opened the select window")
	}
	if !tab.noticeOverlay.isOpen() {
		t.Fatal("busy profile did not open a notice")
	}
	if !strings.Contains(tab.noticeOverlay.noticeView.Message, "in use by another MOB3") {
		t.Fatalf("message = %q", tab.noticeOverlay.noticeView.Message)
	}
	// A page state event must not close a front-end-only notice.
	tab.noticeOverlay.applyState(tab, protocol.State{KeysEngine: false})
	if !tab.noticeOverlay.isOpen() {
		t.Fatal("local notice closed on an engine state")
	}
}

func TestProfileWindowLockedShowsNotice(t *testing.T) {
	ctrl := newFakeProfile(ProfileLocked)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	if tab.profileOverlay.isOpen() {
		t.Fatal("locked profile opened the select window")
	}
	if !tab.noticeOverlay.isOpen() {
		t.Fatal("locked profile did not open a notice")
	}
	if !strings.Contains(tab.noticeOverlay.noticeView.Message, "locked") {
		t.Fatalf("message = %q", tab.noticeOverlay.noticeView.Message)
	}
	// A page state event must not close a front-end-only notice.
	tab.noticeOverlay.applyState(tab, protocol.State{KeysEngine: false})
	if !tab.noticeOverlay.isOpen() {
		t.Fatal("local notice closed on an engine state")
	}
}

func TestProfileWindowNilControl(t *testing.T) {
	tab := profileTestTab(nil)
	tab.profileOverlay.start(tab)
	if tab.profileOverlay.isOpen() {
		t.Fatal("window opened without a controller")
	}
}

func TestConfigKeyOpensWindow(t *testing.T) {
	tab := &Tab{Session: &recordSession{}}
	tab.State.Page = protocol.State{Width: 100, Height: 30}
	if _, err := tab.handleInput("C"); err != nil {
		t.Fatalf("key: %v", err)
	}
	if !tab.configOverlay.isOpen() {
		t.Fatal("C did not open the config window")
	}
}

func TestProfileKeyAndChromeOpenWindow(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnprotected)
	tab := &Tab{Session: &recordSession{}, Profile: ctrl}
	tab.State.Page = protocol.State{Width: 100, Height: 30}
	if _, err := tab.handleInput("P"); err != nil {
		t.Fatalf("key: %v", err)
	}
	if !tab.profileOverlay.isOpen() {
		t.Fatal("P did not open the profile window")
	}
	tab.profileOverlay.close(tab)
	tab.activateChromeHit(ChromeHit{Kind: ChromeHitProfile})
	if !tab.profileOverlay.isOpen() {
		t.Fatal("profile hit did not open the profile window")
	}
}

func TestChromeHidesProfileAction(t *testing.T) {
	st := chromeState()
	with := LayoutChrome(st)
	if !hasChromeHit(with, ChromeHitProfile) {
		t.Fatal("profile action missing")
	}
	hidden := layoutChromeWithTabs(st, nil, 0, false, colHeaderFG)
	if hasChromeHit(hidden, ChromeHitProfile) {
		t.Fatal("profile action was not hidden")
	}
}

func hasChromeHit(layout ChromeLayout, kind ChromeHitKind) bool {
	for _, hit := range layout.Hits {
		if hit.Kind == kind {
			return true
		}
	}
	return false
}

func TestDrawProfile(t *testing.T) {
	ctrl := newFakeProfile(ProfileUnlocked)
	tab := profileTestTab(ctrl)
	tab.profileOverlay.start(tab)
	st := tab.State.Page
	cells := make([]protocol.Cell, st.Width*st.Height)
	canvas := &chromeCanvas{w: st.Width, h: st.Height, cells: cells}
	layout := DrawProfile(canvas, st, &tab.profileOverlay.view)
	if layout.BoxW <= 0 || layout.BoxH <= 0 {
		t.Fatalf("layout = %+v", layout)
	}
	found := false
	for _, cell := range cells {
		if cell.R == 'P' {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("profile title was not painted")
	}
}
