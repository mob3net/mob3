package frontend

import (
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

func configTestTab() (*Tab, *recordSession) {
	s := &recordSession{}
	loop := &Tab{Session: s}
	loop.State.Page = protocol.State{FrontendChrome: true, Width: 80, Height: 24, HeaderRows: 2}
	return loop, s
}

func configTestState() protocol.ConfigState {
	return protocol.ConfigState{Values: []protocol.ConfigValue{
		{Field: protocol.ConfigNoJS, Value: "on"},
		{Field: protocol.ConfigNoPDF, Value: "off"},
		{Field: protocol.ConfigIgnoreBlocks, Value: "off"},
		{Field: protocol.ConfigHome, Value: "about:home"},
		{Field: protocol.ConfigMemLimit, Value: "0"},
		{Field: protocol.ConfigLayoutBudget, Value: "standard"},
		{Field: protocol.ConfigZoom, Value: "100"},
		{Field: protocol.ConfigTextScale, Value: "auto"},
		{Field: protocol.ConfigUserAgent, Value: "MOB3"},
		{Field: protocol.ConfigSearch, Value: "https://search.example/?q=%s"},
		{Field: protocol.ConfigCerts, Value: "system"},
		{Field: protocol.ConfigNoUnicode, Value: "off"},
		{Field: protocol.ConfigDark, Value: "off"},
	}}
}

func TestConfigOverlayLoadsAndChangesValues(t *testing.T) {
	loop, s := configTestTab()
	loop.configOverlay.start(loop)
	if !loop.configOverlay.isOpen() {
		t.Fatal("settings window did not open")
	}
	if len(s.cmds) != 2 ||
		s.cmds[0].Body != (protocol.App{Action: protocol.AppFrontendOverlay, Arg: 1}) ||
		s.cmds[1].Body != (protocol.Config{Action: protocol.ConfigGet}) {
		t.Fatalf("open commands = %#v", s.cmds)
	}
	if !loop.configView.Loading || len(loop.configView.Rows) != len(configDefinitions) {
		t.Fatalf("initial view = %+v", loop.configView)
	}

	loop.applyEvent(protocol.Event{Body: configTestState()})
	if loop.configView.Loading || loop.configView.Rows[0].Value != "off" {
		t.Fatalf("loaded view = %+v", loop.configView)
	}
	if got := loop.configView.Rows[14].Value; got != "standard" {
		t.Fatalf("layout budget row = %q", got)
	}
	if got := loop.configView.Rows[1].Value; got != "on" {
		t.Fatalf("PDF row = %q", got)
	}
	if got := loop.configView.Rows[7].Value; got != "on" {
		t.Fatalf("Unicode row = %q", got)
	}
	if got := loop.configView.Rows[8].Value; got != "off" {
		t.Fatalf("Dark mode row = %q", got)
	}
	if got := loop.configView.Rows[0].Label; got != "JavaScript*" {
		t.Fatalf("saved label = %q", got)
	}
	if got := loop.configView.Rows[10].Label; got != "Toolbar*" {
		t.Fatalf("toolbar label = %q", got)
	}
	if got := loop.configView.Rows[11].Label; got != "Keys*" {
		t.Fatalf("keys label = %q", got)
	}
	if got := loop.configView.Rows[14].Label; got != "Layout budget" {
		t.Fatalf("session-only label = %q", got)
	}

	s.cmds = nil
	loop.handleShellKey(" ")
	if len(s.cmds) != 1 || s.cmds[0].Body != (protocol.Config{Action: protocol.ConfigSet, Field: protocol.ConfigNoJS, Value: "off"}) {
		t.Fatalf("javascript toggle = %#v", s.cmds)
	}
	if got := loop.configView.Rows[0].Value; got != "on" {
		t.Fatalf("javascript row = %q", got)
	}

	for i := 0; i < 14; i++ {
		loop.handleShellKey("down")
	}
	s.cmds = nil
	loop.handleShellKey(" ")
	if len(s.cmds) != 1 || s.cmds[0].Body != (protocol.Config{Action: protocol.ConfigSet, Field: protocol.ConfigLayoutBudget, Value: "high"}) {
		t.Fatalf("layout change = %#v", s.cmds)
	}
	if got := loop.configView.Rows[14].Value; got != "high" {
		t.Fatalf("layout row = %q", got)
	}
}

func TestConfigKeysEditorAppliesDocument(t *testing.T) {
	SetKeymap(nil, "")
	defer SetKeymap(nil, "")
	loop, _ := configTestTab()
	loop.configOverlay.start(loop)
	loop.applyEvent(protocol.Event{Body: configTestState()})
	index := -1
	for i, def := range configDefinitions {
		if def.field == protocol.ConfigKeys {
			index = i
		}
	}
	if index < 0 {
		t.Fatal("Keys row is missing")
	}
	loop.configIndex = index
	loop.KeysJSON = `{"version":1,"name":"Mine","bindings":{"browser.config":"x"}}`
	var applied keymap.Parsed
	var raw string
	loop.KeysChanged = func(parsed keymap.Parsed, text string) {
		applied, raw = parsed, text
		SetKeymap(parsed.Map, parsed.Document.Name)
	}
	loop.handleShellKey("enter")
	if loop.configOverlay.editor == nil || loop.configOverlay.editor.target != editorKeys {
		t.Fatal("Keys editor did not open")
	}
	if !strings.Contains(string(loop.configOverlay.editor.runes), `"browser.config"`) {
		t.Fatalf("editor text = %q", string(loop.configOverlay.editor.runes))
	}
	loop.handleShellKey("esc")
	if loop.configOverlay.editor != nil {
		t.Fatal("valid keymap did not leave the editor")
	}
	if raw != loop.KeysJSON {
		t.Fatalf("applied raw = %q", raw)
	}
	if action, ok := applied.Map.Lookup("x"); !ok || action != keymap.ActionConfig {
		t.Fatalf("x = %q, %v", action, ok)
	}
	if currentKeymapName() != "Mine" {
		t.Fatalf("keymap name = %q", currentKeymapName())
	}

	loop.configIndex = index
	loop.handleShellKey("enter")
	loop.configOverlay.editor.runes = []rune(`{"version":2}`)
	loop.configOverlay.editor.cursor = len(loop.configOverlay.editor.runes)
	loop.handleShellKey("esc")
	if loop.configOverlay.editor == nil {
		t.Fatal("invalid keymap closed the editor")
	}
	if loop.configOverlay.editor.err == "" {
		t.Fatal("invalid keymap did not set an error")
	}
}

func TestConfigThemeEditorAppliesValidJSON(t *testing.T) {
	loop, _ := configTestTab()
	loop.configOverlay.start(loop)
	loop.applyEvent(protocol.Event{Body: configTestState()})
	for i := 0; i < 9; i++ {
		loop.handleShellKey("down")
	}
	if got := loop.configView.Rows[9].Label; got != "Theme*" {
		t.Fatalf("theme row = %q", got)
	}
	loop.handleShellKey("enter")
	if loop.configOverlay.editor == nil || !loop.configView.Editor {
		t.Fatal("theme editor did not open")
	}

	var applied theme.Theme
	loop.ThemeChanged = func(t theme.Theme, raw string) {
		applied = t
	}
	raw := `{"version":1,"name":"Test","colors":{"page.bg":"#010203"}}`
	loop.handleShellKey("ctrl-a")
	for _, r := range raw {
		loop.handleShellKey(string(r))
	}
	if string(loop.configOverlay.editor.runes) != raw {
		t.Fatalf("editor text = %q", string(loop.configOverlay.editor.runes))
	}
	if applied.Name != "" {
		t.Fatalf("theme applied before Esc: %+v", applied)
	}
	loop.handleShellKey("esc")
	if loop.configOverlay.editor != nil {
		t.Fatal("valid theme did not leave the editor")
	}
	if loop.configView.EditorErr != "" {
		t.Fatalf("theme error = %q", loop.configView.EditorErr)
	}
	if applied.Name != "Test" || applied.Palette.Engine.PageBG != (protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true}) {
		t.Fatalf("applied theme = %+v", applied)
	}

	loop.configOverlay.openThemeEditor(loop)
	loop.configOverlay.editor.runes = []rune(`{"version":1,"colors":{`)
	loop.configOverlay.editor.cursor = len(loop.configOverlay.editor.runes)
	loop.handleShellKey("esc")
	if loop.configOverlay.editor == nil {
		t.Fatal("invalid theme closed the editor")
	}
	if loop.configOverlay.editor.err == "" {
		t.Fatal("invalid JSON did not set an error")
	}
}

