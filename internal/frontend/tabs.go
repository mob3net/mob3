package frontend

import (
	"errors"
	"fmt"
	"os"
	"reflect"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

// SessionLoop owns the terminal side of the browser: one shared presenter,
// input channels and the active tab. It drains every tab's event stream so a
// background session never blocks on its queue, but only the active tab draws.
// TabFailure reports a contained failure that leaves the tab in place.
type TabFailure struct {
	Tab     *Tab
	Message string
}

const closedTabLimit = 20

type closedTab struct {
	tab   *Tab
	index int
}

type SessionLoop struct {
	Tabs   []*Tab
	Active *Tab

	// Presenter is the one terminal presenter. It moves between tabs on a
	// switch; the old tab's overlay pointers and native placements are cleared.
	Presenter *Presenter

	// OpenTab creates and starts one tab with the supplied protocol session ID,
	// content geometry and target URL. An empty target opens the home page.
	// CloseTab releases the transport and per-tab engine resources. The app
	// supplies both; tests may leave them nil.
	OpenTab  func(id protocol.SessionID, w, h, contentTop, contentHeight int, target string) (*Tab, error)
	CloseTab func(*Tab)
	// ReopenTab attaches a fresh engine session to an existing tab after its
	// previous session died. History, tab position and chrome state stay with
	// the tab; the app supplies the replacement transport.
	ReopenTab func(tab *Tab, id protocol.SessionID, w, h, contentTop, contentHeight int, target string) error

	Keys   <-chan string
	Resize <-chan os.Signal
	Quit   <-chan os.Signal
	// Stuck carries tabs whose liveness probe expired. They are discarded on
	// the loop goroutine.
	Stuck <-chan *Tab
	// Failed carries a contained backend failure, usually a child process exit.
	Failed <-chan TabFailure

	// KillTab force-releases a tab that cannot answer a graceful close. The app
	// supplies it; a nil callback falls back to CloseTab.
	KillTab func(*Tab)

	// TerminalSize supplies the current width/height for a resize command.
	TerminalSize func() (w, h int, ok bool)
	CellW        int
	CellH        int

	// GraphicsModes records the modes available to this session; CurrentGraphics
	// is the mode shared by every tab.
	GraphicsModes   []GraphicsMode
	CurrentGraphics GraphicsMode
	// Dark is the browser-wide dark-mode preference. Toggling it applies to
	// every open tab and to tabs opened later.
	Dark bool

	lastTabs      []TabView
	tabOffset     int
	lastTabOffset int
	nextSessionID protocol.SessionID
	revealPending bool
	zoomPercent   int
	history       *historyLog
	bookmarks     *bookmarkLog
	promptHistory *lineHistory
	tabHistory    []*Tab // previously active tabs, most recent first
	closedTabs    []closedTab

	// Settings records config-window changes made in this run, so the app can
	// persist them. Values are the engine's own strings ("on", "off", ...).
	Settings map[protocol.ConfigField]string
	// Theme is the browser-wide palette. ThemeJSON is the document to save;
	// an empty value leaves any existing profile section untouched.
	Theme     theme.Theme
	ThemeJSON string
	// ThemeUpdated lets the app update the theme used by new tabs.
	ThemeUpdated func(theme.Theme, string)
	// KeysJSON is the saved user keymap document; empty means the built-in
	// bindings are active.
	KeysJSON string
	// ViewPrefs is the browser-wide set of page-view options. ViewPrefsSet
	// distinguishes an explicit all-off set from an uninitialized zero value.
	ViewPrefs    protocol.ViewPrefs
	ViewPrefsSet bool
	// Profile is the app-owned controller shown by the header action. Nil
	// hides the action for -no-profile.
	Profile ProfileControl
	// Downloads is the app-owned process-wide download manager. Nil hides the
	// download manager and uses the curl-hint fallback.
	Downloads DownloadControl
	// Uploads is the app-owned local-file selector. Nil or disabled leaves the
	// engine's upload-unavailable notice in place.
	Uploads UploadControl
	// seedHistory holds URLs restored before the loop starts.
	seedHistory []string
	// seedBookmarks holds bookmarks restored before the loop starts.
	seedBookmarks []Bookmark
}

// Run processes keys, resizes and every tab's events until it quits or the
// terminal closes.
func (l *SessionLoop) Run() error {
	if l.Active == nil || l.Active.Session == nil {
		return errors.New("no active tab")
	}
	if l.Active.Stderr == nil {
		l.Active.Stderr = os.Stderr
	}
	if l.Presenter == nil {
		l.Presenter = l.Active.Presenter
	}
	log := l.ensureHistory()
	bookmarks := l.ensureBookmarks()
	promptHistory := l.ensurePromptHistory()
	for _, tab := range l.Tabs {
		if tab != nil && tab.Stderr == nil {
			tab.Stderr = os.Stderr
		}
		if tab != nil {
			tab.historyLog = log
			tab.bookmarks = bookmarks
			tab.promptHistory = promptHistory
		}
		l.installTabActions(tab)
		l.sendGraphics(tab)
		l.sendDark(tab)
	}
	l.syncTabBar()
	l.refreshDownloads()
	if l.Active.Presenter == nil && l.Presenter != nil {
		l.Active.AttachPresenter(l.Presenter)
	}
	defer l.CloseAll()

	for {
		cases := make([]reflect.SelectCase, 0, 3+len(l.Tabs))
		kinds := make([]int, 0, 3+len(l.Tabs))
		eventTabs := make([]*Tab, 0, len(l.Tabs))
		add := func(ch any, kind int, tab *Tab) {
			if ch == nil {
				return
			}
			v := reflect.ValueOf(ch)
			if v.Kind() != reflect.Chan || v.IsNil() {
				return
			}
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectRecv, Chan: v})
			kinds = append(kinds, kind)
			eventTabs = append(eventTabs, tab)
		}
		add(l.Keys, 0, nil)
		add(l.Resize, 1, nil)
		add(l.Quit, 2, nil)
		add(l.Stuck, 4, nil)
		add(l.Failed, 5, nil)
		if l.Presenter != nil {
			add(l.Presenter.ImageWake(), 6, nil)
		}
		if l.Downloads != nil {
			add(l.Downloads.Updates(), 7, nil)
		}
		for _, tab := range l.Tabs {
			if tab == nil || tab.Session == nil {
				continue
			}
			add(tab.Session.Events(), 3, tab)
		}
		if len(cases) == 0 {
			return nil
		}
		chosen, recv, ok := reflect.Select(cases)
		switch kinds[chosen] {
		case 0:
			if !ok {
				return nil
			}
			if l.Active == nil {
				return nil
			}
			k, _ := recv.Interface().(string)
			if l.Active.Dead {
				quit, err := l.Active.handleDeadInput(k)
				if err != nil {
					return err
				}
				if quit {
					return nil
				}
				continue
			}
			quit, err := l.Active.handleInput(k)
			if errors.Is(err, protocol.ErrSessionBusy) {
				l.DiscardTab(l.Active, blockedEngineMessage)
				continue
			}
			if err != nil {
				return err
			}
			if quit {
				return nil
			}
		case 1:
			if !ok {
				l.Resize = nil
				continue
			}
			if l.TerminalSize == nil {
				continue
			}
			if err := l.resizeTab(l.Active); err != nil {
				if errors.Is(err, protocol.ErrSessionBusy) {
					l.DiscardTab(l.Active, blockedEngineMessage)
					continue
				}
				return err
			}
			l.revealPending = true
		case 2:
			if !ok {
				l.Quit = nil
				continue
			}
			return nil
		case 4:
			if !ok {
				l.Stuck = nil
				continue
			}
			if tab, _ := recv.Interface().(*Tab); tab != nil {
				l.DiscardTab(tab, stuckEngineMessage)
			}
		case 5:
			if !ok {
				l.Failed = nil
				continue
			}
			if failure, _ := recv.Interface().(TabFailure); failure.Tab != nil {
				l.markDead(failure.Tab, failure.Message)
			}
		case 6:
			if l.Presenter == nil {
				continue
			}
			if err := l.Presenter.Refresh(); err != nil {
				return err
			}
		case 7:
			l.refreshDownloads()
		case 3:
			tab := eventTabs[chosen]
			if !ok {
				l.markDead(tab, sessionEndedMessage)
				continue
			}
			ev, _ := recv.Interface().(protocol.Event)
			if quit, err := l.handleEvent(tab, ev); err != nil {
				return err
			} else if quit {
				return nil
			}
		}
	}
}

