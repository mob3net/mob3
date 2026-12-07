package frontend

import (
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func suggestTestTab() (*Tab, *recordSession) {
	s := &recordSession{}
	tab := &Tab{Session: s}
	tab.State.Page = protocol.State{
		FrontendChrome: true, Width: 80, Height: 24, HeaderRows: 2,
	}
	tab.historyLog = newHistoryLog()
	tab.historyLog.Upsert(historyEntry{id: 1, url: "https://news.example.com/item"})
	tab.historyLog.Upsert(historyEntry{id: 2, url: "https://docs.example.org/guide"})
	tab.bookmarks = newBookmarkLog()
	tab.bookmarks.Add(Bookmark{URL: "https://shop.example.net/cart", Title: "Shopping Cart"})
	return tab, s
}

func typePrompt(t *testing.T, tab *Tab, text string) {
	t.Helper()
	for _, r := range text {
		tab.handleShellKey(string(r))
	}
}

func TestFuzzyScorePrefersPrefixAndSubsequence(t *testing.T) {
	prefix, ok := fuzzyScore("exa", "https://example.com/")
	if !ok {
		t.Fatal("prefix did not match")
	}
	scattered, ok := fuzzyScore("exa", "https://site.test/a/e/x/a")
	if !ok {
		t.Fatal("subsequence did not match")
	}
	if prefix <= scattered {
		t.Fatalf("prefix score %d <= scattered %d", prefix, scattered)
	}
	if _, ok := fuzzyScore("xyz", "https://example.com/"); ok {
		t.Fatal("absent subsequence matched")
	}
	if _, ok := fuzzyScore("EXAMPLE", "https://example.com/"); !ok {
		t.Fatal("matching is not case-insensitive")
	}
}

func TestFuzzyScorePrefersContiguousTokenRun(t *testing.T) {
	// "serb" scattered through scheme/wiki letters must not beat the same run
	// at the start of a "+serbia" token.
	scattered, ok := fuzzyScore("serb", "https://en.example.org/wiki/berlin")
	if !ok {
		t.Fatal("scattered match failed")
	}
	run, ok := fuzzyScore("serb", "https://search.example.net/?q=wiki+serbia")
	if !ok {
		t.Fatal("token run failed")
	}
	if run <= scattered {
		t.Fatalf("token run %d <= scattered %d", run, scattered)
	}
	got := matchPromptSuggestions("serb", []historyEntry{
		{url: "https://en.example.org/wiki/berlin"},
		{url: "https://search.example.net/?q=wiki+serbia"},
	}, nil, 8)
	if len(got) == 0 || got[0].url != "https://search.example.net/?q=wiki+serbia" {
		t.Fatalf("ranking = %+v", got)
	}
}

func TestMatchPromptSuggestionsRanksAndDeduplicates(t *testing.T) {
	history := []historyEntry{
		{url: "https://example.com/older"},
		{url: "https://example.com/cart"},
	}
	bookmarks := []Bookmark{
		{URL: "https://shop.example.net/cart", Title: "Shopping Cart"},
		{URL: "https://example.com/cart", Title: "Saved Cart"},
	}
	got := matchPromptSuggestions("cart", history, bookmarks, 8)
	if len(got) != 2 {
		t.Fatalf("got %d suggestions: %+v", len(got), got)
	}
	seen := map[string]promptSuggestion{}
	for _, entry := range got {
		if !entry.bookmark {
			t.Fatalf("history duplicate survived: %+v", entry)
		}
		seen[entry.url] = entry
	}
	if seen["https://example.com/cart"].title != "Saved Cart" {
		t.Fatalf("duplicate should keep the bookmark title: %+v", seen)
	}
	if _, ok := seen["https://shop.example.net/cart"]; !ok {
		t.Fatalf("bookmark missing: %+v", seen)
	}
}

func TestMatchPromptSuggestionsLimitAndTitleMatch(t *testing.T) {
	bookmarks := []Bookmark{
		{URL: "https://one.test/a", Title: "Alpha"},
		{URL: "https://two.test/b", Title: "Alphabet"},
		{URL: "https://three.test/c", Title: "Alphanumeric"},
	}
	got := matchPromptSuggestions("alpha", nil, bookmarks, 2)
	if len(got) != 2 {
		t.Fatalf("limit not applied: %+v", got)
	}
	if got := matchPromptSuggestions("numeric", nil, bookmarks, 8); len(got) != 1 || got[0].url != "https://three.test/c" {
		t.Fatalf("title match = %+v", got)
	}
}

func TestPromptTypingShowsBookmarkAndHistorySuggestions(t *testing.T) {
	tab, _ := suggestTestTab()
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	if len(tab.suggestions) == 0 {
		t.Fatal("no suggestions for cart")
	}
	if tab.suggestions[0].url != "https://shop.example.net/cart" {
		t.Fatalf("first = %+v", tab.suggestions[0])
	}
	if tab.suggestAt != -1 {
		t.Fatalf("selected = %d, want no selection", tab.suggestAt)
	}

	tab.promptOverlay.close(tab)
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "guide")
	if len(tab.suggestions) == 0 || tab.suggestions[0].url != "https://docs.example.org/guide" {
		t.Fatalf("history suggestions = %+v", tab.suggestions)
	}
}

