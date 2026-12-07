package keymap

import (
	"strings"
	"testing"
)

func parse(t *testing.T, src string) Parsed {
	t.Helper()
	got, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return got
}

func TestParseEmptyDocumentKeepsDefaults(t *testing.T) {
	got := parse(t, `{}`)
	if got.Document.Version != 1 {
		t.Fatalf("version = %d", got.Document.Version)
	}
	if action, ok := got.Map.Lookup("C"); !ok || action != ActionConfig {
		t.Fatalf("C = %q, %v", action, ok)
	}
	if action, ok := got.Map.Lookup("?"); !ok || action != ActionHelp {
		t.Fatalf("? = %q, %v", action, ok)
	}
}

func TestParsePartialOverrideReplacesActionKeys(t *testing.T) {
	got := parse(t, `{"bindings":{"browser.config":["x","y"]}}`)
	if action, ok := got.Map.Lookup("x"); !ok || action != ActionConfig {
		t.Fatalf("x = %q, %v", action, ok)
	}
	if _, ok := got.Map.Lookup("C"); ok {
		t.Fatal("C still bound after the action was remapped")
	}
	if action, ok := got.Map.Lookup("?"); !ok || action != ActionHelp {
		t.Fatalf("unrelated action changed: %q, %v", action, ok)
	}
}

func TestParseStringAndEmptyArray(t *testing.T) {
	got := parse(t, `{"bindings":{"browser.config":"x","browser.help":[]}}`)
	if action, ok := got.Map.Lookup("x"); !ok || action != ActionConfig {
		t.Fatalf("x = %q, %v", action, ok)
	}
	if _, ok := got.Map.Lookup("?"); ok {
		t.Fatal("empty array did not unbind the action")
	}
}

func TestParseUnbind(t *testing.T) {
	got := parse(t, `{"unbind":["browser.help"]}`)
	if _, ok := got.Map.Lookup("?"); ok {
		t.Fatal("unbind left the key active")
	}
	if got.Document.Unbind[0] != ActionHelp {
		t.Fatalf("unbind = %#v", got.Document.Unbind)
	}
}

func TestParseIgnoresUnknownActions(t *testing.T) {
	got := parse(t, `{"bindings":{"future.action":42,"browser.config":"x"},"unbind":["future.gone"]}`)
	if action, ok := got.Map.Lookup("x"); !ok || action != ActionConfig {
		t.Fatalf("config = %q, %v", action, ok)
	}
}

func TestParseRejectsInvalidDocuments(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want string
	}{
		{"version", `{"version":2}`, "version must be 1"},
		{"invalid json", `{"bindings":`, "invalid keymap JSON"},
		{"trailing", `{} {}`, "unexpected data"},
		{"null binding", `{"bindings":{"browser.config":null}}`, "must be a string or an array"},
		{"bad key", `{"bindings":{"browser.config":"ctrl-nope"}}`, "invalid key"},
		{"empty key", `{"bindings":{"browser.config":""}}`, "invalid key"},
		{"duplicate in action", `{"bindings":{"browser.config":["x","x"]}}`, "twice"},
		{"esc reserved", `{"bindings":{"browser.help":"esc"}}`, "reserved"},
		{"ctrl-c reserved", `{"bindings":{"browser.help":"ctrl-c"}}`, "reserved"},
		{"locked abort", `{"bindings":{"browser.abort":"x"}}`, "fixed"},
		{"locked abort unbind", `{"unbind":["browser.abort"]}`, "fixed"},
		{"both bound and unbound", `{"bindings":{"browser.help":"x"},"unbind":["browser.help"]}`, "both bound and unbound"},
		{"config unbound", `{"bindings":{"browser.config":[]}}`, "must leave at least one key"},
		{"collision", `{"bindings":{"browser.config":"?"}}`, "key \"?\" is bound to both"},
		{"long name", `{"name":"` + strings.Repeat("x", MaxNameRunes+1) + `"}`, "longer than"},
		{"control name", `{"name":"bad\nname"}`, "control"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.doc))
			if err == nil {
				t.Fatal("document was accepted")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want %q", err, tc.want)
			}
		})
	}
}

func TestParseResolvesCollisionWhenBothActionsAreRemapped(t *testing.T) {
	got := parse(t, `{"bindings":{"browser.config":"?","browser.help":"V"}}`)
	if action, ok := got.Map.Lookup("?"); !ok || action != ActionConfig {
		t.Fatalf("? = %q, %v", action, ok)
	}
	if action, ok := got.Map.Lookup("V"); !ok || action != ActionHelp {
		t.Fatalf("V = %q, %v", action, ok)
	}
}

func TestParseMovesConfigAndFreesOldKey(t *testing.T) {
	got := parse(t, `{"bindings":{"browser.config":["x"]}}`)
	if _, ok := got.Map.Lookup("C"); ok {
		t.Fatal("old Config key was not released")
	}
	if action, ok := got.Map.Lookup("x"); !ok || action != ActionConfig {
		t.Fatalf("x = %q, %v", action, ok)
	}
}

func TestParseSizeCap(t *testing.T) {
	doc := `{"name":"` + strings.Repeat("x", MaxDocumentBytes) + `"}`
	if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("size cap error = %v", err)
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	src := `{"name":" Mine ","bindings":{"browser.config":["x"],"browser.help":[]},"unbind":["browser.history","browser.bookmarks"]}`
	got := parse(t, src)
	data, err := got.Document.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	first := strings.Index(text, `"browser.bookmarks"`)
	second := strings.Index(text, `"browser.history"`)
	if first < 0 || second < 0 || first > second {
		t.Fatalf("unbind is not sorted:\n%s", text)
	}
	if !strings.Contains(text, `"name": "Mine"`) {
		t.Fatalf("name not preserved:\n%s", text)
	}
	again := parse(t, text)
	if _, ok := again.Map.Lookup("x"); !ok {
		t.Fatal("round-trip lost the binding")
	}
	if _, ok := again.Map.Lookup("?"); ok {
		t.Fatal("round-trip lost the unbind")
	}
}

func TestParseLetsContextCancelsKeepReservedKeys(t *testing.T) {
	parse(t, `{"bindings":{"selection.cancel":["esc","q"]}}`)
	parse(t, `{"bindings":{"page.escape":["esc","q"]}}`)
	parse(t, `{"bindings":{"hint.confirm.cancel":["esc","n","ctrl-c"]}}`)
}

func TestParseAllowsKeysSharedAcrossContexts(t *testing.T) {
	got := parse(t, `{"bindings":{"prompt.suggestion.next":"ctrl-n"}}`)
	if action, ok := got.Map.LookupIn(ContextPromptSuggestion, "ctrl-n"); !ok || action != ActionPromptSuggestionNext {
		t.Fatalf("prompt ctrl-n = %q, %v", action, ok)
	}
	if action, ok := got.Map.LookupIn(ContextBrowser, "ctrl-n"); !ok || action != ActionTabNext {
		t.Fatalf("browser ctrl-n = %q, %v", action, ok)
	}
}

func TestParseRejectsCollisionWithinOneContext(t *testing.T) {
	_, err := Parse([]byte(`{"bindings":{"prompt.suggestion.prev":"down"}}`))
	if err == nil || !strings.Contains(err.Error(), "bound to both") {
		t.Fatalf("error = %v", err)
	}
}
