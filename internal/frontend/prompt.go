package frontend

import (
	"strings"
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textedit"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// promptOverlay is the URL and command line.
type promptOverlay struct {
	promptActive    bool
	promptVim       bool
	promptText      string
	promptCursor    int
	promptSelectAll bool
	promptBase      protocol.State

	// suggestions is the URL dropdown built from bookmarks and history on each
	// text change. suggestAt is the highlighted row, or -1 for none.
	suggestions  []promptSuggestion
	suggestAt    int
	suggestQuery string
	suggestShown bool
	// suppressSuggestions keeps the dropdown hidden while the user cycles
	// recalled prompt history. Editing the text turns it back off.
	suppressSuggestions bool
}

func (w *promptOverlay) isOpen() bool       { return w.promptActive }
func (w *promptOverlay) layer() windowLayer { return layerPrompt }
func (w *promptOverlay) persistent() bool   { return false }

func (w *promptOverlay) reset(l *Tab) {
	w.clearSuggestions(l)
	w.promptActive = false
	w.promptVim = false
	w.promptText = ""
	w.promptCursor = 0
	w.promptSelectAll = false
}

// install republishes the dropdown after a tab switch. The prompt stays part
// of the base surface, so it never takes the whole screen.
func (w *promptOverlay) install(l *Tab) bool {
	w.presentSuggestions(l)
	return false
}

func (w *promptOverlay) start(l *Tab, vim bool) {
	w.startValue(l, l.State.Page.URL, vim, true)
}

// startEmpty opens the URL prompt with no text, used by a fresh tab so the next
// keystrokes go straight into the address.
func (w *promptOverlay) startEmpty(l *Tab) {
	w.startValue(l, "", false, false)
}

func (w *promptOverlay) startValue(l *Tab, text string, vim, selectAll bool) {
	if w.promptActive {
		return
	}
	w.promptActive = true
	w.promptVim = vim
	w.promptBase = l.State.Page
	w.promptText = text
	w.promptCursor = len(w.promptText)
	w.promptSelectAll = selectAll
	l.ensurePromptHistory().reset()
	w.suggestions = nil
	w.suggestAt = -1
	w.suggestQuery = text
	w.suppressSuggestions = false
	w.sync(l)
}

func (w *promptOverlay) sync(l *Tab) {
	w.refreshSuggestions(l)
	st := l.State.Page
	st.PromptActive = true
	st.PromptText = w.promptText
	st.PromptCursor = w.promptCursor
	st.PromptSelectAll = w.promptSelectAll
	st.KeysEngine = true
	l.State.Page = st
	w.presentSuggestions(l)
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		_ = l.Presenter.Refresh()
	}
}

func (w *promptOverlay) close(l *Tab) {
	if !w.promptActive {
		return
	}
	w.clearSuggestions(l)
	w.promptActive = false
	w.promptVim = false
	w.promptText = ""
	w.promptCursor = 0
	w.promptSelectAll = false
	w.suggestQuery = ""
	l.State.Page = w.promptBase
	if l.Presenter != nil {
		l.Presenter.SetState(w.promptBase)
		_ = l.Presenter.Refresh()
	}
}

func (w *promptOverlay) applyState(l *Tab, st protocol.State) bool {
	w.promptBase = st
	if st.KeysEngine {
		w.close(l)
		return true
	}
	nextPageState(l, st)
	w.sync(l)
	return true
}