// handleEvent applies one event. Background frames are discarded, but state,
// history, titles and overlay events still update that tab's own model.
func (l *SessionLoop) handleEvent(tab *Tab, ev protocol.Event) (bool, error) {
	if tab != l.Active {
		if _, isFrame := ev.Body.(protocol.Frame); isFrame {
			return false, nil
		}
		quit, err := tab.applyEvent(ev)
		if err != nil {
			return false, err
		}
		if quit {
			// A background tab asking to quit is closed; the application keeps
			// running for the other tabs.
			l.removeTab(tab)
			return false, nil
		}
		l.syncTabBar()
		return false, nil
	}
	quit, err := l.Active.applyEvent(ev)
	if err != nil {
		return false, err
	}
	if st, ok := ev.Body.(protocol.State); ok {
		l.restoreScroll(l.Active, st)
		if st.ZoomPercent > 0 {
			l.zoomPercent = st.ZoomPercent
		}
	}
	if l.revealPending {
		if _, ok := ev.Body.(protocol.State); ok {
			l.revealActiveTab(l.tabViews())
			l.revealPending = false
		}
	}
	l.syncTabBar()
	return quit, nil
}

// markDead contains a failed tab: its transport is released, but the tab keeps
// its place in the bar and can still be selected, closed or used to open another
// tab.
func (l *SessionLoop) markDead(tab *Tab, message string) {
	if tab == nil {
		return
	}
	tab.MarkDead(message)
	l.releaseTab(tab)
	if tab == l.Active && l.Presenter != nil {
		tab.AttachPresenter(l.Presenter)
	}
	l.syncTabBar()
}

