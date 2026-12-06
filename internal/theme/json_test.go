package theme

import (
	"reflect"
	"strings"
	"testing"
)

func TestParsePartialAndUnknownTokens(t *testing.T) {
	data := []byte(`{
		"version": 1,
		"name": "Test",
		"future": {"ignored": true},
		"colors": {
			"chrome.header.bg": "#123",
			"chrome.footer.fg": "#aBcDeF",
			"future.token": "#000000"
		}
	}`)
	got, err := Parse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Name != "Test" {
		t.Fatalf("name = %q", got.Name)
	}
	if got.Palette.Chrome.HeaderBG != rgb(0x11, 0x22, 0x33) {
		t.Fatalf("header = %+v", got.Palette.Chrome.HeaderBG)
	}
	if got.Palette.Chrome.FooterFG != rgb(0xab, 0xcd, 0xef) {
		t.Fatalf("footer = %+v", got.Palette.Chrome.FooterFG)
	}
	want := Default()
	if got.Palette.Chrome.TitleFG != want.Chrome.TitleFG {
		t.Fatalf("missing token did not keep its default: %+v", got.Palette.Chrome.TitleFG)
	}
}

func TestParseRejectsBadDocuments(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
	}{
		{"empty", ``},
		{"bad json", `{`},
		{"version", `{"version":2,"colors":{}}`},
		{"not a string", `{"version":1,"colors":{"page.bg":1}}`},
		{"bad color", `{"version":1,"colors":{"page.bg":"white"}}`},
		{"short hex", `{"version":1,"colors":{"page.bg":"#12"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse([]byte(tc.data)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestParseRejectsOversizedTheme(t *testing.T) {
	data := []byte(`{"version":1,"colors":{"page.bg":"` + strings.Repeat("x", MaxBytes) + `"}}`)
	if _, err := Parse(data); err == nil {
		t.Fatal("expected an error")
	}
}

func TestDefaultRoundTrip(t *testing.T) {
	data, err := DefaultJSON()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !reflect.DeepEqual(got.Palette, Default()) {
		t.Fatal("default theme did not round-trip")
	}
	if got.Name != "Default" {
		t.Fatalf("name = %q", got.Name)
	}
}

func TestMarshalUnknownNameAndVersionDefaults(t *testing.T) {
	p := Default()
	p.Engine.PageBG = rgb(1, 2, 3)
	got, err := (Theme{Palette: p}).Marshal()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	parsed, err := Parse(got)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.Version != Version || parsed.Name != "Custom" {
		t.Fatalf("version=%d name=%q", parsed.Version, parsed.Name)
	}
	if parsed.Palette.Engine.PageBG != rgb(1, 2, 3) {
		t.Fatalf("page background = %+v", parsed.Palette.Engine.PageBG)
	}
}
