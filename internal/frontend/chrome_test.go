package frontend

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

func chromeState() protocol.State {
	return protocol.State{
		Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true,
		URL: "https://example.com/", Title: "Example", Loading: false,
		FooterLeft: " Ready", FooterRight: "Graphics:blocks   JavaScript:on   Reader:off   MEM 42MB",
		FooterLevel: protocol.FooterNormal, ZoomLabel: " 100% ",
	}
}

func TestLayoutChromeHeaderAndFooter(t *testing.T) {
	st := chromeState()
	layout := LayoutChrome(st)
	if len(layout.Header) != st.Width*st.HeaderRows {
		t.Fatalf("header cells = %d", len(layout.Header))
	}
	if len(layout.Footer) != st.Width {
		t.Fatalf("footer cells = %d", len(layout.Footer))
	}
	var header, footer strings.Builder
	for _, c := range layout.Header {
		if c.R != 0 {
			header.WriteRune(c.R)
		}
	}
	for _, c := range layout.Footer {
		if c.R != 0 {
			footer.WriteRune(c.R)
		}
	}
	for _, want := range []string{"Example", "example.com", "100%"} {
		if !strings.Contains(header.String(), want) {
			t.Errorf("header %q does not contain %q", header.String(), want)
		}
	}
	if strings.Contains(header.String(), "History") {
		t.Errorf("header %q still shows a History button", header.String())
	}
	if strings.Contains(header.String(), "Help") {
		t.Errorf("header %q still shows the full Help label", header.String())
	}
	for _, hit := range layout.Hits {
		if hit.Kind != ChromeHitHelp {
			continue
		}
		cell := layout.Header[hit.Y*st.Width+hit.X+1]
		if cell.R != '?' || cell.Attrs&protocol.AttrUnderline == 0 {
			t.Errorf("help button %q is not an underlined ?", string(cell.R))
		}
	}
	for _, want := range []string{"Ready", "Graphics:blocks", ">_"} {
		if !strings.Contains(footer.String(), want) {
			t.Errorf("footer %q does not contain %q", footer.String(), want)
		}
	}
}

func TestChromeURLInsecureMark(t *testing.T) {
	cases := []struct {
		name, url, mark, scheme string
	}{
		{"http", "http://example.com/", "!", "http://"},
		{"uppercase", "HTTP://example.com/", "!", "HTTP://"},
		{"https", "https://example.com/", "", ""},
		{"about", "about:home", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := chromeState()
			st.URL = tc.url
			layout := LayoutChrome(st)
			row := layout.Header[st.Width : 2*st.Width]
			var text strings.Builder
			for _, c := range row {
				if c.R != 0 {
					text.WriteRune(c.R)
				}
			}
			want := " " + tc.mark
			if tc.mark != "" {
				want += " "
			}
			want += tc.scheme
			if !strings.HasPrefix(text.String(), want) {
				t.Fatalf("URL row = %q, want prefix %q", text.String(), want)
			}
			if tc.mark == "" {
				for x, c := range row {
					if c.FG == colHeaderRed {
						t.Fatalf("unmarked URL has a red cell at %d: %+v", x, c)
					}
				}
				return
			}
			if row[1].R != '!' || row[1].FG != colHeaderRed {
				t.Fatalf("marker cell = %+v, want a red !", row[1])
			}
			schemeX := 1 + textwidth.StringWidth(tc.mark) + 1
			for i, r := range []rune(tc.scheme) {
				c := row[schemeX+i]
				if c.R != r || c.FG != colHeaderRed || c.Attrs&protocol.AttrBold == 0 {
					t.Fatalf("scheme cell %d = %+v, want %q", i, c, r)
				}
			}
			bodyX := schemeX + textwidth.StringWidth(tc.scheme)
			if body := row[bodyX]; body.R != 'e' || body.FG != colHeaderFG || body.Attrs&protocol.AttrBold != 0 {
				t.Fatalf("URL body cell = %+v, want the base colour", body)
			}
		})
	}
}

func TestChromeURLInsecureMarkNarrowField(t *testing.T) {
	st := chromeState()
	st.Width = 15
	st.URL = "http://example.com/"
	layout := LayoutChrome(st)
	row := layout.Header[st.Width : 2*st.Width]
	fieldW := st.Width - textwidth.StringWidth(st.ZoomLabel)
	for x, c := range row {
		if c.FG == colHeaderRed && x >= fieldW {
			t.Fatalf("warning colour leaked into the zoom badge at %d: %+v", x, c)
		}
		if x >= fieldW && c.BG != colButtonBG {
			t.Fatalf("zoom badge cell %d was overdrawn: %+v", x, c)
		}
	}
	if row[1].R != '!' || row[1].FG != colHeaderRed {
		t.Fatalf("narrow field lost the red marker: %+v", row[1])
	}
}

