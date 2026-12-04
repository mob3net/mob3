package app

import (
	"reflect"
	"testing"

	"browser/internal/engine"
	"browser/internal/frontend"
	"browser/internal/protocol"
)

func TestSixelGraphicsWiring(t *testing.T) {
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
