package app

import (
	"browser/internal/engine"
	"browser/internal/frontend"
	"browser/internal/protocol"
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
	// The graphics menu may switch to sixel even when another native protocol
	// was selected automatically, so the engine must accept that mode.
	if frontend.SixelCapable() {
		caps |= protocol.CapSixelGraphics
	}
	if g := frontend.NewGFXRenderer(native, cellW, cellH); g != nil && g.TextSizing() {
		caps |= protocol.CapKittyText
	}
	return caps
}

// graphicsModesFor records the i-key cycle: native inline graphics when
// available, then blocks, then none.
func graphicsModesFor(requested frontend.GraphicsMode) []engine.GraphicsMode {
	native := nativeGraphicsMode(requested)
	modes := make([]engine.GraphicsMode, 0, 4)
	if nativeGraphics(native) {
		modes = append(modes, native)
	}
	if frontend.SixelCapable() && native != frontend.GraphicsSixel {
		modes = append(modes, frontend.GraphicsSixel)
	}
	return append(modes, frontend.GraphicsBlocks, frontend.GraphicsNone)
}