func (l *SessionLoop) removeTab(tab *Tab) {
	l.removeTabWith(tab)
}

// Messages for a tab that is still alive but can no longer be driven. They are
// the retained reason in the tab's crash view.
const (
	stuckEngineMessage   = "liveness probe timed out"
	blockedEngineMessage = "stopped accepting input (write queue full)"
)

// DiscardTab force-stops a tab whose session is wedged and keeps it in the bar
// as a crashed tab, so the reason stays visible. It uses KillTab instead of
// waiting for a graceful close, so a hung engine cannot hold the loop.
func (l *SessionLoop) DiscardTab(tab *Tab, message string) {
	if tab == nil {
		return
	}
	l.discardTab(tab)
	l.markDead(tab, message)
}

func (l *SessionLoop) removeTabWith(tab *Tab) {
	if tab == nil {
		return
	}
	index := -1
	for i, candidate := range l.Tabs {
		if candidate == tab {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	active := tab == l.Active
	if active {
		tab.DetachPresenter()
		l.Active = nil
	}
	l.Tabs = append(l.Tabs[:index], l.Tabs[index+1:]...)
	l.forgetTabHistory(tab)
	l.rememberClosedTab(tab, index)
	l.releaseTab(tab)
	if active && len(l.Tabs) > 0 {
		if next := l.previousTab(); next != nil {
			l.activateTab(l.tabIndex(next))
		} else {
			next := index
			if next >= len(l.Tabs) {
				next = len(l.Tabs) - 1
			}
			l.activateTab(next)
		}
		return
	}
	l.syncTabBar()
}

func (l *SessionLoop) discardTab(tab *Tab) {
	if tab == nil {
		return
	}
	if l.KillTab != nil {
		l.KillTab(tab)
	} else if tab.Session != nil {
		_ = tab.Session.Close()
	}
	tab.Session = nil
	tab.Presenter = nil
}

// releaseTab closes the transport and releases any per-tab resources.
func (l *SessionLoop) releaseTab(tab *Tab) {
	if tab == nil || tab.Session == nil {
		return
	}
	if l.CloseTab != nil {
		l.CloseTab(tab)
	} else {
		_ = tab.Session.Close()
	}
	tab.Session = nil
	tab.Presenter = nil
}

// CloseAll releases every remaining tab. It is safe to call more than once.
func (l *SessionLoop) CloseAll() {
	for _, tab := range l.Tabs {
		l.releaseTab(tab)
	}
}

func (l *SessionLoop) refreshDownloads() {
	if l == nil || l.Downloads == nil {
		return
	}
	items := l.Downloads.Snapshot()
	active := 0
	for _, item := range items {
		if item.State == "active" {
			active++
		}
	}
	visible := len(items) > 0
	if l.Presenter != nil {
		l.Presenter.SetDownloads(active, visible)
	}
	// Hit testing reads the tab state, while the presenter draws from its own
	// copy. Keep both sides in sync so the header badge is clickable.
	for _, tab := range l.Tabs {
		if tab != nil {
			tab.downloads = active
			tab.downloadVisible = visible
			tab.State.Page.DownloadCount = active
			tab.State.Page.DownloadVisible = visible
		}
	}
	if l.Active != nil && l.Active.downloadOverlay.isOpen() &&
		l.Active.downloadOverlay.mode == downloadViewManager {
		l.Active.downloadOverlay.refreshItems(l.Active)
		l.Active.downloadOverlay.sync(l.Active)
	}
}

func (l *SessionLoop) installTabActions(tab *Tab) {
	if tab == nil {
		return
	}
	tab.SettingsChanged = l.noteSetting
	tab.ThemeChanged = l.noteTheme
	tab.KeysChanged = l.noteKeys
	tab.KeysJSON = l.KeysJSON
	tab.promptHistory = l.ensurePromptHistory()
	tab.Profile = l.Profile
	tab.Actions = TabActions{
		Select:            l.selectTab,
		Cycle:             l.cycleTab,
		Close:             l.closeTab,
		ReopenClosed:      l.reopenClosedTab,
		New:               l.newTab,
		NewTabURL:         l.newTabURL,
		OpenTabForeground: l.newTabForeground,
		OpenTabBackground: l.newTabBackground,
		SetView:           l.setViewPrefs,
		Scroll:            l.scrollTabs,
		SetGraphics:       l.setGraphics,
		CycleGraphics:     l.cycleGraphics,
		Downloads:         l.Downloads,
		Uploads:           l.Uploads,
		Reload:            l.reloadDead,
	}
	value := "off"
	if noUnicodeEnabled() {
		value = "on"
	}
	if tab.Session != nil {
		_ = tab.Session.Send(protocol.Command{Body: protocol.Config{
			Action: protocol.ConfigSet, Field: protocol.ConfigNoUnicode, Value: value,
		}})
	}
	l.sendKeymap(tab)
	l.sendViewPrefs(tab)
}

// currentViewPrefs returns the browser-wide view preferences, defaulting to the
// built-in set for callers that never initialized them.
func (l *SessionLoop) currentViewPrefs() protocol.ViewPrefs {
	if !l.ViewPrefsSet {
		return protocol.DefaultViewPrefs
	}
	return l.ViewPrefs
}

// CurrentViewPrefs exposes the effective view preferences to the app profile.
func (l *SessionLoop) CurrentViewPrefs() protocol.ViewPrefs { return l.currentViewPrefs() }

// setViewPrefs stores one preference set and applies it to every tab.
func (l *SessionLoop) setViewPrefs(prefs protocol.ViewPrefs) {
	l.ViewPrefs = prefs
	l.ViewPrefsSet = true
	for _, tab := range l.Tabs {
		if tab != nil {
			l.sendViewPrefs(tab)
		}
	}
}

func (l *SessionLoop) sendViewPrefs(tab *Tab) {
	if tab == nil || tab.Session == nil {
		return
	}
	_ = tab.Session.Send(protocol.Command{Body: protocol.App{
		Action: protocol.AppSetView, Arg: int(l.currentViewPrefs()),
	}})
}

// sendKeymap gives one engine the effective page-action bindings.
func (l *SessionLoop) sendKeymap(tab *Tab) {
	if tab == nil || tab.Session == nil {
		return
	}
	out := make([]protocol.KeyBinding, 0, 64)
	for _, ctx := range []keymap.Context{
		keymap.ContextPage, keymap.ContextSelection, keymap.ContextHintConfirm,
	} {
		for _, binding := range currentKeymap().ContextBindings(ctx) {
			out = append(out, protocol.KeyBinding{
				Action: string(binding.Action),
				Keys:   append([]string(nil), binding.Keys...),
			})
		}
	}
	_ = tab.Session.Send(protocol.Command{Body: protocol.Keymap{Bindings: out}})
}

// reloadDead restarts a crashed tab in place at its current URL. The app
// callback owns the new transport; the tab keeps its history and identity.
func (l *SessionLoop) reloadDead(tab *Tab) {
	if tab == nil || !tab.Dead {
		return
	}
	if l.ReopenTab == nil {
		l.showStatusError("Reload unavailable")
		return
	}
	target := tab.currentURL()
	if target == "" {
		l.showStatusError("Reload failed: no URL")
		return
	}
	w, h := l.currentSize()
	top, contentH := ContentBounds(h)
	id := l.allocateSessionID()
	if err := l.ReopenTab(tab, id, w, h, top, contentH, target); err != nil {
		l.showStatusError("Reload failed: " + err.Error())
		return
	}
	tab.SessionID = id
	tab.TargetURL = target
	tab.PendingURL = ""
	tab.PendingScroll = 0
	tab.RestoreScroll = 0
	tab.scrollArmed = false
	tab.historyLog = l.ensureHistory()
	tab.bookmarks = l.ensureBookmarks()
	tab.Revive()
	l.installTabActions(tab)
	l.sendGraphics(tab)
	l.sendDark(tab)
	if tab == l.Active {
		l.setVisible(tab, true)
		if l.Presenter != nil {
			tab.AttachPresenter(l.Presenter)
		}
	}
	if isAboutHistory(target) {
		tab.sendHistorySnapshot()
	}
	l.syncTabBar()
}

func (l *SessionLoop) sendGraphics(tab *Tab) {
	if tab == nil || tab.Session == nil || len(l.GraphicsModes) == 0 {
		return
	}
	_ = tab.Session.Send(protocol.Command{Body: protocol.Graphics{Mode: l.CurrentGraphics}})
}

func (l *SessionLoop) sendDark(tab *Tab) {
	if tab == nil || tab.Session == nil {
		return
	}
	arg := 0
	if l.Dark {
		arg = 1
	}
	_ = tab.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppSetDark, Arg: arg}})
}

