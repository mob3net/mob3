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

func TestApplyKeymapEngineContexts(t *testing.T) {
	b := newTestSession(80, 10)
	b.ApplyKeymap(protocol.Keymap{Bindings: []protocol.KeyBinding{
		{Action: "selection.move.left", Keys: []string{"x"}},
		{Action: "hint.confirm.open", Keys: []string{"z"}},
	}})
	if action, ok := b.selectionAction("x"); !ok || action != keymap.ActionSelectionLeft {
		t.Fatalf("selection x = %q, %v", action, ok)
	}
	if action, ok := b.hintConfirmAction("z"); !ok || action != keymap.ActionHintConfirmOpen {
		t.Fatalf("hint z = %q, %v", action, ok)
	}
}

func TestApplyEmptyKeymapUnbindsPageActions(t *testing.T) {
	b := newTestSession(80, 10)
	b.ApplyKeymap(protocol.Keymap{})
	if _, ok := b.pageAction("j"); ok {
		t.Fatal("empty keymap fell back to defaults")
	}
}

func TestDegradeImagesOption(t *testing.T) {
	b := newTestSession(40, 10)
	b.caps |= protocol.CapKittyGraphics
	if !b.DegradeImages {
		t.Fatal("images should degrade by default")
	}
	b.DegradeImages = false
	if b.stateMessage().ViewFlags&protocol.ViewFlagImagesOverText == 0 {
		t.Fatal("state did not report images-over-text")
	}
	b.DegradeImages = true
	if b.stateMessage().ViewFlags&protocol.ViewFlagImagesOverText != 0 {
		t.Fatal("state still reported images-over-text")
	}
}

func TestApplyViewPrefs(t *testing.T) {
	b := newTestSession(40, 10)
	prefs := protocol.DefaultViewPrefs &^ (protocol.ViewPrefFixed | protocol.ViewPrefBackgrounds | protocol.ViewPrefDegradeImages)
	b.applyViewPrefs(prefs)
	if !b.HideFixed || b.NoSticky || !b.HideBackgrounds || b.DegradeImages {
		t.Fatalf("view state = fixed=%v sticky=%v backgrounds=%v degrade=%v",
			b.HideFixed, b.NoSticky, b.HideBackgrounds, b.DegradeImages)
	}
	st := b.stateMessage()
	if st.ViewFlags&protocol.ViewFlagFixed != 0 ||
		st.ViewFlags&protocol.ViewFlagSticky == 0 ||
		st.ViewFlags&protocol.ViewFlagBackgrounds != 0 ||
		st.ViewFlags&protocol.ViewFlagImagesOverText == 0 {
		t.Fatalf("view flags = %#x", st.ViewFlags)
	}
}
