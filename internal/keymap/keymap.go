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
	ContextPromptHistory    Context = "prompt.history"
	ContextList             Context = "list"
	ContextPage             Context = "page"
	ContextSelection        Context = "selection"
	ContextHintConfirm      Context = "hint.confirm"
	ContextConsole          Context = "console"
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
	ActionPromptHistoryNext    Action = "prompt.history.next"
	ActionPromptHistoryPrev    Action = "prompt.history.previous"

	// Front-end list selection, shared by history, bookmarks, Config, menus,
	// downloads and uploads.
	ActionListUp     Action = "list.up"
	ActionListDown   Action = "list.down"
	ActionListTop    Action = "list.top"
	ActionListBottom Action = "list.bottom"

	// Engine page actions.
	ActionPageScrollLineUp   Action = "page.scroll.lineUp"
	ActionPageScrollLineDown Action = "page.scroll.lineDown"
	ActionPageScrollHalfUp   Action = "page.scroll.halfUp"
	ActionPageScrollHalfDown Action = "page.scroll.halfDown"
	ActionPageScrollPageUp   Action = "page.scroll.pageUp"
	ActionPageScrollPageDown Action = "page.scroll.pageDown"
	ActionPageScrollTop      Action = "page.scroll.top"
	ActionPageScrollBottom   Action = "page.scroll.bottom"
	ActionPageHintFollow     Action = "page.hint.follow"
	ActionPageHintBackground Action = "page.hint.background"
	ActionPageHintPreview    Action = "page.hint.preview"
	ActionPageLinkPreview    Action = "page.link.preview"
	ActionPageHintDismiss    Action = "page.hint.dismiss"
	ActionPageSelectionStart Action = "page.selection.start"
	ActionPageFindNext       Action = "page.find.next"
	ActionPageFindPrevious   Action = "page.find.previous"
	ActionPageFocusNext      Action = "page.focus.next"
	ActionPageFocusPrevious  Action = "page.focus.previous"
	ActionPageFocusFollow    Action = "page.focus.follow"
	ActionPageCopySelection  Action = "page.copy.selection"
	ActionPageCopyPage       Action = "page.copy.page"
	ActionPageCopyViewport   Action = "page.copy.viewport"
	ActionPageEscape         Action = "page.escape"

	// Keyboard selection mode.
	ActionSelectionCancel         Action = "selection.cancel"
	ActionSelectionToggle         Action = "selection.toggle"
	ActionSelectionCopy           Action = "selection.copy"
	ActionSelectionHintFollow     Action = "selection.hint.follow"
	ActionSelectionHintBackground Action = "selection.hint.background"
	ActionSelectionLinkPreview    Action = "selection.link.preview"
	ActionSelectionOpen           Action = "selection.open"
	ActionSelectionLeft           Action = "selection.move.left"
	ActionSelectionRight          Action = "selection.move.right"
	ActionSelectionUp             Action = "selection.move.up"
	ActionSelectionDown           Action = "selection.move.down"
	ActionSelectionWordLeft       Action = "selection.word.left"
	ActionSelectionWordRight      Action = "selection.word.right"
	ActionSelectionLineStart      Action = "selection.line.start"
	ActionSelectionLineEnd        Action = "selection.line.end"
	ActionSelectionDocStart       Action = "selection.doc.start"
	ActionSelectionDocEnd         Action = "selection.doc.end"
	ActionSelectionHalfUp         Action = "selection.half.up"
	ActionSelectionHalfDown       Action = "selection.half.down"
	ActionSelectionPageUp         Action = "selection.page.up"
	ActionSelectionPageDown       Action = "selection.page.down"

	// Hint destination confirmation.
	ActionHintConfirmOpen   Action = "hint.confirm.open"
	ActionHintConfirmCancel Action = "hint.confirm.cancel"

	// JS console navigation.
	ActionConsoleClose          Action = "console.close"
	ActionConsoleQuit           Action = "console.quit"
	ActionConsoleNext           Action = "console.next"
	ActionConsolePrevious       Action = "console.previous"
	ActionConsoleOpen           Action = "console.open"
	ActionConsoleInput          Action = "console.input"
	ActionConsoleCopy           Action = "console.copy"
	ActionConsoleClear          Action = "console.clear"
	ActionConsoleFind           Action = "console.find"
	ActionConsoleFindNext       Action = "console.find.next"
	ActionConsoleFindPrevious   Action = "console.find.previous"
	ActionConsoleScrollLineUp   Action = "console.scroll.lineUp"
	ActionConsoleScrollLineDown Action = "console.scroll.lineDown"
	ActionConsoleScrollHalfUp   Action = "console.scroll.halfUp"
	ActionConsoleScrollHalfDown Action = "console.scroll.halfDown"
	ActionConsoleScrollPageUp   Action = "console.scroll.pageUp"
	ActionConsoleScrollPageDown Action = "console.scroll.pageDown"
	ActionConsoleScrollTop      Action = "console.scroll.top"
	ActionConsoleScrollBottom   Action = "console.scroll.bottom"
	ActionFind                  Action = "browser.find"
	ActionHistory               Action = "browser.history"
	ActionBookmarks             Action = "browser.bookmarks"
	ActionConfig                Action = "browser.config"
	ActionProfile               Action = "browser.profile"
	ActionHelp                  Action = "browser.help"
	ActionConsole               Action = "browser.console"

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