func TestFooterStatePartsHandlePadding(t *testing.T) {
	text := "Graphics:none    JavaScript:on    Reader:on    MEM 18MB"
	parts := footerStateParts(text)
	var got []string
	for _, part := range parts {
		got = append(got, part.text)
	}
	want := []string{"Graphics:none", "JavaScript:on", "Reader:on", "MEM 18MB"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("parts = %v, want %v", got, want)
	}
	if parts[1].start != strings.Index(text, "JavaScript:") {
		t.Fatalf("JavaScript offset = %d", parts[1].start)
	}
}

func TestProfileChromeLabel(t *testing.T) {
	st := chromeState()
	layout := LayoutChrome(st)
	var hit ChromeHit
	found := false
	for _, h := range layout.Hits {
		if h.Kind == ChromeHitProfile {
			hit, found = h, true
			break
		}
	}
	if !found {
		t.Fatal("profile action missing")
	}
	if want := textwidth.StringWidth(" Profile "); hit.W != want {
		t.Fatalf("wide profile width = %d, want %d", hit.W, want)
	}
	idx := hit.Y*layout.Width + hit.X + 1
	if idx >= len(layout.Header) {
		t.Fatal("profile label outside the header")
	}
	if cell := layout.Header[idx]; cell.R != 'P' || cell.Attrs&protocol.AttrUnderline == 0 {
		t.Fatalf("mnemonic cell = %q attrs %d", cell.R, cell.Attrs)
	}

	st.Width = 60
	layout = LayoutChrome(st)
	found = false
	for _, h := range layout.Hits {
		if h.Kind == ChromeHitProfile {
			hit, found = h, true
			break
		}
	}
	if !found {
		t.Fatal("narrow profile action missing")
	}
	if want := textwidth.StringWidth(" P "); hit.W != want {
		t.Fatalf("narrow profile width = %d, want %d", hit.W, want)
	}
}

func TestProfileColor(t *testing.T) {
	if got := profileColor(ProfileUnprotected); got != colHeaderBlue {
		t.Fatalf("unprotected = %+v", got)
	}
	if got := profileColor(ProfileUnlocked); got != colHeaderGreen {
		t.Fatalf("unlocked = %+v", got)
	}
	if got := profileColor(ProfileLocked); got != colHeaderRed {
		t.Fatalf("locked = %+v", got)
	}
	if got := profileColor(ProfileUnavailable); got != colHeaderRed {
		t.Fatalf("unavailable = %+v", got)
	}
	if got := profileColor(ProfileBusy); got != colHeaderAmber {
		t.Fatalf("busy = %+v", got)
	}
	if got := profileColor(ProfileOff); got != colHeaderGray {
		t.Fatalf("off = %+v", got)
	}
}

func TestConfigChromeLabel(t *testing.T) {
	st := chromeState()
	layout := LayoutChrome(st)
	var hit ChromeHit
	found := false
	for _, h := range layout.Hits {
		if h.Kind == ChromeHitConfig {
			hit, found = h, true
			break
		}
	}
	if !found {
		t.Fatal("config action missing")
	}
	if want := textwidth.StringWidth(" Config "); hit.W != want {
		t.Fatalf("wide config width = %d, want %d", hit.W, want)
	}
	idx := hit.Y*layout.Width + hit.X + 1
	if idx >= len(layout.Header) {
		t.Fatal("config label outside the header")
	}
	if cell := layout.Header[idx]; cell.R != 'C' || cell.Attrs&protocol.AttrUnderline == 0 {
		t.Fatalf("config mnemonic = %q attrs %d", cell.R, cell.Attrs)
	}

	st.Width = 60
	layout = LayoutChrome(st)
	found = false
	for _, h := range layout.Hits {
		if h.Kind == ChromeHitConfig {
			hit, found = h, true
			break
		}
	}
	if !found {
		t.Fatal("narrow config action missing")
	}
	if want := textwidth.StringWidth(" C "); hit.W != want {
		t.Fatalf("narrow config width = %d, want %d", hit.W, want)
	}
}

func TestHeaderActionOrder(t *testing.T) {
	layout := LayoutChrome(chromeState())
	var help, config, profile ChromeHit
	for _, h := range layout.Hits {
		switch h.Kind {
		case ChromeHitHelp:
			help = h
		case ChromeHitConfig:
			config = h
		case ChromeHitProfile:
			profile = h
		}
	}
	if help.W == 0 || config.W == 0 || profile.W == 0 {
		t.Fatal("missing header action")
	}
	if !(help.X < config.X && config.X < profile.X) {
		t.Fatalf("order help=%d config=%d profile=%d", help.X, config.X, profile.X)
	}
	if profile.X+profile.W != layout.Width {
		t.Fatalf("profile ends at %d, want %d", profile.X+profile.W, layout.Width)
	}
}

func TestLayoutChromeHits(t *testing.T) {
	hits := LayoutChrome(chromeState()).Hits
	want := []ChromeHitKind{ChromeHitBack, ChromeHitForward, ChromeHitReload, ChromeHitHome, ChromeHitURL, ChromeHitZoom, ChromeHitGraphics, ChromeHitJS, ChromeHitReader, ChromeHitConsole, ChromeHitProfile}
	seen := map[ChromeHitKind]bool{}
	for _, h := range hits {
		seen[h.Kind] = true
	}
	for _, kind := range want {
		if !seen[kind] {
			t.Errorf("missing chrome hit %v", kind)
		}
	}
}

