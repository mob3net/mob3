package engine

import (
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

// enginePalette is theme.EnginePalette converted to the engine's Color type.
type enginePalette struct {
	PageBG, PageFG                   Color
	LinkFG, MutedFG                  Color
	Border, CodeBG, TableHeaderBG    Color
	FormBorder, FormBG, FormFG       Color
	WarnBG, WarnBorder, WarnFG       Color
	BlockedTitleFG                   Color
	BlockedTryBG, BlockedTryBorder   Color
	PDFNoteFG, PDFPageNoFG           Color
	PDFRuleFG                        Color
	SelectionBG, SelectionFG         Color
	PageSelectionBG, PageSelectionFG Color
	CaretBG, CaretFG                 Color
	FocusBG, FocusFG                 Color
	HintBG, HintFG                   Color
	HintMatchBG, HintMatchFG         Color
	FindMatchBG, FindCurrentBG       Color
	FindMatchFG                      Color
	ImagePlaceholderBG               Color
	BackgroundPlaceholderBG          Color
	ControlBG, ControlFG             Color
	ControlDisabledBG                Color
	ControlDisabledFG                Color
	ControlReadOnlyBG                Color
	ControlReadOnlyFG                Color
	ControlCheckedBG                 Color
	ControlCheckedFG                 Color
	ControlSelectedBG                Color
	ControlSelectedFG                Color
	IFrameFG, IFrameBG               Color
	White                            Color
}

func engineColor(v protocol.Color) Color {
	return Color{R: v.R, G: v.G, B: v.B, A: v.A, Set: v.Set}
}

func enginePaletteFrom(p theme.EnginePalette) enginePalette {
	c := engineColor
	return enginePalette{
		PageBG: c(p.PageBG), PageFG: c(p.PageFG),
		LinkFG: c(p.LinkFG), MutedFG: c(p.MutedFG),
		Border: c(p.Border), CodeBG: c(p.CodeBG), TableHeaderBG: c(p.TableHeaderBG),
		FormBorder: c(p.FormBorder), FormBG: c(p.FormBG), FormFG: c(p.FormFG),
		WarnBG: c(p.WarnBG), WarnBorder: c(p.WarnBorder), WarnFG: c(p.WarnFG),
		BlockedTitleFG: c(p.BlockedTitleFG),
		BlockedTryBG:   c(p.BlockedTryBG), BlockedTryBorder: c(p.BlockedTryBorder),
		PDFNoteFG: c(p.PDFNoteFG), PDFPageNoFG: c(p.PDFPageNoFG),
		PDFRuleFG:   c(p.PDFRuleFG),
		SelectionBG: c(p.SelectionBG), SelectionFG: c(p.SelectionFG),
		PageSelectionBG: c(p.PageSelectionBG), PageSelectionFG: c(p.PageSelectionFG),
		CaretBG: c(p.CaretBG), CaretFG: c(p.CaretFG),
		FocusBG: c(p.FocusBG), FocusFG: c(p.FocusFG),
		HintBG: c(p.HintBG), HintFG: c(p.HintFG),
		HintMatchBG: c(p.HintMatchBG), HintMatchFG: c(p.HintMatchFG),
		FindMatchBG: c(p.FindMatchBG), FindCurrentBG: c(p.FindCurrentBG),
		FindMatchFG:             c(p.FindMatchFG),
		ImagePlaceholderBG:      c(p.ImagePlaceholderBG),
		BackgroundPlaceholderBG: c(p.BackgroundPlaceholderBG),
		ControlBG:               c(p.ControlBG), ControlFG: c(p.ControlFG),
		ControlDisabledBG: c(p.ControlDisabledBG), ControlDisabledFG: c(p.ControlDisabledFG),
		ControlReadOnlyBG: c(p.ControlReadOnlyBG), ControlReadOnlyFG: c(p.ControlReadOnlyFG),
		ControlCheckedBG: c(p.ControlCheckedBG), ControlCheckedFG: c(p.ControlCheckedFG),
		ControlSelectedBG: c(p.ControlSelectedBG), ControlSelectedFG: c(p.ControlSelectedFG),
		IFrameFG: c(p.IFrameFG), IFrameBG: c(p.IFrameBG),
		White: c(p.White),
	}
}

// defaultEnginePalette is the built-in palette used by generated pages.
var defaultEnginePalette = enginePaletteFrom(theme.Default().Engine)

// activeTheme is the document used by the engine. activePalette is its
// converted colour set.
var activeTheme = theme.DefaultTheme()
var activePalette = defaultEnginePalette

// SetTheme installs a theme document and refreshes the generated stylesheets
// and package-level colours. The caller must redraw afterwards.
func SetTheme(t theme.Theme) {
	activeTheme = t
	setEnginePalette(t.Palette.Engine)
}

// SetPalette installs only a palette, leaving start-page art empty. Tests and
// direct palette users use it; the app installs a full theme.
func SetPalette(p theme.Palette) {
	SetTheme(theme.Theme{Version: theme.Version, Palette: p})
}

// setEnginePalette installs a palette and refreshes the generated stylesheets
// and package-level colours. The caller must redraw afterwards.
func setEnginePalette(p theme.EnginePalette) {
	activePalette = enginePaletteFrom(p)
	uaRules = ParseStylesheet(uaStylesheetFor(activePalette))
	ReaderRules = ParseStylesheet(readerRulesFor(activePalette))
	backgroundPlaceholderBG = activePalette.BackgroundPlaceholderBG
	BackgroundPlaceholderBG = backgroundPlaceholderBG
	imagePlaceholderBG = activePalette.ImagePlaceholderBG
	selectionBG = activePalette.SelectionBG
	selectionFG = activePalette.SelectionFG
	caretBG = activePalette.CaretBG
	caretFG = activePalette.CaretFG
}

// hexColor returns a CSS #rrggbb value for c.
func hexColor(c Color) string {
	const digits = "0123456789abcdef"
	return string([]byte{
		'#',
		digits[c.R>>4], digits[c.R&0xf],
		digits[c.G>>4], digits[c.G&0xf],
		digits[c.B>>4], digits[c.B&0xf],
	})
}