func promptHistory(action Action, keys ...string) Binding {
	return Binding{Context: ContextPromptHistory, Action: action, Keys: keys}
}

func list(action Action, keys ...string) Binding {
	return Binding{Context: ContextList, Action: action, Keys: keys}
}

func page(action Action, keys ...string) Binding {
	return Binding{Context: ContextPage, Action: action, Keys: keys}
}

func selection(action Action, keys ...string) Binding {
	return Binding{Context: ContextSelection, Action: action, Keys: keys}
}

func hintConfirm(action Action, keys ...string) Binding {
	return Binding{Context: ContextHintConfirm, Action: action, Keys: keys}
}

func console(action Action, keys ...string) Binding {
	return Binding{Context: ContextConsole, Action: action, Keys: keys}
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
	promptHistory(ActionPromptHistoryNext, "down", "ctrl-n"),
	promptHistory(ActionPromptHistoryPrev, "up", "ctrl-p"),

	list(ActionListUp, "k", "up", "ctrl-p"),
	list(ActionListDown, "j", "down", "ctrl-n"),
	list(ActionListTop, "g", "home"),
	list(ActionListBottom, "G", "end"),

	page(ActionPageScrollLineUp, "k", "up", "ctrl-p"),
	page(ActionPageScrollLineDown, "j", "down", "ctrl-n"),
	page(ActionPageScrollHalfUp, "u", "ctrl-u"),
	page(ActionPageScrollHalfDown, "d", "ctrl-d"),
	page(ActionPageScrollPageUp, "b", "pgup"),
	page(ActionPageScrollPageDown, " ", "space", "pgdn", "ctrl-v"),
	page(ActionPageScrollTop, "g", "home"),
	page(ActionPageScrollBottom, "G", "end"),
	page(ActionPageHintFollow, "f"),
	page(ActionPageHintBackground, "F"),
	page(ActionPageHintPreview, "p"),
	page(ActionPageLinkPreview, "alt-p"),
	page(ActionPageHintDismiss, "x"),
	page(ActionPageSelectionStart, "v", "V"),
	page(ActionPageFindNext, "n"),
	page(ActionPageFindPrevious, "N"),
	page(ActionPageFocusNext, "tab"),
	page(ActionPageFocusPrevious, "backtab"),
	page(ActionPageFocusFollow, "enter"),
	page(ActionPageCopySelection, "y"),
	page(ActionPageCopyPage, "Y"),
	page(ActionPageCopyViewport, "ctrl-y"),
	page(ActionPageEscape, "esc"),

	selection(ActionSelectionCancel, "esc"),
	selection(ActionSelectionToggle, "v", "V"),
	selection(ActionSelectionCopy, "y"),
	selection(ActionSelectionHintFollow, "f"),
	selection(ActionSelectionHintBackground, "F"),
	selection(ActionSelectionLinkPreview, "alt-p"),
	selection(ActionSelectionOpen, "enter"),
	selection(ActionSelectionLeft, "h", "left", "ctrl-b"),
	selection(ActionSelectionRight, "l", "right", "ctrl-f"),
	selection(ActionSelectionUp, "k", "up", "ctrl-p"),
	selection(ActionSelectionDown, "j", "down", "ctrl-n"),
	selection(ActionSelectionWordLeft, "b"),
	selection(ActionSelectionWordRight, "w"),
	selection(ActionSelectionLineStart, "0", "home"),
	selection(ActionSelectionLineEnd, "$", "end"),
	selection(ActionSelectionDocStart, "g"),
	selection(ActionSelectionDocEnd, "G"),
	selection(ActionSelectionHalfUp, "u", "ctrl-u"),
	selection(ActionSelectionHalfDown, "d", "ctrl-d"),
	selection(ActionSelectionPageUp, "pgup"),
	selection(ActionSelectionPageDown, " ", "space", "pgdn", "ctrl-v"),

	hintConfirm(ActionHintConfirmOpen, "enter", "y", "Y"),
	hintConfirm(ActionHintConfirmCancel, "esc", "n", "N", "ctrl-c"),

	console(ActionConsoleClose, "esc", "!"),
	console(ActionConsoleQuit, "q", "ctrl-c"),
	console(ActionConsoleNext, "tab", "l", "right"),
	console(ActionConsolePrevious, "backtab", "h", "left"),
	console(ActionConsoleOpen, "enter"),
	console(ActionConsoleInput, ":"),
	console(ActionConsoleCopy, "y"),
	console(ActionConsoleClear, "X"),
	console(ActionConsoleFind, "/", "ctrl-f"),
	console(ActionConsoleFindNext, "n"),
	console(ActionConsoleFindPrevious, "N"),
	console(ActionConsoleScrollLineUp, "k", "up", "ctrl-p"),
	console(ActionConsoleScrollLineDown, "j", "down", "ctrl-n"),
	console(ActionConsoleScrollHalfUp, "u", "ctrl-u"),
	console(ActionConsoleScrollHalfDown, "d", "ctrl-d"),
	console(ActionConsoleScrollPageUp, "b", "pgup"),
	console(ActionConsoleScrollPageDown, " ", "space", "pgdn", "ctrl-v"),
	console(ActionConsoleScrollTop, "g", "home"),
	console(ActionConsoleScrollBottom, "G", "end"),
}