func (w *promptOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	if strings.HasPrefix(k, "paste:") {
		w.paste(l, strings.TrimPrefix(k, "paste:"))
		return true, false
	}
	if len(w.suggestions) > 0 {
		if action, ok := currentKeymap().LookupIn(keymap.ContextPromptSuggestion, k); ok {
			switch action {
			case keymap.ActionPromptSuggestionNext:
				w.moveSuggestion(1)
				w.sync(l)
				return true, false
			case keymap.ActionPromptSuggestionPrev:
				w.moveSuggestion(-1)
				w.sync(l)
				return true, false
			}
		}
	} else if action, ok := currentKeymap().LookupIn(keymap.ContextPromptHistory, k); ok {
		switch action {
		case keymap.ActionPromptHistoryNext:
			if next, ok := l.ensurePromptHistory().down(w.promptText); ok {
				w.promptText = next
				w.promptCursor = len(next)
			}
			w.promptSelectAll = false
			w.suppressSuggestions = true
			w.sync(l)
			return true, false
		case keymap.ActionPromptHistoryPrev:
			if prev, ok := l.ensurePromptHistory().up(w.promptText); ok {
				w.promptText = prev
				w.promptCursor = len(prev)
			}
			w.promptSelectAll = false
			w.suppressSuggestions = true
			w.sync(l)
			return true, false
		}
	}
	switch k {
	case "enter":
		text := strings.TrimSpace(w.promptText)
		q := w.promptVim && (text == "q" || text == ":q")
		target := text
		if w.suggestAt >= 0 && w.suggestAt < len(w.suggestions) {
			target = w.suggestions[w.suggestAt].url
		}
		if !q && text != "" {
			l.ensurePromptHistory().record(text)
		}
		w.close(l)
		if q {
			return true, true
		}
		if target != "" {
			l.navigate(target)
		}
		return true, false
	case "esc":
		w.close(l)
		return true, false
	case "ctrl-c":
		l.Session.Abort()
		w.close(l)
		return true, false
	case "tab":
		at := w.suggestAt
		if at < 0 && len(w.suggestions) > 0 {
			at = 0
		}
		if at >= 0 && at < len(w.suggestions) {
			w.promptText = w.suggestions[at].url
			w.promptCursor = len(w.promptText)
			w.promptSelectAll = false
			w.sync(l)
		}
		return true, false
	}
	text, cur, _ := textedit.EditLineKey(w.promptText, w.promptCursor, k, textedit.EditConfig{
		SelAll:            &w.promptSelectAll,
		CollapseSelection: true,
	})
	if text != w.promptText {
		w.suppressSuggestions = false
	}
	w.promptText = text
	if cur > len(text) {
		cur = len(text)
	}
	w.promptCursor = cur
	w.sync(l)
	return true, false
}

const maxPromptPasteRunes = 8192

// refreshSuggestions rebuilds the dropdown only when the typed text changes,
// so moving the caret or the selection never rescans bookmarks and history.
func (w *promptOverlay) refreshSuggestions(l *Tab) {
	if w.promptText == w.suggestQuery {
		return
	}
	w.suggestQuery = w.promptText
	w.suggestions = nil
	w.suggestAt = -1
	if w.promptSelectAll || w.suppressSuggestions {
		return
	}
	query := strings.TrimSpace(w.promptText)
	if query == "" {
		return
	}
	var history []historyEntry
	if l.historyLog != nil {
		history = l.historyLog.Entries()
	}
	var bookmarks []Bookmark
	if l.bookmarks != nil {
		bookmarks = l.bookmarks.Entries()
	}
	w.suggestions = matchPromptSuggestions(query, history, bookmarks, maxPromptSuggestions)
}

// presentSuggestions installs or clears the dropdown painter. The engine is
// told once when the dropdown appears so native images do not composite over
// the text rows.
func (w *promptOverlay) presentSuggestions(l *Tab) {
	open := w.promptActive && len(w.suggestions) > 0
	if open {
		if !w.suggestShown {
			w.suggestShown = true
			l.setFrontendOverlay(true)
		}
		if l.Presenter != nil {
			l.Presenter.SetPromptSuggestions(&promptSuggestionView{
				entries: w.suggestions, selected: w.suggestAt,
			})
		}
		return
	}
	if w.suggestShown {
		w.suggestShown = false
		if l.Presenter != nil {
			l.Presenter.SetPromptSuggestions(nil)
		}
		l.setFrontendOverlay(false)
	}
}

func (w *promptOverlay) clearSuggestions(l *Tab) {
	w.suggestions = nil
	w.suggestAt = -1
	if w.suggestShown {
		w.suggestShown = false
		if l.Presenter != nil {
			l.Presenter.SetPromptSuggestions(nil)
		}
		l.setFrontendOverlay(false)
	}
}

// moveSuggestion wraps the highlighted row.
func (w *promptOverlay) moveSuggestion(delta int) {
	n := len(w.suggestions)
	if n == 0 {
		return
	}
	if w.suggestAt < 0 {
		if delta < 0 {
			w.suggestAt = n - 1
		} else {
			w.suggestAt = 0
		}
		return
	}
	w.suggestAt = (w.suggestAt + delta + n) % n
}

func (w *promptOverlay) paste(l *Tab, text string) {
	text = pasteLineText(text, maxPromptPasteRunes)
	if text == "" {
		return
	}
	w.suppressSuggestions = false
	w.promptText, w.promptCursor = insertPasteText(
		w.promptText, w.promptCursor, &w.promptSelectAll, text, maxPromptPasteRunes,
	)
	w.sync(l)
}