func TestSessionLoopThemeBroadcast(t *testing.T) {
	defer SetTheme(theme.DefaultTheme(), "")
	first, second := &recordSession{}, &recordSession{}
	a := &Tab{Session: first}
	b := &Tab{Session: second}
	loop := &SessionLoop{Tabs: []*Tab{a, b}}
	var updated theme.Theme
	loop.ThemeUpdated = func(t theme.Theme, raw string) { updated = t }
	palette := theme.Default()
	palette.Chrome.HeaderBG = rgb(1, 2, 3)
	raw := `{"version":1,"colors":{"chrome.header.bg":"#010203"}}`
	loop.noteTheme(theme.Theme{Version: 1, Name: "Test", Palette: palette}, raw)

	if loop.ThemeJSON != raw || loop.Theme.Name != "Test" || updated.Name != "Test" {
		t.Fatalf("loop theme = %+v json=%q updated=%+v", loop.Theme, loop.ThemeJSON, updated)
	}
	for i, session := range []*recordSession{first, second} {
		if len(session.cmds) != 1 {
			t.Fatalf("tab %d commands = %#v", i, session.cmds)
		}
		cfg, ok := session.cmds[0].Body.(protocol.Config)
		if !ok || cfg.Field != protocol.ConfigTheme || cfg.Value != raw {
			t.Fatalf("tab %d config = %#v", i, session.cmds[0].Body)
		}
	}
}

