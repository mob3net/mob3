package engine

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

func TestStartPageArtUsesTheme(t *testing.T) {
	defer SetTheme(theme.DefaultTheme())
	doc := theme.DefaultTheme()
	doc.Start = theme.StartPage{
		Align: "right",
		FG:    protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true},
		BG:    protocol.Color{R: 4, G: 5, B: 6, A: 255, Set: true},
		Art:   []string{"  /\\  ", "█ <&>"},
	}
	SetTheme(doc)

	got := startPageHTML()
	for _, want := range []string{
		`<pre class="start-art">  /\  `,
		`█ &lt;&amp;&gt;`,
		`color: #010203`,
		`background: #040506`,
		`padding-left: calc(100vw - 6ch)`,
		`text-align: left`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("start page missing %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"Getting started", "Search or enter address", "small terminal web browser"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("art page kept built-in content %q:\n%s", unwanted, got)
		}
	}
}

func startArtY(t *testing.T, align string, viewportH int) int {
	t.Helper()
	doc := theme.DefaultTheme()
	doc.Start = theme.StartPage{Align: align, Art: []string{"ART"}}
	SetTheme(doc)
	root := ParseHTML(startPageHTML())
	author := CollectStylesheets(context.Background(), nil, root, nil)
	author = append(author, ReaderRules...)
	ly := BuildLayoutViewportDeadline(root, author, 40, viewportH, false, time.Time{})
	for _, f := range ly.Frags {
		if f.Kind == FragText && strings.Contains(f.Text, "ART") {
			return f.Y
		}
	}
	t.Fatalf("art text not found for %q", align)
	return 0
}

func TestStartPageArtTransparentBackground(t *testing.T) {
	defer SetTheme(theme.DefaultTheme())
	doc := theme.DefaultTheme()
	doc.Start = theme.StartPage{Align: "center", FG: protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true}, Art: []string{"ART"}}
	SetTheme(doc)
	got := startPageHTML()
	if !strings.Contains(got, "background: transparent") {
		t.Fatalf("art background is not transparent:\n%s", got)
	}
	if !strings.Contains(got, "background: #ffffff") {
		t.Fatalf("page background missing:\n%s", got)
	}
}

func TestBuiltinPagesIgnoreTheme(t *testing.T) {
	defer SetTheme(theme.DefaultTheme())
	custom := theme.DefaultTheme()
	custom.Palette.Engine.PageBG = protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true}
	custom.Palette.Engine.PageFG = protocol.Color{R: 4, G: 5, B: 6, A: 255, Set: true}
	SetTheme(custom)

	help := HelpPageHTML("test")
	if strings.Contains(help, "#010203") {
		t.Fatal("help page used the custom theme background")
	}
	if !strings.Contains(help, "background: #ffffff") || !strings.Contains(help, "color: #1f2328") {
		t.Fatalf("help page is missing the built-in colors:\n%s", help)
	}

	root := ParseHTML(`<html><body class="builtin-page"><input></body></html>`)
	input := root.FindFirst("input")
	if input == nil || formPalette(input) != defaultEnginePalette {
		t.Fatal("built-in form controls did not use the default palette")
	}

	u, _ := url.Parse("about:home")
	page := AssembleAboutPage(context.Background(), nil, u, "", nil, 0, false)
	ly := BuildLayoutViewportDeadline(page.Root, page.Author, 40, 20, false, time.Time{})
	if ly.PageBG != defaultEnginePalette.PageBG {
		t.Fatalf("start page background = %+v", ly.PageBG)
	}
}