func (w *promptOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	if ev.Wheel != 0 {
		return false
	}
	st := l.State.Page
	x, y := ev.X-1, ev.Y-1
	if idx, ok := promptSuggestionAt(st, x, y, len(w.suggestions)); ok && idx < len(w.suggestions) {
		if ev.Motion {
			if w.suggestAt != idx {
				w.suggestAt = idx
				w.sync(l)
			}
			return true
		}
		if ev.Press {
			url := w.suggestions[idx].url
			if text := strings.TrimSpace(w.promptText); text != "" {
				l.ensurePromptHistory().record(text)
			}
			w.close(l)
			l.navigate(url)
			return true
		}
	}
	if ev.Motion || !ev.Press {
		return true
	}
	state := ProfileOff
	if l.Profile != nil {
		state = l.Profile.State()
	}
	for _, hit := range layoutChromeWithTabs(st, l.TabBar, l.TabOffset, l.Profile != nil, profileColor(state)).Hits {
		if x < hit.X || x >= hit.X+hit.W || y < hit.Y || y >= hit.Y+hit.H {
			continue
		}
		switch hit.Kind {
		case ChromeHitURL:
			w.promptCursor = promptOffsetAt(w.promptText, w.promptCursor, w.promptSelectAll, x-hit.X, hit.W)
			w.promptSelectAll = false
			w.sync(l)
			return true
		case ChromeHitZoom:
			w.close(l)
			_ = l.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppOpenZoom}})
			return true
		default:
			// A click on another chrome control closes the prompt and runs that
			// control in the same event, like Esc followed by the click. A
			// middle click on a tab is a close action, not a select action.
			w.close(l)
			if ev.Button == MouseButtonMiddle && (hit.Kind == ChromeHitTab || hit.Kind == ChromeHitTabClose) {
				l.handleMiddleTabClick(ev)
				return true
			}
			l.activateChromeHit(hit)
			return true
		}
	}
	w.close(l)
	return true
}

func runeIndexToByte(runes []rune, i int) int {
	if i <= 0 {
		return 0
	}
	if i > len(runes) {
		i = len(runes)
	}
	return len(string(runes[:i]))
}

func promptWindow(text string, cursor, contentW int, selectAll bool) (runes []rune, start, end, cur int) {
	runes = []rune(text)
	if contentW < 1 {
		return runes, 0, 0, 0
	}
	if selectAll {
		visible := text
		if textwidth.StringWidth(visible) > contentW {
			visible = textwidth.Tail(visible, contentW)
		}
		start = len(runes) - utf8.RuneCountInString(visible)
		return runes, start, len(runes), -1
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(text) {
		cursor = len(text)
	}
	cur = utf8.RuneCountInString(text[:cursor])
	if cur < 0 {
		cur = 0
	}
	if cur > len(runes) {
		cur = len(runes)
	}
	start = cur
	used := 0
	for start > 0 {
		rw := textwidth.RuneWidth(runes[start-1])
		if used+rw > contentW-1 {
			break
		}
		used += rw
		start--
	}
	after := cur
	if cur < len(runes) {
		after = cur + 1
	}
	used++
	end = after
	for end < len(runes) {
		rw := textwidth.RuneWidth(runes[end])
		if used+rw > contentW {
			break
		}
		used += rw
		end++
	}
	return runes, start, end, cur
}

func promptOffsetAt(text string, cursor int, selectAll bool, x, width int) int {
	prefixW := textwidth.StringWidth(" Open: ")
	return textOffsetAt(text, cursor, selectAll, x-prefixW, width-prefixW)
}

// textOffsetAt maps a click at cell rel in a text field of contentW cells to a
// byte offset, using the same visible window as the field painter.
func textOffsetAt(text string, cursor int, selectAll bool, rel, contentW int) int {
	if contentW < 1 || rel <= 0 {
		return 0
	}
	runes, start, end, cur := promptWindow(text, cursor, contentW, selectAll)
	used := 0
	for i := start; i < end; i++ {
		if i == cur {
			if rel < used+1 {
				return runeIndexToByte(runes, i)
			}
			used++
			continue
		}
		rw := textwidth.RuneWidth(runes[i])
		if rel < used+rw {
			return runeIndexToByte(runes, i)
		}
		used += rw
	}
	return runeIndexToByte(runes, end)
}
