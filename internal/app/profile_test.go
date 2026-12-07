package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/profile"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

func TestApplyProfileState(t *testing.T) {
	o := runOptions{
		Zoom: "100", Graphics: "none", Home: "about:home", Certs: "system",
		LayoutBudget: "standard", MemLimit: 0,
		Explicit: map[string]bool{},
	}
	st := profileState{Settings: storedSettings{
		Fields: map[string]string{
			"no-js":         "on",
			"no-pdf":        "on",
			"no-unicode":    "on",
			"home":          "https://example.com/",
			"text-scale":    "off",
			"user-agent":    "Test/1.0",
			"search":        "https://search.example/?q=%s",
			"ignore-blocks": "on",
			"mem-limit":     "256",
			"layout-budget": "high",
			"certs":         "embedded",
			"toolbar":       "minimal",
		},
		Dark: true, Zoom: 150, Graphics: "blocks",
	}}
	applyProfileState(&o, st)
	if !o.Dark || o.Zoom != "150" || o.Graphics != "blocks" {
		t.Fatalf("dark=%v zoom=%q graphics=%q", o.Dark, o.Zoom, o.Graphics)
	}
	if !o.NoJS || !o.NoPDF {
		t.Fatalf("toggles: js=%v pdf=%v", o.NoJS, o.NoPDF)
	}
	if !o.NoUnicode {
		t.Fatal("no-unicode persisted setting was not applied")
	}
	if o.Home != "https://example.com/" {
		t.Fatalf("home=%q", o.Home)
	}
	if o.TextScale != "off" || o.UA != "Test/1.0" || o.Search != "https://search.example/?q=%s" {
		t.Fatalf("text=%q ua=%q search=%q", o.TextScale, o.UA, o.Search)
	}
	if o.Toolbar != "minimal" {
		t.Fatalf("toolbar=%q", o.Toolbar)
	}
	// Policy and environment settings are no longer persisted.
	if o.IgnoreBlocks || o.MemLimit != 0 || o.LayoutBudget != "standard" || o.Certs != "system" {
		t.Fatalf("removed fields were applied: %+v", o)
	}
}

