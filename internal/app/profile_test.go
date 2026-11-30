package app

import (
	"path/filepath"
	"reflect"
	"testing"

	"browser/internal/frontend"
	"browser/internal/profile"
	"browser/internal/protocol"
)

func TestApplyProfileState(t *testing.T) {
	o := runOptions{
		Zoom: "100", Graphics: "none", Home: "about:home", Certs: "system",
		Explicit: map[string]bool{},
	}
	st := profileState{Settings: storedSettings{
		Fields: map[string]string{
			"no-js":         "on",
			"no-pdf":        "on",
			"ignore-blocks": "on",
			"home":          "https://example.com/",
			"mem-limit":     "256",
			"layout-budget": "high",
			"text-scale":    "off",
			"user-agent":    "Test/1.0",
			"search":        "https://search.example/?q=%s",
			"certs":         "embedded",
		},
		Dark: true, Zoom: 150, Graphics: "blocks",
	}}
	applyProfileState(&o, st)
	if !o.Dark || o.Zoom != "150" || o.Graphics != "blocks" {
		t.Fatalf("dark=%v zoom=%q graphics=%q", o.Dark, o.Zoom, o.Graphics)
	}
	if !o.NoJS || !o.NoPDF || !o.IgnoreBlocks {
		t.Fatalf("toggles: js=%v pdf=%v blocks=%v", o.NoJS, o.NoPDF, o.IgnoreBlocks)
	}
	if o.Home != "https://example.com/" || o.MemLimit != 256 || o.LayoutBudget != "high" {
		t.Fatalf("home=%q mem=%d budget=%q", o.Home, o.MemLimit, o.LayoutBudget)
	}
	if o.TextScale != "off" || o.UA != "Test/1.0" || o.Search != "https://search.example/?q=%s" || o.Certs != "embedded" {
		t.Fatalf("text=%q ua=%q search=%q certs=%q", o.TextScale, o.UA, o.Search, o.Certs)
	}
}

func TestApplyProfileStateFlagsWin(t *testing.T) {
	o := runOptions{
		Zoom: "100", Graphics: "none", Dark: false, NoJS: false,
		Explicit: map[string]bool{
			"dark": true, "zoom": true, "graphics": true, "no-js": true,
		},
	}
	st := profileState{Settings: storedSettings{
		Fields: map[string]string{"no-js": "on", "home": "https://example.com/"},
		Dark:   true, Zoom: 150, Graphics: "blocks",
	}}
	applyProfileState(&o, st)
	if o.Dark || o.Zoom != "100" || o.Graphics != "none" || o.NoJS {
		t.Fatalf("flags were overridden: dark=%v zoom=%q graphics=%q nojs=%v", o.Dark, o.Zoom, o.Graphics, o.NoJS)
	}
	if o.Home != "https://example.com/" {
		t.Fatalf("unset flag was not restored: home=%q", o.Home)
	}
}

func TestApplyProfileStateRejectsInvalid(t *testing.T) {
	o := runOptions{Zoom: "100", Graphics: "none", LayoutBudget: "standard", Certs: "system", MemLimit: 0, Explicit: map[string]bool{}}
	st := profileState{Settings: storedSettings{
		Fields: map[string]string{
			"no-js":         "maybe",
			"mem-limit":     "-4",
			"layout-budget": "huge",
			"text-scale":    "sideways",
			"certs":         "file",
		},
		Zoom: 5, Graphics: "plasma",
	}}
	applyProfileState(&o, st)
	if o.Zoom != "100" || o.Graphics != "none" || o.LayoutBudget != "standard" ||
		o.Certs != "system" || o.MemLimit != 0 || o.NoJS {
		t.Fatalf("invalid values applied: %+v", o)
	}
}