type recordSession struct{ cmds []protocol.Command }

func (s *recordSession) Send(c protocol.Command) error { s.cmds = append(s.cmds, c); return nil }
func (s *recordSession) Events() <-chan protocol.Event { return nil }
func (s *recordSession) Abort()                        {}
func (s *recordSession) Close() error                  { return nil }

func TestHandleChromeMouseSendsHeaderActions(t *testing.T) {
	cases := []struct {
		name string
		kind ChromeHitKind
		body any
	}{
		{"reload", ChromeHitReload, protocol.App{Action: protocol.AppReload}},
	}
	st := chromeState()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &recordSession{}
			loop := &Tab{Session: s}
			loop.State.Page = st
			var hit ChromeHit
			for _, h := range LayoutChrome(st).Hits {
				if h.Kind == tc.kind {
					hit = h
					break
				}
			}
			if hit.W == 0 {
				t.Fatalf("no hit %v", tc.kind)
			}
			if !loop.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
				t.Fatalf("hit %v was not consumed", tc.kind)
			}
			if len(s.cmds) != 1 {
				t.Fatalf("commands = %d, want 1", len(s.cmds))
			}
			if s.cmds[0].Body != tc.body {
				t.Fatalf("command = %#v, want %#v", s.cmds[0].Body, tc.body)
			}
		})
	}
}

func TestChromeConsoleIconOpensConsole(t *testing.T) {
	s := &recordSession{}
	loop := &Tab{Session: s}
	loop.State.Page = chromeState()
	var hit ChromeHit
	for _, h := range LayoutChrome(loop.State.Page).Hits {
		if h.Kind == ChromeHitConsole {
			hit = h
			break
		}
	}
	if hit.W == 0 {
		t.Fatal("no console hit")
	}
	if !loop.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
		t.Fatal("console hit not consumed")
	}
	if !loop.consoleActive {
		t.Fatal("console did not open")
	}
	if len(s.cmds) != 2 {
		t.Fatalf("commands = %d, want open and window", len(s.cmds))
	}
	if a, ok := s.cmds[0].Body.(protocol.ConsoleAction); !ok || a.Op != protocol.ConsoleOpen {
		t.Fatalf("first command = %#v", s.cmds[0].Body)
	}
	if a, ok := s.cmds[1].Body.(protocol.ConsoleAction); !ok || a.Op != protocol.ConsoleWindow {
		t.Fatalf("second command = %#v", s.cmds[1].Body)
	}
	s.cmds = nil
	loop.applyEvent(protocol.Event{Body: protocol.ConsoleView{
		Width: 80, Height: 24, Pane: consolePaneLogs,
		Tabs: []string{" JS logs ", " Requests ", " Storage ", " HTML ", " Tools "},
	}})
	if !loop.handleChromeMouse(MouseEvent{X: 80, Y: 1, Press: true}) {
		t.Fatal("console close hit not consumed")
	}
	if loop.consoleActive {
		t.Fatal("console did not close")
	}
	if len(s.cmds) != 1 {
		t.Fatalf("close commands = %d, want 1", len(s.cmds))
	}
	if a, ok := s.cmds[0].Body.(protocol.ConsoleAction); !ok || a.Op != protocol.ConsoleClose {
		t.Fatalf("close command = %#v", s.cmds[0].Body)
	}
}

func TestChromeBackSendsHistoryRestore(t *testing.T) {
	s := &recordSession{}
	loop := &Tab{Session: s}
	loop.State.Page = chromeState()
	loop.history = []historyEntry{{id: 1, url: "https://example.com/a"}, {id: 2, url: "https://example.com/b"}}
	loop.historyIndex = 1
	var hit ChromeHit
	for _, h := range LayoutChrome(loop.State.Page).Hits {
		if h.Kind == ChromeHitBack {
			hit = h
			break
		}
	}
	if hit.W == 0 {
		t.Fatal("no back hit")
	}
	if !loop.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
		t.Fatal("back hit was not consumed")
	}
	want := protocol.Restore{EntryID: 1, URL: "https://example.com/a"}
	if len(s.cmds) != 1 || s.cmds[0].Body != want {
		t.Fatalf("commands = %#v, want %#v", s.cmds, want)
	}
}

func TestChromeURLHitStartsPrompt(t *testing.T) {
	s := &recordSession{}
	loop := &Tab{Session: s}
	loop.State.Page = chromeState()
	var hit ChromeHit
	for _, h := range LayoutChrome(loop.State.Page).Hits {
		if h.Kind == ChromeHitURL {
			hit = h
			break
		}
	}
	if hit.W == 0 {
		t.Fatal("no URL hit")
	}
	if !loop.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
		t.Fatal("URL click not consumed")
	}
	if !loop.promptActive || loop.promptText != loop.State.Page.URL {
		t.Fatalf("prompt = %v %q", loop.promptActive, loop.promptText)
	}
	if len(s.cmds) != 0 {
		t.Fatalf("commands = %#v", s.cmds)
	}
}

