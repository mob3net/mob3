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
	if got.Author != "mob3" {
		t.Fatalf("default author = %q", got.Author)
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

func TestParseStartArt(t *testing.T) {
	got, err := Parse([]byte(`{
		"version": 1,
		"colors": {"page.bg": "#ffffff"},
		"start": {"align": "right", "fg": "#010203", "bg": "#040506", "art": ["  /\\  ", "<b>&</b>"]}
	}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Start.Align != "right" {
		t.Fatalf("align = %q", got.Start.Align)
	}
	if got.Start.FG != rgb(1, 2, 3) || got.Start.BG != rgb(4, 5, 6) {
		t.Fatalf("start colors = %+v / %+v", got.Start.FG, got.Start.BG)
	}
	if !reflect.DeepEqual(got.Start.Art, []string{"  /\\  ", "<b>&</b>"}) {
		t.Fatalf("art = %#v", got.Start.Art)
	}

	defaults, err := Parse([]byte(`{"version":1,"start":{"art":["x"]}}`))
	if err != nil {
		t.Fatalf("parse defaults: %v", err)
	}
	if defaults.Start.FG != rgb(0x2f, 0x6f, 0xbf) || defaults.Start.BG.Set {
		t.Fatalf("default start colors = %+v / %+v", defaults.Start.FG, defaults.Start.BG)
	}
}

func TestNormalizeAlign(t *testing.T) {
	cases := map[string]string{
		"": "center", "center": "center", "middle": "center",
		"top": "top", "top-center": "top", "bottom": "bottom",
		"left": "left", "center-left": "left", "right": "right",
		"top-left": "top-left", "top-right": "top-right",
		"bottom-left": "bottom-left", "bottom-right": "bottom-right",
	}
	for in, want := range cases {
		got, ok := normalizeAlign(in)
		if !ok || got != want {
			t.Fatalf("normalizeAlign(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if _, ok := normalizeAlign("diagonal"); ok {
		t.Fatal("diagonal was accepted")
	}
}

func TestParseStartArtLimits(t *testing.T) {
	long := strings.Repeat("x", MaxArtColumns+1)
	tooMany := make([]string, MaxArtLines+1)
	for _, tc := range []struct {
		name string
		body string
	}{
		{"align", `{"version":1,"start":{"align":"diagonal","art":["x"]}}`},
		{"fg", `{"version":1,"start":{"fg":"red","art":["x"]}}`},
		{"bg", `{"version":1,"start":{"bg":"#12","art":["x"]}}`},
		{"newline", `{"version":1,"start":{"art":["a\nb"]}}`},
		{"columns", `{"version":1,"start":{"art":["` + long + `"]}}`},
		{"lines", `{"version":1,"start":{"art":[` + strings.Repeat(`"x",`, len(tooMany)) + `]}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse([]byte(tc.body)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestMarshalStartArt(t *testing.T) {
	p := DefaultTheme()
	p.Start = StartPage{Align: "center", FG: rgb(1, 2, 3), BG: rgb(4, 5, 6), Art: []string{" /\\ ", "<&>"}}
	data, err := p.Marshal()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !reflect.DeepEqual(got.Start, p.Start) {
		t.Fatalf("start = %#v, want %#v", got.Start, p.Start)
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