func TestConfigOverlayTextEdit(t *testing.T) {
	loop, s := configTestTab()
	loop.configOverlay.start(loop)
	loop.applyEvent(protocol.Event{Body: configTestState()})
	for i := 0; i < 2; i++ {
		loop.handleShellKey("down")
	}
	s.cmds = nil
	loop.handleShellKey("enter")
	if !loop.configEditing || loop.configEditValue != "about:home" || !loop.configEditAll {
		t.Fatalf("edit state = %v %q %v", loop.configEditing, loop.configEditValue, loop.configEditAll)
	}
	loop.handleShellKey("x")
	if loop.configEditValue != "x" {
		t.Fatalf("typed value = %q", loop.configEditValue)
	}
	loop.handleShellKey("enter")
	if loop.configEditing {
		t.Fatal("edit did not commit")
	}
	if len(s.cmds) != 1 || s.cmds[0].Body != (protocol.Config{Action: protocol.ConfigSet, Field: protocol.ConfigHome, Value: "x"}) {
		t.Fatalf("home edit = %#v", s.cmds)
	}

	// Esc cancels an edit without sending anything.
	s.cmds = nil
	loop.handleShellKey("enter")
	loop.handleShellKey("y")
	loop.handleShellKey("esc")
	if loop.configEditing || len(s.cmds) != 0 {
		t.Fatalf("esc edit = editing:%v cmds:%#v", loop.configEditing, s.cmds)
	}
	if !loop.configOverlay.isOpen() {
		t.Fatal("Esc during an edit closed the window")
	}
}

func TestConfigNoUnicodeSyncsChrome(t *testing.T) {
	defer SetNoUnicode(false)
	loop, _ := configTestTab()
	loop.configOverlay.start(loop)
	state := configTestState()
	for i := range state.Values {
		if state.Values[i].Field == protocol.ConfigNoUnicode {
			state.Values[i].Value = "on"
		}
	}
	loop.applyEvent(protocol.Event{Body: state})
	if !loop.State.Page.NoUnicode {
		t.Fatal("config state did not update the page chrome state")
	}
	layout := LayoutChrome(loop.State.Page)
	var header strings.Builder
	for _, cell := range layout.Header {
		if cell.R != 0 {
			header.WriteRune(cell.R)
		}
	}
	if !strings.Contains(header.String(), "< Back") {
		t.Fatalf("chrome was not redrawn as ASCII: %q", header.String())
	}
}

func TestConfigNoUnicodeIsBrowserWide(t *testing.T) {
	first, firstSession := configTestTab()
	second := &Tab{Session: &recordSession{}}
	loop := &SessionLoop{Tabs: []*Tab{first, second}, Active: first}
	defer SetNoUnicode(false)
	loop.noteSetting(protocol.ConfigNoUnicode, "on")
	if !noUnicodeEnabled() || !first.State.Page.NoUnicode || !second.State.Page.NoUnicode {
		t.Fatalf("ASCII state not applied to every tab")
	}
	for _, session := range []*recordSession{firstSession, second.Session.(*recordSession)} {
		found := false
		for _, cmd := range session.cmds {
			if cfg, ok := cmd.Body.(protocol.Config); ok &&
				cfg.Action == protocol.ConfigSet && cfg.Field == protocol.ConfigNoUnicode && cfg.Value == "on" {
				found = true
			}
		}
		if !found {
			t.Fatalf("tab did not receive the browser-wide ASCII setting: %+v", session.cmds)
		}
	}
}