// ensurePromptHistory returns the browser-wide prompt recall list.
func (l *SessionLoop) ensurePromptHistory() *lineHistory {
	if l.promptHistory == nil {
		l.promptHistory = &lineHistory{}
	}
	return l.promptHistory
}

func (l *SessionLoop) ensureHistory() *historyLog {
	if l.history == nil {
		l.history = newHistoryLog()
		if len(l.seedHistory) > 0 {
			l.history.Seed(l.seedHistory)
			l.seedHistory = nil
		}
	}
	return l.history
}

// noteSetting records a config-window change for the profile snapshot.
func (l *SessionLoop) noteSetting(field protocol.ConfigField, value string) {
	if l.Settings == nil {
		l.Settings = make(map[protocol.ConfigField]string)
	}
	l.Settings[field] = value
	switch field {
	case protocol.ConfigNoUnicode:
		on := value == "on"
		SetNoUnicode(on)
		for _, tab := range l.Tabs {
			if tab == nil {
				continue
			}
			st := tab.State.Page
			st.NoUnicode = on
			tab.State.Page = st
			if tab.Session != nil {
				_ = tab.Session.Send(protocol.Command{Body: protocol.Config{
					Action: protocol.ConfigSet, Field: protocol.ConfigNoUnicode, Value: value,
				}})
			}
		}
	case protocol.ConfigDark:
		l.Dark = value == "on"
		for _, tab := range l.Tabs {
			if tab == nil {
				continue
			}
			st := tab.State.Page
			if l.Dark {
				st.Flags |= protocol.StateDark
			} else {
				st.Flags &^= protocol.StateDark
			}
			tab.State.Page = st
			l.sendDark(tab)
		}
	case protocol.ConfigToolbar:
		SetMinimalToolbar(value == "minimal")
		if l.Presenter != nil {
			l.Presenter.Reset()
		}
	}
}

