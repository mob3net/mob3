// Package keymap defines the stable browser action names and the built-in key
// bindings. It contains no input or rendering code: the front end and engine
// look up an action for a key token and run their own handler.
package keymap

// Action identifies one browser command. The string values are stable and are
// safe to store in a profile or a user keymap document; do not derive them from
// numeric positions.
type Action string

const (
	// Browser navigation and page state.
	ActionBack       Action = "browser.back"
	ActionForward    Action = "browser.forward"
	ActionReload     Action = "browser.reload"
	ActionQuit       Action = "browser.quit"
	ActionAbort      Action = "browser.abort"
	ActionReader     Action = "browser.reader"
	ActionJavascript Action = "browser.javascript"

	// Browser UI windows and prompts.
	ActionPrompt    Action = "browser.prompt"
	ActionPromptVim Action = "browser.prompt.vim"
	ActionFind      Action = "browser.find"
	ActionHistory   Action = "browser.history"
	ActionBookmarks Action = "browser.bookmarks"
	ActionConfig    Action = "browser.config"
	ActionProfile   Action = "browser.profile"
	ActionHelp      Action = "browser.help"
	ActionConsole   Action = "browser.console"

	// Display controls.
	ActionZoomIn        Action = "browser.zoom.in"
	ActionZoomOut       Action = "browser.zoom.out"
	ActionZoomReset     Action = "browser.zoom.reset"
	ActionZoomMenu      Action = "browser.zoom.menu"
	ActionViewMenu      Action = "browser.view.menu"
	ActionGraphicsCycle Action = "browser.graphics.cycle"
	ActionGraphicsMenu  Action = "browser.graphics.menu"
	ActionDownloads     Action = "browser.downloads"
	ActionStatusDetails Action = "browser.status.details"

	// Tabs.
	ActionTabReopen   Action = "tab.reopen"
	ActionTabNew      Action = "tab.new"
	ActionTabClose    Action = "tab.close"
	ActionTabNext     Action = "tab.next"
	ActionTabPrevious Action = "tab.previous"
	ActionTabSelect1  Action = "tab.select.1"
	ActionTabSelect2  Action = "tab.select.2"
	ActionTabSelect3  Action = "tab.select.3"
	ActionTabSelect4  Action = "tab.select.4"
	ActionTabSelect5  Action = "tab.select.5"
	ActionTabSelect6  Action = "tab.select.6"
	ActionTabSelect7  Action = "tab.select.7"
	ActionTabSelect8  Action = "tab.select.8"
	ActionTabSelect9  Action = "tab.select.9"
)

// Binding is one action and its default keys.
type Binding struct {
	Action Action
	Keys   []string
}

// Defaults holds every browser-level action in catalog order. Keys use the
// token names produced by the terminal reader.
var Defaults = []Binding{
	{ActionBack, []string{"ctrl-o", "["}},
	{ActionForward, []string{"ctrl-i", "]"}},
	{ActionReload, []string{"r", "ctrl-r"}},
	{ActionQuit, []string{"q"}},
	{ActionAbort, []string{"ctrl-c"}},
	{ActionReader, []string{"R"}},
	{ActionJavascript, []string{"J"}},

	{ActionPrompt, []string{"o", "ctrl-l"}},
	{ActionPromptVim, []string{":"}},
	{ActionFind, []string{"/", "ctrl-f"}},
	{ActionHistory, []string{"H", "ctrl-h"}},
	{ActionBookmarks, []string{"B"}},
	{ActionConfig, []string{"C"}},
	{ActionProfile, []string{"P"}},
	{ActionHelp, []string{"?"}},
	{ActionConsole, []string{"!"}},

	{ActionZoomIn, []string{"+"}},
	{ActionZoomOut, []string{"-"}},
	{ActionZoomReset, []string{"0"}},
	{ActionZoomMenu, []string{"Z"}},
	{ActionViewMenu, []string{"X"}},
	{ActionGraphicsCycle, []string{"i"}},
	{ActionGraphicsMenu, []string{"I"}},
	{ActionDownloads, []string{"D"}},
	{ActionStatusDetails, []string{"E"}},

	{ActionTabReopen, []string{"ctrl-z"}},
	{ActionTabNew, []string{"t", "ctrl-t"}},
	{ActionTabClose, []string{"W", "ctrl-w"}},
	{ActionTabNext, []string{"ctrl-n", "alt-right", "ctrl-tab", "l"}},
	{ActionTabPrevious, []string{"ctrl-p", "alt-left", "ctrl-backtab", "h"}},
	{ActionTabSelect1, []string{"1", "alt-1"}},
	{ActionTabSelect2, []string{"2", "alt-2"}},
	{ActionTabSelect3, []string{"3", "alt-3"}},
	{ActionTabSelect4, []string{"4", "alt-4"}},
	{ActionTabSelect5, []string{"5", "alt-5"}},
	{ActionTabSelect6, []string{"6", "alt-6"}},
	{ActionTabSelect7, []string{"7", "alt-7"}},
	{ActionTabSelect8, []string{"8", "alt-8"}},
	{ActionTabSelect9, []string{"9", "alt-9"}},
}

// Map is an immutable key-to-action lookup with the original key lists.
type Map struct {
	byKey    map[string]Action
	byAction map[Action][]string
	order    []Action
}

// New builds a map from bindings. A key that repeats in one map keeps the last
// binding; the document loader validates duplicates before calling New.
func New(bindings []Binding) *Map {
	m := &Map{
		byKey:    make(map[string]Action, len(bindings)*2),
		byAction: make(map[Action][]string, len(bindings)),
		order:    make([]Action, 0, len(bindings)),
	}
	for _, b := range bindings {
		keys := append([]string(nil), b.Keys...)
		m.byAction[b.Action] = keys
		m.order = append(m.order, b.Action)
		for _, key := range keys {
			m.byKey[key] = b.Action
		}
	}
	return m
}

var defaultMap = New(Defaults)

// knownActions is the catalog used to recognise stored action IDs.
var knownActions = func() map[Action]bool {
	m := make(map[Action]bool, len(Defaults))
	for _, b := range Defaults {
		m[b.Action] = true
	}
	return m
}()

// lockedActions keep their built-in keys. Ctrl-C must remain the emergency
// abort/quit binding even if a user keymap tries to replace it.
var lockedActions = map[Action]bool{ActionAbort: true}

// Default returns the built-in binding map. It is shared and must not be
// mutated.
func Default() *Map { return defaultMap }

// IsAction reports whether id is a known browser action.
func IsAction(id string) bool { return knownActions[Action(id)] }

// Locked reports whether an action's keys cannot be changed by a user keymap.
func Locked(action Action) bool { return lockedActions[action] }

// Lookup returns the action bound to a key token.
func (m *Map) Lookup(key string) (Action, bool) {
	if m == nil {
		return "", false
	}
	action, ok := m.byKey[key]
	return action, ok
}

// Keys returns a copy of the keys bound to an action.
func (m *Map) Keys(action Action) []string {
	if m == nil {
		return nil
	}
	return append([]string(nil), m.byAction[action]...)
}

// Actions returns the action catalog order.
func (m *Map) Actions() []Action {
	if m == nil {
		return nil
	}
	return append([]Action(nil), m.order...)
}
