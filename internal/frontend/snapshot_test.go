package frontend

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestSnapshotCapturesSession(t *testing.T) {
	active := &Tab{State: LoopState{
		Scroll: 7,
		Page: protocol.State{
			URL:         "https://example.com/a",
			Title:       "A",
			Scroll:      7,
			ZoomPercent: 125,
			Flags:       protocol.StateDark | protocol.StateReader | protocol.StateJSDisabled,
		},
	}}
	deferred := &Tab{
		PendingURL:    "https://example.com/b",
		PendingTitle:  "B",
		PendingScroll: 3,
		State:         LoopState{Page: protocol.State{URL: "about:blank"}},
	}
	l := &SessionLoop{
		Tabs: []*Tab{active, deferred}, Active: active,
		CurrentGraphics: GraphicsBlocks, zoomPercent: 125,
	}
	l.history = newHistoryLog()
	l.history.Seed([]string{"https://example.com/old"})
	l.noteSetting(protocol.ConfigNoPDF, "on")

	snap := l.Snapshot()
	if len(snap.Tabs) != 2 {
		t.Fatalf("tabs = %d", len(snap.Tabs))
	}
	if snap.Tabs[0].URL != "https://example.com/a" || snap.Tabs[0].Scroll != 7 ||
		!snap.Tabs[0].Reader || !snap.Tabs[0].NoJS {
		t.Fatalf("active tab = %+v", snap.Tabs[0])
	}
	if snap.Tabs[1].URL != "https://example.com/b" || snap.Tabs[1].Title != "B" || snap.Tabs[1].Scroll != 3 {
		t.Fatalf("deferred tab = %+v", snap.Tabs[1])
	}
	if snap.Active != 0 {
		t.Fatalf("active = %d", snap.Active)
	}
	if len(snap.History) != 1 || snap.History[0] != "https://example.com/old" {
		t.Fatalf("history = %v", snap.History)
	}
	if snap.Settings[protocol.ConfigNoPDF] != "on" {
		t.Fatalf("settings = %v", snap.Settings)
	}
	if !snap.Dark {
		t.Fatalf("dark=%v", snap.Dark)
	}
	if snap.ZoomPercent != 125 || snap.Graphics != GraphicsBlocks {
		t.Fatalf("zoom=%d graphics=%v", snap.ZoomPercent, snap.Graphics)
	}
}

func TestSnapshotCapsTabsAroundActive(t *testing.T) {
	var tabs []*Tab
	for i := 0; i < 20; i++ {
		url := "https://example.com/" + string(rune('a'+i))
		tabs = append(tabs, &Tab{State: LoopState{Page: protocol.State{URL: url}}})
	}
	l := &SessionLoop{Tabs: tabs, Active: tabs[10]}
	snap := l.Snapshot()
	if len(snap.Tabs) != maxSnapshotTabs {
		t.Fatalf("tabs = %d, want %d", len(snap.Tabs), maxSnapshotTabs)
	}
	if snap.Active != 6 {
		t.Fatalf("active = %d, want 6", snap.Active)
	}
	if snap.Tabs[snap.Active].URL != "https://example.com/k" {
		t.Fatalf("active url = %q", snap.Tabs[snap.Active].URL)
	}
}

func TestSeedHistoryFiltersAndBounds(t *testing.T) {
	l := &SessionLoop{}
	l.SeedHistory([]string{
		"https://example.com/a",
		"about:home",
		"https://example.com/a",
		"https://example.com/b",
		"https://example.com/b",
		"file:///nope",
		"https://example.com/c",
	})
	log := l.ensureHistory()
	entries := log.Entries()
	if len(entries) != 3 {
		t.Fatalf("entries = %d", len(entries))
	}
	want := []string{"https://example.com/a", "https://example.com/b", "https://example.com/c"}
	for i, u := range want {
		if entries[i].url != u {
			t.Fatalf("entry %d = %q, want %q", i, entries[i].url, u)
		}
	}
}

func TestHistoryLogSkipsAboutAndRepeats(t *testing.T) {
	log := newHistoryLog()
	log.Upsert(historyEntry{id: 1, url: "about:home"})
	log.Upsert(historyEntry{id: 2, url: "https://example.com/a"})
	log.Upsert(historyEntry{id: 3, url: "https://example.com/a"})
	log.Upsert(historyEntry{id: 4, url: "https://example.com/b"})
	log.Upsert(historyEntry{id: 5, url: "https://example.com/a"})
	entries := log.Entries()
	if len(entries) != 3 {
		t.Fatalf("entries = %+v", entries)
	}
	want := []string{"https://example.com/a", "https://example.com/b", "https://example.com/a"}
	for i, u := range want {
		if entries[i].url != u {
			t.Fatalf("entry %d = %q, want %q", i, entries[i].url, u)
		}
	}
	// Updating an existing ID still works.
	log.Upsert(historyEntry{id: 2, url: "https://example.com/a", scroll: 7})
	entries = log.Entries()
	if entries[0].id != 2 || entries[0].scroll != 7 {
		t.Fatalf("update = %+v", entries[0])
	}
}

func TestBarViewUsesPendingTitle(t *testing.T) {
	tab := &Tab{PendingTitle: "Saved", State: LoopState{Page: protocol.State{URL: "about:blank"}}}
	if got := tab.BarView(false).Title; got != "Saved" {
		t.Fatalf("title = %q", got)
	}
	tab.State.Page = protocol.State{URL: "https://example.com/", Title: "Loaded"}
	if got := tab.BarView(false).Title; got != "Loaded" {
		t.Fatalf("title = %q", got)
	}
}

func TestActivateTabLoadsPendingURL(t *testing.T) {
	activeRec := &recordSession{}
	deferredRec := &recordSession{}
	active := &Tab{Session: activeRec}
	deferred := &Tab{
		Session:       deferredRec,
		PendingURL:    "https://example.com/b",
		PendingTitle:  "B",
		PendingScroll: 4,
	}
	l := &SessionLoop{
		Tabs: []*Tab{active, deferred}, Active: active,
		TerminalSize: func() (int, int, bool) { return 80, 24, true },
	}
	l.activateTab(1)
	if deferred.PendingURL != "" {
		t.Fatal("pending URL was not cleared")
	}
	if deferred.RestoreScroll != 4 {
		t.Fatalf("restore scroll = %d", deferred.RestoreScroll)
	}
	var navigate *protocol.Navigate
	for _, cmd := range deferredRec.cmds {
		if n, ok := cmd.Body.(protocol.Navigate); ok {
			navigate = &n
		}
	}
	if navigate == nil || navigate.URL != "https://example.com/b" || !navigate.Push {
		t.Fatalf("navigate = %+v", navigate)
	}
}

func TestRestoreScrollWaitsForSettle(t *testing.T) {
	tab := &Tab{RestoreScroll: 12}
	l := &SessionLoop{}
	l.restoreScroll(tab, protocol.State{Loading: true})
	if tab.RestoreScroll != 12 {
		t.Fatal("scroll applied while loading")
	}
	l.restoreScroll(tab, protocol.State{Loading: false})
	if tab.RestoreScroll != 0 {
		t.Fatal("scroll was not consumed after settling")
	}
}
