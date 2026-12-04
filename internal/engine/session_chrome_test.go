package engine

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

func TestTextScaleCanBeDisabled(t *testing.T) {
	t.Setenv("TERM", "xterm-kitty")
	t.Setenv("KITTY_WINDOW_ID", "1")
	b := newTestSession(40, 10)
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.Page = &Page{URL: mustParse(t, "https://example.com"), Root: ParseHTML(`<h1>big</h1>`)}
	b.NoBigText = true
	b.rebuild()
	if b.BigText {
		t.Fatal("scaled text was not disabled")
	}
	b.NoBigText = false
	b.rebuild()
	if !b.BigText {
		t.Fatal("scaled text should be enabled in kitty by default")
	}
}

func TestJSErrorFooterLabel(t *testing.T) {
	b := newTestSession(200, 10)
	b.color = true
	b.usage = procUsage{rss: 18 << 20}
	if strings.Contains(b.footerRight(140), "Error") {
		t.Fatal("error label shown without a JS error")
	}
	b.logJS("error", "TypeError: boom")
	if !b.jsErr {
		t.Fatal("JS error was not recorded")
	}
	right := b.footerRight(140)
	if !strings.Contains(right, "JavaScript:Err") {
		t.Fatalf("footer right = %q", right)
	}
	if strings.Contains(right, "JS: Error") {
		t.Fatalf("separate error hint still present: %q", right)
	}
	for _, want := range []string{"Graphics:none", "Reader:off", "MEM 18MB"} {
		if !strings.Contains(right, want) {
			t.Fatalf("footer right missing %q: %q", want, right)
		}
	}
	if strings.Index(right, "JavaScript:Err") > strings.Index(right, "Reader:off") {
		t.Fatalf("JS state is not before reader state: %q", right)
	}
	if strings.Index(right, "Reader:off") > strings.Index(right, "MEM") {
		t.Fatalf("reader state is not before memory: %q", right)
	}

}

func TestFooterRightCollapsesLeftToRight(t *testing.T) {
	b := newTestSession(160, 10)
	b.usage = procUsage{rss: 18 << 20}
	full := b.footerRight(100)
	for _, want := range []string{"JavaScript:on", "Graphics:none", "Dark:off", "Reader:off", "MEM 18MB"} {
		if !strings.Contains(full, want) {
			t.Fatalf("wide footer missing %q: %q", want, full)
		}
	}
	cases := []struct {
		width int
		want  string
		gone  []string
	}{
		{60, "Graphics:none", []string{"MEM 18MB"}},
		{40, "JavaScript:on", []string{"Dark:off", "Reader:off", "MEM 18MB"}},
		{25, "Graphics:none", []string{"JavaScript:on", "Dark:off", "Reader:off", "MEM 18MB"}},
		{20, "Graphics:none", []string{"JavaScript:on", "Dark:off", "Reader:off", "MEM 18MB"}},
		{10, "", []string{"Graphics:none", "JavaScript:on", "Dark:off", "Reader:off", "MEM 18MB"}},
	}
	for _, tc := range cases {
		got := b.footerRight(tc.width)
		if tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("footerRight(%d) = %q, want %q kept", tc.width, got, tc.want)
		}
		for _, gone := range tc.gone {
			if strings.Contains(got, gone) {
				t.Errorf("footerRight(%d) = %q, still has %q", tc.width, got, gone)
			}
		}
	}
}

func TestFooterRightKeepsGraphicsBlocks(t *testing.T) {
	b := newTestSession(160, 10)
	b.usage = procUsage{rss: 18 << 20}
	b.loader = newTestLoader()
	b.loader.NoImages = false
	b.graphicsMode = GraphicsBlocks
	// At this width the old left-to-right drop removed the two characters
	// longer "Graphics:blocks" while keeping "Graphics:none".
	got := b.footerRight(65)
	if !strings.Contains(got, "Graphics:blocks") {
		t.Fatalf("footerRight(65) = %q, want the blocks label", got)
	}
	if strings.Contains(got, "MEM 18MB") {
		t.Fatalf("footerRight(65) = %q, want memory dropped first", got)
	}
}