func TestPromptArrowsCycleOnlySuggestions(t *testing.T) {
	tab, _ := suggestTestTab()
	tab.bookmarks.Add(Bookmark{URL: "https://shop.example.net/cart/checkout", Title: "Cart Checkout"})
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	if len(tab.suggestions) < 2 {
		t.Fatalf("need two suggestions: %+v", tab.suggestions)
	}
	tab.handleShellKey("down")
	if tab.suggestAt != 0 {
		t.Fatalf("down selected %d", tab.suggestAt)
	}
	tab.handleShellKey("down")
	if tab.suggestAt != 1 {
		t.Fatalf("second down selected %d", tab.suggestAt)
	}
	tab.handleShellKey("up")
	if tab.suggestAt != 0 {
		t.Fatalf("up selected %d", tab.suggestAt)
	}
	tab.handleShellKey("up")
	if tab.suggestAt != len(tab.suggestions)-1 {
		t.Fatalf("up did not wrap: %d", tab.suggestAt)
	}
}

func TestPromptEnterOpensSuggestionAndTabCompletes(t *testing.T) {
	tab, s := suggestTestTab()
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	tab.handleShellKey("down")
	tab.handleShellKey("enter")
	if tab.promptActive {
		t.Fatal("prompt stayed open")
	}
	if len(s.cmds) == 0 {
		t.Fatal("no navigation")
	}
	nav, ok := s.cmds[len(s.cmds)-1].Body.(protocol.Navigate)
	if !ok || nav.URL != "https://shop.example.net/cart" {
		t.Fatalf("navigate = %#v", s.cmds)
	}
	if got, ok := tab.ensurePromptHistory().up(""); !ok || got != "cart" {
		t.Fatalf("history after suggestion = %q, %v", got, ok)
	}

	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "guide")
	tab.handleShellKey("tab")
	if tab.promptText != "https://docs.example.org/guide" {
		t.Fatalf("tab completion = %q", tab.promptText)
	}
	if !tab.promptActive {
		t.Fatal("tab completion closed the prompt")
	}
}

func TestPromptEnterUsesTypedTextWithoutSelection(t *testing.T) {
	tab, s := suggestTestTab()
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	if len(tab.suggestions) == 0 || tab.suggestAt != -1 {
		t.Fatalf("suggestions = %+v selected = %d", tab.suggestions, tab.suggestAt)
	}
	tab.handleShellKey("enter")
	if tab.promptActive {
		t.Fatal("prompt stayed open")
	}
	if len(s.cmds) == 0 {
		t.Fatal("no navigation")
	}
	nav, ok := s.cmds[len(s.cmds)-1].Body.(protocol.Navigate)
	if !ok || nav.URL != "cart" {
		t.Fatalf("navigate = %#v", s.cmds[len(s.cmds)-1].Body)
	}
	if got, ok := tab.ensurePromptHistory().up(""); !ok || got != "cart" {
		t.Fatalf("history after typed enter = %q, %v", got, ok)
	}
}

func TestPromptEscapeClosesPromptWithDropdownOpen(t *testing.T) {
	tab, _ := suggestTestTab()
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	if len(tab.suggestions) == 0 {
		t.Fatal("no suggestions")
	}
	tab.handleShellKey("esc")
	if tab.promptActive {
		t.Fatal("esc did not close the prompt")
	}
	if len(tab.suggestions) != 0 {
		t.Fatalf("suggestions survived close: %+v", tab.suggestions)
	}
}

