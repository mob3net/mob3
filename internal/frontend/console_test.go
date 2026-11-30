package frontend

import (
	"strings"
	"testing"

	"browser/internal/protocol"
)

func TestConsoleClearSiteDataConfirm(t *testing.T) {
	rec := &recordSession{}
	tab := &Tab{Session: rec}
	tab.consoleOverlay.consoleActive = true
	tab.consoleOverlay.consolePane = consolePaneStorage
	tab.consoleOverlay.consoleView.Width = 80
	tab.consoleOverlay.consoleView.Height = 24

	if !strings.Contains(tab.consoleOverlay.ui().Footer, "X: clear site data") {
		t.Fatalf("footer = %q", tab.consoleOverlay.ui().Footer)
	}
	tab.consoleOverlay.handleKey(tab, "X")
	if !tab.consoleOverlay.consoleConfirmClear {
		t.Fatal("X did not ask for confirmation")
	}
	if !strings.Contains(tab.consoleOverlay.ui().Footer, "y/N") {
		t.Fatalf("confirm footer = %q", tab.consoleOverlay.ui().Footer)
	}
	tab.consoleOverlay.handleKey(tab, "enter")
	if tab.consoleOverlay.consoleConfirmClear {
		t.Fatal("Enter did not cancel")
	}

	tab.consoleOverlay.handleKey(tab, "X")
	tab.consoleOverlay.handleKey(tab, "y")
	found := false
	for _, cmd := range rec.cmds {
		if a, ok := cmd.Body.(protocol.ConsoleAction); ok && a.Op == protocol.ConsoleClearSiteData {
			found = true
		}
	}
	if !found {
		t.Fatalf("clear command missing: %+v", rec.cmds)
	}
}

func TestConsoleClearCacheConfirm(t *testing.T) {
	rec := &recordSession{}
	tab := &Tab{Session: rec}
	tab.consoleOverlay.consoleActive = true
	tab.consoleOverlay.consolePane = consolePaneRequests
	tab.consoleOverlay.consoleView.Width = 80
	tab.consoleOverlay.consoleView.Height = 24

	if !strings.Contains(tab.consoleOverlay.ui().Footer, "X: clear cache") {
		t.Fatalf("footer = %q", tab.consoleOverlay.ui().Footer)
	}
	tab.consoleOverlay.handleKey(tab, "X")
	if !tab.consoleOverlay.consoleConfirmClear {
		t.Fatal("X did not ask for confirmation")
	}
	if !strings.Contains(tab.consoleOverlay.ui().Footer, "y/N") {
		t.Fatalf("confirm footer = %q", tab.consoleOverlay.ui().Footer)
	}
	tab.consoleOverlay.handleKey(tab, "esc")
	if tab.consoleOverlay.consoleConfirmClear {
		t.Fatal("Esc did not cancel")
	}
	if len(rec.cmds) != 0 {
		t.Fatalf("cancel sent %+v", rec.cmds)
	}

	tab.consoleOverlay.handleKey(tab, "X")
	tab.consoleOverlay.handleKey(tab, "y")
	found := false
	for _, cmd := range rec.cmds {
		if a, ok := cmd.Body.(protocol.ConsoleAction); ok && a.Op == protocol.ConsoleClearCache {
			found = true
		}
	}
	if !found {
		t.Fatalf("clear command missing: %+v", rec.cmds)
	}
}
