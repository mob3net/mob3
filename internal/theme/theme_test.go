package theme

import (
	"reflect"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestDefaultPaletteEveryColorIsSet(t *testing.T) {
	p := Default()
	var walk func(reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Struct:
			if v.Type() == reflect.TypeOf(protocol.Color{}) {
				c := v.Interface().(protocol.Color)
				if !c.Set || c.A != 255 {
					t.Fatalf("unset default colour: %+v", c)
				}
				return
			}
			for i := 0; i < v.NumField(); i++ {
				walk(v.Field(i))
			}
		}
	}
	walk(reflect.ValueOf(p))
}

func TestDefaultPaletteMatchesBuiltInLook(t *testing.T) {
	p := Default()
	if p.Chrome.HeaderBG != rgb(0x1f, 0x29, 0x37) {
		t.Fatalf("header background = %+v", p.Chrome.HeaderBG)
	}
	if p.Chrome.FooterBG != rgb(0xea, 0xee, 0xf2) {
		t.Fatalf("footer background = %+v", p.Chrome.FooterBG)
	}
	if p.Overlay.BG != rgb(0xff, 0xff, 0xff) || p.OverlayDark.BG != rgb(0x1b, 0x20, 0x27) {
		t.Fatalf("overlay backgrounds = %+v / %+v", p.Overlay.BG, p.OverlayDark.BG)
	}
	if p.Console.BG != rgb(0x0f, 0x14, 0x1a) {
		t.Fatalf("console background = %+v", p.Console.BG)
	}
}
