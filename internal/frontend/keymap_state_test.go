package frontend

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
)

func TestActiveKeymapDrivesShellDispatch(t *testing.T) {
	SetKeymap(nil, "")
	defer SetKeymap(nil, "")
	tab, _ := configTestTab()
	if handled, _ := tab.handleShellKey("C"); !handled || !tab.configOverlay.isOpen() {
		t.Fatal("default C did not open Config")
	}
	tab.configOverlay.close(tab)

	SetKeymap(keymap.New([]keymap.Binding{
		{Action: keymap.ActionConfig, Keys: []string{"x"}},
	}), "Mine")
	if handled, _ := tab.handleShellKey("C"); handled || tab.configOverlay.isOpen() {
		t.Fatal("old C still opened Config")
	}
	if handled, _ := tab.handleShellKey("x"); !handled || !tab.configOverlay.isOpen() {
		t.Fatal("new x did not open Config")
	}
	if currentKeymapName() != "Mine" {
		t.Fatalf("name = %q", currentKeymapName())
	}
}

func TestNoteKeysAppliesEverywhere(t *testing.T) {
	SetKeymap(nil, "")
	defer SetKeymap(nil, "")
	first := multiTab(1, "one")
	second := multiTab(2, "two")
	loop := &SessionLoop{Tabs: []*Tab{first, second}, Active: first}
	raw := `{"version":1,"name":"Mine","bindings":{"browser.config":"x"}}`
	parsed, err := keymap.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	loop.noteKeys(parsed, raw)
	if loop.KeysJSON != raw || first.KeysJSON != raw || second.KeysJSON != raw {
		t.Fatalf("keys JSON = loop %q first %q second %q", loop.KeysJSON, first.KeysJSON, second.KeysJSON)
	}
	if action, ok := currentKeymap().Lookup("x"); !ok || action != keymap.ActionConfig {
		t.Fatalf("x = %q, %v", action, ok)
	}
	if currentKeymapName() != "Mine" {
		t.Fatalf("name = %q", currentKeymapName())
	}
}

func TestCustomKeymapDoesNotStealFormKeys(t *testing.T) {
	SetKeymap(keymap.New([]keymap.Binding{
		{Action: keymap.ActionBack, Keys: []string{"j"}},
		{Action: keymap.ActionConfig, Keys: []string{"x"}},
	}), "")
	defer SetKeymap(nil, "")
	tab, s := configTestTab()
	tab.history = []historyEntry{
		{id: 1, url: "https://example.com/a"},
		{id: 2, url: "https://example.com/b"},
	}
	tab.historyIndex = 1
	tab.State.Page.KeysEngine = true
	if handled, _ := tab.handleShellKey("j"); handled {
		t.Fatal("form key was stolen by a browser binding")
	}
	if len(s.cmds) != 0 {
		t.Fatalf("commands = %#v", s.cmds)
	}
}
