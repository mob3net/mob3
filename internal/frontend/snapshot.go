package frontend

import (
	"github.com/mob3net/mob3/v7/internal/protocol"
)

const (
	// maxSnapshotTabs bounds the tabs written to a profile. Restoration only
	// reopens this many, centered on the active tab.
	maxSnapshotTabs = 12
	// maxSnapshotTitle bounds one tab title in the profile.
	maxSnapshotTitle = 200
)

// SnapshotTab is one restorable tab.
type SnapshotTab struct {
	URL    string
	Title  string
	Scroll int
	Reader bool
	NoJS   bool
}

// Snapshot is the front-end-owned state the app persists in a profile. It
// deliberately contains no page content, form state or JavaScript heap.
type Snapshot struct {
	Tabs      []SnapshotTab
	Active    int
	History   []string
	Bookmarks []Bookmark
	// Settings holds only config-window changes made in this run.
	Settings    map[protocol.ConfigField]string
	Dark        bool
	ZoomPercent int
	Graphics    GraphicsMode
}

// SeedHistory preloads the browser-wide visited list before the loop starts.
func (l *SessionLoop) SeedHistory(urls []string) {
	l.seedHistory = append([]string(nil), urls...)
}

// Snapshot captures the session for saving. It is safe to call after Run
// returns, while the tab models are still present.
func (l *SessionLoop) Snapshot() Snapshot {
	var out Snapshot
	active := l.activeIndex()

	for i, tab := range l.Tabs {
		if tab == nil || tab.Dead {
			continue
		}
		url := tab.PendingURL
		if url == "" {
			url = tab.State.Page.URL
		}
		if url == "" {
			url = tab.TargetURL
		}
		if !validDisplayURL(url) {
			continue
		}
		title := tab.State.Page.Title
		if tab.PendingTitle != "" && (title == "" || isNewTabPage(tab.State.Page.URL)) {
			title = tab.PendingTitle
		}
		title = protocol.StripControls(title)
		if r := []rune(title); len(r) > maxSnapshotTitle {
			title = string(r[:maxSnapshotTitle])
		}
		scroll := tab.State.Scroll
		if tab.PendingURL != "" {
			scroll = tab.PendingScroll
		} else if tab.RestoreScroll > 0 && scroll == 0 {
			scroll = tab.RestoreScroll
		}
		if scroll < 0 {
			scroll = 0
		}
		out.Tabs = append(out.Tabs, SnapshotTab{
			URL: url, Title: title, Scroll: scroll,
			Reader: tab.State.Page.Flags&protocol.StateReader != 0,
			NoJS:   tab.State.Page.Flags&protocol.StateJSDisabled != 0,
		})
		if i == active {
			out.Active = len(out.Tabs) - 1
		}
	}
	if len(out.Tabs) == 0 {
		out.Active = -1
	}
	if len(out.Tabs) > maxSnapshotTabs {
		start := 0
		if out.Active >= 0 {
			start = out.Active - maxSnapshotTabs/2
		}
		if start < 0 {
			start = 0
		}
		if start+maxSnapshotTabs > len(out.Tabs) {
			start = len(out.Tabs) - maxSnapshotTabs
		}
		out.Tabs = append([]SnapshotTab(nil), out.Tabs[start:start+maxSnapshotTabs]...)
		out.Active -= start
	}
	if out.Active < 0 || out.Active >= len(out.Tabs) {
		if len(out.Tabs) > 0 {
			out.Active = 0
		}
	}

	if l.history != nil {
		entries := l.history.Entries()
		start := 0
		if len(entries) > historyLogLimit {
			start = len(entries) - historyLogLimit
		}
		for _, e := range entries[start:] {
			if validDisplayURL(e.url) {
				out.History = append(out.History, e.url)
			}
		}
	}

	if l.bookmarks != nil || len(l.seedBookmarks) > 0 {
		out.Bookmarks = l.ensureBookmarks().Entries()
	}

	if len(l.Settings) > 0 {
		out.Settings = make(map[protocol.ConfigField]string, len(l.Settings))
		for k, v := range l.Settings {
			out.Settings[k] = v
		}
	}
	if l.Active != nil {
		out.Dark = l.Active.State.Page.Flags&protocol.StateDark != 0
	}
	out.ZoomPercent = l.zoomPercent
	if out.ZoomPercent == 0 {
		for _, tab := range l.Tabs {
			if tab != nil && tab.State.Page.ZoomPercent > 0 {
				out.ZoomPercent = tab.State.Page.ZoomPercent
				break
			}
		}
	}
	out.Graphics = l.CurrentGraphics
	return out
}
