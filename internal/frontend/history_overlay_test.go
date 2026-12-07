package frontend

import (
	"io"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestHistoryListIsGlobalAcrossTabs(t *testing.T) {
	log := newHistoryLog()
	first := &Tab{historyLog: log, AttestedURL: func(id uint64) (string, bool) {
		if id == 1 {
			return "https://example.test/a", true
		}
		return "", false
	}}
	second := &Tab{historyLog: log, AttestedURL: func(id uint64) (string, bool) {
		if id == 2 {
			return "https://example.test/b", true
		}
		return "", false
	}}
	first.applyHistoryCommit(protocol.HistoryCommit{EntryID: 1, Scroll: 2, Push: true})
	second.applyHistoryCommit(protocol.HistoryCommit{EntryID: 2, Scroll: 4, Push: true})

	firstView := first.historyOverlay.build(first)
	secondView := second.historyOverlay.build(second)
	if len(firstView.entries) != 2 || len(secondView.entries) != 2 {
		t.Fatalf("global history rows = %d/%d", len(firstView.entries), len(secondView.entries))
	}
	if firstView.entries[0].url != "https://example.test/b" ||
		firstView.entries[1].url != "https://example.test/a" {
		t.Fatalf("global history order = %+v", firstView.entries)
	}
	if firstView.current != 1 || secondView.current != 0 {
		t.Fatalf("tab current markers = %d/%d", firstView.current, secondView.current)
	}
	if len(first.history) != 1 || len(second.history) != 1 {
		t.Fatalf("per-tab stacks = %d/%d", len(first.history), len(second.history))
	}

	second.Session = &recordSession{}
	second.Presenter = NewPresenter(io.Discard, true)
	second.State.Page = protocol.State{Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true}
	second.historyOverlay.start(second)
	second.handleShellKey("end")
	second.handleShellKey("enter")
	found := false
	for _, cmd := range second.Session.(*recordSession).cmds {
		if cmd.Body == (protocol.Navigate{URL: "https://example.test/a", Push: true}) {
			found = true
		}
	}
	if !found {
		t.Fatal("selecting a global entry did not open it in the current tab")
	}
}

func TestHistoryOverlayDeletesSelectedEntry(t *testing.T) {
	log := newHistoryLog()
	log.Upsert(historyEntry{id: 1, url: "https://example.test/a"})
	log.Upsert(historyEntry{id: 2, url: "https://example.test/b"})
	log.Upsert(historyEntry{id: 3, url: "https://example.test/c"})
	tab := &Tab{Session: &recordSession{}, historyLog: log, Presenter: NewPresenter(io.Discard, true)}
	tab.State.Page = protocol.State{Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true}
	tab.historyOverlay.start(tab)
	if len(tab.historyView.entries) != 3 || tab.historyView.index != 0 {
		t.Fatalf("history rows = %d index = %d", len(tab.historyView.entries), tab.historyView.index)
	}
	if handled, quit := tab.handleShellKey("x"); !handled || quit {
		t.Fatalf("x: handled=%v quit=%v", handled, quit)
	}
	entries := log.Entries()
	if len(entries) != 2 || entries[len(entries)-1].url != "https://example.test/b" {
		t.Fatalf("log after delete = %+v", entries)
	}
	if len(tab.historyView.entries) != 2 || tab.historyView.entries[0].url != "https://example.test/b" {
		t.Fatalf("view after delete = %+v", tab.historyView.entries)
	}
	if !tab.historyActive {
		t.Fatal("history overlay closed after deleting one of two entries")
	}
}

func TestHistoryOverlayOpensAndChoosesEntry(t *testing.T) {
	s := &recordSession{}
	tab := &Tab{
		Session: s, Presenter: NewPresenter(io.Discard, true),
		history: []historyEntry{
			{id: 1, url: "https://example.test/a", scroll: 2},
			{id: 2, url: "https://example.test/b", scroll: 4},
			{id: 3, url: "https://example.test/c", scroll: 6},
		},
		historyIndex: 2,
	}
	tab.State.Page = protocol.State{Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true}
	tab.historyOverlay.start(tab)
	if !tab.historyActive {
		t.Fatal("history overlay did not open")
	}
	if got := len(tab.historyView.entries); got != 3 {
		t.Fatalf("history rows = %d", got)
	}
	if tab.historyView.index != 0 || tab.historyView.current != 0 {
		t.Fatalf("history selection = %d current = %d", tab.historyView.index, tab.historyView.current)
	}
	if !tab.State.Page.KeysEngine || tab.Presenter.history == nil {
		t.Fatal("history overlay state was not presented")
	}
	if handled, quit := tab.handleShellKey("down"); !handled || quit || tab.historyView.index != 1 {
		t.Fatalf("down: handled=%v quit=%v index=%d", handled, quit, tab.historyView.index)
	}
	if handled, quit := tab.handleShellKey("enter"); !handled || quit {
		t.Fatalf("enter: handled=%v quit=%v", handled, quit)
	}
	if tab.historyActive || tab.Presenter.history != nil {
		t.Fatal("history overlay stayed open after choosing")
	}
	if tab.historyIndex != 2 {
		t.Fatalf("back/forward index changed to %d", tab.historyIndex)
	}
	found := false
	for _, cmd := range s.cmds {
		if cmd.Body == (protocol.Navigate{URL: "https://example.test/b", Push: true}) {
			found = true
		}
		if _, ok := cmd.Body.(protocol.Restore); ok {
			t.Fatalf("history overlay restored an old entry instead of opening: %#v", cmd.Body)
		}
	}
	if !found {
		t.Fatalf("history navigation missing: %#v", s.cmds)
	}
}

func hasFrontendOverlayCommand(s *recordSession, open bool) bool {
	arg := 0
	if open {
		arg = 1
	}
	want := protocol.App{Action: protocol.AppFrontendOverlay, Arg: arg}
	for _, cmd := range s.cmds {
		if cmd.Body == want {
			return true
		}
	}
	return false
}

func TestHistoryOverlayDowngradesScaledText(t *testing.T) {
	s := &recordSession{}
	tab := &Tab{
		Session: s, Presenter: NewPresenter(io.Discard, true),
		history: []historyEntry{{id: 1, url: "https://example.test/a"}},
	}
	tab.State.Page = protocol.State{Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true}
	tab.historyOverlay.start(tab)
	if !hasFrontendOverlayCommand(s, true) {
		t.Fatal("opening history did not tell the engine to downgrade scaled text")
	}
	s.cmds = nil
	tab.historyOverlay.close(tab)
	if !hasFrontendOverlayCommand(s, false) {
		t.Fatal("closing history did not restore scaled text")
	}
}
