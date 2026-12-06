package frontend

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/theme"
)

func TestApplyPaletteUpdatesChromeAndOverlays(t *testing.T) {
	old := theme.Default()
	defer applyPalette(old)

	p := theme.Default()
	p.Chrome.HeaderBG = rgb(1, 2, 3)
	p.Status.Warn = rgb(4, 5, 6)
	p.Overlay.BG = rgb(7, 8, 9)
	p.OverlayDark.BG = rgb(10, 11, 12)
	applyPalette(p)

	if colHeaderBG != rgb(1, 2, 3) {
		t.Fatalf("header background = %+v", colHeaderBG)
	}
	if colWarnFG != rgb(4, 5, 6) {
		t.Fatalf("warning = %+v", colWarnFG)
	}
	if modalLight.bg != rgb(7, 8, 9) || modalDark.bg != rgb(10, 11, 12) {
		t.Fatalf("modal backgrounds = %+v / %+v", modalLight.bg, modalDark.bg)
	}
}
