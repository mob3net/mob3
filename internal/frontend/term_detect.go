package frontend

// Terminal capability detection. This file is frontend-owned: the engine's
// paint path takes capabilities as input and never reads the environment.

import (
	"os"
	"strings"
)

func inMultiplexer() bool {
	term := strings.ToLower(os.Getenv("TERM"))
	return os.Getenv("TMUX") != "" || os.Getenv("ZELLIJ") != "" ||
		strings.HasPrefix(term, "screen") || strings.HasPrefix(term, "tmux")
}

func kittyTerminal() bool {
	term := strings.ToLower(os.Getenv("TERM"))
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	if strings.Contains(term, "kitty") || os.Getenv("KITTY_WINDOW_ID") != "" {
		return true
	}
	if strings.Contains(program, "wezterm") || os.Getenv("WEZTERM_PANE") != "" {
		return true
	}
	if strings.Contains(program, "ghostty") || os.Getenv("GHOSTTY_RESOURCES_DIR") != "" {
		return true
	}
	return false
}

// footTerminal reports whether TERM identifies foot. foot does not set a
// vendor-specific environment variable, so the terminal name is the only
// reliable local signal.
func footTerminal() bool {
	return strings.HasPrefix(strings.ToLower(os.Getenv("TERM")), "foot")
}

// sixelTerminal reports whether the environment identifies a terminal known
// to decode sixel. Auto graphics selection stays narrower; this only widens
// the modes offered by the graphics menu.
func sixelTerminal() bool {
	if inMultiplexer() {
		return false
	}
	if footTerminal() {
		return true
	}
	term := strings.ToLower(os.Getenv("TERM"))
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	if strings.Contains(term, "sixel") || strings.Contains(term, "mlterm") ||
		strings.Contains(term, "contour") {
		return true
	}
	if strings.Contains(program, "wezterm") || os.Getenv("WEZTERM_PANE") != "" {
		return true
	}
	if strings.Contains(program, "konsole") || os.Getenv("KONSOLE_VERSION") != "" {
		return true
	}
	if os.Getenv("WT_SESSION") != "" {
		return true
	}
	if (os.Getenv("MSYSTEM") != "" || os.Getenv("MINGW_PREFIX") != "") &&
		(strings.HasPrefix(term, "xterm") || strings.HasPrefix(term, "cygwin")) {
		return true
	}
	return false
}

// SixelCapable exposes sixel detection to the app wiring for the graphics
// menu. It does not change auto graphics selection.
func SixelCapable() bool { return sixelTerminal() }

// GraphicsSupported reports whether the current terminal is known to implement
// a concrete graphics mode. It is used when restoring a profile saved on a
// different terminal, so a stale native protocol does not hide the modes the
// current terminal actually supports.
func GraphicsSupported(mode GraphicsMode) bool {
	switch mode {
	case GraphicsAuto, GraphicsNone, GraphicsBlocks:
		return true
	case GraphicsKitty:
		return kittyTerminal()
	case GraphicsITerm:
		return itermTerminal()
	case GraphicsSixel:
		return sixelTerminal()
	}
	return false
}

// kittyKeyboardEnabled reports whether the terminal is expected to implement
// the kitty keyboard protocol. Multiplexers are excluded because their
// forwarding of the push/pop sequences is inconsistent.
func KittyKeyboardEnabled() bool {
	if inMultiplexer() || os.Getenv("STY") != "" {
		return false
	}
	if kittyTerminal() {
		return true
	}
	return footTerminal()
}

func itermTerminal() bool {
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	return strings.Contains(program, "iterm") || strings.EqualFold(os.Getenv("LC_TERMINAL"), "iTerm2")
}