// noteKeys applies one valid user keymap across the browser and records it for
// the profile.
func (l *SessionLoop) noteKeys(parsed keymap.Parsed, raw string) {
	l.KeysJSON = raw
	SetKeymap(parsed.Map, parsed.Document.Name)
	for _, tab := range l.Tabs {
		if tab != nil {
			tab.KeysJSON = raw
			l.sendKeymap(tab)
		}
	}
}

// noteTheme applies one valid theme document across the browser and records
// it for the profile.
func (l *SessionLoop) noteTheme(t theme.Theme, raw string) {
	l.Theme = t
	l.ThemeJSON = raw
	SetTheme(t, raw)
	if l.ThemeUpdated != nil {
		l.ThemeUpdated(t, raw)
	}
	for _, tab := range l.Tabs {
		if tab == nil || tab.Session == nil {
			continue
		}
		_ = tab.Session.Send(protocol.Command{Body: protocol.Config{
			Action: protocol.ConfigSet, Field: protocol.ConfigTheme, Value: raw,
		}})
	}
}

// restoreScroll applies a saved scroll position once the restored load has
// started and settled, so an early loading state cannot scroll the old page.
func (l *SessionLoop) restoreScroll(tab *Tab, st protocol.State) {
	if tab == nil || tab.RestoreScroll <= 0 {
		return
	}
	if st.Loading {
		tab.scrollArmed = true
		return
	}
	if !tab.scrollArmed {
		return
	}
	to := tab.RestoreScroll
	tab.RestoreScroll, tab.scrollArmed = 0, false
	if tab.Session != nil {
		_ = tab.Session.Send(protocol.Command{Body: protocol.Scroll{To: to, HasTo: true}})
	}
}

// cycleGraphics advances through the modes available on this terminal and
// applies the next one to every tab.
func (l *SessionLoop) cycleGraphics() {
	if len(l.GraphicsModes) == 0 {
		return
	}
	idx := -1
	for i, mode := range l.GraphicsModes {
		if mode == l.CurrentGraphics {
			idx = i
			break
		}
	}
	if idx < 0 {
		idx = 0
	} else {
		idx = (idx + 1) % len(l.GraphicsModes)
	}
	l.setGraphics(l.GraphicsModes[idx])
}

// setGraphics switches every tab and the presenter to one graphics mode. The
// graphics menu selects from the session's available modes.
func (l *SessionLoop) setGraphics(mode GraphicsMode) {
	l.CurrentGraphics = mode
	if l.Presenter != nil {
		l.Presenter.SetGraphics(mode, l.CellW, l.CellH)
	}
	for _, tab := range l.Tabs {
		l.sendGraphics(tab)
	}
}

func (l *SessionLoop) selectTab(index int) {
	if index < 0 || index >= len(l.Tabs) {
		return
	}
	l.activateTab(index)
}

func (l *SessionLoop) cycleTab(delta int) {
	if len(l.Tabs) < 2 {
		return
	}
	index := l.activeIndex()
	if index < 0 {
		return
	}
	next := index + delta
	if next < 0 {
		next = 0
	}
	if next >= len(l.Tabs) {
		next = len(l.Tabs) - 1
	}
	if next == index {
		return
	}
	l.activateTab(next)
}

func (l *SessionLoop) activeIndex() int {
	for i, tab := range l.Tabs {
		if tab == l.Active {
			return i
		}
	}
	return -1
}

func (l *SessionLoop) tabIndex(tab *Tab) int {
	for i, candidate := range l.Tabs {
		if candidate == tab {
			return i
		}
	}
	return -1
}

