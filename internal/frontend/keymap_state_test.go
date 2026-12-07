package frontend

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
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

func TestInstallAndUpdateSendPageKeymap(t *testing.T) {
	SetKeymap(nil, "")
	defer SetKeymap(nil, "")
	tab := multiTab(1, "one")
	session := tab.Session.(*eventSession)
	loop := &SessionLoop{Tabs: []*Tab{tab}, Active: tab}
	loop.installTabActions(tab)
	pageFound, selectionFound, hintFound := false, false, false
	for _, cmd := range session.cmds {
		if km, ok := cmd.Body.(protocol.Keymap); ok {
			for _, binding := range km.Bindings {
				switch binding.Action {
				case string(keymap.ActionPageScrollLineDown):
					pageFound = len(binding.Keys) > 0 && binding.Keys[0] == "j"
				case string(keymap.ActionSelectionLeft):
					selectionFound = len(binding.Keys) > 0 && binding.Keys[0] == "h"
				case string(keymap.ActionHintConfirmOpen):
					hintFound = len(binding.Keys) > 0 && binding.Keys[0] == "enter"
				}
			}
		}
	}
	if !pageFound || !selectionFound || !hintFound {
		t.Fatalf("install bindings: page=%v selection=%v hint=%v %#v", pageFound, selectionFound, hintFound, session.cmds)
	}

	parsed, err := keymap.Parse([]byte(`{"bindings":{"page.scroll.lineDown":"alt-j"}}`))
	if err != nil {
		t.Fatal(err)
	}
	session.cmds = nil
	loop.noteKeys(parsed, `{"bindings":{"page.scroll.lineDown":"alt-j"}}`)
	updated := false
	for _, cmd := range session.cmds {
		if km, ok := cmd.Body.(protocol.Keymap); ok {
			for _, binding := range km.Bindings {
				if binding.Action == string(keymap.ActionPageScrollLineDown) && len(binding.Keys) == 1 && binding.Keys[0] == "alt-j" {
					updated = true
				}
			}
		}
	}
	if !updated {
		t.Fatalf("update did not send the new page binding: %#v", session.cmds)
	}
}
