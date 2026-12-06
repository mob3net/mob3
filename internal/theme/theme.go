// Package theme holds the colour palette shared by the browser's own
// surfaces. The default values reproduce the built-in look; later theme
// parsing can replace the palette without touching rendering code.
package theme

import "github.com/mob3net/mob3/v7/internal/protocol"

// Palette is the front-end-owned colour set. Fields are grouped by surface so
// a future theme can expose stable tokens without flattening the names here.
type Palette struct {
	Chrome      ChromePalette
	Overlay     OverlayPalette
	OverlayDark OverlayPalette
	Console     ConsolePalette
	Hint        HintPalette
	Scrollbar   ScrollbarPalette
	Status      StatusPalette
	Canvas      CanvasPalette
}

// ChromePalette holds header, footer, tab, URL, prompt and find-bar colours.
type ChromePalette struct {
	HeaderBG, HeaderFG protocol.Color
	FooterBG, FooterFG protocol.Color
	ButtonBG           protocol.Color
	TabFrom, TabTo     protocol.Color
	TabDimFG           protocol.Color
	URLBG, PromptBG    protocol.Color
	SelectedBG         protocol.Color
	GradientBG         protocol.Color
	LinkFG, TitleFG    protocol.Color
	ProgressFill       protocol.Color
	White              protocol.Color
	FindBG, FindFG     protocol.Color
	FindCaretFG        protocol.Color
	FindCaretBG        protocol.Color
}

// OverlayPalette is one modal-window palette. Overlay and OverlayDark keep the
// current light/dark split until the theme format decides how variants work.
type OverlayPalette struct {
	BG, FG                      protocol.Color
	Border, TitleFG             protocol.Color
	DimBG, DimFG                protocol.Color
	ActiveBG, ActiveFG          protocol.Color
	InputBG, CaretFG            protocol.Color
	InfoFG, WarnFG, ErrFG, OkFG protocol.Color
}

// ConsolePalette holds the console window's body, tab strip and find colours.
type ConsolePalette struct {
	FG, BG                  protocol.Color
	HeaderBG, FooterBG      protocol.Color
	ActiveBG                protocol.Color
	DimFG                   protocol.Color
	MatchBG, CurrentMatchBG protocol.Color
	MatchFG                 protocol.Color
	CaretFG, CaretBG        protocol.Color
}

// HintPalette holds link-hint labels and the highlighted target.
type HintPalette struct {
	BG, FG           protocol.Color
	MatchBG, MatchFG protocol.Color
}

// ScrollbarPalette holds the page scrollbar track and thumb.
type ScrollbarPalette struct {
	Track, Thumb protocol.Color
}

// StatusPalette holds footer state colours and the crash-page background.
type StatusPalette struct {
	Warn, Error, Success    protocol.Color
	HeaderGreen, HeaderBlue protocol.Color
	HeaderRed, HeaderAmber  protocol.Color
	HeaderGray              protocol.Color
	CrashBG                 protocol.Color
}

// CanvasPalette holds the blank content background used before a page frame
// arrives, split by dark mode.
type CanvasPalette struct {
	Light, Dark protocol.Color
}

