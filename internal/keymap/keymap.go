// Package keymap defines the stable browser action names and the built-in key
// bindings. It contains no input or rendering code: the front end and engine
// look up an action for a key token and run their own handler.
package keymap

// Action identifies one browser command. The string values are stable and are
// safe to store in a profile or a user keymap document; do not derive them from
// numeric positions.
type Action string

// Context names an input surface. Keys are unique within one context, so the
// same key may move a list and scroll a page when those surfaces never own
// input at the same time.
type Context string

const (
	ContextBrowser          Context = "browser"
	ContextPromptSuggestion Context = "prompt.suggestion"
	ContextList             Context = "list"
)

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
	ActionPrompt               Action = "browser.prompt"
	ActionPromptVim            Action = "browser.prompt.vim"
	ActionPromptSuggestionNext Action = "prompt.suggestion.next"
	ActionPromptSuggestionPrev Action = "prompt.suggestion.prev"

	// Front-end list selection, shared by history, bookmarks, Config, menus,
	// downloads and uploads.
	ActionListUp     Action = "list.up"
	ActionListDown   Action = "list.down"
	ActionListTop    Action = "list.top"
	ActionListBottom Action = "list.bottom"
	ActionFind       Action = "browser.find"
	ActionHistory    Action = "browser.history"
	ActionBookmarks  Action = "browser.bookmarks"
	ActionConfig     Action = "browser.config"
	ActionProfile    Action = "browser.profile"
	ActionHelp       Action = "browser.help"
	ActionConsole    Action = "browser.console"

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

// Binding is one action, its context and its default keys.
type Binding struct {
	Context Context
	Action  Action
	Keys    []string
}

func browser(action Action, keys ...string) Binding {
	return Binding{Context: ContextBrowser, Action: action, Keys: keys}
}

func promptSuggestion(action Action, keys ...string) Binding {
	return Binding{Context: ContextPromptSuggestion, Action: action, Keys: keys}
}

func list(action Action, keys ...string) Binding {
	return Binding{Context: ContextList, Action: action, Keys: keys}
}

// Defaults holds every browser-level action in catalog order. Keys use the
// token names produced by the terminal reader.
var Defaults = []Binding{
	browser(ActionBack, "ctrl-o", "["),
	browser(ActionForward, "ctrl-i", "]"),
	browser(ActionReload, "r", "ctrl-r"),
	browser(ActionQuit, "q"),
	browser(ActionAbort, "ctrl-c"),
	browser(ActionReader, "R"),
	browser(ActionJavascript, "J"),

	browser(ActionPrompt, "o", "ctrl-l"),
	browser(ActionPromptVim, ":"),
	browser(ActionFind, "/", "ctrl-f"),
	browser(ActionHistory, "H", "ctrl-h"),
	browser(ActionBookmarks, "B"),
	browser(ActionConfig, "C"),
	browser(ActionProfile, "P"),
	browser(ActionHelp, "?"),
	browser(ActionConsole, "!"),

	browser(ActionZoomIn, "+"),
	browser(ActionZoomOut, "-"),
	browser(ActionZoomReset, "0"),
	browser(ActionZoomMenu, "Z"),
	browser(ActionViewMenu, "X"),
	browser(ActionGraphicsCycle, "i"),
	browser(ActionGraphicsMenu, "I"),
	browser(ActionDownloads, "D"),
	browser(ActionStatusDetails, "E"),

	browser(ActionTabReopen, "ctrl-z"),
	browser(ActionTabNew, "t", "ctrl-t"),
	browser(ActionTabClose, "W", "ctrl-w"),
	browser(ActionTabNext, "ctrl-n", "alt-right", "ctrl-tab", "l"),
	browser(ActionTabPrevious, "ctrl-p", "alt-left", "ctrl-backtab", "h"),
	browser(ActionTabSelect1, "1", "alt-1"),
	browser(ActionTabSelect2, "2", "alt-2"),
	browser(ActionTabSelect3, "3", "alt-3"),
	browser(ActionTabSelect4, "4", "alt-4"),
	browser(ActionTabSelect5, "5", "alt-5"),
	browser(ActionTabSelect6, "6", "alt-6"),
	browser(ActionTabSelect7, "7", "alt-7"),
	browser(ActionTabSelect8, "8", "alt-8"),
	browser(ActionTabSelect9, "9", "alt-9"),

	promptSuggestion(ActionPromptSuggestionNext, "down", "ctrl-n"),
	promptSuggestion(ActionPromptSuggestionPrev, "up", "ctrl-p"),

	list(ActionListUp, "k", "up", "ctrl-p"),
	list(ActionListDown, "j", "down", "ctrl-n"),
	list(ActionListTop, "g", "home"),
	list(ActionListBottom, "G", "end"),
}

// Map is an immutable per-context key-to-action lookup with the original key
// lists.
type Map struct {
	byContext map[Context]map[string]Action
	byAction  map[Action][]string
	order     []Action
}

// New builds a map from bindings. A key that repeats in one map keeps the last
// binding; the document loader validates duplicates before calling New.
func New(bindings []Binding) *Map {
	m := &Map{
		byContext: make(map[Context]map[string]Action),
		byAction:  make(map[Action][]string, len(bindings)),
		order:     make([]Action, 0, len(bindings)),
	}
	for _, b := range bindings {
		ctx := b.Context
		if ctx == "" {
			ctx = ContextBrowser
		}
		keys := append([]string(nil), b.Keys...)
		m.byAction[b.Action] = keys
		m.order = append(m.order, b.Action)
		if m.byContext[ctx] == nil {
			m.byContext[ctx] = make(map[string]Action)
		}
		for _, key := range keys {
			m.byContext[ctx][key] = b.Action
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

// Lookup returns the action bound to a key token in the browser context.
func (m *Map) Lookup(key string) (Action, bool) {
	return m.LookupIn(ContextBrowser, key)
}

// LookupIn returns the action bound to a key token in one context.
func (m *Map) LookupIn(ctx Context, key string) (Action, bool) {
	if m == nil {
		return "", false
	}
	actions := m.byContext[ctx]
	if actions == nil {
		return "", false
	}
	action, ok := actions[key]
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
