package frontend

import (
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestMinimalToolbarHidesToolbarControls(t *testing.T) {
	SetMinimalToolbar(true)
	defer SetMinimalToolbar(false)

	st := chromeState()
	st.DownloadVisible = true
	st.DownloadCount = 2
	layout := LayoutChromeWithTabs(st, []TabView{
		{Title: "One", Active: true},
		{Title: "Two"},
	}, 0)

	hidden := map[ChromeHitKind]string{
		ChromeHitBack:      "back",
		ChromeHitForward:   "forward",
		ChromeHitReload:    "reload",
		ChromeHitHome:      "home",
		ChromeHitHelp:      "help",
		ChromeHitConfig:    "config",
		ChromeHitProfile:   "profile",
		ChromeHitZoom:      "zoom",
		ChromeHitDownloads: "downloads",
	}
	seen := map[ChromeHitKind]bool{}
	for _, hit := range layout.Hits {
		if name, ok := hidden[hit.Kind]; ok {
			t.Errorf("minimal chrome still has a %s hit at %d,%d", name, hit.X, hit.Y)
		}
		seen[hit.Kind] = true
	}
	for _, kind := range []ChromeHitKind{ChromeHitTab, ChromeHitNewTab, ChromeHitURL} {
		if !seen[kind] {
			t.Errorf("minimal chrome dropped the required hit kind %v", kind)
		}
	}
	for _, hit := range layout.Hits {
		if hit.Kind == ChromeHitTab && hit.Index == 0 && hit.X != 0 {
			t.Fatalf("first tab starts at %d, want 0", hit.X)
		}
		if hit.Kind == ChromeHitURL && hit.W != st.Width {
			t.Fatalf("URL field width = %d, want %d", hit.W, st.Width)
		}
	}

	var header strings.Builder
	for _, cell := range layout.Header {
		if cell.R != 0 {
			header.WriteRune(cell.R)
		}
	}
	for _, unwanted := range []string{"Back", "Config", "Profile", "100%", "↓"} {
		if strings.Contains(header.String(), unwanted) {
			t.Errorf("minimal header %q still contains %q", header.String(), unwanted)
		}
	}
	if !strings.Contains(header.String(), "One") {
		t.Errorf("minimal header %q lost the tab strip", header.String())
	}
}

func TestConfigToolbarChoiceIsFrontendOnly(t *testing.T) {
	SetMinimalToolbar(false)
	defer SetMinimalToolbar(false)

	loop, s := configTestTab()
	session := &SessionLoop{Tabs: []*Tab{loop}}
	loop.SettingsChanged = session.noteSetting
	loop.configOverlay.start(loop)
	loop.configOverlay.applyConfigState(loop, configTestState())
	index := -1
	for i, def := range configDefinitions {
		if def.field == protocol.ConfigToolbar {
			index = i
		}
	}
	if index < 0 {
		t.Fatal("Toolbar row is missing")
	}
	loop.configIndex = index
	before := len(s.cmds)
	loop.configOverlay.change(loop, 1)
	if !minimalToolbarEnabled() {
		t.Fatal("Toolbar choice did not switch to minimal")
	}
	if got := loop.configOverlay.currentValue(configDefinitions[index]); got != "minimal" {
		t.Fatalf("Toolbar value = %q", got)
	}
	if len(s.cmds) != before {
		t.Fatalf("frontend-only setting sent commands: %#v", s.cmds[before:])
	}
	if got := session.Settings[protocol.ConfigToolbar]; got != "minimal" {
		t.Fatalf("recorded toolbar setting = %q", got)
	}
}
