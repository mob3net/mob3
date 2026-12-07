package frontend

import (
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestConsoleClearSiteDataConfirm(t *testing.T) {
	rec := &recordSession{}
	tab := &Tab{Session: rec}
	tab.consoleOverlay.consoleActive = true
	tab.consoleOverlay.consolePane = consolePaneStorage
	tab.consoleOverlay.consoleView.Width = 80
	tab.consoleOverlay.consoleView.Height = 24

	if got := tab.consoleOverlay.ui().Hint; !strings.Contains(got, "X to clear site data") {
		t.Fatalf("hint = %q", got)
	}
	tab.consoleOverlay.handleKey(tab, "X")
	if !tab.consoleOverlay.consoleConfirmClear {
		t.Fatal("X did not ask for confirmation")
	}
	if got := tab.consoleOverlay.ui().Footer; !strings.Contains(got, "cookies and storage") || !strings.Contains(got, "y/N") {
		t.Fatalf("confirm footer = %q", got)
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

	if got := tab.consoleOverlay.ui().Hint; !strings.Contains(got, "X to clear cache") {
		t.Fatalf("hint = %q", got)
	}
	tab.consoleOverlay.handleKey(tab, "X")
	if !tab.consoleOverlay.consoleConfirmClear {
		t.Fatal("X did not ask for confirmation")
	}
	if got := tab.consoleOverlay.ui().Footer; !strings.Contains(got, "resource cache") || !strings.Contains(got, "y/N") {
		t.Fatalf("confirm footer = %q", got)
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

func TestConsoleRequestsDetailToggle(t *testing.T) {
	rec := &recordSession{}
	tab := &Tab{Session: rec}
	w := &tab.consoleOverlay
	w.consoleActive = true
	w.consolePane = consolePaneRequests
	w.consoleView.Width = 80
	w.consoleView.Height = 24

	w.handleKey(tab, "enter")
	if !w.consoleRequestDetail {
		t.Fatal("Enter did not enable request details")
	}
	if got := w.ui().Hint; !strings.Contains(got, "details") {
		t.Fatalf("hint = %q", got)
	}
	found := false
	for _, cmd := range rec.cmds {
		if a, ok := cmd.Body.(protocol.ConsoleAction); ok && a.Op == protocol.ConsoleWindow && a.Detail {
			found = true
		}
	}
	if !found {
		t.Fatalf("detail window request missing: %+v", rec.cmds)
	}
	w.handleKey(tab, "enter")
	if w.consoleRequestDetail {
		t.Fatal("Enter did not disable request details")
	}
}

func TestConsoleStatusRows(t *testing.T) {
	for pane := 0; pane < consolePaneCount; pane++ {
		l := consoleLayoutFor(24, pane)
		if l.inputY != 22 {
			t.Fatalf("pane %d status row = %d, want 22", pane, l.inputY)
		}
		if got := (&consoleOverlay{consolePane: pane}).contentRowsFor(l); got != 21 {
			t.Fatalf("pane %d content rows = %d, want 21", pane, got)
		}
	}
}

func frameRowText(f protocol.Frame, y int) string {
	var b strings.Builder
	for x := 0; x < f.W; x++ {
		b.WriteRune(f.Cells[y*f.W+x].R)
	}
	return strings.TrimRight(b.String(), " ")
}

func TestConsoleRequestsStatusRow(t *testing.T) {
	v := &protocol.ConsoleView{
		Width: 80, Height: 24, Pane: consolePaneRequests,
		Lines: []string{"GET /a"}, Summary: "Cache: 1B/2B",
	}
	ui := ConsoleUI{Pane: consolePaneRequests, Hint: requestsHint}
	f := BuildConsoleFrame(v, ui)
	if got := frameRowText(f, 1); !strings.Contains(got, "GET /a") {
		t.Fatalf("content row = %q", got)
	}
	status := frameRowText(f, 22)
	if !strings.HasPrefix(status, " Cache: 1B/2B · Enter: details · X to clear cache") {
		t.Fatalf("status row = %q", status)
	}
	if strings.Contains(status, ">") {
		t.Fatalf("status row has an input prompt: %q", status)
	}
}

func TestConsoleFooterSharedAcrossSections(t *testing.T) {
	tab := &Tab{Session: &recordSession{}}
	tab.consoleOverlay.consoleActive = true
	tab.consoleOverlay.consoleView.Width = 80
	tab.consoleOverlay.consoleView.Height = 24
	wantFooter, wantHint := "", ""
	for pane := 0; pane < consolePaneCount; pane++ {
		tab.consoleOverlay.consolePane = pane
		ui := tab.consoleOverlay.ui()
		if pane == 0 {
			wantFooter, wantHint = ui.Footer, ui.Hint
		} else if ui.Footer != wantFooter {
			t.Fatalf("pane %d footer = %q, want %q", pane, ui.Footer, wantFooter)
		}
		switch pane {
		case consolePaneRequests:
			if !strings.Contains(ui.Hint, "X to clear cache") {
				t.Fatalf("requests hint = %q", ui.Hint)
			}
		case consolePaneStorage:
			if !strings.Contains(ui.Hint, "X to clear site data") {
				t.Fatalf("storage hint = %q", ui.Hint)
			}
		case consolePaneHTML:
			if !strings.Contains(ui.Hint, "/ to search") {
				t.Fatalf("html hint = %q", ui.Hint)
			}
		case consolePaneTools:
			if !strings.Contains(ui.Hint, "Tools: help") {
				t.Fatalf("tools hint = %q", ui.Hint)
			}
		default:
			if ui.Hint != wantHint {
				t.Fatalf("pane %d hint = %q, want %q", pane, ui.Hint, wantHint)
			}
		}
	}
	for _, gone := range []string{"Space/b", "g/G"} {
		if strings.Contains(wantFooter, gone) {
			t.Fatalf("footer still advertises %q: %q", gone, wantFooter)
		}
	}
	if !strings.Contains(wantFooter, "j/k d/u") {
		t.Fatalf("footer lost the scroll hint: %q", wantFooter)
	}
	if wantHint != "JavaScript input" {
		t.Fatalf("default hint = %q", wantHint)
	}
}

func TestConsoleStatusRowLeadingSpace(t *testing.T) {
	cases := []struct {
		pane int
		hint string
		want string
	}{
		{consolePaneStorage, storageHint, " X to clear site data"},
		{consolePaneHTML, htmlHint, " / to search"},
	}
	for _, tc := range cases {
		v := &protocol.ConsoleView{Width: 80, Height: 24, Pane: tc.pane}
		f := BuildConsoleFrame(v, ConsoleUI{Pane: tc.pane, Hint: tc.hint})
		got := frameRowText(f, 22)
		if !strings.HasPrefix(got, tc.want) {
			t.Fatalf("pane %d status row = %q, want prefix %q", tc.pane, got, tc.want)
		}
	}
}

func TestConsoleNavigationUsesActiveKeymap(t *testing.T) {
	parsed, err := keymap.Parse([]byte(`{"bindings":{"console.next":"alt-j"}}`))
	if err != nil {
		t.Fatal(err)
	}
	SetKeymap(parsed.Map, "")
	defer SetKeymap(nil, "")
	tab := &Tab{Session: &recordSession{}}
	tab.consoleOverlay.consoleActive = true
	tab.consoleOverlay.consolePane = consolePaneLogs
	tab.consoleOverlay.consoleView = protocol.ConsoleView{
		Width: 80, Height: 24, Pane: consolePaneLogs,
		Tabs: []string{" JS logs ", " Requests ", " Storage ", " HTML ", " Tools "},
	}
	tab.consoleOverlay.handleKey(tab, "alt-j")
	if tab.consoleOverlay.consolePane != consolePaneRequests {
		t.Fatalf("alt-j pane = %d", tab.consoleOverlay.consolePane)
	}
	tab.consoleOverlay.consolePane = consolePaneLogs
	tab.consoleOverlay.handleKey(tab, "tab")
	if tab.consoleOverlay.consolePane != consolePaneLogs {
		t.Fatalf("old tab key still cycled to %d", tab.consoleOverlay.consolePane)
	}
}
