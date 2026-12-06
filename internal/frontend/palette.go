package frontend

import "github.com/mob3net/mob3/v7/internal/theme"

// activePalette is the current front-end colour set. SetTheme keeps the
// document alongside it for the theme editor and profile save.
var activePalette = theme.Default()

var (
	currentTheme     = theme.DefaultTheme()
	currentThemeJSON = defaultThemeJSON()
)

func defaultThemeJSON() string {
	data, err := theme.DefaultJSON()
	if err != nil {
		return `{"version":1,"colors":{}}`
	}
	return string(data)
}

var (
	colHeaderBG    = activePalette.Chrome.HeaderBG
	colFooterBG    = activePalette.Chrome.FooterBG
	colHeaderFG    = activePalette.Chrome.HeaderFG
	colFooterFG    = activePalette.Chrome.FooterFG
	colButtonBG    = activePalette.Chrome.ButtonBG
	colTabFrom     = activePalette.Chrome.TabFrom
	colTabTo       = activePalette.Chrome.TabTo
	colTabDimFG    = activePalette.Chrome.TabDimFG
	colURLBG       = activePalette.Chrome.URLBG
	colPromptBG    = activePalette.Chrome.PromptBG
	colSelectedBG  = activePalette.Chrome.SelectedBG
	colGradientBG  = activePalette.Chrome.GradientBG
	colLinkFG      = activePalette.Chrome.LinkFG
	colTitleFG     = activePalette.Chrome.TitleFG
	colWarnFG      = activePalette.Status.Warn
	colErrorFG     = activePalette.Status.Error
	colSuccessFG   = activePalette.Status.Success
	colHeaderGreen = activePalette.Status.HeaderGreen
	colHeaderBlue  = activePalette.Status.HeaderBlue
	colHeaderRed   = activePalette.Status.HeaderRed
	colHeaderAmber = activePalette.Status.HeaderAmber
	colHeaderGray  = activePalette.Status.HeaderGray
	colWhite       = activePalette.Chrome.White
	colModalBG     = activePalette.Overlay.BG
	colModalDimBG  = activePalette.Overlay.DimBG
	colModalDimFG  = activePalette.Overlay.DimFG
	modalLight     = modalPaletteFrom(activePalette.Overlay)
	modalDark      = modalPaletteFrom(activePalette.OverlayDark)
)

// SetTheme installs a theme document and its palette in the front end. An
// empty raw value uses the theme's canonical JSON so the editor always has a
// complete document. Rendering must happen on the session loop.
func SetTheme(t theme.Theme, raw string) {
	if raw == "" {
		if data, err := t.Marshal(); err == nil {
			raw = string(data)
		}
	}
	currentTheme = t
	currentThemeJSON = raw
	applyPalette(t.Palette)
}

// SetPalette installs a palette without changing the stored theme document.
func SetPalette(p theme.Palette) { applyPalette(p) }

// applyPalette installs a new palette in the front end. Rendering must happen
// on the session loop, so this is not called concurrently with a draw.
func applyPalette(p theme.Palette) {
	activePalette = p
	colHeaderBG = p.Chrome.HeaderBG
	colFooterBG = p.Chrome.FooterBG
	colHeaderFG = p.Chrome.HeaderFG
	colFooterFG = p.Chrome.FooterFG
	colButtonBG = p.Chrome.ButtonBG
	colTabFrom = p.Chrome.TabFrom
	colTabTo = p.Chrome.TabTo
	colTabDimFG = p.Chrome.TabDimFG
	colURLBG = p.Chrome.URLBG
	colPromptBG = p.Chrome.PromptBG
	colSelectedBG = p.Chrome.SelectedBG
	colGradientBG = p.Chrome.GradientBG
	colLinkFG = p.Chrome.LinkFG
	colTitleFG = p.Chrome.TitleFG
	colWarnFG = p.Status.Warn
	colErrorFG = p.Status.Error
	colSuccessFG = p.Status.Success
	colHeaderGreen = p.Status.HeaderGreen
	colHeaderBlue = p.Status.HeaderBlue
	colHeaderRed = p.Status.HeaderRed
	colHeaderAmber = p.Status.HeaderAmber
	colHeaderGray = p.Status.HeaderGray
	colWhite = p.Chrome.White
	colModalBG = p.Overlay.BG
	colModalDimBG = p.Overlay.DimBG
	colModalDimFG = p.Overlay.DimFG
	modalLight = modalPaletteFrom(p.Overlay)
	modalDark = modalPaletteFrom(p.OverlayDark)
}

func modalPaletteFrom(p theme.OverlayPalette) modalPalette {
	return modalPalette{
		bg: p.BG, fg: p.FG,
		border: p.Border, titleFG: p.TitleFG,
		dimBG: p.DimBG, dimFG: p.DimFG,
		activeBG: p.ActiveBG, activeFG: p.ActiveFG,
		inputBG: p.InputBG, caretFG: p.CaretFG,
		infoFG: p.InfoFG, warnFG: p.WarnFG,
		errFG: p.ErrFG, okFG: p.OkFG,
	}
}
