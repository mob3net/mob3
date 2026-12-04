package app

import (
	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

// nativeGraphicsMode reports the native protocol the terminal supports, or
// GraphicsNone when only half-block art is available.
func nativeGraphicsMode(requested frontend.GraphicsMode) frontend.GraphicsMode {
	current := frontend.DetectGraphics(requested)
	if nativeGraphics(current) {
		return current
	}
	if detected := frontend.DetectGraphics(frontend.GraphicsAuto); nativeGraphics(detected) {
		return detected
	}
	return frontend.GraphicsNone
}

func nativeGraphics(mode frontend.GraphicsMode) bool {
	return mode == frontend.GraphicsKitty || mode == frontend.GraphicsITerm || mode == frontend.GraphicsSixel
}

// capabilitiesFor reports the terminal features the engine may assume. Native
// image placement is still performed by the front end.
func capabilitiesFor(native frontend.GraphicsMode, cellW, cellH int) protocol.Capabilities {
	var caps protocol.Capabilities
	switch native {
	case frontend.GraphicsKitty:
		caps |= protocol.CapKittyGraphics
	case frontend.GraphicsITerm:
		caps |= protocol.CapITermGraphics
	case frontend.GraphicsSixel:
		caps |= protocol.CapSixelGraphics
	}
	// The graphics menu can switch to every native protocol the terminal is
	// known to support, so the engine must accept all of them.
	if frontend.GraphicsSupported(frontend.GraphicsKitty) {
		caps |= protocol.CapKittyGraphics
	}
	if frontend.GraphicsSupported(frontend.GraphicsITerm) {
		caps |= protocol.CapITermGraphics
	}
	if frontend.GraphicsSupported(frontend.GraphicsSixel) {
		caps |= protocol.CapSixelGraphics
	}
	if g := frontend.NewGFXRenderer(frontend.GraphicsKitty, cellW, cellH); g != nil && g.TextSizing() {
		caps |= protocol.CapKittyText
	}
	return caps
}

// graphicsModesFor records the i-key cycle: native inline graphics when
// available, then blocks, then none.
func graphicsModesFor(requested frontend.GraphicsMode) []engine.GraphicsMode {
	modes := make([]engine.GraphicsMode, 0, 4)
	add := func(mode frontend.GraphicsMode) {
		if !nativeGraphics(mode) {
			return
		}
		for _, existing := range modes {
			if existing == mode {
				return
			}
		}
		modes = append(modes, mode)
	}
	// Start from what auto-detection finds, then add sixel when the terminal
	// is known to support it, and finally keep an explicitly requested native
	// mode so a forced flag remains selectable.
	add(nativeGraphicsMode(frontend.GraphicsAuto))
	if frontend.SixelCapable() {
		add(frontend.GraphicsSixel)
	}
	add(requested)
	return append(modes, frontend.GraphicsBlocks, frontend.GraphicsNone)
}