func TestHandleChromeMouseLeavesContentAndPromptAlone(t *testing.T) {
	st := chromeState()
	st.PromptActive = true
	s := &recordSession{}
	loop := &Tab{Session: s}
	loop.State.Page = st
	if loop.handleChromeMouse(MouseEvent{X: 1, Y: 1, Press: true}) {
		t.Fatal("prompt header mouse was consumed")
	}
	st.PromptActive = false
	st.FrontendChrome = false
	loop.State.Page = st
	if loop.handleChromeMouse(MouseEvent{X: 1, Y: 1, Press: true}) {
		t.Fatal("non-frontend chrome mouse was consumed")
	}
	loop.State.Page = chromeState()
	if loop.handleChromeMouse(MouseEvent{X: 10, Y: 10, Press: true}) {
		t.Fatal("content mouse was consumed")
	}
}

func TestPresenterComposesFrontendChrome(t *testing.T) {
	var out bytes.Buffer
	p := NewPresenter(&out, false)
	st := protocol.State{
		Width: 20, Height: 3, HeaderRows: 1, FrontendChrome: true,
		URL: "x", FooterLeft: " Ready", FooterRight: "MEM 1MB",
	}
	p.SetState(st)
	content := protocol.Frame{W: 20, H: 1, Cells: make([]protocol.Cell, 20)}
	for i := range content.Cells {
		content.Cells[i].R = 'p'
	}
	if err := p.Present(content, 0, false); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"Ready", "MEM 1MB", "pppp"} {
		if !strings.Contains(got, want) {
			t.Errorf("presented output %q does not contain %q", got, want)
		}
	}
	if strings.Index(got, "Ready") < strings.Index(got, "pppp") {
		t.Error("footer was not composed below the content")
	}
}

func TestDrawScrollBarFrame(t *testing.T) {
	f := protocol.Frame{W: 20, H: 10, Cells: make([]protocol.Cell, 200)}
	for i := range f.Cells {
		f.Cells[i].R = 'x'
	}
	DrawScrollBarFrame(&f, protocol.State{FrontendChrome: true, MaxScroll: 100, Scroll: 50})
	thumb := rgb(0x7a, 0x8a, 0x9a)
	track := rgb(0xdd, 0xe3, 0xea)
	foundThumb, foundTrack := false, false
	for y := 0; y < f.H; y++ {
		c := f.Cells[y*f.W+f.W-1]
		if c.R != ' ' {
			t.Fatalf("scrollbar row %d kept glyph %q", y, c.R)
		}
		switch c.BG {
		case thumb:
			foundThumb = true
		case track:
			foundTrack = true
		default:
			t.Fatalf("scrollbar row %d has background %+v", y, c.BG)
		}
	}
	if !foundThumb || !foundTrack {
		t.Fatalf("thumb=%v track=%v", foundThumb, foundTrack)
	}
}

func TestFindBarLayout(t *testing.T) {
	st := chromeState()
	st.FindActive = true
	st.FindText = "alpha"
	st.FindCursor = 5
	st.FindCurrent = 1
	st.FindTotal = 2
	layout := LayoutChrome(st)
	var footer strings.Builder
	for _, c := range layout.Footer {
		if c.R != 0 {
			footer.WriteRune(c.R)
		}
	}
	for _, want := range []string{"Find:", "alpha", "1/2"} {
		if !strings.Contains(footer.String(), want) {
			t.Errorf("find bar %q does not contain %q", footer.String(), want)
		}
	}
}

func TestChromeZoomHitStartsMenu(t *testing.T) {
	s := &recordSession{}
	loop := &Tab{Session: s}
	loop.State.Page = chromeState()
	var hit ChromeHit
	for _, h := range LayoutChrome(loop.State.Page).Hits {
		if h.Kind == ChromeHitZoom {
			hit = h
			break
		}
	}
	if hit.W == 0 {
		t.Fatal("no zoom hit")
	}
	if !loop.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
		t.Fatal("zoom click not consumed")
	}
	if loop.menuKind != protocol.MenuZoom {
		t.Fatalf("menu = %v", loop.menuKind)
	}
}

func TestGraphicsFooterClickOpensMenu(t *testing.T) {
	st := chromeState()
	st.GraphicsMode = protocol.GraphicsBlocks
	st.GraphicsAvailable = 1<<protocol.GraphicsSixel | 1<<protocol.GraphicsBlocks | 1<<protocol.GraphicsNone
	tab := &Tab{Session: &recordSession{}}
	tab.State.Page = st
	for _, hit := range LayoutChrome(st).Hits {
		if hit.Kind != ChromeHitGraphics {
			continue
		}
		if !tab.handleChromeMouse(MouseEvent{X: hit.X + 1, Y: hit.Y + 1, Press: true}) {
			t.Fatal("graphics hit was not consumed")
		}
		if !tab.menuOverlay.isOpen() || tab.menuOverlay.menuKind != protocol.MenuGraphics {
			t.Fatalf("graphics click opened menu %v", tab.menuOverlay.menuKind)
		}
		return
	}
	t.Fatal("missing graphics hit")
}