func TestConfigOverlayShowsRejectedValue(t *testing.T) {
	loop, _ := configTestTab()
	loop.configOverlay.start(loop)
	state := configTestState()
	state.Err = "Certificate source not changed: system or embedded"
	loop.applyEvent(protocol.Event{Body: state})
	if !strings.Contains(loop.configView.Err, "system or embedded") {
		t.Fatalf("error = %q", loop.configView.Err)
	}
	state.Err = ""
	loop.applyEvent(protocol.Event{Body: state})
	if loop.configView.Err != "" {
		t.Fatalf("stale error = %q", loop.configView.Err)
	}
}

func TestConfigMouseThemeRowOpensEditor(t *testing.T) {
	loop, _ := configTestTab()
	loop.configOverlay.start(loop)
	loop.applyEvent(protocol.Event{Body: configTestState()})
	layout := LayoutConfig(loop.State.Page, &loop.configView)
	if len(layout.Rects) <= 9 {
		t.Fatalf("layout rows = %d", len(layout.Rects))
	}
	row := layout.Rects[9]
	loop.handleChromeMouse(MouseEvent{X: row.X + 1, Y: row.Y + 1, Press: true})
	if loop.configOverlay.editor == nil || !loop.configView.Editor {
		t.Fatal("clicking Theme did not open the editor")
	}
}

func TestConfigOverlayMouseRowsAndClose(t *testing.T) {
	loop, s := configTestTab()
	loop.configOverlay.start(loop)
	loop.applyEvent(protocol.Event{Body: configTestState()})
	layout := LayoutConfig(loop.State.Page, &loop.configView)
	if layout.BoxW <= 0 || len(layout.Rects) != len(configDefinitions) {
		t.Fatalf("layout = %+v", layout)
	}
	s.cmds = nil
	row := layout.Rects[1]
	loop.handleChromeMouse(MouseEvent{X: row.X + 1, Y: row.Y + 1, Press: true})
	if loop.configIndex != 1 {
		t.Fatalf("clicked row = %d", loop.configIndex)
	}
	if len(s.cmds) != 1 || s.cmds[0].Body != (protocol.Config{Action: protocol.ConfigSet, Field: protocol.ConfigNoPDF, Value: "on"}) {
		t.Fatalf("row click = %#v", s.cmds)
	}

	loop.handleChromeMouse(MouseEvent{X: 1, Y: 1, Press: true})
	if loop.configOverlay.isOpen() {
		t.Fatal("backdrop click did not close settings")
	}
	if len(s.cmds) != 2 || s.cmds[1].Body != (protocol.App{Action: protocol.AppFrontendOverlay, Arg: 0}) {
		t.Fatalf("close commands = %#v", s.cmds)
	}
}

func TestConfigWindowTitle(t *testing.T) {
	layout := LayoutConfig(chromeState(), &ConfigView{Rows: []ConfigRowView{{Label: "JavaScript", Value: "on"}}})
	if layout.Title != "Config" {
		t.Fatalf("title = %q", layout.Title)
	}
}

func TestNavigateAboutConfigNoLongerOpensSettings(t *testing.T) {
	loop, s := configTestTab()
	loop.navigate("about:config")
	if loop.configOverlay.isOpen() {
		t.Fatal("about:config should not open the Config window")
	}
	found := false
	for _, cmd := range s.cmds {
		if nav, ok := cmd.Body.(protocol.Navigate); ok && nav.URL == "about:config" {
			found = true
		}
	}
	if !found {
		t.Fatalf("about:config was not navigated normally: %#v", s.cmds)
	}
}

func TestConfigThemeEditorPasteAppliesOnEsc(t *testing.T) {
	loop, _ := configTestTab()
	loop.configOverlay.start(loop)
	loop.applyEvent(protocol.Event{Body: configTestState()})
	loop.configOverlay.openThemeEditor(loop)
	var applied theme.Theme
	loop.ThemeChanged = func(t theme.Theme, raw string) { applied = t }
	raw := "{\n  \"version\": 1,\n  \"name\": \"Paste\",\n  \"colors\": {\"page.bg\": \"#010203\"}\n}"
	loop.handleShellKey("ctrl-a")
	if _, err := loop.handleInput("paste:" + raw); err != nil {
		t.Fatal(err)
	}
	if got := string(loop.configOverlay.editor.runes); got != raw {
		t.Fatalf("pasted text = %q", got)
	}
	if applied.Name != "" {
		t.Fatal("paste applied before Esc")
	}
	loop.handleShellKey("esc")
	if applied.Name != "Paste" {
		t.Fatalf("applied theme = %+v", applied)
	}
}
