package frontend

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func hasViewPrefsCommand(tab *Tab, prefs protocol.ViewPrefs) bool {
	s, ok := tab.Session.(*eventSession)
	if !ok {
		return false
	}
	want := protocol.App{Action: protocol.AppSetView, Arg: int(prefs)}
	for _, cmd := range s.cmds {
		if cmd.Body == want {
			return true
		}
	}
	return false
}

func TestViewPrefsApplyToEveryTab(t *testing.T) {
	first := multiTab(1, "one")
	second := multiTab(2, "two")
	loop := &SessionLoop{Tabs: []*Tab{first, second}, Active: first}
	loop.installTabActions(first)
	loop.installTabActions(second)

	prefs := protocol.DefaultViewPrefs &^ protocol.ViewPrefSticky
	loop.setViewPrefs(prefs)
	if loop.CurrentViewPrefs() != prefs {
		t.Fatalf("prefs = %#x", loop.CurrentViewPrefs())
	}
	if !hasViewPrefsCommand(first, prefs) || !hasViewPrefsCommand(second, prefs) {
		t.Fatalf("view prefs were not sent to both tabs")
	}

	third := multiTab(3, "three")
	loop.Tabs = append(loop.Tabs, third)
	loop.installTabActions(third)
	if !hasViewPrefsCommand(third, prefs) {
		t.Fatal("new tab did not inherit the view prefs")
	}
}

func TestSessionLoopDefaultsViewPrefs(t *testing.T) {
	loop := &SessionLoop{}
	if loop.CurrentViewPrefs() != protocol.DefaultViewPrefs {
		t.Fatalf("defaults = %#x, want %#x", loop.CurrentViewPrefs(), protocol.DefaultViewPrefs)
	}
}