func TestGraphicsMenuLayoutAndActivation(t *testing.T) {
	st := chromeState()
	st.Menu = protocol.MenuGraphics
	st.GraphicsMode = protocol.GraphicsSixel
	st.GraphicsAvailable = 1<<protocol.GraphicsKitty | 1<<protocol.GraphicsSixel |
		1<<protocol.GraphicsBlocks | 1<<protocol.GraphicsNone
	st.MenuIndex = 1
	layout := LayoutMenu(st)
	want := []string{"kitty", "sixel", "blocks", "none"}
	if len(layout.Rows) != len(want) {
		t.Fatalf("rows = %d, want %d", len(layout.Rows), len(want))
	}
	for i, label := range want {
		if layout.Rows[i].Label != label {
			t.Fatalf("row %d label = %q, want %q", i, layout.Rows[i].Label, label)
		}
		wantMarker := "  "
		if i == 1 {
			wantMarker = "● "
		}
		if layout.Rows[i].Marker != wantMarker {
			t.Fatalf("row %d marker = %q, want %q", i, layout.Rows[i].Marker, wantMarker)
		}
	}
	if !layout.Rows[1].On || layout.Active != 1 {
		t.Fatalf("active row = %d, row = %+v", layout.Active, layout.Rows[1])
	}

	base := chromeState()
	base.GraphicsMode = protocol.GraphicsSixel
	base.GraphicsAvailable = st.GraphicsAvailable
	tab := &Tab{Session: &recordSession{}}
	tab.State.Page = base
	var got GraphicsMode
	tab.Actions.SetGraphics = func(mode GraphicsMode) { got = mode }
	tab.menuOverlay.start(tab, protocol.MenuGraphics)
	tab.menuOverlay.menuIndex = 1
	if handled, _ := tab.menuOverlay.handleKey(tab, "enter"); !handled {
		t.Fatal("enter was not handled")
	}
	if got != protocol.GraphicsSixel {
		t.Fatalf("selected graphics = %v, want sixel", got)
	}
	if tab.menuOverlay.isOpen() {
		t.Fatal("menu stayed open after activation")
	}
}

func TestMenuLayoutAndDraw(t *testing.T) {
	st := chromeState()
	st.Menu = protocol.MenuView
	st.MenuIndex = 0
	st.ViewFlags = protocol.ViewFlagFixed | protocol.ViewFlagSticky
	layout := LayoutMenu(st)
	if len(layout.Rows) != 4 || layout.BoxW <= 0 {
		t.Fatalf("layout = %+v", layout)
	}
	if layout.Rows[0].Marker != "☑ " || layout.Rows[2].Marker != "☐ " || layout.Rows[3].Marker != "☑ " {
		t.Fatalf("markers = %q %q %q", layout.Rows[0].Marker, layout.Rows[2].Marker, layout.Rows[3].Marker)
	}
	c := newCanvas(st.Width, st.Height)
	DrawMenu(c, st)
	var text strings.Builder
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	for _, want := range []string{"View options", "Fixed elements", "Background images", "Degrade images under text", "Space toggle"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("menu %q does not contain %q", text.String(), want)
		}
	}
}

func modalColorBrightness(c protocol.Color) int {
	return int(c.R) + int(c.G) + int(c.B)
}

