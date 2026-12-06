package engine

import (
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

func TestStartPageArtUsesTheme(t *testing.T) {
	defer SetTheme(theme.DefaultTheme())
	doc := theme.DefaultTheme()
	doc.Palette.Engine.StartArtFG = protocol.Color{R: 1, G: 2, B: 3, A: 255, Set: true}
	doc.Start = theme.StartPage{Align: "right", Art: []string{"  /\\  ", "█ <&>"}}
	SetTheme(doc)

	got := startPageHTML()
	for _, want := range []string{
		`<pre class="start-art">  /\  `,
		`█ &lt;&amp;&gt;`,
		`color: #010203`,
		`text-align: right`,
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