// rememberPreviousTab records the tab that was active before a switch. The most
// recently used tab stays at the front, so closing the active tab can return to
// it.
func (l *SessionLoop) rememberPreviousTab(tab *Tab) {
	if tab == nil {
		return
	}
	l.forgetTabHistory(tab)
	l.tabHistory = append(l.tabHistory, nil)
	copy(l.tabHistory[1:], l.tabHistory)
	l.tabHistory[0] = tab
}

func (l *SessionLoop) forgetTabHistory(tab *Tab) {
	out := l.tabHistory[:0]
	for _, candidate := range l.tabHistory {
		if candidate != tab {
			out = append(out, candidate)
		}
	}
	l.tabHistory = out
}

// previousTab returns the most recently used tab that is still open and removes
// it from the history stack.
func (l *SessionLoop) previousTab() *Tab {
	for len(l.tabHistory) > 0 {
		tab := l.tabHistory[0]
		l.tabHistory = l.tabHistory[1:]
		if tab != nil && l.tabIndex(tab) >= 0 {
			return tab
		}
	}
	return nil
}

func (l *SessionLoop) currentSize() (int, int) {
	if l.TerminalSize != nil {
		if w, h, ok := l.TerminalSize(); ok {
			return w, h
		}
	}
	if l.Active != nil && l.Active.State.Page.Width > 0 && l.Active.State.Page.Height > 0 {
		return l.Active.State.Page.Width, l.Active.State.Page.Height
	}
	return 100, 30
}

// resizeTab applies the current terminal and content rectangle to one tab. A
// background tab is resized when it becomes active, so switching after a
// window resize cannot present a frame laid out for the old size.
func (l *SessionLoop) resizeTab(tab *Tab) error {
	if tab == nil || tab.Session == nil {
		return nil
	}
	w, h := l.currentSize()
	if err := tab.Session.Send(protocol.Command{Body: l.resizeCommand(w, h)}); err != nil && !errors.Is(err, protocol.ErrSessionClosed) {
		return err
	}
	tab.consoleOverlay.resize(tab, w, h)
	return nil
}

func (l *SessionLoop) setVisible(tab *Tab, active bool) {
	if tab == nil || tab.Session == nil {
		return
	}
	_ = tab.Session.Send(protocol.Command{Body: protocol.Visibility{Active: active}})
}

func (l *SessionLoop) allocateSessionID() protocol.SessionID {
	if l.nextSessionID == 0 {
		for _, tab := range l.Tabs {
			if tab != nil && tab.SessionID > l.nextSessionID {
				l.nextSessionID = tab.SessionID
			}
		}
	}
	l.nextSessionID++
	return l.nextSessionID
}

// newTab opens the configured home page in a new tab and switches to it.
func (l *SessionLoop) newTab() {
	l.newTabAt("", true, false)
}

// newTabURL opens target in a new tab and switches to it. An empty target opens
// the home page and focuses its URL prompt.
func (l *SessionLoop) newTabURL(target string) {
	l.newTabAt(target, true, false)
}

// newTabBackground opens target without moving away from the current tab. Link
// tabs go directly after the current tab; explicit new-tab actions use newTab.
func (l *SessionLoop) newTabBackground(target string) {
	l.newTabAt(target, false, true)
}

// newTabForeground opens target directly after the active tab and selects it.
// It backs window.open and target="_blank", which stay next to their opener
// instead of jumping to the end of the strip.
func (l *SessionLoop) newTabForeground(target string) {
	l.newTabAt(target, true, true)
}

func (l *SessionLoop) newTabAt(target string, activate, afterActive bool) {
	if l.OpenTab == nil {
		return
	}
	w, h := l.currentSize()
	top, contentH := ContentBounds(h)
	id := l.allocateSessionID()
	tab, err := l.OpenTab(id, w, h, top, contentH, target)
	if err != nil {
		l.showStatusError("New tab failed: " + err.Error())
		return
	}
	if tab == nil {
		l.showStatusError("New tab failed")
		return
	}
	tab.SessionID = id
	tab.historyLog = l.ensureHistory()
	tab.bookmarks = l.ensureBookmarks()
	l.installTabActions(tab)
	l.sendGraphics(tab)
	l.sendDark(tab)
	insert := len(l.Tabs)
	if afterActive {
		if current := l.activeIndex(); current >= 0 {
			insert = current + 1
		}
	}
	l.Tabs = append(l.Tabs, nil)
	copy(l.Tabs[insert+1:], l.Tabs[insert:])
	l.Tabs[insert] = tab
	if activate {
		if target == "" {
			tab.promptOverlay.startEmpty(tab)
		}
		l.activateTab(insert)
		return
	}
	l.setVisible(tab, false)
	l.syncTabBar()
}