func TestModalWindowsFollowDarkMode(t *testing.T) {
	menuState := chromeState()
	menuState.Menu = protocol.MenuView
	menuState.MenuIndex = 1
	menuState.ViewFlags = protocol.ViewFlagFixed | protocol.ViewFlagSticky
	selectView := &SelectView{Options: []string{"One", "Two", "Three"}, Selected: 1, Index: 1}
	configView := &ConfigView{Rows: []ConfigRowView{
		{Label: "JavaScript", Value: "on"},
		{Label: "Zoom", Value: "100%"},
	}, Index: 1}
	profileView := &ProfileView{Rows: []profileRow{{Label: "Save now"}, {Label: "Clear history"}}, Index: 1}
	historyView := &historyView{
		entries: []historyEntry{{url: "https://example.com/one"}, {url: "https://example.com/two"}},
		current: -1, index: 1,
	}
	bookmarkListView := &bookmarkView{
		Mode:    bookmarkList,
		Entries: []Bookmark{{URL: "https://example.com/one", Title: "One"}, {URL: "https://example.com/two", Title: "Two"}},
		Index:   1,
	}
	bookmarkEdit := &bookmarkView{
		Mode: bookmarkEdit, URL: "https://example.com/one", Title: "One",
	}
	alert := &DialogView{Kind: protocol.DialogAlert, Text: "Hello"}
	download := &DownloadView{Name: "f.bin", Command: "curl -L -o 'f.bin' -- 'https://example.com/f.bin'"}
	notice := &NoticeView{Title: "Notice", Message: "Body text"}

	cases := []struct {
		name string
		draw func(*chromeCanvas, protocol.State) (int, int, int, int)
	}{
		{"menu", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawMenu(c, st)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"select", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawSelect(c, st, selectView)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"config", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawConfig(c, st, configView)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"profile", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawProfile(c, st, profileView)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"history", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawHistory(c, st, historyView)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"bookmarks", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawBookmarks(c, st, bookmarkListView)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"bookmark edit", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawBookmarks(c, st, bookmarkEdit)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"dialog", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawDialog(c, st, alert)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"download", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawDownload(c, st, download)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
		{"notice", func(c *chromeCanvas, st protocol.State) (int, int, int, int) {
			l := DrawNotice(c, st, notice)
			return l.BoxX, l.BoxY, l.BoxW, l.BoxH
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			light := menuState
			lc := newCanvas(light.Width, light.Height)
			lx, ly, lw, lh := tc.draw(lc, light)
			if lw <= 0 || lh <= 0 {
				t.Fatalf("light layout = %d,%d %dx%d", lx, ly, lw, lh)
			}
			dark := light
			dark.Flags |= protocol.StateDark
			dc := newCanvas(dark.Width, dark.Height)
			dx, dy, dw, dh := tc.draw(dc, dark)
			if dw != lw || dh != lh {
				t.Fatalf("layout changed with dark mode: light %dx%d dark %dx%d", lw, lh, dw, dh)
			}
			lightBody := lc.cells[(ly+2)*lc.w+lx+2]
			darkBody := dc.cells[(dy+2)*dc.w+dx+2]
			if modalColorBrightness(darkBody.BG) > 200 {
				t.Fatalf("dark body BG = %+v, want a dark surface", darkBody.BG)
			}
			if modalColorBrightness(lightBody.BG) < 700 {
				t.Fatalf("light body BG = %+v, want a light surface", lightBody.BG)
			}
			if modalColorBrightness(darkBody.FG) < 400 {
				t.Fatalf("dark body FG = %+v, want light text", darkBody.FG)
			}
			if modalColorBrightness(dc.cells[0].BG) > 100 {
				t.Fatalf("dark backdrop BG = %+v, want a near-black backdrop", dc.cells[0].BG)
			}
			if modalColorBrightness(lc.cells[0].BG) < 500 {
				t.Fatalf("light backdrop BG = %+v, want the light backdrop", lc.cells[0].BG)
			}
		})
	}
}

func TestConfigEditFieldUsesDarkSurface(t *testing.T) {
	st := chromeState()
	st.Flags |= protocol.StateDark
	view := &ConfigView{
		Rows:      []ConfigRowView{{Label: "Home", Value: "about:blank"}},
		Index:     0,
		Editing:   true,
		EditValue: "about:blank",
	}
	c := newCanvas(st.Width, st.Height)
	layout := DrawConfig(c, st, view)
	field := c.cells[(layout.BoxY+2)*c.w+layout.ValueX+2]
	if modalColorBrightness(field.BG) > 200 {
		t.Fatalf("dark input BG = %+v, want a dark surface", field.BG)
	}
}

func TestDialogLayoutAndDraw(t *testing.T) {
	st := chromeState()
	d := &DialogView{Kind: protocol.DialogPrompt, Text: "name?", Value: "alice", Cursor: 5, SelectAll: true}
	layout := LayoutDialog(st, d)
	if layout.BoxW <= 0 || layout.BoxH <= 0 {
		t.Fatalf("layout = %+v", layout)
	}
	c := newCanvas(st.Width, st.Height)
	DrawDialog(c, st, d)
	var text strings.Builder
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	for _, want := range []string{"JavaScript prompt", "name?", "alice", "Enter: OK"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("dialog %q does not contain %q", text.String(), want)
		}
	}
}

func TestSelectLayoutAndDraw(t *testing.T) {
	st := chromeState()
	view := &SelectView{ID: 1, Options: []string{"One", "Two", "Three"}, Selected: 1, Index: 1}
	layout := LayoutSelect(st, view)
	if len(layout.Rows) != 3 || layout.Rows[1].Marker != "✓ " {
		t.Fatalf("layout = %+v", layout)
	}
	c := newCanvas(st.Width, st.Height)
	DrawSelect(c, st, view)
	var text strings.Builder
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	for _, want := range []string{"Select an option", "One", "Two", "Three"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("select %q does not contain %q", text.String(), want)
		}
	}
}

func TestLayoutChromeNoUnicode(t *testing.T) {
	st := chromeState()
	st.NoUnicode = true
	st.DownloadVisible = true
	st.DownloadCount = 2
	layout := LayoutChrome(st)
	var header, footer strings.Builder
	for _, c := range layout.Header {
		if c.R != 0 {
			header.WriteRune(c.R)
		}
	}
	for _, c := range layout.Footer {
		if c.R != 0 {
			footer.WriteRune(c.R)
		}
	}
	for _, want := range []string{"< Back", "v2"} {
		if !strings.Contains(header.String(), want) {
			t.Errorf("ASCII header %q does not contain %q", header.String(), want)
		}
	}
	if strings.ContainsAny(header.String()+footer.String(), "←→↑↓⟳⌂×☑☐◉○·↓") {
		t.Fatalf("ASCII chrome still has Unicode glyphs: %q", header.String()+footer.String())
	}
}

