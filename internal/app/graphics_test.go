package app

import (
	"reflect"
	"testing"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestGraphicsMenuAddsKnownSixelMode(t *testing.T) {
	for _, k := range []string{
		"TERM", "TERM_PROGRAM", "KITTY_WINDOW_ID", "WEZTERM_PANE",
		"GHOSTTY_RESOURCES_DIR", "TMUX", "ZELLIJ", "STY", "LC_TERMINAL",
	} {
		t.Setenv(k, "")
	}
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("WEZTERM_PANE", "1")
	want := []engine.GraphicsMode{
		frontend.GraphicsKitty, frontend.GraphicsSixel,
		frontend.GraphicsBlocks, frontend.GraphicsNone,
	}
	if got := graphicsModesFor(frontend.GraphicsAuto); !reflect.DeepEqual(got, want) {
		t.Fatalf("WezTerm auto graphics modes = %v, want %v", got, want)
	}
	if got := graphicsModesFor(frontend.GraphicsSixel); !reflect.DeepEqual(got, want) {
		t.Fatalf("WezTerm saved-sixel graphics modes = %v, want %v", got, want)
	}
	caps := capabilitiesFor(frontend.GraphicsKitty, 8, 16)
	if caps&protocol.CapKittyGraphics == 0 || caps&protocol.CapSixelGraphics == 0 {
		t.Fatalf("WezTerm capabilities = %v, want kitty and sixel", caps)
	}
}

func TestProfileRestoreValidatesGraphicsMode(t *testing.T) {
	clear := func() {
		for _, k := range []string{
			"TERM", "TERM_PROGRAM", "KITTY_WINDOW_ID", "WEZTERM_PANE",
			"GHOSTTY_RESOURCES_DIR", "TMUX", "ZELLIJ", "STY", "LC_TERMINAL",
			"KONSOLE_VERSION", "WT_SESSION", "MSYSTEM", "MINGW_PREFIX",
		} {
			t.Setenv(k, "")
		}
	}

	clear()
	t.Setenv("TERM", "xterm-kitty")
	t.Setenv("KITTY_WINDOW_ID", "1")
	o := runOptions{Graphics: "none"}
	applyProfileState(&o, profileState{Settings: storedSettings{Graphics: "sixel"}})
	if o.Graphics != "auto" {
		t.Fatalf("unsupported saved sixel = %q, want auto", o.Graphics)
	}

	clear()
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("WEZTERM_PANE", "1")
	o = runOptions{Graphics: "none"}
	applyProfileState(&o, profileState{Settings: storedSettings{Graphics: "sixel"}})
	if o.Graphics != "sixel" {
		t.Fatalf("supported saved sixel = %q, want sixel", o.Graphics)
	}

	clear()
	t.Setenv("TERM", "xterm-256color")
	o = runOptions{Graphics: "none"}
	applyProfileState(&o, profileState{Settings: storedSettings{Graphics: "blocks"}})
	if o.Graphics != "blocks" {
		t.Fatalf("saved blocks = %q, want blocks", o.Graphics)
	}
}

func TestSixelGraphicsWiring(t *testing.T) {
	for _, k := range []string{
		"TERM", "TERM_PROGRAM", "KITTY_WINDOW_ID", "WEZTERM_PANE",
		"GHOSTTY_RESOURCES_DIR", "TMUX", "ZELLIJ", "STY", "LC_TERMINAL",
		"KONSOLE_VERSION", "WT_SESSION", "MSYSTEM", "MINGW_PREFIX",
	} {
		t.Setenv(k, "")
	}
	t.Setenv("TERM", "xterm-256color")
	if got := normalizeGraphics("sixel"); got != "sixel" {
		t.Fatalf("normalizeGraphics(sixel) = %q", got)
	}
	if got := graphicsLabel(frontend.GraphicsSixel); got != "sixel" {
		t.Fatalf("graphicsLabel(sixel) = %q", got)
	}
	if got := nativeGraphicsMode(frontend.GraphicsSixel); got != frontend.GraphicsSixel {
		t.Fatalf("nativeGraphicsMode(sixel) = %v", got)
	}
	if caps := capabilitiesFor(frontend.GraphicsSixel, 8, 16); caps&protocol.CapSixelGraphics == 0 {
		t.Fatalf("sixel capabilities = %v", caps)
	}
	want := []engine.GraphicsMode{
		frontend.GraphicsSixel, frontend.GraphicsBlocks, frontend.GraphicsNone,
	}
	if got := graphicsModesFor(frontend.GraphicsSixel); !reflect.DeepEqual(got, want) {
		t.Fatalf("graphicsModesFor(sixel) = %v, want %v", got, want)
	}
}