// closeTab removes one tab. Closing the final tab exits the browser
// immediately instead of asking for the normal quit confirmation. Index -1
// means the active tab.
func (l *SessionLoop) closeTab(index int) bool {
	if index < 0 {
		index = l.activeIndex()
	}
	if index < 0 || index >= len(l.Tabs) {
		return false
	}
	tab := l.Tabs[index]
	if len(l.Tabs) == 1 {
		return true
	}
	active := tab == l.Active
	if active {
		tab.DetachPresenter()
		l.Active = nil
	}
	l.Tabs = append(l.Tabs[:index], l.Tabs[index+1:]...)
	l.forgetTabHistory(tab)
	l.rememberClosedTab(tab, index)
	l.releaseTab(tab)
	if active {
		if next := l.previousTab(); next != nil {
			l.activateTab(l.tabIndex(next))
		} else {
			next := index
			if next >= len(l.Tabs) {
				next = len(l.Tabs) - 1
			}
			l.activateTab(next)
		}
		return false
	}
	l.syncTabBar()
	return false
}

// rememberClosedTab keeps one bounded, fully detached tab for Ctrl-Z. The tab
// object retains its front-end history and scroll; its transport is released.
func (l *SessionLoop) rememberClosedTab(tab *Tab, index int) {
	if tab == nil {
		return
	}
	tab.clearOverlaysAfterCrash()
	l.closedTabs = append([]closedTab{{tab: tab, index: index}}, l.closedTabs...)
	if len(l.closedTabs) > closedTabLimit {
		l.closedTabs = l.closedTabs[:closedTabLimit]
	}
}

// reopenClosedTab restores the most recently closed tab at its old strip
// position with a fresh engine session. Front-end history and scroll stay.
func (l *SessionLoop) reopenClosedTab() {
	for len(l.closedTabs) > 0 {
		closed := l.closedTabs[0]
		l.closedTabs = l.closedTabs[1:]
		tab := closed.tab
		if tab == nil {
			continue
		}
		if l.ReopenTab == nil {
			l.showStatusError("Reopen unavailable")
			return
		}
		target := tab.currentURL()
		if target == "" {
			target = tab.TargetURL
		}
		if target == "" {
			target = "about:blank"
		}
		w, h := l.currentSize()
		top, contentH := ContentBounds(h)
		id := l.allocateSessionID()
		if err := l.ReopenTab(tab, id, w, h, top, contentH, target); err != nil {
			l.showStatusError("Reopen failed: " + err.Error())
			continue
		}
		tab.SessionID = id
		tab.TargetURL = target
		tab.PendingURL = ""
		tab.PendingTitle = ""
		tab.PendingScroll = 0
		tab.RestoreScroll = 0
		tab.scrollArmed = false
		tab.historyLog = l.ensureHistory()
		tab.bookmarks = l.ensureBookmarks()
		tab.Revive()
		l.installTabActions(tab)
		l.sendGraphics(tab)
		l.sendDark(tab)
		insert := closed.index
		if insert < 0 {
			insert = 0
		}
		if insert > len(l.Tabs) {
			insert = len(l.Tabs)
		}
		l.Tabs = append(l.Tabs, nil)
		copy(l.Tabs[insert+1:], l.Tabs[insert:])
		l.Tabs[insert] = tab
		l.activateTab(insert)
		return
	}
	l.showStatusError("No closed tab to reopen")
}

// scrollTabs moves the visible window of a tab strip that cannot fit every
// tab at the minimum width.
func (l *SessionLoop) scrollTabs(delta int) {
	views := l.tabViews()
	if len(views) < 2 {
		return
	}
	visible := l.visibleTabCount(views, l.tabOffset)
	maxOffset := len(views) - visible
	if maxOffset < 0 {
		maxOffset = 0
	}
	offset := l.tabOffset + delta
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset == l.tabOffset {
		return
	}
	l.tabOffset = offset
	l.revealPending = false
	l.syncTabBar()
}

func (l *SessionLoop) visibleTabCount(views []TabView, offset int) int {
	st := l.chromeState()
	if st.Width <= 0 || st.Height <= 0 {
		return len(views)
	}
	layout := LayoutChromeWithTabs(st, views, offset)
	count := 0
	for _, hit := range layout.Hits {
		if hit.Kind == ChromeHitTab {
			count++
		}
	}
	if count < 1 {
		return len(views)
	}
	return count
}

// chromeState returns a state snapshot with usable geometry. A newly opened
// tab has no state until its first event, so the strip measures against the
// active tab or any sibling that already knows the terminal size.
func (l *SessionLoop) chromeState() protocol.State {
	if l.Active != nil && l.Active.State.Page.Width > 0 && l.Active.State.Page.Height > 0 {
		return l.Active.State.Page
	}
	for _, tab := range l.Tabs {
		if tab != nil && tab.State.Page.Width > 0 && tab.State.Page.Height > 0 {
			return tab.State.Page
		}
	}
	return protocol.State{}
}