func TestSelectNoUnicodeMarkers(t *testing.T) {
	st := chromeState()
	st.NoUnicode = true
	view := &SelectView{Options: []string{"One", "Two", "Three"}, Selected: 1, Index: 1}
	layout := LayoutSelect(st, view)
	c := newCanvas(st.Width, st.Height)
	c.noUnicode = true
	DrawSelect(c, st, view)
	var text strings.Builder
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	for _, want := range []string{">", "*"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("ASCII select %q does not contain %q", text.String(), want)
		}
	}
	if strings.ContainsAny(text.String(), "›✓●↑↓·") {
		t.Fatalf("ASCII select still has Unicode: %q", text.String())
	}
	if layout.BoxW <= 0 {
		t.Fatal("select layout is empty")
	}
}

func TestDownloadHeaderBadge(t *testing.T) {
	st := chromeState()
	st.DownloadCount = 2
	st.DownloadVisible = true
	out := LayoutChrome(st)
	found := false
	for _, hit := range out.Hits {
		if hit.Kind == ChromeHitDownloads {
			found = true
			if hit.W != len([]rune(downloadBadge(2))) {
				t.Fatalf("download hit width = %d", hit.W)
			}
			cell := out.Header[hit.Y*st.Width+hit.X+1]
			if cell.FG != colHeaderGreen {
				t.Fatalf("active badge colour = %+v, want green", cell.FG)
			}
		}
	}
	if !found {
		t.Fatal("download header hit missing")
	}
	if got := downloadBadge(0); got != " ↓ " {
		t.Fatalf("zero badge = %q", got)
	}
	if got := downloadBadge(120); got != " ↓99+ " {
		t.Fatalf("capped badge = %q", got)
	}

	st = chromeState()
	st.DownloadVisible = true
	out = LayoutChrome(st)
	found = false
	for _, hit := range out.Hits {
		if hit.Kind != ChromeHitDownloads {
			continue
		}
		found = true
		cell := out.Header[hit.Y*st.Width+hit.X+1]
		if cell.FG != colHeaderFG {
			t.Fatalf("idle badge colour = %+v, want header foreground", cell.FG)
		}
	}
	if !found {
		t.Fatal("idle download badge is missing after the first download")
	}
}

func TestDownloadAndNoticeLayout(t *testing.T) {
	st := chromeState()
	d := &DownloadView{Name: "f.bin", Command: "curl -L -o 'f.bin' -- 'https://example.com/f.bin'"}
	layout := downloadLayout(st, d)
	if layout.BoxW <= 0 {
		t.Fatal("download layout is empty")
	}
	c := newCanvas(st.Width, st.Height)
	DrawDownload(c, st, d)
	var text strings.Builder
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	for _, want := range []string{"Download f.bin", "curl -L", "copy curl command"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("download %q does not contain %q", text.String(), want)
		}
	}

	n := &NoticeView{Title: "Notice", Message: "Body text"}
	c = newCanvas(st.Width, st.Height)
	DrawNotice(c, st, n)
	text.Reset()
	for _, cell := range c.cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	for _, want := range []string{"Notice", "Body text", "Enter / Esc"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("notice %q does not contain %q", text.String(), want)
		}
	}
}

func TestApplyHintsStylesMatchingLetters(t *testing.T) {
	f := protocol.Frame{W: 10, H: 3, Cells: make([]protocol.Cell, 30)}
	for i := range f.Cells {
		f.Cells[i].R = 'x'
	}
	ApplyHints(&f, &HintView{Prefix: "", Items: []protocol.HintItem{
		{Label: "d", Chars: []protocol.HintChar{{R: 'D', X: 2, Y: 1}}},
	}}, true)
	c := f.Cells[1*10+2]
	if c.R != 'D' || c.BG != rgb(0xff, 0xd7, 0x00) || c.Attrs&protocol.AttrUnderline == 0 {
		t.Fatalf("hint cell = %+v", c)
	}
}

func TestApplyDismissHintsUseRed(t *testing.T) {
	f := protocol.Frame{W: 10, H: 3, Cells: make([]protocol.Cell, 30)}
	for i := range f.Cells {
		f.Cells[i].R = 'x'
	}
	ApplyHints(&f, &HintView{Mode: protocol.HintDismiss, Items: []protocol.HintItem{
		{Label: "a", X: 1, Y: 1},
	}}, true)
	c := f.Cells[1*10+1]
	if c.R != 'a' || c.FG != rgb(0xff, 0xff, 0xff) || c.BG != rgb(0xc6, 0x28, 0x28) || c.Attrs&protocol.AttrUnderline == 0 {
		t.Fatalf("dismiss hint cell = %+v", c)
	}
}

