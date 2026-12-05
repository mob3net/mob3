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
		ID: id, Name: req.Name, URL: req.URL, Destination: f.Directory(),
		State: "active", Total: 100,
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
	w.start(tab, protocol.Download{URL: "https://example.com/f.bin", Name: "f.bin", Command: "curl -L f.bin"})
	if w.mode != downloadViewPrompt || w.path != "f.bin" {
		t.Fatalf("prompt mode = %v path = %q", w.mode, w.path)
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

func TestDownloadManagerStartsFromSKey(t *testing.T) {
	manager := &fakeDownloadControl{updates: make(chan struct{}, 1)}
	manager.items = []DownloadStatus{{ID: 1, Name: "one.bin", State: "done"}}
	tab := &Tab{Actions: TabActions{Downloads: manager}}
	tab.State.Page.Width = 100
	tab.State.Page.Height = 30
	if _, quit := tab.handleShellKey("S"); quit {
		t.Fatal("S quit the tab")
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
