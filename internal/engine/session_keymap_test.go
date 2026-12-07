package engine

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestPageActionDefaults(t *testing.T) {
	b := newTestSession(80, 10)
	if action, ok := b.pageAction("j"); !ok || action != keymap.ActionPageScrollLineDown {
		t.Fatalf("j = %q, %v", action, ok)
	}
	if action, ok := b.pageAction("f"); !ok || action != keymap.ActionPageHintFollow {
		t.Fatalf("f = %q, %v", action, ok)
	}
}

func TestApplyKeymapReplacesPageActions(t *testing.T) {
	b := newTestSession(80, 10)
	b.ApplyKeymap(protocol.Keymap{Bindings: []protocol.KeyBinding{
		{Action: "page.scroll.lineDown", Keys: []string{"x"}},
		{Action: "browser.config", Keys: []string{"z"}},
	}})
	if action, ok := b.pageAction("x"); !ok || action != keymap.ActionPageScrollLineDown {
		t.Fatalf("x = %q, %v", action, ok)
	}
	if _, ok := b.pageAction("j"); ok {
		t.Fatal("old page key survived an explicit map")
	}
	if _, ok := b.pageAction("z"); ok {
		t.Fatal("browser action was installed as a page action")
	}
}

func TestApplyEmptyKeymapUnbindsPageActions(t *testing.T) {
	b := newTestSession(80, 10)
	b.ApplyKeymap(protocol.Keymap{})
	if _, ok := b.pageAction("j"); ok {
		t.Fatal("empty keymap fell back to defaults")
	}
}