func TestStateCarriesGraphicsMenuState(t *testing.T) {
	b := newTestSession(80, 10)
	b.graphicsMode = GraphicsKitty
	b.graphicsModes = []GraphicsMode{GraphicsKitty, GraphicsSixel, GraphicsBlocks, GraphicsNone}
	st := b.stateMessage()
	if st.GraphicsMode != GraphicsKitty {
		t.Fatalf("graphics mode = %v", st.GraphicsMode)
	}
	want := uint8(1<<GraphicsKitty | 1<<GraphicsSixel | 1<<GraphicsBlocks | 1<<GraphicsNone)
	if st.GraphicsAvailable != want {
		t.Fatalf("graphics available = %08b, want %08b", st.GraphicsAvailable, want)
	}
}

func TestFooterGraphicsLabelsShareWidth(t *testing.T) {
	b := newTestSession(160, 10)
	b.loader = newTestLoader()
	modes := []struct {
		mode GraphicsMode
		caps protocol.Capabilities
		load bool
		want string
	}{
		{GraphicsNone, 0, false, "Graphics:none  "},
		{GraphicsKitty, protocol.CapKittyGraphics, true, "Graphics:kitty "},
		{GraphicsBlocks, 0, true, "Graphics:blocks"},
		{GraphicsITerm, protocol.CapITermGraphics, true, "Graphics:iterm "},
		{GraphicsSixel, protocol.CapSixelGraphics, true, "Graphics:sixel "},
	}
	for _, tc := range modes {
		b.graphicsMode = tc.mode
		b.caps = tc.caps
		b.loader.NoImages = !tc.load
		label := b.graphicsFooterText()
		if label != tc.want {
			t.Errorf("mode %v label = %q, want %q", tc.mode, label, tc.want)
		}
		if got := textwidth.StringWidth(label); got != len("Graphics:blocks") {
			t.Errorf("mode %v width = %d, want %d", tc.mode, got, len("Graphics:blocks"))
		}
	}
}

func TestFooterModeLabelsShareWidth(t *testing.T) {
	b := newTestSession(160, 10)
	check := func(name string, got string, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
		if width := textwidth.StringWidth(got); width != textwidth.StringWidth(want) {
			t.Errorf("%s width = %d, want %d", name, width, textwidth.StringWidth(want))
		}
	}
	b.NoJS = false
	b.jsErr = false
	check("JavaScript:on", b.jsStatusText(), "JavaScript:on ")
	b.NoJS = true
	check("JavaScript:off", b.jsStatusText(), "JavaScript:off")
	b.jsErr = true
	check("JavaScript:error", b.jsStatusText(), "JavaScript:Err")

	b.Dark = false
	check("Dark:off", b.darkStatusText(), "Dark:off")
	b.Dark = true
	check("Dark:on", b.darkStatusText(), "Dark:on ")

	b.Reader = false
	check("Reader:off", b.readerStatusText(), "Reader:off")
	b.Reader = true
	check("Reader:on", b.readerStatusText(), "Reader:on ")
}

func TestFooterRightDoesNotShrinkForLongLeftText(t *testing.T) {
	b := newTestSession(100, 10)
	right := b.footerRight(100/2 - 7)
	if right == "" {
		t.Fatal("no right footer state")
	}
	b.status = strings.Repeat("long status ", 30)
	if got := b.footerModel().right; got != right {
		t.Fatalf("long footer collapsed the right state: %q, want %q", got, right)
	}
}

func TestFooterShowsJSAndGraphicsState(t *testing.T) {
	b := newTestSession(120, 10)
	right := b.footerRight(120)
	if !strings.Contains(right, "JavaScript:on") || !strings.Contains(right, "Graphics:none") {
		t.Fatalf("footer right = %q", right)
	}
	b.loader.NoImages = false
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	if got := b.footerRight(120); !strings.Contains(got, "Graphics:kitty") {
		t.Fatalf("resolved graphics footer = %q", got)
	}
	b.NoJS = true
	if got := b.footerRight(120); !strings.Contains(got, "JavaScript:off") {
		t.Fatalf("JavaScript-off footer = %q", got)
	}
}

