package frontend

import (
	"errors"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

type fakeDownloadControl struct {
	started   []DownloadRequest
	cancelled []uint64
	items     []DownloadStatus
	updates   chan struct{}
	dir       string
	home      string
	dirs      []string
	startErr  error
}

func (f *fakeDownloadControl) Enabled() bool { return true }
func (f *fakeDownloadControl) Directory() string {
	if f.dir == "" {
		return f.home
	}
	return f.dir
}
func (f *fakeDownloadControl) HomeDir() string { return f.home }
func (f *fakeDownloadControl) SetDirectory(path string) error {
	f.dir = path
	return nil
}
func (f *fakeDownloadControl) ListDirs(string) ([]string, error) {
	out := make([]string, len(f.dirs))
	copy(out, f.dirs)
	return out, nil
}

func (f *fakeDownloadControl) Start(req DownloadRequest) (uint64, error) {
	if f.startErr != nil {
		return 0, f.startErr
	}
	f.started = append(f.started, req)
	id := uint64(len(f.started))
	f.items = append(f.items, DownloadStatus{
		ID: id, Name: req.Name, URL: req.URL, Source: req.Initiator,
		Destination: f.Directory(), State: "active", Total: 100,
	})
	return id, nil
}

func (f *fakeDownloadControl) Cancel(id uint64) { f.cancelled = append(f.cancelled, id) }
func (f *fakeDownloadControl) Snapshot() []DownloadStatus {
	out := make([]DownloadStatus, len(f.items))
	copy(out, f.items)
	return out
}
func (f *fakeDownloadControl) Updates() <-chan struct{} { return f.updates }

func TestDownloadPromptStartsDownload(t *testing.T) {
	manager := &fakeDownloadControl{updates: make(chan struct{}, 1)}
	tab := &Tab{Actions: TabActions{Downloads: manager}}
	tab.State.Page.Width = 100
	tab.State.Page.Height = 30
	w := &tab.downloadOverlay
	w.start(tab, protocol.Download{
		URL: "https://example.com/f.bin", Name: "f.bin", Command: "curl -L f.bin",
		Initiator: "https://example.com/page", PageLocal: true,
	})
	if w.mode != downloadViewPrompt || w.path != "f.bin" {
		t.Fatalf("prompt mode = %v path = %q", w.mode, w.path)
	}
	if got := w.downloadView.Source; got != "https://example.com" {
		t.Fatalf("prompt source = %q", got)
	}
	if w.selectAll {
		t.Fatal("filename selected by default")
	}
	w.path = "renamed.bin"
	w.cursor = len([]rune(w.path))
	w.handleKey(tab, "enter")
	if len(manager.started) != 1 {
		t.Fatalf("start calls = %d", len(manager.started))
	}
	if got := manager.started[0].Name; got != "renamed.bin" {
		t.Fatalf("name = %q", got)
	}
	if w.mode != downloadViewManager || len(w.items) != 1 || w.items[0].State != "active" {
		t.Fatalf("manager view = %+v", w.downloadView)
	}
	w.handleKey(tab, "x")
	if len(manager.cancelled) != 1 || manager.cancelled[0] != 1 {
		t.Fatalf("cancelled = %+v", manager.cancelled)
	}
}

func TestDownloadPromptKeepsOpenWhenStartFails(t *testing.T) {
	manager := &fakeDownloadControl{
		updates:  make(chan struct{}, 1),
		startErr: errors.New("destination already exists"),
	}
	tab := &Tab{Actions: TabActions{Downloads: manager}}
	tab.State.Page.Width = 100
	tab.State.Page.Height = 30
	w := &tab.downloadOverlay
	w.start(tab, protocol.Download{URL: "https://example.com/f.bin", Name: "f.bin", Command: "curl -L f.bin"})
	w.handleKey(tab, "enter")
	if w.mode != downloadViewPrompt {
		t.Fatalf("mode after failure = %v, want prompt", w.mode)
	}
	if w.statusLine != "destination already exists" {
		t.Fatalf("status = %q", w.statusLine)
	}
}

func TestDownloadOverlayDimsPage(t *testing.T) {
	rec := &recordSession{}
	tab := &Tab{Session: rec}
	tab.State.Page.Width = 100
	tab.State.Page.Height = 30
	w := &tab.downloadOverlay
	w.start(tab, protocol.Download{URL: "https://example.com/f.bin", Name: "f.bin", Command: "curl -L f.bin"})
	w.close(tab)
	var sawOpen, sawClose bool
	for _, cmd := range rec.cmds {
		a, ok := cmd.Body.(protocol.App)
		if !ok || a.Action != protocol.AppFrontendOverlay {
			continue
		}
		if a.Arg == 1 {
			sawOpen = true
		}
		if a.Arg == 0 {
			sawClose = true
		}
	}
	if !sawOpen || !sawClose {
		t.Fatalf("overlay commands open=%v close=%v: %+v", sawOpen, sawClose, rec.cmds)
	}
}

func TestDownloadDirectoryPicker(t *testing.T) {
	manager := &fakeDownloadControl{
		updates: make(chan struct{}, 1), home: "/home/user",
		dirs: []string{"/home/user/Downloads", "/home/user/Documents"},
	}
	tab := &Tab{Actions: TabActions{Downloads: manager}}
	tab.State.Page.Width = 100
	tab.State.Page.Height = 30
	w := &tab.downloadOverlay
	w.start(tab, protocol.Download{URL: "https://example.com/f.bin", Name: "f.bin", Command: "curl -L f.bin"})
	w.handleKey(tab, "tab")
	if w.mode != downloadViewDir || w.dirPath != "/home/user" {
		t.Fatalf("dir mode = %v path = %q", w.mode, w.dirPath)
	}
	layout := downloadLayout(tab.State.Page, &w.downloadView)
	w.handleMouse(tab, MouseEvent{
		Motion: true, X: layout.BoxX + 4, Y: layout.BoxY + 6 + 1,
	})
	if w.dirSelected != 1 {
		t.Fatalf("hover selected = %d", w.dirSelected)
	}
	w.handleMouse(tab, MouseEvent{
		Press: true, Button: MouseButtonLeft, X: layout.BoxX + 4, Y: layout.BoxY + 6 + 1,
	})
	if w.dirPath != "/home/user/Downloads" {
		t.Fatalf("click entered %q", w.dirPath)
	}
	w.handleKey(tab, " ")
	if got := manager.Directory(); got != "/home/user/Downloads" {
		t.Fatalf("chosen directory = %q", got)
	}
	if w.mode != downloadViewPrompt {
		t.Fatalf("mode after choose = %v", w.mode)
	}
	if w.statusLine != "" {
		t.Fatalf("status after choose = %q, want empty", w.statusLine)
	}
}

func TestDownloadSourceLabel(t *testing.T) {
	for _, tc := range []struct {
		raw, want string
	}{
		{"https://example.com/page/secret", "https://example.com"},
		{"http://127.0.0.1:8080/a", "http://127.0.0.1:8080"},
		{"about:start", "about:start"},
		{"", ""},
	} {
		if got := downloadSourceLabel(tc.raw); got != tc.want {
			t.Fatalf("source label %q = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestDownloadRowShowsPercentage(t *testing.T) {
	got := downloadRow(DownloadStatus{
		Name: "file.bin", State: "active", Received: 50, Total: 100,
	})
	if !strings.Contains(got, "50%") {
		t.Fatalf("row = %q, want a percentage", got)
	}
	if got := downloadRow(DownloadStatus{Name: "file.bin", State: "active", Received: 50}); strings.Contains(got, "%") {
		t.Fatalf("unknown-size row = %q, want bytes only", got)
	}
	if got := downloadRow(DownloadStatus{Name: "file.bin", State: "done", Source: "https://example.com/page"}); !strings.Contains(got, "from https://example.com") {
		t.Fatalf("row = %q, want source site", got)
	}
}

func TestDownloadBadgeClickOpensManager(t *testing.T) {
	manager := &fakeDownloadControl{
		updates: make(chan struct{}, 1),
		items:   []DownloadStatus{{ID: 1, Name: "one.bin", State: "active"}},
	}
	tab := &Tab{Actions: TabActions{Downloads: manager}}
	tab.State.Page = protocol.State{
		FrontendChrome: true, Width: 100, Height: 30, HeaderRows: 2,
	}
	loop := &SessionLoop{Tabs: []*Tab{tab}, Active: tab, Downloads: manager}
	loop.refreshDownloads()
	if got := tab.State.Page.DownloadCount; got != 1 {
		t.Fatalf("tab download count = %d, want 1", got)
	}
	layout := LayoutChrome(tab.State.Page)
	var hit ChromeHit
	found := false
	for _, h := range layout.Hits {
		if h.Kind == ChromeHitDownloads {
			hit, found = h, true
			break
		}
	}
	if !found {
		t.Fatal("download header hit missing after refresh")
	}
	if !tab.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
		t.Fatal("download badge click was not consumed")
	}
	if !tab.downloadOverlay.isOpen() || tab.downloadOverlay.mode != downloadViewManager {
		t.Fatalf("download manager not open: %+v", tab.downloadOverlay)
	}
}

func TestDownloadBadgeStaysVisibleAfterFinish(t *testing.T) {
	manager := &fakeDownloadControl{
		updates: make(chan struct{}, 1),
		items:   []DownloadStatus{{ID: 1, Name: "one.bin", State: "done"}},
	}
	tab := &Tab{Actions: TabActions{Downloads: manager}}
	tab.State.Page = protocol.State{
		FrontendChrome: true, Width: 100, Height: 30, HeaderRows: 2,
	}
	loop := &SessionLoop{Tabs: []*Tab{tab}, Active: tab, Downloads: manager}
	loop.refreshDownloads()
	if got := tab.State.Page.DownloadCount; got != 0 {
		t.Fatalf("active count = %d, want 0", got)
	}
	if !tab.State.Page.DownloadVisible {
		t.Fatal("download badge disappeared after the job finished")
	}
	if _, err := tab.applyEvent(protocol.Event{Body: protocol.State{
		FrontendChrome: true, Width: 100, Height: 30, HeaderRows: 2,
	}}); err != nil {
		t.Fatal(err)
	}
	if !tab.State.Page.DownloadVisible || tab.State.Page.DownloadCount != 0 {
		t.Fatalf("page state erased badge: %+v", tab.State.Page)
	}
	layout := LayoutChrome(tab.State.Page)
	found := false
	for _, hit := range layout.Hits {
		if hit.Kind == ChromeHitDownloads {
			found = true
			if !tab.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
				t.Fatal("download badge click was not consumed")
			}
			break
		}
	}
	if !found {
		t.Fatal("finished-download badge hit missing")
	}
	if !tab.downloadOverlay.isOpen() || tab.downloadOverlay.mode != downloadViewManager {
		t.Fatalf("download manager not open: %+v", tab.downloadOverlay)
	}
}

func TestDownloadManagerStartsFromDKey(t *testing.T) {
	manager := &fakeDownloadControl{updates: make(chan struct{}, 1)}
	manager.items = []DownloadStatus{{ID: 1, Name: "one.bin", State: "done"}}
	tab := &Tab{Actions: TabActions{Downloads: manager}}
	tab.State.Page.Width = 100
	tab.State.Page.Height = 30
	if _, quit := tab.handleShellKey("D"); quit {
		t.Fatal("D quit the tab")
	}
	if !tab.downloadOverlay.isOpen() || tab.downloadOverlay.mode != downloadViewManager {
		t.Fatalf("download manager not open: %+v", tab.downloadOverlay)
	}
	if len(tab.downloadOverlay.items) != 1 {
		t.Fatalf("manager items = %+v", tab.downloadOverlay.items)
	}
	if !tab.downloadOverlay.local {
		t.Fatal("shell-opened manager is not marked local")
	}
	tab.downloadOverlay.applyState(tab, protocol.State{Width: 100, Height: 30})
	if !tab.downloadOverlay.isOpen() || tab.downloadOverlay.mode != downloadViewManager {
		t.Fatalf("manager closed on page state: %+v", tab.downloadOverlay)
	}
}

func TestDownloadManagerHintOmitsPDFAction(t *testing.T) {
	st := chromeState()
	v := &DownloadView{
		Mode:  downloadViewManager,
		Items: []DownloadStatus{{ID: 1, Name: "one.bin", State: "done"}},
	}
	c := newCanvas(st.Width, st.Height)
	DrawDownload(c, st, v)
	var text strings.Builder
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	if strings.Contains(text.String(), "current PDF") {
		t.Fatalf("manager hint still mentions current PDF: %q", text.String())
	}
	if !strings.Contains(text.String(), "x: stop") {
		t.Fatalf("manager hint missing stop action: %q", text.String())
	}
}

func TestDownloadPromptShowsStatusAboveFooter(t *testing.T) {
	st := chromeState()
	v := &DownloadView{
		Mode: downloadViewPrompt, Name: "report.pdf", Path: "report.pdf",
		Directory: "/tmp", Status: "destination already exists",
	}
	c := newCanvas(st.Width, st.Height)
	DrawDownload(c, st, v)
	var text strings.Builder
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	got := text.String()
	if !strings.Contains(got, "destination already exists") {
		t.Fatalf("download prompt did not show the error status: %q", got)
	}
	if !strings.Contains(got, "Enter: save") {
		t.Fatalf("download prompt footer missing: %q", got)
	}
}
