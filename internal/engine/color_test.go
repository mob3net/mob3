package engine

import "testing"

func colorNear(got Color, want Color, tolerance int) bool {
	if !got.Set || int(got.R)-int(want.R) > tolerance || int(want.R)-int(got.R) > tolerance ||
		int(got.G)-int(want.G) > tolerance || int(want.G)-int(got.G) > tolerance ||
		int(got.B)-int(want.B) > tolerance || int(want.B)-int(got.B) > tolerance ||
		int(got.A)-int(want.A) > tolerance || int(want.A)-int(got.A) > tolerance {
		return false
	}
	return true
}

func TestModernColorFunctions(t *testing.T) {
	cases := []struct {
		in        string
		want      Color
		tolerance int
		why       string
	}{
		{"oklch(62.7955% 0.257683 29.234)", RGB(255, 0, 0), 2, "oklch red"},
		{"oklch(0.7 0.1 200)", RGB(64, 177, 183), 2, "oklch green-blue"},
		{"oklab(0.627955 0.224863 0.125846)", RGB(255, 0, 0), 2, "oklab red"},
		{"lab(54.29% 80.8 69.89)", RGB(255, 0, 0), 3, "lab red"},
		{"lab(50% 0 0)", RGB(119, 119, 119), 2, "lab grey"},
		{"lch(54.29% 106.84 40.86)", RGB(255, 0, 0), 3, "lch red"},
		{"hwb(0 0% 0%)", RGB(255, 0, 0), 0, "hwb pure red"},
		{"hwb(0 20% 30%)", RGB(179, 51, 51), 2, "hwb tinted red"},
		{"color-mix(in srgb, red 50%, blue)", RGB(128, 0, 128), 1, "srgb mix"},
		{"color-mix(in srgb, red, blue)", RGB(128, 0, 128), 1, "default 50/50"},
		{"color-mix(in srgb, red 30%, blue)", RGB(77, 0, 179), 1, "weighted mix"},
		{"color-mix(in srgb-linear, red 50%, blue)", RGB(188, 0, 188), 2, "linear mix"},
		{"light-dark(#112233, #ffffff)", RGB(0x11, 0x22, 0x33), 0, "light scheme"},
	}
	for _, tc := range cases {
		got, ok := ParseColor(tc.in, Color{})
		if !ok {
			t.Fatalf("%s: %q did not parse", tc.why, tc.in)
		}
		if !colorNear(got, tc.want, tc.tolerance) {
			t.Fatalf("%s: %q = %+v, want %+v", tc.why, tc.in, got, tc.want)
		}
	}
}

func TestModernColorAlpha(t *testing.T) {
	got, ok := ParseColor("oklch(62.7955% 0.257683 29.234 / 50%)", Color{})
	if !ok || got.A < 126 || got.A > 130 {
		t.Fatalf("oklch alpha = %+v (ok=%v), want about 50%%", got, ok)
	}
	got, ok = ParseColor("color-mix(in srgb, red, transparent)", Color{})
	if !ok || !colorNear(got, Color{R: 255, A: 128, Set: true}, 2) {
		t.Fatalf("transparent mix = %+v (ok=%v), want translucent red", got, ok)
	}
	got, ok = ParseColor("color-mix(in srgb, red 20%, blue 20%)", Color{})
	if !ok || !colorNear(got, Color{R: 128, B: 128, A: 102, Set: true}, 2) {
		t.Fatalf("partial mix = %+v (ok=%v), want 40%% translucent purple", got, ok)
	}
}

func TestModernColorRejectsUnsupported(t *testing.T) {
	for _, in := range []string{
		"color(display-p3 1 0 0)",
		"color-mix(in lch, red, blue)",
		"oklch(0.7 0.1)",
		"hwb(0 20%)",
	} {
		if c, ok := ParseColor(in, Color{}); ok {
			t.Fatalf("%q parsed as %+v, want rejected", in, c)
		}
	}
}

func TestModernColorInStyleDeclaration(t *testing.T) {
	doc := ParseHTML(`<p style="color: oklch(62.7955% 0.257683 29.234); ` +
		`background-color: color-mix(in srgb, red, blue)">x</p>`)
	st := newStyleEngine(nil, 0).computeAll(doc)[doc.FindFirst("p")]
	if !colorNear(st.Color, RGB(255, 0, 0), 2) {
		t.Fatalf("color = %+v, want red", st.Color)
	}
	if !colorNear(st.Background, RGB(128, 0, 128), 1) {
		t.Fatalf("background = %+v, want purple", st.Background)
	}
}

func TestColorMixPerceptualSpaces(t *testing.T) {
	cases := []struct {
		in        string
		want      Color
		tolerance int
		why       string
	}{
		{"color-mix(in oklab, red, blue)", RGB(140, 83, 162), 3, "oklab mix"},
		{"color-mix(in oklch, red, blue)", RGB(186, 0, 194), 3, "oklch shortest-hue mix"},
	}
	for _, tc := range cases {
		got, ok := ParseColor(tc.in, Color{})
		if !ok {
			t.Fatalf("%s: %q did not parse", tc.why, tc.in)
		}
		if !colorNear(got, tc.want, tc.tolerance) {
			t.Fatalf("%s: %q = %+v, want %+v", tc.why, tc.in, got, tc.want)
		}
	}
}