func TestArtOnlyStartPageUsesThemeBackground(t *testing.T) {
	defer SetTheme(theme.DefaultTheme())
	doc := theme.DefaultTheme()
	doc.Palette.Engine.PageBG = protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true}
	doc.Start = theme.StartPage{
		Align: "center",
		FG:    protocol.Color{R: 4, G: 5, B: 6, A: 255, Set: true},
		BG:    protocol.Color{R: 7, G: 8, B: 9, A: 255, Set: true},
		Art:   []string{"ART"},
	}
	SetTheme(doc)
	u, _ := url.Parse("about:home")
	page := AssembleAboutPage(context.Background(), nil, u, "", nil, 0, false)
	ly := BuildLayoutViewportDeadline(page.Root, page.Author, 40, 20, false, time.Time{})
	if ly.PageBG != RGB(1, 2, 3) {
		t.Fatalf("page background = %+v", ly.PageBG)
	}
	found := false
	for _, f := range ly.Frags {
		if f.Kind == FragText && strings.Contains(f.Text, "ART") {
			found = true
			if f.Style == nil || f.Style.Color != RGB(4, 5, 6) {
				t.Fatalf("art color = %+v", f.Style)
			}
			if f.Style.Background != RGB(7, 8, 9) {
				t.Fatalf("art background = %+v", f.Style.Background)
			}
		}
	}
	if !found {
		t.Fatal("art text was not laid out")
	}
}

func TestStartPageArtPreservesIndent(t *testing.T) {
	defer SetTheme(theme.DefaultTheme())
	doc := theme.DefaultTheme()
	doc.Start = theme.StartPage{
		Align: "center",
		FG:    protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true},
		Art:   []string{"  A", "    B"},
	}
	SetTheme(doc)
	root := ParseHTML(startPageHTML())
	author := CollectStylesheets(context.Background(), nil, root, nil)
	author = append(author, defaultReaderRules...)
	ly := BuildLayoutViewportDeadline(root, author, 40, 20, false, time.Time{})
	g := NewGrid(40, 20, ly.Body.Style.Color, ly.PageBG)
	PaintLayout(g, ly, 0, 0, 20, nil, ly.Body.Style.Color)

	ax, bx := -1, -1
	for i, cell := range g.Cells {
		if cell.R == 'A' && ax < 0 {
			ax = i % 40
		}
		if cell.R == 'B' && bx < 0 {
			bx = i % 40
		}
	}
	if ax < 0 || bx < 0 {
		t.Fatalf("art not painted: A=%d B=%d", ax, bx)
	}
	if bx-ax != 2 {
		t.Fatalf("art indentation shifted: A=%d B=%d", ax, bx)
	}
}

func TestStartPageArtVerticalPosition(t *testing.T) {
	defer SetTheme(theme.DefaultTheme())
	top := startArtY(t, "top", 20)
	center := startArtY(t, "center", 20)
	bottom := startArtY(t, "bottom", 20)
	if !(top < center && center < bottom) {
		t.Fatalf("positions top=%d center=%d bottom=%d", top, center, bottom)
	}
	if bottom > 18 {
		t.Fatalf("bottom art row = %d, want at least one row above the footer", bottom)
	}
	resized := startArtY(t, "center", 30)
	if resized <= center {
		t.Fatalf("centered art did not follow resize: %d at 20 rows, %d at 30", center, resized)
	}
	left := startArtY(t, "left", 20)
	if left != center {
		t.Fatalf("left should stay vertically centered: left=%d center=%d", left, center)
	}
}

func TestSetEnginePaletteRefreshesGeneratedStyles(t *testing.T) {
	defer setEnginePalette(theme.Default().Engine)

	p := theme.Default().Engine
	p.PageFG = protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true}
	p.SelectionBG = protocol.Color{R: 4, G: 5, B: 6, A: 255, Set: true}
	p.ImagePlaceholderBG = protocol.Color{R: 7, G: 8, B: 9, A: 255, Set: true}
	setEnginePalette(p)

	if !strings.Contains(AppPageCSS, "#d0d7de") {
		t.Fatalf("app page CSS lost its default border:\n%s", AppPageCSS)
	}
	if !strings.Contains(uaStylesheetFor(enginePaletteFrom(p)), "#010203") {
		t.Fatal("UA stylesheet did not use the new page foreground")
	}
	want := enginePaletteFrom(p)
	if selectionBG != want.SelectionBG || imagePlaceholderBG != want.ImagePlaceholderBG {
		t.Fatalf("selection=%+v image=%+v", selectionBG, imagePlaceholderBG)
	}
	if len(uaRules) == 0 || len(ReaderRules) == 0 {
		t.Fatal("generated stylesheets were not parsed")
	}
}
