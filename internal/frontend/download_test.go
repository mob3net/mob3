package frontend

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

type fakeDownloadControl struct {
	started   []DownloadRequest
	cancelled []uint64
	items     []DownloadStatus
	updates   chan struct{}
}

func (f *fakeDownloadControl) Enabled() bool { return true }

func (f *fakeDownloadControl) Start(req DownloadRequest) (uint64, error) {
	f.started = append(f.started, req)
	id := uint64(len(f.started))
	f.items = append(f.items, DownloadStatus{
		ID: id, Name: req.Name, URL: req.URL, Destination: req.Destination,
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
	w.path = "/tmp/f.bin"
	w.cursor = len([]rune(w.path))
	w.handleKey(tab, "enter")
	if len(manager.started) != 1 {
		t.Fatalf("start calls = %d", len(manager.started))
	}
	if got := manager.started[0].Destination; got != "/tmp/f.bin" {
		t.Fatalf("destination = %q", got)
	}
	if w.mode != downloadViewManager || len(w.items) != 1 || w.items[0].State != "active" {
		t.Fatalf("manager view = %+v", w.downloadView)
	}
	w.handleKey(tab, "x")
	if len(manager.cancelled) != 1 || manager.cancelled[0] != 1 {
		t.Fatalf("cancelled = %+v", manager.cancelled)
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
}