func TestPromptMouseOpensSuggestion(t *testing.T) {
	tab, s := suggestTestTab()
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	top, _ := promptSuggestionRows(tab.State.Page)
	if !tab.handleChromeMouse(MouseEvent{X: 2, Y: top + 1, Press: true}) {
		t.Fatal("suggestion click was not consumed")
	}
	if tab.promptActive {
		t.Fatal("prompt stayed open")
	}
	if len(s.cmds) == 0 {
		t.Fatal("no navigation")
	}
	if nav, ok := s.cmds[len(s.cmds)-1].Body.(protocol.Navigate); !ok || nav.URL != "https://shop.example.net/cart" {
		t.Fatalf("navigate = %#v", s.cmds)
	}
	if got, ok := tab.ensurePromptHistory().up(""); !ok || got != "cart" {
		t.Fatalf("history after click = %q, %v", got, ok)
	}
}

func TestDrawPromptSuggestionsMarksSelection(t *testing.T) {
	st := protocol.State{
		FrontendChrome: true, PromptActive: true,
		Width: 32, Height: 8, HeaderRows: 2,
	}
	c := newCanvas(st.Width, st.Height)
	view := &promptSuggestionView{
		entries: []promptSuggestion{
			{url: "https://example.com/cart", title: "Cart", bookmark: true},
			{url: "https://example.com/guide"},
		},
		selected: 1,
	}
	DrawPromptSuggestions(c, st, view)
	top, _ := promptSuggestionRows(st)
	row := func(y int) string {
		var b strings.Builder
		for x := 0; x < st.Width; x++ {
			b.WriteRune(c.cells[y*st.Width+x].R)
		}
		return b.String()
	}
	if got := row(top); !strings.Contains(got, "Cart") || !strings.Contains(got, "cart") {
		t.Fatalf("first row = %q", got)
	}
	pal := modalPaletteFor(st)
	if c.cells[top*st.Width].BG != pal.bg || c.cells[top*st.Width].FG != pal.fg {
		t.Fatalf("unselected colours = %+v / %+v", c.cells[top*st.Width].BG, c.cells[top*st.Width].FG)
	}
	if c.cells[(top+1)*st.Width].BG != pal.activeBG || c.cells[(top+1)*st.Width].FG != pal.activeFG {
		t.Fatalf("selected colours = %+v / %+v", c.cells[(top+1)*st.Width].BG, c.cells[(top+1)*st.Width].FG)
	}
	if !strings.Contains(row(top+1), "guide") {
		t.Fatalf("second row = %q", row(top+1))
	}

	st.Flags |= protocol.StateDark
	dark := newCanvas(st.Width, st.Height)
	DrawPromptSuggestions(dark, st, view)
	darkPal := modalPaletteFor(st)
	if dark.cells[top*st.Width].BG != darkPal.bg || dark.cells[top*st.Width].FG != darkPal.fg {
		t.Fatalf("dark colours = %+v / %+v", dark.cells[top*st.Width].BG, dark.cells[top*st.Width].FG)
	}
}

func TestPromptSuggestionKeysAreConfigurable(t *testing.T) {
	tab, _ := suggestTestTab()
	tab.bookmarks.Add(Bookmark{URL: "https://shop.example.net/cart/checkout", Title: "Cart Checkout"})
	parsed, err := keymap.Parse([]byte(`{"bindings":{"prompt.suggestion.next":"alt-j","prompt.suggestion.prev":"alt-k"}}`))
	if err != nil {
		t.Fatal(err)
	}
	SetKeymap(parsed.Map, "")
	defer SetKeymap(nil, "")
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	if len(tab.suggestions) < 2 {
		t.Fatalf("need two suggestions: %+v", tab.suggestions)
	}
	tab.handleShellKey("down")
	if tab.suggestAt != -1 {
		t.Fatalf("old down moved to %d", tab.suggestAt)
	}
	tab.handleShellKey("alt-j")
	if tab.suggestAt != 0 {
		t.Fatalf("alt-j selected %d", tab.suggestAt)
	}
	tab.handleShellKey("alt-j")
	if tab.suggestAt != 1 {
		t.Fatalf("second alt-j selected %d", tab.suggestAt)
	}
	tab.handleShellKey("alt-k")
	if tab.suggestAt != 0 {
		t.Fatalf("alt-k selected %d", tab.suggestAt)
	}
}

