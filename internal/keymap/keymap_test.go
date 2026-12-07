package keymap

import (
	"reflect"
	"testing"
)

func TestDefaultsHaveUniqueKeysPerContext(t *testing.T) {
	seen := make(map[Context]map[string]Action)
	actions := make(map[Action]bool)
	for _, binding := range Defaults {
		if binding.Action == "" {
			t.Fatal("binding with empty action")
		}
		if actions[binding.Action] {
			t.Fatalf("action %q is listed twice", binding.Action)
		}
		actions[binding.Action] = true
		if len(binding.Keys) == 0 {
			t.Fatalf("action %q has no keys", binding.Action)
		}
		for _, key := range binding.Keys {
			if key == "" {
				t.Fatalf("action %q has an empty key", binding.Action)
			}
			if seen[binding.Context] == nil {
				seen[binding.Context] = make(map[string]Action)
			}
			if other, ok := seen[binding.Context][key]; ok {
				t.Fatalf("key %q in %q is bound to %q and %q", key, binding.Context, other, binding.Action)
			}
			seen[binding.Context][key] = binding.Action
		}
	}
	m := Default()
	if got, want := len(m.Actions()), len(Defaults); got != want {
		t.Fatalf("actions = %d, want %d", got, want)
	}
}

func TestDefaultLookup(t *testing.T) {
	cases := []struct {
		key  string
		want Action
	}{
		{"ctrl-o", ActionBack},
		{"[", ActionBack},
		{"ctrl-i", ActionForward},
		{"]", ActionForward},
		{"q", ActionQuit},
		{"ctrl-c", ActionAbort},
		{"o", ActionPrompt},
		{"ctrl-l", ActionPrompt},
		{":", ActionPromptVim},
		{"?", ActionHelp},
		{"C", ActionConfig},
		{"P", ActionProfile},
		{"!", ActionConsole},
		{"ctrl-z", ActionTabReopen},
		{"t", ActionTabNew},
		{"ctrl-t", ActionTabNew},
		{"W", ActionTabClose},
		{"ctrl-w", ActionTabClose},
		{"l", ActionTabNext},
		{"h", ActionTabPrevious},
		{"1", ActionTabSelect1},
		{"alt-9", ActionTabSelect9},
	}
	for _, tc := range cases {
		got, ok := Default().Lookup(tc.key)
		if !ok || got != tc.want {
			t.Errorf("Lookup(%q) = %q, %v; want %q", tc.key, got, ok, tc.want)
		}
	}
	if _, ok := Default().Lookup("not-a-key"); ok {
		t.Fatal("unknown key matched")
	}
	if action, ok := Default().LookupIn(ContextPromptSuggestion, "down"); !ok || action != ActionPromptSuggestionNext {
		t.Fatalf("prompt down = %q, %v", action, ok)
	}
	if _, ok := Default().Lookup("down"); ok {
		t.Fatal("prompt key leaked into the browser context")
	}
	if action, ok := Default().LookupIn(ContextList, "j"); !ok || action != ActionListDown {
		t.Fatalf("list j = %q, %v", action, ok)
	}
	if action, ok := Default().LookupIn(ContextList, "G"); !ok || action != ActionListBottom {
		t.Fatalf("list G = %q, %v", action, ok)
	}
	if action, ok := Default().LookupIn(ContextSelection, "h"); !ok || action != ActionSelectionLeft {
		t.Fatalf("selection h = %q, %v", action, ok)
	}
	if action, ok := Default().LookupIn(ContextHintConfirm, "y"); !ok || action != ActionHintConfirmOpen {
		t.Fatalf("hint confirm y = %q, %v", action, ok)
	}
	if action, ok := Default().LookupIn(ContextPromptHistory, "up"); !ok || action != ActionPromptHistoryPrev {
		t.Fatalf("prompt history up = %q, %v", action, ok)
	}
	if action, ok := Default().LookupIn(ContextConsole, "tab"); !ok || action != ActionConsoleNext {
		t.Fatalf("console tab = %q, %v", action, ok)
	}
	if action, ok := Default().LookupIn(ContextConsole, "j"); !ok || action != ActionConsoleScrollLineDown {
		t.Fatalf("console j = %q, %v", action, ok)
	}
}

func TestKeysAreCopied(t *testing.T) {
	m := Default()
	keys := m.Keys(ActionBack)
	keys[0] = "changed"
	if got := m.Keys(ActionBack)[0]; got != "ctrl-o" {
		t.Fatalf("Keys exposed mutable storage: %q", got)
	}
}

func TestActionNamesAreStable(t *testing.T) {
	// These IDs are stored in profiles and user keymap documents.
	want := map[Action]string{
		ActionBack:       "browser.back",
		ActionPromptVim:  "browser.prompt.vim",
		ActionTabSelect1: "tab.select.1",
		ActionTabReopen:  "tab.reopen",
	}
	for action, value := range want {
		if string(action) != value {
			t.Errorf("%q = %q, want %q", action, string(action), value)
		}
	}
}

func TestNewFromBindings(t *testing.T) {
	m := New([]Binding{
		{Context: ContextBrowser, Action: ActionConfig, Keys: []string{"c"}},
		{Context: ContextBrowser, Action: ActionHelp, Keys: []string{"?", "h"}},
	})
	if got, ok := m.Lookup("h"); !ok || got != ActionHelp {
		t.Fatalf("lookup = %q, %v", got, ok)
	}
	if got := m.Keys(ActionHelp); !reflect.DeepEqual(got, []string{"?", "h"}) {
		t.Fatalf("keys = %#v", got)
	}
	if got := m.Actions(); !reflect.DeepEqual(got, []Action{ActionConfig, ActionHelp}) {
		t.Fatalf("actions = %#v", got)
	}
}

func TestContextsAllowSharedKeys(t *testing.T) {
	m := New([]Binding{
		{Context: ContextBrowser, Action: ActionTabNext, Keys: []string{"j"}},
		{Context: ContextPromptSuggestion, Action: ActionPromptSuggestionNext, Keys: []string{"j"}},
	})
	if action, ok := m.LookupIn(ContextBrowser, "j"); !ok || action != ActionTabNext {
		t.Fatalf("browser j = %q, %v", action, ok)
	}
	if action, ok := m.LookupIn(ContextPromptSuggestion, "j"); !ok || action != ActionPromptSuggestionNext {
		t.Fatalf("prompt j = %q, %v", action, ok)
	}
}