// revealActiveTab scrolls the strip so the active tab is visible.
func (l *SessionLoop) revealActiveTab(views []TabView) {
	if len(views) < 2 || l.Active == nil {
		l.tabOffset = 0
		return
	}
	index := l.activeIndex()
	if index < 0 {
		return
	}
	visible := l.visibleTabCount(views, l.tabOffset)
	if l.tabOffset > len(views)-visible {
		l.tabOffset = len(views) - visible
	}
	if l.tabOffset < 0 {
		l.tabOffset = 0
	}
	if index < l.tabOffset {
		l.tabOffset = index
	} else if index >= l.tabOffset+visible {
		l.tabOffset = index - visible + 1
	}
}

// activateTab moves the shared presenter to another tab. The old tab keeps its
// own state and overlay models but no longer owns any presenter pointers.
func (l *SessionLoop) activateTab(index int) {
	if index < 0 || index >= len(l.Tabs) {
		return
	}
	target := l.Tabs[index]
	if target == nil || target == l.Active {
		return
	}
	if l.Active != nil {
		l.rememberPreviousTab(l.Active)
		l.Active.DetachPresenter()
		l.setVisible(l.Active, false)
	}
	l.forgetTabHistory(target)
	l.Active = target
	st := target.State.Page
	st.NoUnicode = noUnicodeEnabled()
	target.State.Page = st
	l.patchZoom(target)
	_ = l.resizeTab(target)
	l.revealPending = l.needsResize(target)
	l.setVisible(target, true)
	if target.PendingURL != "" {
		url := target.PendingURL
		target.PendingURL = ""
		target.RestoreScroll = target.PendingScroll
		target.PendingScroll = 0
		target.scrollArmed = false
		target.TargetURL = url
		_ = target.Session.Send(protocol.Command{Body: protocol.Navigate{URL: url, Push: true}})
	}
	l.revealActiveTab(l.tabViews())
	l.syncTabBar()
	if l.Presenter != nil {
		target.AttachPresenter(l.Presenter)
	}
	l.refreshDownloads()
}

func (l *SessionLoop) needsResize(tab *Tab) bool {
	if tab == nil || tab.Session == nil {
		return false
	}
	w, h := l.currentSize()
	top, contentH := ContentBounds(h)
	st := tab.State.Page
	return st.Width != w || st.Height != h || st.HeaderRows != top || st.Height-st.HeaderRows-1 != contentH
}

// patchZoom updates a tab's cached chrome snapshot before it is presented so a
// switch cannot briefly show the previous tab's zoom percentage.
func (l *SessionLoop) patchZoom(tab *Tab) {
	if tab == nil || l.zoomPercent <= 0 || tab.State.Page.ZoomPercent == l.zoomPercent {
		return
	}
	st := tab.State.Page
	st.ZoomPercent = l.zoomPercent
	st.ZoomLabel = fmt.Sprintf(" %d%% ", l.zoomPercent)
	tab.State.Page = st
}

func (l *SessionLoop) tabViews() []TabView {
	views := make([]TabView, 0, len(l.Tabs))
	for _, tab := range l.Tabs {
		if tab == nil {
			continue
		}
		views = append(views, tab.BarView(tab == l.Active))
	}
	return views
}

func (l *SessionLoop) syncTabBar() {
	views := l.tabViews()
	if len(views) < 2 {
		l.tabOffset = 0
	} else if visible := l.visibleTabCount(views, l.tabOffset); visible > 0 {
		if max := len(views) - visible; l.tabOffset > max {
			l.tabOffset = max
		}
		if l.tabOffset < 0 {
			l.tabOffset = 0
		}
	}
	offsetChanged := l.tabOffset != l.lastTabOffset
	viewsChanged := !tabsEqual(l.lastTabs, views)
	if !viewsChanged && !offsetChanged {
		return
	}
	if viewsChanged {
		l.lastTabs = append(l.lastTabs[:0], views...)
	}
	l.lastTabOffset = l.tabOffset
	for _, tab := range l.Tabs {
		if tab != nil {
			tab.TabBar = l.lastTabs
			tab.TabOffset = l.tabOffset
		}
	}
	if l.Presenter == nil {
		return
	}
	if viewsChanged {
		l.Presenter.SetTabs(views)
	}
	l.Presenter.SetTabOffset(l.tabOffset)
	if l.Active != nil && l.Active.Presenter == l.Presenter {
		_ = l.Presenter.Refresh()
	}
}

func (l *SessionLoop) showStatusError(message string) {
	if l.Active == nil {
		return
	}
	st := l.Active.State.Page
	st.FrontendChrome = true
	st.FooterLeft = " " + protocol.StripControls(message)
	st.FooterLevel = protocol.FooterError
	st.FooterStatusHit = false
	l.Active.State.Page = st
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		_ = l.Presenter.Refresh()
	}
}

// resizeCommand builds the terminal resize plus the front-end-owned content
// rectangle.
func (l *SessionLoop) resizeCommand(w, h int) protocol.Resize {
	top, contentH := ContentBounds(h)
	return protocol.Resize{
		Width: w, Height: h, ContentTop: top, ContentHeight: contentH,
		CellW: l.CellW, CellH: l.CellH,
	}
}