// Default returns the built-in palette.
func Default() Palette {
	return Palette{
		Chrome: ChromePalette{
			HeaderBG:     rgb(0x1f, 0x29, 0x37),
			HeaderFG:     rgb(0xf6, 0xf8, 0xfa),
			FooterBG:     rgb(0xea, 0xee, 0xf2),
			FooterFG:     rgb(0x24, 0x29, 0x2f),
			ButtonBG:     rgb(0x2b, 0x3a, 0x4c),
			TabFrom:      rgb(0x3a, 0x45, 0x52),
			TabTo:        rgb(0x24, 0x2c, 0x36),
			TabDimFG:     rgb(0x8b, 0x98, 0xa8),
			URLBG:        rgb(0x13, 0x1d, 0x29),
			PromptBG:     rgb(0x27, 0x44, 0x63),
			SelectedBG:   rgb(0x2f, 0x6f, 0xbf),
			GradientBG:   rgb(0x31, 0x43, 0x5c),
			LinkFG:       rgb(0x1f, 0x4f, 0x9f),
			TitleFG:      rgb(0xff, 0xd7, 0x66),
			ProgressFill: rgb(0x1f, 0x4f, 0x8a),
			White:        rgb(0xff, 0xff, 0xff),
			FindBG:       rgb(0x27, 0x44, 0x63),
			FindFG:       rgb(0xff, 0xff, 0xff),
			FindCaretFG:  rgb(0x0f, 0x14, 0x1a),
			FindCaretBG:  rgb(0xf8, 0xfa, 0xfc),
		},
		Overlay: OverlayPalette{
			BG:       rgb(0xff, 0xff, 0xff),
			FG:       rgb(0x1f, 0x23, 0x28),
			Border:   rgb(0x2f, 0x6f, 0xbf),
			TitleFG:  rgb(0xff, 0xff, 0xff),
			DimBG:    rgb(0xdf, 0xe4, 0xea),
			DimFG:    rgb(0xb2, 0xbc, 0xc8),
			ActiveBG: rgb(0x1f, 0x4f, 0x9f),
			ActiveFG: rgb(0xff, 0xff, 0xff),
			InputBG:  rgb(0xe8, 0xf0, 0xfe),
			CaretFG:  rgb(0xff, 0xff, 0xff),
			InfoFG:   rgb(0x5b, 0x66, 0x73),
			WarnFG:   rgb(0x9a, 0x5b, 0x00),
			ErrFG:    rgb(0xb3, 0x1d, 0x1d),
			OkFG:     rgb(0x17, 0x6b, 0x35),
		},
		OverlayDark: OverlayPalette{
			BG:       rgb(0x1b, 0x20, 0x27),
			FG:       rgb(0xe6, 0xed, 0xf3),
			Border:   rgb(0x2f, 0x6f, 0xbf),
			TitleFG:  rgb(0xff, 0xff, 0xff),
			DimBG:    rgb(0x0d, 0x11, 0x17),
			DimFG:    rgb(0x3b, 0x44, 0x4f),
			ActiveBG: rgb(0x1f, 0x4f, 0x9f),
			ActiveFG: rgb(0xff, 0xff, 0xff),
			InputBG:  rgb(0x11, 0x16, 0x1c),
			CaretFG:  rgb(0xff, 0xff, 0xff),
			InfoFG:   rgb(0x9a, 0xa4, 0xb2),
			WarnFG:   rgb(0xf2, 0xc0, 0x4d),
			ErrFG:    rgb(0xff, 0x7a, 0x7a),
			OkFG:     rgb(0x74, 0xd6, 0x8f),
		},
		Console: ConsolePalette{
			FG:             rgb(0xdd, 0xe6, 0xee),
			BG:             rgb(0x0f, 0x14, 0x1a),
			HeaderBG:       rgb(0x1f, 0x29, 0x37),
			FooterBG:       rgb(0x1b, 0x24, 0x30),
			ActiveBG:       rgb(0x2f, 0x6f, 0xbf),
			DimFG:          rgb(0x8a, 0x9a, 0xaa),
			MatchBG:        rgb(0xff, 0xe0, 0x66),
			CurrentMatchBG: rgb(0xff, 0x9d, 0x2a),
			MatchFG:        rgb(0x1f, 0x23, 0x28),
			CaretFG:        rgb(0x0f, 0x14, 0x1a),
			CaretBG:        rgb(0xf8, 0xfa, 0xfc),
		},
		Hint: HintPalette{
			BG:      rgb(0xff, 0xd7, 0x00),
			FG:      rgb(0x1f, 0x23, 0x28),
			MatchBG: rgb(0xc6, 0x28, 0x28),
			MatchFG: rgb(0xff, 0xff, 0xff),
		},
		Scrollbar: ScrollbarPalette{
			Track: rgb(0xdd, 0xe3, 0xea),
			Thumb: rgb(0x7a, 0x8a, 0x9a),
		},
		Status: StatusPalette{
			Warn:        rgb(0x9a, 0x5b, 0x00),
			Error:       rgb(0xb3, 0x1d, 0x1d),
			Success:     rgb(0x17, 0x6b, 0x35),
			HeaderGreen: rgb(0x74, 0xd6, 0x8f),
			HeaderBlue:  rgb(0x6c, 0xb6, 0xff),
			HeaderRed:   rgb(0xff, 0x7a, 0x7a),
			HeaderAmber: rgb(0xf2, 0xc0, 0x4d),
			HeaderGray:  rgb(0x9a, 0xa0, 0xa6),
			CrashBG:     rgb(0xfb, 0xf2, 0xf2),
		},
		Canvas: CanvasPalette{
			Light: rgb(0xff, 0xff, 0xff),
			Dark:  rgb(0x1b, 0x20, 0x27),
		},
	}
}

func rgb(r, g, b uint8) protocol.Color {
	return protocol.Color{R: r, G: g, B: b, A: 255, Set: true}
}