// Map is an immutable per-context key-to-action lookup with the original key
// lists.
type Map struct {
	byContext map[Context]map[string]Action
	byAction  map[Action][]string
	context   map[Action]Context
	order     []Action
}

// New builds a map from bindings. A key that repeats in one map keeps the last
// binding; the document loader validates duplicates before calling New.
func New(bindings []Binding) *Map {
	m := &Map{
		byContext: make(map[Context]map[string]Action),
		byAction:  make(map[Action][]string, len(bindings)),
		context:   make(map[Action]Context, len(bindings)),
		order:     make([]Action, 0, len(bindings)),
	}
	for _, b := range bindings {
		ctx := b.Context
		if ctx == "" {
			ctx = ContextBrowser
		}
		keys := append([]string(nil), b.Keys...)
		m.byAction[b.Action] = keys
		m.context[b.Action] = ctx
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

// ContextBindings returns one context's actions and keys in catalog order.
func (m *Map) ContextBindings(ctx Context) []Binding {
	if m == nil {
		return nil
	}
	out := make([]Binding, 0, 8)
	for _, action := range m.order {
		if m.context[action] != ctx {
			continue
		}
		out = append(out, Binding{Context: ctx, Action: action, Keys: m.Keys(action)})
	}
	return out
}

// actionContext records the catalog context for each known action.
var actionContext = func() map[Action]Context {
	m := make(map[Action]Context, len(Defaults))
	for _, b := range Defaults {
		m[b.Action] = b.Context
	}
	return m
}()

// ContextOf returns the catalog context for an action.
func ContextOf(action Action) Context { return actionContext[action] }

// IsEngineContext reports a context whose bindings the engine dispatches.
func IsEngineContext(ctx Context) bool {
	switch ctx {
	case ContextPage, ContextSelection, ContextHintConfirm:
		return true
	}
	return false
}