func TestApplyProfileStateKeys(t *testing.T) {
	raw := `{"version":1,"name":"Mine","bindings":{"browser.config":"x"}}`
	o := runOptions{Explicit: map[string]bool{}}
	applyProfileState(&o, profileState{Keys: storedKeys{JSON: raw}})
	if o.KeysJSON != raw || o.KeysName != "Mine" || o.Keys == nil {
		t.Fatalf("keys = %q name=%q map=%v", o.KeysJSON, o.KeysName, o.Keys)
	}
	if action, ok := o.Keys.Lookup("x"); !ok || action != keymap.ActionConfig {
		t.Fatalf("x = %q, %v", action, ok)
	}

	bad := runOptions{Explicit: map[string]bool{}}
	applyProfileState(&bad, profileState{Keys: storedKeys{JSON: `{"version":2}`}})
	if bad.Keys != nil || bad.KeysJSON != "" {
		t.Fatalf("invalid keymap was applied: %+v", bad)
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
	o := runOptions{Zoom: "100", Graphics: "none", TextScale: "auto", Explicit: map[string]bool{}}
	st := profileState{Settings: storedSettings{
		Fields: map[string]string{
			"no-js":      "maybe",
			"text-scale": "sideways",
		},
		Zoom: 5, Graphics: "plasma",
	}}
	applyProfileState(&o, st)
	if o.Zoom != "100" || o.Graphics != "none" || o.TextScale != "auto" || o.NoJS {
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

type modeTestSession struct{ cmds []protocol.Command }

func (s *modeTestSession) Send(c protocol.Command) error { s.cmds = append(s.cmds, c); return nil }
func (s *modeTestSession) Events() <-chan protocol.Event { return nil }
func (s *modeTestSession) Abort()                        {}
func (s *modeTestSession) Close() error                  { return nil }

func TestCaptureProfileTabModes(t *testing.T) {
	active := &frontend.Tab{State: frontend.LoopState{Page: protocol.State{
		URL:   "https://example.com/",
		Flags: protocol.StateReader | protocol.StateJSDisabled,
	}}}
	loop := &frontend.SessionLoop{Tabs: []*frontend.Tab{active}, Active: active}
	st := captureProfileState(runOptions{}, loop)
	if len(st.Tabs.Tabs) != 1 {
		t.Fatalf("tabs = %+v", st.Tabs)
	}
	tab := st.Tabs.Tabs[0]
	if tab.Reader == nil || !*tab.Reader || tab.NoJS == nil || !*tab.NoJS {
		t.Fatalf("tab modes = %+v", tab)
	}
}

func TestCaptureProfileConfigFields(t *testing.T) {
	tab := &frontend.Tab{}
	tab.State.Page.ZoomPercent = 150
	loop := &frontend.SessionLoop{
		Tabs: []*frontend.Tab{tab}, Active: tab,
		Settings: map[protocol.ConfigField]string{
			protocol.ConfigNoPDF:     "on",
			protocol.ConfigNoUnicode: "on",
			protocol.ConfigNoJS:      "off",
			protocol.ConfigZoom:      "150",
			protocol.ConfigToolbar:   "minimal",
		},
	}
	st := captureProfileState(runOptions{Zoom: "100", ThemeJSON: `{"version":1}`}, loop)
	if st.Theme.JSON != `{"version":1}` {
		t.Fatalf("theme JSON = %q", st.Theme.JSON)
	}
	if st.Settings.Fields["no-pdf"] != "on" || st.Settings.Fields["no-unicode"] != "on" || st.Settings.Fields["no-js"] != "off" {
		t.Fatalf("fields = %+v", st.Settings.Fields)
	}
	if st.Settings.Fields["toolbar"] != "minimal" {
		t.Fatalf("toolbar field = %+v", st.Settings.Fields)
	}
	if st.Settings.Zoom != 150 {
		t.Fatalf("zoom = %d", st.Settings.Zoom)
	}
	o := runOptions{Zoom: "100", Explicit: map[string]bool{}}
	applyProfileState(&o, st)
	if !o.NoPDF || !o.NoUnicode || o.NoJS || o.Zoom != "150" || o.Toolbar != "minimal" {
		t.Fatalf("restored = %+v", o)
	}
}

func TestWorkerArgsCarryResolvedSettings(t *testing.T) {
	o := runOptions{
		NoJS: true, NoPDF: true, NoUnicode: true, Dark: true,
		Home:      "https://home.example/",
		Search:    "https://search.example/?q=%s",
		UA:        "Test/1.0",
		TextScale: "off",
		Zoom:      "150",
	}
	original := []string{"-process", "per-tab", "https://example.com/"}
	got := workerArgs(o, original)
	want := []string{
		"-no-js=true", "-no-pdf=true", "-no-unicode=true", "-dark=true",
		"-home=https://home.example/", "-search=https://search.example/?q=%s",
		"-ua=Test/1.0", "-text-scale=off", "-zoom=150",
		"-process", "per-tab", "https://example.com/",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("worker args = %#v", got)
	}
}

func TestApplyRestoredTabSettings(t *testing.T) {
	s := &modeTestSession{}
	tab := &frontend.Tab{Session: s}
	on := true
	applyRestoredTabSettings(tab, storedTab{Reader: &on, NoJS: &on}, runOptions{})
	if len(s.cmds) != 2 ||
		s.cmds[0].Body != (protocol.Config{Action: protocol.ConfigSet, Field: protocol.ConfigNoJS, Value: "on"}) ||
		s.cmds[1].Body != (protocol.App{Action: protocol.AppSetReader, Arg: 1}) {
		t.Fatalf("restored commands = %#v", s.cmds)
	}

	s.cmds = nil
	applyRestoredTabSettings(tab, storedTab{Reader: &on, NoJS: &on}, runOptions{
		NoJS: false, Reader: false,
		Explicit: map[string]bool{"no-js": true, "reader": true},
	})
	if len(s.cmds) != 2 ||
		s.cmds[0].Body != (protocol.Config{Action: protocol.ConfigSet, Field: protocol.ConfigNoJS, Value: "off"}) ||
		s.cmds[1].Body != (protocol.App{Action: protocol.AppSetReader, Arg: 0}) {
		t.Fatalf("explicit override commands = %#v", s.cmds)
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
			Flags:       protocol.StateDark,
		},
	}}
	loop := &frontend.SessionLoop{
		Tabs: []*frontend.Tab{active}, Active: active,
		CurrentGraphics: frontend.GraphicsBlocks,
		Settings:        map[protocol.ConfigField]string{protocol.ConfigNoJS: "on"},
		Downloads:       &downloadManager{dir: "/home/user/Downloads"},
		Uploads:         &uploadControl{dir: "/home/user/Documents", home: "/home/user"},
	}
	loop.SeedBookmarks([]frontend.Bookmark{{URL: "https://example.com/", Title: "Example"}})
	st := captureProfileState(runOptions{Zoom: "100"}, loop)
	if !st.Settings.Dark || st.Settings.Fields["no-js"] != "on" {
		t.Fatalf("settings = %+v", st.Settings)
	}
	if st.Settings.Zoom != 125 || st.Settings.Graphics != "blocks" {
		t.Fatalf("zoom=%d graphics=%q", st.Settings.Zoom, st.Settings.Graphics)
	}
	if st.Settings.DownloadDir != "/home/user/Downloads" {
		t.Fatalf("download dir = %q", st.Settings.DownloadDir)
	}
	if st.Settings.UploadDir != "/home/user/Documents" {
		t.Fatalf("upload dir = %q", st.Settings.UploadDir)
	}
	if len(st.Tabs.Tabs) != 1 || st.Tabs.Active != 0 {
		t.Fatalf("tabs = %+v", st.Tabs)
	}
	if st.Tabs.Tabs[0].URL != "https://example.com/" || st.Tabs.Tabs[0].Scroll != 9 {
		t.Fatalf("tab = %+v", st.Tabs.Tabs[0])
	}
	if len(st.Bookmarks.Entries) != 1 || st.Bookmarks.Entries[0].URL != "https://example.com/" {
		t.Fatalf("bookmarks = %+v", st.Bookmarks)
	}

	// A J toggle alone must not be saved as a setting.
	loop.Settings = nil
	st = captureProfileState(runOptions{Zoom: "100"}, loop)
	if _, ok := st.Settings.Fields["no-js"]; ok {
		t.Fatal("scripting toggle was saved without a config-window change")
	}
}

func TestSaveAndReadProfileState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	p, err := profile.Create(path, profile.NewPayload(), nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	reader, noJS := true, true
	want := profileState{
		Settings: storedSettings{
			Fields:   map[string]string{"no-js": "on", "home": "https://example.com/"},
			Dark:     true,
			Zoom:     125,
			Graphics: "blocks",
		},
		Tabs: storedTabs{
			Tabs: []storedTab{{
				URL: "https://example.com/", Title: "Example", Scroll: 4,
				Reader: &reader, NoJS: &noJS,
			}},
			Active: 0,
		},
		History: storedHistory{URLs: []string{"https://example.com/"}},
		Bookmarks: storedBookmarks{Entries: []frontend.Bookmark{
			{URL: "https://example.com/", Title: "Example"},
		}},
	}
	c := newProfileController(path)
	c.store = p
	c.capture = func() profileState { return want }
	if err := c.SaveNow(); err != nil {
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

func testCapture() profileState {
	return profileState{
		Settings: storedSettings{
			Fields:   map[string]string{"no-js": "on"},
			Dark:     true,
			Zoom:     125,
			Graphics: "blocks",
		},
		Tabs:    storedTabs{Tabs: []storedTab{{URL: "https://example.com/", Title: "Example"}}, Active: 0},
		History: storedHistory{URLs: []string{"https://example.com/"}},
		Keys:    storedKeys{JSON: `{"version":1,"bindings":{"browser.config":"x"}}`},
	}
}

func TestProfileControllerCreateAndSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	c := newProfileController(path)
	c.capture = testCapture
	if err := c.Create(nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer c.Close()
	if c.State() != frontend.ProfileUnprotected {
		t.Fatalf("state = %v", c.State())
	}
	if c.Info().Size <= 0 {
		t.Fatal("info size was not refreshed")
	}
	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	st, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !st.Settings.Dark || st.Settings.Zoom != 125 || st.Settings.Graphics != "blocks" {
		t.Fatalf("settings = %+v", st.Settings)
	}
	if len(st.Tabs.Tabs) != 1 || st.Tabs.Tabs[0].URL != "https://example.com/" {
		t.Fatalf("tabs = %+v", st.Tabs)
	}
	if len(st.History.URLs) != 1 {
		t.Fatalf("history = %v", st.History.URLs)
	}
	if st.Keys.JSON != `{"version":1,"bindings":{"browser.config":"x"}}` {
		t.Fatalf("keys = %q", st.Keys.JSON)
	}
}

func TestProfileControllerWeakPassword(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	c := newProfileController(path)
	c.capture = testCapture
	if err := c.Create([]byte("abc")); !errors.Is(err, profile.ErrWeakPassword) {
		t.Fatalf("err = %v", err)
	}
	if c.State() != frontend.ProfileOff {
		t.Fatalf("state = %v", c.State())
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("weak password created a file")
	}
}

func TestProfileControllerProtected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	c := newProfileController(path)
	c.capture = testCapture
	if err := c.Create([]byte("abcd")); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer c.Close()
	if c.State() != frontend.ProfileUnlocked {
		t.Fatalf("state = %v", c.State())
	}
	if err := c.SetPassword([]byte("wrong"), []byte("efgh")); !errors.Is(err, profile.ErrWrongPassword) {
		t.Fatalf("wrong current: %v", err)
	}
	if err := c.SetPassword([]byte("abcd"), []byte("efgh")); err != nil {
		t.Fatalf("set password: %v", err)
	}
	if err := c.RemovePassword([]byte("efgh")); err != nil {
		t.Fatalf("remove password: %v", err)
	}
	if c.State() != frontend.ProfileUnprotected {
		t.Fatalf("state = %v", c.State())
	}
}

func TestProfileControllerNoProfile(t *testing.T) {
	c := newProfileController("")
	if err := c.SaveNow(); !errors.Is(err, errNoProfile) {
		t.Fatalf("err = %v", err)
	}
}

func TestProfilePromptNotice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my profile.bin")
	got := profilePromptNotice(path)
	want := "mob3: profile: " + strconv.Quote(path) + " (password protected)\n"
	if got != want {
		t.Fatalf("notice = %q, want %q", got, want)
	}
}

func TestPrepareProfileOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	o := runOptions{Profile: path, Explicit: map[string]bool{}}
	c := prepareProfile(&o)
	if c == nil || c.State() != frontend.ProfileOff {
		t.Fatalf("controller = %+v", c)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("probing created a file")
	}
}

func TestPrepareProfileAppliesSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	payload := profile.NewPayload()
	if err := payload.Set("settings", 1, storedSettings{
		Dark: true, Zoom: 150,
		Fields: map[string]string{"home": "https://example.com/"},
	}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if _, err := profile.Create(path, payload, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	o := runOptions{
		Profile: path, Zoom: "100", Graphics: "none", Dark: false,
		Explicit: map[string]bool{},
	}
	c := prepareProfile(&o)
	if c == nil {
		t.Fatal("no controller")
	}
	defer c.Close()
	if c.State() != frontend.ProfileUnprotected {
		t.Fatalf("state = %v", c.State())
	}
	if !o.Dark || o.Zoom != "150" {
		t.Fatalf("dark=%v zoom=%q", o.Dark, o.Zoom)
	}

	// A save with no config-window changes must keep the stored fields.
	c.capture = func() profileState { return profileState{} }
	if err := c.SaveNow(); err != nil {
		t.Fatalf("save: %v", err)
	}
	reloaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	again, err := readProfileState(reloaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := again.Settings.Fields["home"]; got != "https://example.com/" {
		t.Fatalf("home field = %q", got)
	}
}

func TestPrepareProfileAppliesTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	pageBG := protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true}
	palette := theme.Default()
	palette.Engine.PageBG = pageBG
	raw, err := (theme.Theme{Version: theme.Version, Name: "Custom", Palette: palette}).Marshal()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	payload := profile.NewPayload()
	if err := payload.Set("theme", 1, storedTheme{JSON: string(raw)}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if _, err := profile.Create(path, payload, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	o := runOptions{
		Profile: path, Zoom: "100", Graphics: "none",
		Explicit: map[string]bool{}, Theme: theme.DefaultTheme(),
	}
	c := prepareProfile(&o)
	if c == nil {
		t.Fatal("no controller")
	}
	defer c.Close()
	if o.Theme.Name != "Custom" || o.Theme.Palette.Engine.PageBG != pageBG {
		t.Fatalf("theme = %+v", o.Theme)
	}
	if o.ThemeJSON == "" {
		t.Fatal("theme JSON was not retained for saving")
	}

	// Saving the same theme keeps it in the profile.
	c.capture = func() profileState {
		return profileState{Theme: storedTheme{JSON: o.ThemeJSON}}
	}
	if err := c.SaveNow(); err != nil {
		t.Fatalf("save: %v", err)
	}
	reloaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	again, err := readProfileState(reloaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if again.Theme.JSON != string(raw) {
		t.Fatal("saved theme JSON changed")
	}
}

func TestPrepareProfileKeepsInvalidTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	bad := `{"version":1,"colors":{"page.bg":"not-a-color"}}`
	payload := profile.NewPayload()
	if err := payload.Set("theme", 1, storedTheme{JSON: bad}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if _, err := profile.Create(path, payload, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	o := runOptions{
		Profile: path, Zoom: "100", Graphics: "none",
		Explicit: map[string]bool{}, Theme: theme.DefaultTheme(),
	}
	c := prepareProfile(&o)
	if c == nil {
		t.Fatal("no controller")
	}
	defer c.Close()
	if o.Theme.Palette != theme.Default() {
		t.Fatal("invalid theme did not fall back to the default")
	}
	if o.ThemeJSON != "" {
		t.Fatal("invalid theme was marked for saving")
	}
	c.capture = func() profileState {
		return profileState{Theme: storedTheme{JSON: o.ThemeJSON}}
	}
	if err := c.SaveNow(); err != nil {
		t.Fatalf("save: %v", err)
	}
	reloaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	again, err := readProfileState(reloaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if again.Theme.JSON != bad {
		t.Fatal("invalid stored theme was overwritten")
	}
}

func TestProfileBusyNotice(t *testing.T) {
	dir := t.TempDir()
	lockPath := profile.LockPath(dir)
	got := profileBusyNotice(lockPath)
	want := fmt.Sprintf("mob3: profile lock %q is in use by another instance.\n", lockPath)
	if got != want {
		t.Fatalf("notice = %q, want %q", got, want)
	}
}

func TestPrepareProfileBusy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.bin")
	payload := profile.NewPayload()
	if _, err := profile.Create(path, payload, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	lock, err := profile.LockDir(dir)
	if err != nil {
		t.Fatalf("lock: %v", err)
	}
	defer lock.Close()
	o := runOptions{Profile: path, Explicit: map[string]bool{}}
	c := prepareProfile(&o)
	if c == nil || c.State() != frontend.ProfileBusy {
		t.Fatalf("controller = %+v", c)
	}
	if got, want := c.LockPath(), profile.LockPath(dir); got != want {
		t.Fatalf("lock path = %q, want %q", got, want)
	}
}

func TestProfileControllerCookiesAndStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	c := newProfileController(path)
	c.hostSess = host.NewSession()
	c.browser = engine.NewBrowserContext()
	c.hostSess.RestoreCookies([]host.StoredCookie{{
		Domain: "example.com", Path: "/", Name: "sid", Value: "v", HostOnly: true,
	}})
	origin := protocol.Origin{Scheme: "https", Host: "example.com"}
	if err := c.browser.Storage().View(engine.StorageLocal, 0, origin).Set("k", "v"); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	c.capture = func() profileState { return c.captureState(runOptions{Zoom: "100"}, nil) }
	if err := c.Create(nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer c.Close()

	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	st, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(st.Cookies.Cookies) != 1 || st.Cookies.Cookies[0].Name != "sid" {
		t.Fatalf("cookies = %+v", st.Cookies)
	}
	if len(st.Storage.Origins) != 1 || st.Storage.Origins[0].Data["k"] != "v" {
		t.Fatalf("storage = %+v", st.Storage)
	}

	again := newProfileController(path)
	again.state = st
	again.hostSess = host.NewSession()
	again.browser = engine.NewBrowserContext()
	again.restoreStores()
	if got := again.hostSess.SnapshotCookies(); len(got) != 1 || got[0].Name != "sid" {
		t.Fatalf("restored cookies = %+v", got)
	}
	if got, ok := again.browser.Storage().View(engine.StorageLocal, 0, origin).Get("k"); !ok || got != "v" {
		t.Fatalf("restored storage = %q, %v", got, ok)
	}
}

func TestProfileControllerClearCookiesAndDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	c := newProfileController(path)
	c.hostSess = host.NewSession()
	c.hostSess.RestoreCookies([]host.StoredCookie{{
		Domain: "example.com", Path: "/", Name: "sid", Value: "v", HostOnly: true,
	}})
	c.capture = func() profileState { return c.captureState(runOptions{Zoom: "100"}, nil) }
	if err := c.Create(nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer c.Close()
	if err := c.ClearCookies(); err != nil {
		t.Fatalf("clear cookies: %v", err)
	}
	if got := c.hostSess.SnapshotCookies(); len(got) != 0 {
		t.Fatalf("live cookies = %+v", got)
	}
	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	st, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(st.Cookies.Cookies) != 0 {
		t.Fatalf("saved cookies = %+v", st.Cookies)
	}
	if err := c.Delete(); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if c.State() != frontend.ProfileOff {
		t.Fatalf("state = %v", c.State())
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("profile file still exists")
	}
	if err := c.SaveNow(); !errors.Is(err, errNoProfile) {
		t.Fatalf("save after delete = %v", err)
	}
}

func TestProfileControllerClearStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.bin")
	c := newProfileController(path)
	c.browser = engine.NewBrowserContext()
	origin := protocol.Origin{Scheme: "https", Host: "example.com"}
	if err := c.browser.Storage().View(engine.StorageLocal, 0, origin).Set("k", "v"); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	c.capture = func() profileState { return c.captureState(runOptions{Zoom: "100"}, nil) }
	if err := c.Create(nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer c.Close()
	if err := c.ClearStorage(); err != nil {
		t.Fatalf("clear storage: %v", err)
	}
	if _, ok := c.browser.Storage().View(engine.StorageLocal, 0, origin).Get("k"); ok {
		t.Fatal("live localStorage survived the clear")
	}
	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	st, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(st.Storage.Origins) != 0 {
		t.Fatalf("saved storage = %+v", st.Storage)
	}
}

func TestMCPProfileCreatesOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp-profile.bin")
	c, err := prepareMCPProfile(path)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	defer c.Close()
	c.hostSess = host.NewSession()
	c.browser = engine.NewBrowserContext()
	c.hostSess.RestoreCookies([]host.StoredCookie{{
		Domain: "example.com", Path: "/", Name: "sid", Value: "v", HostOnly: true,
	}})
	origin := protocol.Origin{Scheme: "https", Host: "example.com"}
	if err := c.browser.Storage().View(engine.StorageLocal, 0, origin).Set("token", "abc"); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	if _, err := c.SaveMCPProfile(); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Kind() != profile.KindUnprotected {
		t.Fatalf("kind = %v, want unprotected", loaded.Kind())
	}
	st, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(st.Cookies.Cookies) != 1 || st.Cookies.Cookies[0].Name != "sid" {
		t.Fatalf("cookies = %+v", st.Cookies)
	}
	if len(st.Storage.Origins) != 1 || st.Storage.Origins[0].Data["token"] != "abc" {
		t.Fatalf("storage = %+v", st.Storage)
	}
	c.Close()
	loadedCtrl, err := prepareMCPProfile(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	defer loadedCtrl.Close()
	loadedCtrl.hostSess = host.NewSession()
	loadedCtrl.browser = engine.NewBrowserContext()
	loadedCtrl.restoreStores()
	if got := loadedCtrl.hostSess.SnapshotCookies(); len(got) != 1 || got[0].Name != "sid" {
		t.Fatalf("restored cookies = %+v", got)
	}
	if got, ok := loadedCtrl.browser.Storage().View(engine.StorageLocal, 0, origin).Get("token"); !ok || got != "abc" {
		t.Fatalf("restored storage = %q, %v", got, ok)
	}
}

func TestMCPProfileRejectsProtected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "protected.bin")
	if _, err := profile.Create(path, profile.NewPayload(), []byte("secret123")); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := prepareMCPProfile(path); err == nil {
		t.Fatal("protected MCP profile was accepted")
	}
}

func TestMCPProfileRejectsDefaultPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	def, ok := profile.SystemDefaultPath()
	if !ok {
		t.Skip("no default profile path on this platform")
	}
	if _, err := prepareMCPProfile(def); err == nil {
		t.Fatal("default profile path was accepted for MCP")
	}
}

func TestMCPProfileSavePreservesOtherSections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.bin")
	payload := profile.NewPayload()
	if err := payload.Set("tabs", 1, storedTabs{Tabs: []storedTab{{URL: "https://example.com/"}}}); err != nil {
		t.Fatalf("set tabs: %v", err)
	}
	if _, err := profile.Create(path, payload, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	c, err := prepareMCPProfile(path)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	defer c.Close()
	c.hostSess = host.NewSession()
	c.browser = engine.NewBrowserContext()
	if _, err := c.SaveMCPProfile(); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := profile.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	st, err := readProfileState(loaded.Payload())
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(st.Tabs.Tabs) != 1 || st.Tabs.Tabs[0].URL != "https://example.com/" {
		t.Fatalf("tabs = %+v, want preserved", st.Tabs)
	}
}

func TestProfileViewPrefsRoundTrip(t *testing.T) {
	prefs := protocol.DefaultViewPrefs &^ (protocol.ViewPrefFixed | protocol.ViewPrefDegradeImages)
	st := profileState{View: viewFromPrefs(prefs), ViewSet: true}
	o := runOptions{ViewPrefs: protocol.DefaultViewPrefs}
	applyProfileState(&o, st)
	if o.ViewPrefs != prefs {
		t.Fatalf("view prefs = %#x, want %#x", o.ViewPrefs, prefs)
	}

	loop := &frontend.SessionLoop{ViewPrefs: prefs, ViewPrefsSet: true}
	got := captureProfileState(runOptions{}, loop)
	if !got.ViewSet || got.View.prefs() != prefs {
		t.Fatalf("captured view = %+v set=%v", got.View, got.ViewSet)
	}
}

func TestApplyProfileStateWithoutViewKeepsDefaults(t *testing.T) {
	o := runOptions{ViewPrefs: protocol.DefaultViewPrefs}
	applyProfileState(&o, profileState{})
	if o.ViewPrefs != protocol.DefaultViewPrefs {
		t.Fatalf("view prefs = %#x", o.ViewPrefs)
	}
}