func TestBuildConsoleFrame(t *testing.T) {
	v := &protocol.ConsoleView{
		Width: 80, Height: 24, Pane: 0,
		Tabs:  []string{" JS logs (1) ", " Requests (0) ", " Storage ", " HTML ", " Tools "},
		Lines: []string{"[log] hello"},
	}
	ui := ConsoleUI{
		Pane: 0, Input: "1+1", Cursor: 3, Edit: true,
		Footer: " Click/Tab/h/l: switch section · Esc: close ",
	}
	f := BuildConsoleFrame(v, ui)
	if f.W != 80 || f.H != 24 || len(f.Cells) != 80*24 {
		t.Fatalf("frame = %dx%d", f.W, f.H)
	}
	var text strings.Builder
	for _, cell := range f.Cells {
		if cell.R != 0 {
			text.WriteRune(cell.R)
		}
	}
	for _, want := range []string{"JS logs", "Requests", "[log] hello", "1+1", "Click/Tab", "×"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("console %q does not contain %q", text.String(), want)
		}
	}
	active := f.Cells[0]
	if active.BG != activePalette.Console.ActiveBG || active.FG != activePalette.Console.ActiveFG {
		t.Fatalf("active console tab colours = %+v", active)
	}
}

func TestContentBounds(t *testing.T) {
	cases := []struct {
		height, top, content int
	}{
		{1, 0, 1},
		{2, 0, 2},
		{3, 1, 1},
		{4, 1, 2},
		{5, 2, 2},
		{24, 2, 21},
		{35, 2, 32},
	}
	for _, c := range cases {
		top, content := ContentBounds(c.height)
		if top != c.top || content != c.content {
			t.Errorf("ContentBounds(%d) = %d,%d, want %d,%d", c.height, top, content, c.top, c.content)
		}
	}
}

func TestResizeCommandCarriesContentGeometry(t *testing.T) {
	loop := &SessionLoop{CellW: 8, CellH: 16}
	got := loop.resizeCommand(80, 24)
	want := protocol.Resize{Width: 80, Height: 24, ContentTop: 2, ContentHeight: 21, CellW: 8, CellH: 16}
	if got != want {
		t.Fatalf("resize command = %#v, want %#v", got, want)
	}
}

func TestChoiceCursorOnActiveRows(t *testing.T) {
	st := chromeState()
	arrow := func(c *chromeCanvas, x, y int) bool { return c.cells[y*c.w+x].R == '›' }

	st.Menu = protocol.MenuView
	st.MenuIndex = 1
	st.ViewFlags = protocol.ViewFlagFixed
	c := newCanvas(st.Width, st.Height)
	for i := range c.cells {
		c.cells[i].Flags |= protocol.CellImg
	}
	layout := DrawMenu(c, st)
	if !arrow(c, layout.BoxX+1, layout.BoxY+3) {
		t.Fatal("menu did not mark the active row")
	}
	for y := layout.BoxY; y < layout.BoxY+layout.BoxH; y++ {
		for x := layout.BoxX; x < layout.BoxX+layout.BoxW; x++ {
			if c.cells[y*c.w+x].Flags&protocol.CellImg != 0 {
				t.Fatalf("menu kept an image cell at %d,%d", x, y)
			}
		}
	}
	if arrow(c, layout.BoxX+1, layout.BoxY+2) {
		t.Fatal("menu marked an inactive row")
	}

	selectView := &SelectView{Options: []string{"One", "Two", "Three"}, Selected: 1, Index: 1}
	c = newCanvas(st.Width, st.Height)
	selectLayout := DrawSelect(c, st, selectView)
	if !arrow(c, selectLayout.BoxX+1, selectLayout.BoxY+3) {
		t.Fatal("select did not mark the active row")
	}

	configView := &ConfigView{Rows: []ConfigRowView{{Label: "JavaScript", Value: "on"}, {Label: "Zoom", Value: "100%"}}, Index: 1}
	c = newCanvas(st.Width, st.Height)
	configLayout := DrawConfig(c, st, configView)
	if !arrow(c, configLayout.BoxX+1, configLayout.BoxY+3) {
		t.Fatal("config did not mark the active row")
	}

	profileView := &ProfileView{Rows: []profileRow{{Label: "Save now"}, {Label: "Clear history"}}, Index: 0}
	c = newCanvas(st.Width, st.Height)
	profileLayout := DrawProfile(c, st, profileView)
	if !arrow(c, profileLayout.BoxX+1, profileLayout.BoxY+3) {
		t.Fatal("profile did not mark the active row")
	}
}

func TestCanvasFillClearsImageFlags(t *testing.T) {
	c := newCanvas(8, 2)
	c.cells[0] = protocol.Cell{R: 'x', Run: 2, Attrs: protocol.AttrBold, Flags: protocol.CellImg | protocol.CellSkip}
	c.fill(0, 0, 8, 1, colModalBG)
	if got := c.cells[0]; got.R != ' ' || got.Run != 0 || got.Attrs != 0 || got.Flags != 0 {
		t.Fatalf("filled image cell = %+v", got)
	}

	c.cells[c.w] = protocol.Cell{R: 'x', Run: 2, Flags: protocol.CellImg | protocol.CellSkip}
	c.put(0, 1, 'a', colModalBG, 0)
	if got := c.cells[c.w]; got.R != 'a' || got.Run != 0 || got.Flags != 0 {
		t.Fatalf("overwritten image cell = %+v", got)
	}
}