func TestPromptMouseHoverSelectsSuggestion(t *testing.T) {
	tab, _ := suggestTestTab()
	tab.bookmarks.Add(Bookmark{URL: "https://shop.example.net/cart/checkout", Title: "Cart Checkout"})
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	if len(tab.suggestions) < 2 {
		t.Fatalf("need two suggestions: %+v", tab.suggestions)
	}
	top, _ := promptSuggestionRows(tab.State.Page)
	if !tab.handleChromeMouse(MouseEvent{X: 2, Y: top + 1, Motion: true}) {
		t.Fatal("hover was not consumed")
	}
	if tab.suggestAt != 0 {
		t.Fatalf("first row hover selected %d", tab.suggestAt)
	}
	if !tab.handleChromeMouse(MouseEvent{X: 2, Y: top + 2, Motion: true}) {
		t.Fatal("second hover was not consumed")
	}
	if tab.suggestAt != 1 {
		t.Fatalf("second row hover selected %d", tab.suggestAt)
	}
}

func TestPromptHistoryOnlyWhenSuggestionsInactive(t *testing.T) {
	tab, _ := suggestTestTab()
	tab.ensurePromptHistory().record("old query")
	tab.promptOverlay.startValue(tab, "", false, false)
	tab.handleShellKey("up")
	if tab.promptText != "old query" {
		t.Fatalf("empty prompt up = %q", tab.promptText)
	}

	tab.promptOverlay.close(tab)
	tab.bookmarks.Add(Bookmark{URL: "https://shop.example.net/cart", Title: "Shopping Cart"})
	tab.promptOverlay.start(tab, false)
	typePrompt(t, tab, "cart")
	if len(tab.suggestions) == 0 {
		t.Fatal("no suggestions")
	}
	tab.handleShellKey("up")
	if tab.promptText != "cart" {
		t.Fatalf("up changed text to %q instead of moving a suggestion", tab.promptText)
	}
	if tab.suggestAt < 0 {
		t.Fatal("up did not select a suggestion")
	}
}

func TestPromptHistoryKeepsSuggestionsHidden(t *testing.T) {
	tab, _ := suggestTestTab()
	tab.bookmarks.Add(Bookmark{URL: "https://alpha.example/", Title: "alpha"})
	tab.bookmarks.Add(Bookmark{URL: "https://beta.example/", Title: "beta"})
	tab.bookmarks.Add(Bookmark{URL: "https://betax.example/", Title: "betax"})
	tab.ensurePromptHistory().record("alpha")
	tab.ensurePromptHistory().record("beta")
	tab.promptOverlay.startValue(tab, "", false, false)

	tab.handleShellKey("up")
	if tab.promptText != "beta" || len(tab.suggestions) != 0 {
		t.Fatalf("first up text=%q suggestions=%d", tab.promptText, len(tab.suggestions))
	}
	tab.handleShellKey("up")
	if tab.promptText != "alpha" || len(tab.suggestions) != 0 {
		t.Fatalf("second up text=%q suggestions=%d", tab.promptText, len(tab.suggestions))
	}
	tab.handleShellKey("down")
	if tab.promptText != "beta" || len(tab.suggestions) != 0 {
		t.Fatalf("down text=%q suggestions=%d", tab.promptText, len(tab.suggestions))
	}

	// Editing the recalled text resumes suggestions.
	tab.handleShellKey("x")
	if len(tab.suggestions) == 0 {
		t.Fatalf("typing did not restore suggestions: text=%q", tab.promptText)
	}
}

func TestPromptHistorySharedAcrossTabs(t *testing.T) {
	first := multiTab(1, "one")
	second := multiTab(2, "two")
	loop := &SessionLoop{Tabs: []*Tab{first, second}, Active: first}
	loop.installTabActions(first)
	loop.installTabActions(second)
	first.State.Page.URL = "https://example.com/"
	second.State.Page.URL = "https://example.com/"

	first.promptOverlay.start(first, false)
	typePrompt(t, first, "cross-tab query")
	first.handleShellKey("enter")
	if first.promptActive {
		t.Fatal("prompt stayed open")
	}

	second.promptOverlay.start(second, false)
	second.handleShellKey("up")
	if second.promptText != "cross-tab query" {
		t.Fatalf("second tab recalled %q", second.promptText)
	}
}