func TestJSConsoleDoesNotUseFooterText(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		console.log("noise");
		console.warn("warning");
		console.error("boom");
	`)
	b := newTestSession(80, 10)
	b.startJS(page)
	if b.status != "" {
		t.Fatalf("console output set footer status: %q", b.status)
	}
	if !b.jsErr {
		t.Fatal("console.error did not set the footer hint")
	}
}

func TestJSReportErrorUsesFooterHint(t *testing.T) {
	b := newTestSession(80, 10)
	b.status = "keep me"
	j := newJSRuntime(b, nil)
	j.ReportError(errors.New("boom"))
	if b.status != "keep me" {
		t.Fatalf("status = %q", b.status)
	}
	if !b.jsErr {
		t.Fatal("reportError did not set the footer hint")
	}
	if len(b.jsLog) == 0 || !strings.Contains(b.jsLog[0], "boom") {
		t.Fatalf("log = %v", b.jsLog)
	}
}

func TestProcUsageFooterRoundsMemory(t *testing.T) {
	u := procUsage{rss: 18<<20 + 256<<10}
	if got, want := u.footer(), "MEM 18MB"; got != want {
		t.Fatalf("footer = %q, want %q", got, want)
	}
	u.rss = 18<<20 + 600<<10
	if got, want := u.footer(), "MEM 19MB"; got != want {
		t.Fatalf("footer = %q, want %q", got, want)
	}
}

func TestCycleGraphicsModes(t *testing.T) {
	b := newTestSession(80, 20)
	b.CellW, b.CellH = 8, 16
	b.graphicsModes = []GraphicsMode{GraphicsKitty, GraphicsBlocks, GraphicsNone}
	b.graphicsMode = GraphicsKitty
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	if b.loader != nil {
		b.loader.NoImages = false
	}

	b.cycleGraphics()
	if b.graphicsMode != GraphicsBlocks || b.nativeGraphicsEnabled() {
		t.Fatalf("after full graphics: mode=%v native=%v", b.graphicsMode, b.nativeGraphicsEnabled())
	}
	if b.loader != nil && b.loader.NoImages {
		t.Fatal("blocks mode should keep image loading enabled")
	}

	b.cycleGraphics()
	if b.graphicsMode != GraphicsNone || b.nativeGraphicsEnabled() {
		t.Fatalf("after blocks: mode=%v native=%v", b.graphicsMode, b.nativeGraphicsEnabled())
	}
	if b.loader != nil && !b.loader.NoImages {
		t.Fatal("none mode should disable image loading")
	}

	b.cycleGraphics()
	if b.graphicsMode != GraphicsKitty || !b.nativeGraphicsEnabled() {
		t.Fatalf("after none: mode=%v native=%v", b.graphicsMode, b.nativeGraphicsEnabled())
	}
	if b.loader != nil && b.loader.NoImages {
		t.Fatal("full graphics should enable image loading")
	}
}

func TestGraphicsCycleLeavesStatusAlone(t *testing.T) {
	b := newTestSession(80, 20)
	b.CellW, b.CellH = 8, 16
	b.graphicsModes = []GraphicsMode{GraphicsKitty, GraphicsBlocks, GraphicsNone}
	b.graphicsMode = GraphicsKitty
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.status = "keep this"
	b.cycleGraphics()
	if b.status != "keep this" {
		t.Fatalf("graphics cycle replaced status with %q", b.status)
	}
}

func TestGraphicsModeChangeRebuildsWithoutReload(t *testing.T) {
	b := newTestSession(80, 20)
	b.CellW, b.CellH = 8, 16
	u := mustParse(t, "https://example.com/")
	doc := ParseHTML(`<html><body><p>before</p><img alt="pic" src="pic.png"><p>after</p></body></html>`)
	for _, img := range doc.FindAll(func(n *Node) bool { return n.Tag == "img" }) {
		img.Img = image.NewRGBA(image.Rect(0, 0, 160, 80))
		img.ImgSrc = "pic.png"
	}
	b.loader = newTestLoader()
	b.loader.NoImages = false
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.graphicsModes = []GraphicsMode{GraphicsKitty, GraphicsBlocks, GraphicsNone}
	b.graphicsMode = GraphicsKitty
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.rebuild()
	page := b.Page
	seq := b.LoadSeq
	hasImage := func() bool {
		for _, f := range b.Layout.Frags {
			if f.Kind == FragImage {
				return true
			}
		}
		return false
	}
	if !hasImage() {
		t.Fatal("initial layout has no image fragment")
	}

	b.cycleGraphics() // native -> blocks
	if b.Page != page || b.LoadSeq != seq {
		t.Fatal("changing to blocks reloaded the page")
	}
	if b.nativeGraphicsEnabled() || !hasImage() {
		t.Fatalf("blocks mode native=%v image=%v", b.nativeGraphicsEnabled(), hasImage())
	}

	b.cycleGraphics() // blocks -> none
	if b.Page != page || b.LoadSeq != seq {
		t.Fatal("changing to none reloaded the page")
	}
	if !b.loader.NoImages {
		t.Fatal("none mode should disable image loading")
	}
	if hasImage() {
		t.Fatal("none mode still laid out an image fragment")
	}

	b.cycleGraphics() // none -> native
	if b.Page != page || b.LoadSeq != seq {
		t.Fatal("changing back to native graphics reloaded the page")
	}
	if !hasImage() {
		t.Fatal("image fragment did not return after enabling graphics")
	}
	if !b.inlineImagesEnabled() {
		t.Fatal("native image placement did not return")
	}
}

func TestModalDisablesScaledText(t *testing.T) {
	t.Setenv("TERM", "xterm-kitty")
	t.Setenv("KITTY_WINDOW_ID", "1")
	b := newTestSession(40, 10)
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.Page = &Page{URL: mustParse(t, "https://example.com"), Root: ParseHTML(`<h1>big</h1><p>text</p>`)}
	b.rebuild()
	if !b.BigText {
		t.Fatal("scaled text should be enabled in kitty by default")
	}
	b.selectMenu = &selectMenuDialog{}
	drawQuiet(b)
	if b.BigText {
		t.Fatal("scaled text stayed on while a modal was open")
	}
	b.selectMenu = nil
	drawQuiet(b)
	if !b.BigText {
		t.Fatal("scaled text did not return after the modal closed")
	}

	b.frontendOverlay = true
	drawQuiet(b)
	if b.BigText {
		t.Fatal("scaled text stayed on under a front-end overlay")
	}
	b.frontendOverlay = false
	drawQuiet(b)
	if !b.BigText {
		t.Fatal("scaled text did not return after the front-end overlay closed")
	}
}

func TestFrontendOverlayPaintsBlocks(t *testing.T) {
	t.Setenv("TERM", "xterm-kitty")
	t.Setenv("KITTY_WINDOW_ID", "1")
	b := newTestSession(40, 20)
	b.CellW, b.CellH = 8, 16
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.loader = newTestLoader()
	b.loader.NoImages = false
	u := mustParse(t, "https://example.com/")
	doc := ParseHTML(`<html><body><h1>big heading</h1><img alt="pic" src="pic.png"></body></html>`)
	for _, n := range doc.FindAll(func(n *Node) bool { return n.Tag == "img" }) {
		img := image.NewRGBA(image.Rect(0, 0, 160, 80))
		for i := range img.Pix {
			img.Pix[i] = 0xff
		}
		n.Img = img
		n.ImgSrc = "pic.png"
	}
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	drawQuiet(b)
	if !b.BigText {
		t.Fatal("scaled text should be enabled before the overlay opens")
	}
	if hasBlockImage(b.contentGrid) {
		t.Fatal("native images should not be painted as blocks")
	}

	if _, err := b.handleAppAction(protocol.App{Action: protocol.AppFrontendOverlay, Arg: 1}); err != nil {
		t.Fatal(err)
	}
	drawQuiet(b)
	if b.BigText {
		t.Fatal("scaled text stayed on under the front-end overlay")
	}
	if !hasBlockImage(b.contentGrid) {
		t.Fatal("images were not painted as half-block art under the overlay")
	}

	if _, err := b.handleAppAction(protocol.App{Action: protocol.AppFrontendOverlay, Arg: 0}); err != nil {
		t.Fatal(err)
	}
	drawQuiet(b)
	if !b.BigText {
		t.Fatal("scaled text did not return after the overlay closed")
	}
	if hasBlockImage(b.contentGrid) {
		t.Fatal("native images did not return after the overlay closed")
	}
}

func hasBlockImage(g *Grid) bool {
	if g == nil {
		return false
	}
	for i := range g.Cells {
		if g.Cells[i].Img {
			return true
		}
	}
	return false
}

func TestZoomBadgeShows(t *testing.T) {
	b := newTestSession(80, 10)
	SetZoom(1.5)
	defer SetZoom(1)
	b.Zoom = 1.5
	if got, want := b.zoomBadge(), " 150% "; got != want {
		t.Fatalf("zoom badge = %q, want %q", got, want)
	}
	if got := b.stateMessage().ZoomLabel; got != " 150% " {
		t.Fatalf("state zoom label = %q", got)
	}
	if got := b.stateMessage().ZoomPercent; got != 150 {
		t.Fatalf("state zoom percent = %d", got)
	}
}

func TestKeyboardCaretKeepsImageAsBlocks(t *testing.T) {
	u := mustParse(t, "https://example.com/pic")
	doc := ParseHTML(`<html><body><p style="margin:0">intro</p><img src="/pic.png"></body></html>`)
	if n := doc.FindFirst("img"); n != nil {
		img := image.NewRGBA(image.Rect(0, 0, 40, 20))
		for i := range img.Pix {
			img.Pix[i] = 0xff
		}
		n.Img = img
		n.ImgSrc = "/pic.png"
	}
	b := newTestSession(40, 20)
	b.loader = newTestLoader()
	b.loader.NoImages = false
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.emitFrames = true
	b.frontendChrome = true
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.graphicsModes = []GraphicsMode{GraphicsKitty, GraphicsBlocks, GraphicsNone}
	b.setGraphicsMode(GraphicsKitty)
	b.rebuild()
	b.draw()
	if len(b.frameBuf.Placements) == 0 {
		t.Fatal("no native placement before the caret moved")
	}

	cell, ok := CellPos{}, false
	for _, f := range b.Layout.Frags {
		if f.Kind == FragImage && f.Img != nil {
			cell, ok = CellPos{X: f.X, Y: f.Y}, true
			break
		}
	}
	if !ok {
		t.Fatal("layout has no image fragment")
	}
	b.Selection = Selection{Caret: cell, Mode: SelectionCaret}
	b.draw()
	if len(b.frameBuf.Placements) != 0 {
		t.Fatalf("image under the caret produced %d native placements", len(b.frameBuf.Placements))
	}
	if !hasBlockImage(b.contentGrid) {
		t.Fatal("image under the caret was not painted as half blocks")
	}

	b.Selection.Clear()
	b.draw()
	if len(b.frameBuf.Placements) == 0 {
		t.Fatal("native placement did not return after leaving caret mode")
	}
}

func TestKeyboardCaretKeepsBigTextNormalSize(t *testing.T) {
	b := newTestSession(40, 20)
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.graphicsModes = []GraphicsMode{GraphicsKitty, GraphicsBlocks, GraphicsNone}
	b.setGraphicsMode(GraphicsKitty)
	u := mustParse(t, "https://example.com/big")
	b.Page = &Page{URL: u, Base: u, Root: ParseHTML(`<html><body><h1 style="margin:0;line-height:1">Heading</h1></body></html>`)}
	b.URL = u
	b.rebuild()
	b.draw()
	if !b.BigText {
		t.Fatal("scaled text should be enabled")
	}
	if len(b.contentGrid.Runs) == 0 {
		t.Fatal("no scaled run before the caret moved")
	}

	cell, ok := CellPos{}, false
	for _, f := range b.Layout.Frags {
		if f.Kind == FragText && f.Text != "" {
			cell, ok = CellPos{X: f.X, Y: f.Y}, true
			break
		}
	}
	if !ok {
		t.Fatal("layout has no text fragment")
	}
	b.Selection = Selection{Caret: cell, Mode: SelectionCaret}
	b.draw()
	if len(b.contentGrid.Runs) != 0 {
		t.Fatalf("scaled run remained under the caret")
	}

	b.Selection.Clear()
	b.draw()
	if len(b.contentGrid.Runs) == 0 {
		t.Fatal("scaled run did not return after leaving caret mode")
	}
}

func TestGraphicsDowngradeAndRepaintPlacements(t *testing.T) {
	u := mustParse(t, "https://example.com/pic")
	doc := ParseHTML(`<html><body><p>intro</p><img src="/pic.png"></body></html>`)
	if n := doc.FindFirst("img"); n != nil {
		n.Img = image.NewRGBA(image.Rect(0, 0, 40, 20))
		n.ImgSrc = "/pic.png"
	}
	b := newTestSession(80, 20)
	b.loader = newTestLoader()
	b.loader.NoImages = false
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.emitFrames = true
	b.frontendChrome = true
	b.caps |= protocol.CapKittyGraphics | protocol.CapKittyText
	b.graphicsModes = []GraphicsMode{GraphicsKitty, GraphicsBlocks, GraphicsNone}
	b.setGraphicsMode(GraphicsKitty)
	b.draw()
	if len(b.frameBuf.Placements) == 0 {
		t.Fatal("no native placements in kitty mode")
	}
	b.setGraphicsMode(GraphicsBlocks)
	b.draw()
	if len(b.frameBuf.Placements) != 0 {
		t.Fatal("native placements survived blocks mode")
	}
	b.setGraphicsMode(GraphicsKitty)
	b.draw()
	if len(b.frameBuf.Placements) == 0 {
		t.Fatal("native placements did not return after re-enabling kitty")
	}
}