func TestNormalizeTabs(t *testing.T) {
	st := storedTabs{
		Tabs: []storedTab{
			{URL: "https://example.com/a"},
			{URL: "file:///nope"},
			{URL: "https://example.com/b", Title: "B", Scroll: -3},
			{URL: "https://example.com/c", Scroll: 2_000_000},
		},
		Active: 3,
	}
	out := normalizeTabs(st)
	if len(out.Tabs) != 3 {
		t.Fatalf("tabs = %d", len(out.Tabs))
	}
	if out.Active != 2 {
		t.Fatalf("active = %d", out.Active)
	}
	if out.Tabs[1].Scroll != 0 || out.Tabs[2].Scroll != 1_000_000 {
		t.Fatalf("scrolls = %d, %d", out.Tabs[1].Scroll, out.Tabs[2].Scroll)
	}
}

func TestNormalizeTabsCapsAroundActive(t *testing.T) {
	var tabs []storedTab
	for i := 0; i < 20; i++ {
		tabs = append(tabs, storedTab{URL: "https://example.com/" + string(rune('a'+i))})
	}
	out := normalizeTabs(storedTabs{Tabs: tabs, Active: 19})
	if len(out.Tabs) != maxRestoredTabs {
		t.Fatalf("tabs = %d", len(out.Tabs))
	}
	if out.Active != maxRestoredTabs-1 {
		t.Fatalf("active = %d", out.Active)
	}
}

func TestCaptureProfileState(t *testing.T) {
	active := &frontend.Tab{State: frontend.LoopState{
		Scroll: 9,
		Page: protocol.State{
			URL:         "https://example.com/",
			Title:       "Example",
			Scroll:      9,
			ZoomPercent: 125,
			Flags:       protocol.StateDark | protocol.StateNoJS,
		},
	}}
	loop := &frontend.SessionLoop{
		Tabs: []*frontend.Tab{active}, Active: active,
		CurrentGraphics: frontend.GraphicsBlocks,
		Settings:        map[protocol.ConfigField]string{protocol.ConfigNoJS: "on"},
	}
	st := captureProfileState(runOptions{Zoom: "100"}, loop)
	if !st.Settings.Dark || st.Settings.Fields["no-js"] != "on" {
		t.Fatalf("settings = %+v", st.Settings)
	}
	if st.Settings.Zoom != 125 || st.Settings.Graphics != "blocks" {
		t.Fatalf("zoom=%d graphics=%q", st.Settings.Zoom, st.Settings.Graphics)
	}
	if len(st.Tabs.Tabs) != 1 || st.Tabs.Active != 0 {
		t.Fatalf("tabs = %+v", st.Tabs)
	}
	if st.Tabs.Tabs[0].URL != "https://example.com/" || st.Tabs.Tabs[0].Scroll != 9 {
		t.Fatalf("tab = %+v", st.Tabs.Tabs[0])
	}
}

func TestSaveAndReadProfileState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	p, err := profile.Create(path, profile.NewPayload(), nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	want := profileState{
		Settings: storedSettings{
			Fields:   map[string]string{"no-js": "on", "home": "https://example.com/"},
			Dark:     true,
			Zoom:     125,
			Graphics: "blocks",
		},
		Tabs: storedTabs{
			Tabs:   []storedTab{{URL: "https://example.com/", Title: "Example", Scroll: 4}},
			Active: 0,
		},
		History: storedHistory{URLs: []string{"https://example.com/"}},
	}
	if err := saveProfile(p, want); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	got, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("state = %#v, want %#v", got, want)
	}
}

func TestReadProfileStateSkipsNewerSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	payload := profile.NewPayload()
	if err := payload.Set("settings", 1, storedSettings{Dark: true}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := payload.Set("tabs", 2, map[string]any{"future": true}); err != nil {
		t.Fatalf("set tabs: %v", err)
	}
	if _, err := profile.Create(path, payload, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	st, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(st.Tabs.Tabs) != 0 {
		t.Fatalf("newer tabs section was interpreted: %+v", st.Tabs)
	}
	if !st.Settings.Dark {
		t.Fatal("settings section was not read")
	}
}
