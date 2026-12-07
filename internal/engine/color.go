package engine

import (
	"math"
	"strconv"
	"strings"
)

// Color is a straight 8-bit RGBA color. Set=false means "use the default".
type Color struct {
	R, G, B, A uint8
	Set        bool
}

// RGB builds an opaque color.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255, Set: true} }

// Transparent is a set color with zero alpha.
func Transparent() Color { return Color{Set: true} }

func (c Color) Opaque() bool { return c.Set && c.A >= 128 }

var colorNames = map[string]Color{
	"aliceblue": RGB(0xf0, 0xf8, 0xff), "antiquewhite": RGB(0xfa, 0xeb, 0xd7),
	"aqua": RGB(0x00, 0xff, 0xff), "aquamarine": RGB(0x7f, 0xff, 0xd4),
	"azure": RGB(0xf0, 0xff, 0xff), "beige": RGB(0xf5, 0xf5, 0xdc),
	"bisque": RGB(0xff, 0xe4, 0xc4), "black": RGB(0, 0, 0),
	"blanchedalmond": RGB(0xff, 0xeb, 0xcd), "blue": RGB(0, 0, 255),
	"blueviolet": RGB(0x8a, 0x2b, 0xe2), "brown": RGB(0xa5, 0x2a, 0x2a),
	"burlywood": RGB(0xde, 0xb8, 0x87), "cadetblue": RGB(0x5f, 0x9e, 0xa0),
	"chartreuse": RGB(0x7f, 0xff, 0x00), "chocolate": RGB(0xd2, 0x69, 0x1e),
	"coral": RGB(0xff, 0x7f, 0x50), "cornflowerblue": RGB(0x64, 0x95, 0xed),
	"cornsilk": RGB(0xff, 0xf8, 0xdc), "crimson": RGB(0xdc, 0x14, 0x3c),
	"cyan": RGB(0x00, 0xff, 0xff), "darkblue": RGB(0x00, 0x00, 0x8b),
	"darkcyan": RGB(0x00, 0x8b, 0x8b), "darkgoldenrod": RGB(0xb8, 0x86, 0x0b),
	"darkgray": RGB(0xa9, 0xa9, 0xa9), "darkgreen": RGB(0x00, 0x64, 0x00),
	"darkgrey": RGB(0xa9, 0xa9, 0xa9), "darkkhaki": RGB(0xbd, 0xb7, 0x6b),
	"darkmagenta": RGB(0x8b, 0x00, 0x8b), "darkolivegreen": RGB(0x55, 0x6b, 0x2f),
	"darkorange": RGB(0xff, 0x8c, 0x00), "darkorchid": RGB(0x99, 0x32, 0xcc),
	"darkred": RGB(0x8b, 0x00, 0x00), "darksalmon": RGB(0xe9, 0x96, 0x7a),
	"darkseagreen": RGB(0x8f, 0xbc, 0x8f), "darkslateblue": RGB(0x48, 0x3d, 0x8b),
	"darkslategray": RGB(0x2f, 0x4f, 0x4f), "darkturquoise": RGB(0x00, 0xce, 0xd1),
	"darkviolet": RGB(0x94, 0x00, 0xd3), "deeppink": RGB(0xff, 0x14, 0x93),
	"deepskyblue": RGB(0x00, 0xbf, 0xff), "dimgray": RGB(0x69, 0x69, 0x69),
	"dodgerblue": RGB(0x1e, 0x90, 0xff), "firebrick": RGB(0xb2, 0x22, 0x22),
	"floralwhite": RGB(0xff, 0xfa, 0xf0), "forestgreen": RGB(0x22, 0x8b, 0x22),
	"fuchsia": RGB(0xff, 0x00, 0xff), "gainsboro": RGB(0xdc, 0xdc, 0xdc),
	"ghostwhite": RGB(0xf8, 0xf8, 0xff), "gold": RGB(0xff, 0xd7, 0x00),
	"goldenrod": RGB(0xda, 0xa5, 0x20), "gray": RGB(0x80, 0x80, 0x80),
	"green": RGB(0x00, 0x80, 0x00), "greenyellow": RGB(0xad, 0xff, 0x2f),
	"grey": RGB(0x80, 0x80, 0x80), "honeydew": RGB(0xf0, 0xff, 0xf0),
	"hotpink": RGB(0xff, 0x69, 0xb4), "indianred": RGB(0xcd, 0x5c, 0x5c),
	"indigo": RGB(0x4b, 0x00, 0x82), "ivory": RGB(0xff, 0xff, 0xf0),
	"khaki": RGB(0xf0, 0xe6, 0x8c), "lavender": RGB(0xe6, 0xe6, 0xfa),
	"lavenderblush": RGB(0xff, 0xf0, 0xf5), "lawngreen": RGB(0x7c, 0xfc, 0x00),
	"lemonchiffon": RGB(0xff, 0xfa, 0xcd), "lightblue": RGB(0xad, 0xd8, 0xe6),
	"lightcoral": RGB(0xf0, 0x80, 0x80), "lightcyan": RGB(0xe0, 0xff, 0xff),
	"lightgoldenrodyellow": RGB(0xfa, 0xfa, 0xd2), "lightgray": RGB(0xd3, 0xd3, 0xd3),
	"lightgreen": RGB(0x90, 0xee, 0x90), "lightgrey": RGB(0xd3, 0xd3, 0xd3),
	"lightpink": RGB(0xff, 0xb6, 0xc1), "lightsalmon": RGB(0xff, 0xa0, 0x7a),
	"lightseagreen": RGB(0x20, 0xb2, 0xaa), "lightskyblue": RGB(0x87, 0xce, 0xfa),
	"lightslategray": RGB(0x77, 0x88, 0x99), "lightsteelblue": RGB(0xb0, 0xc4, 0xde),
	"lightyellow": RGB(0xff, 0xff, 0xe0), "lime": RGB(0x00, 0xff, 0x00),
	"limegreen": RGB(0x32, 0xcd, 0x32), "linen": RGB(0xfa, 0xf0, 0xe6),
	"magenta": RGB(0xff, 0x00, 0xff), "maroon": RGB(0x80, 0x00, 0x00),
	"mediumaquamarine": RGB(0x66, 0xcd, 0xaa), "mediumblue": RGB(0x00, 0x00, 0xcd),
	"mediumorchid": RGB(0xba, 0x55, 0xd3), "mediumpurple": RGB(0x93, 0x70, 0xdb),
	"mediumseagreen": RGB(0x3c, 0xb3, 0x71), "mediumslateblue": RGB(0x7b, 0x68, 0xee),
	"mediumspringgreen": RGB(0x00, 0xfa, 0x9a), "mediumturquoise": RGB(0x48, 0xd1, 0xcc),
	"mediumvioletred": RGB(0xc7, 0x15, 0x85), "midnightblue": RGB(0x19, 0x19, 0x70),
	"mintcream": RGB(0xf5, 0xff, 0xfa), "mistyrose": RGB(0xff, 0xe4, 0xe1),
	"moccasin": RGB(0xff, 0xe4, 0xb5), "navajowhite": RGB(0xff, 0xde, 0xad),
	"navy": RGB(0x00, 0x00, 0x80), "oldlace": RGB(0xfd, 0xf5, 0xe6),
	"olive": RGB(0x80, 0x80, 0x00), "olivedrab": RGB(0x6b, 0x8e, 0x23),
	"orange": RGB(0xff, 0xa5, 0x00), "orangered": RGB(0xff, 0x45, 0x00),
	"orchid": RGB(0xda, 0x70, 0xd6), "palegoldenrod": RGB(0xee, 0xe8, 0xaa),
	"palegreen": RGB(0x98, 0xfb, 0x98), "paleturquoise": RGB(0xaf, 0xee, 0xee),
	"palevioletred": RGB(0xdb, 0x70, 0x93), "papayawhip": RGB(0xff, 0xef, 0xd5),
	"peachpuff": RGB(0xff, 0xda, 0xb9), "peru": RGB(0xcd, 0x85, 0x3f),
	"pink": RGB(0xff, 0xc0, 0xcb), "plum": RGB(0xdd, 0xa0, 0xdd),
	"powderblue": RGB(0xb0, 0xe0, 0xe6), "purple": RGB(0x80, 0x00, 0x80),
	"rebeccapurple": RGB(0x66, 0x33, 0x99), "red": RGB(0xff, 0x00, 0x00),
	"rosybrown": RGB(0xbc, 0x8f, 0x8f), "royalblue": RGB(0x41, 0x69, 0xe1),
	"saddlebrown": RGB(0x8b, 0x45, 0x13), "salmon": RGB(0xfa, 0x80, 0x72),
	"sandybrown": RGB(0xf4, 0xa4, 0x60), "seagreen": RGB(0x2e, 0x8b, 0x57),
	"seashell": RGB(0xff, 0xf5, 0xee), "sienna": RGB(0xa0, 0x52, 0x2d),
	"silver": RGB(0xc0, 0xc0, 0xc0), "skyblue": RGB(0x87, 0xce, 0xeb),
	"slateblue": RGB(0x6a, 0x5a, 0xcd), "slategray": RGB(0x70, 0x80, 0x90),
	"slategrey": RGB(0x70, 0x80, 0x90), "snow": RGB(0xff, 0xfa, 0xfa),
	"springgreen": RGB(0x00, 0xff, 0x7f), "steelblue": RGB(0x46, 0x82, 0xb4),
	"tan": RGB(0xd2, 0xb4, 0x8c), "teal": RGB(0x00, 0x80, 0x80),
	"thistle": RGB(0xd8, 0xbf, 0xd8), "tomato": RGB(0xff, 0x63, 0x47),
	"turquoise": RGB(0x40, 0xe0, 0xd0), "violet": RGB(0xee, 0x82, 0xee),
	"wheat": RGB(0xf5, 0xde, 0xb3), "white": RGB(0xff, 0xff, 0xff),
	"whitesmoke": RGB(0xf5, 0xf5, 0xf5), "yellow": RGB(0xff, 0xff, 0x00),
	"yellowgreen": RGB(0x9a, 0xcd, 0x32),
}

func ParseColor(v string, current Color) (Color, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return Color{}, false
	}
	if v == "transparent" {
		return Transparent(), true
	}
	if v == "currentcolor" || v == "inherit" {
		return current, true
	}
	if c, ok := colorNames[v]; ok {
		return c, true
	}
	if strings.HasPrefix(v, "#") {
		h := v[1:]
		hex := func(s string) (uint8, bool) {
			n, err := strconv.ParseUint(s, 16, 8)
			return uint8(n), err == nil
		}
		switch len(h) {
		case 3, 4:
			r, ok1 := hex(h[0:1] + h[0:1])
			g, ok2 := hex(h[1:2] + h[1:2])
			b, ok3 := hex(h[2:3] + h[2:3])
			a := uint8(255)
			ok4 := true
			if len(h) == 4 {
				a, ok4 = hex(h[3:4] + h[3:4])
			}
			if ok1 && ok2 && ok3 && ok4 {
				return Color{R: r, G: g, B: b, A: a, Set: true}, true
			}
		case 6, 8:
			r, ok1 := hex(h[0:2])
			g, ok2 := hex(h[2:4])
			b, ok3 := hex(h[4:6])
			a := uint8(255)
			ok4 := true
			if len(h) == 8 {
				a, ok4 = hex(h[6:8])
			}
			if ok1 && ok2 && ok3 && ok4 {
				return Color{R: r, G: g, B: b, A: a, Set: true}, true
			}
		}
		return Color{}, false
	}
	if strings.HasPrefix(v, "rgb(") || strings.HasPrefix(v, "rgba(") {
		inner := v[strings.IndexByte(v, '(')+1:]
		inner = strings.TrimSuffix(inner, ")")
		parts := SplitTopLevel(inner, ',')
		if len(parts) < 3 {
			parts = SplitFields(inner)
		}
		if len(parts) >= 3 {
			ch := func(s string) (uint8, bool) {
				s = strings.TrimSpace(s)
				if strings.HasSuffix(s, "%") {
					f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
					if err != nil {
						return 0, false
					}
					return uint8(math.Round(Clamp(f, 0, 100) * 2.55)), true
				}
				f, err := strconv.ParseFloat(s, 64)
				if err != nil {
					return 0, false
				}
				return uint8(math.Round(Clamp(f, 0, 255))), true
			}
			r, a := ch(parts[0])
			g, b := ch(parts[1])
			bl, c := ch(parts[2])
			if a && b && c {
				alpha := uint8(255)
				if len(parts) >= 4 {
					s := strings.TrimSpace(parts[3])
					if strings.HasSuffix(s, "%") {
						f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
						if err == nil {
							alpha = uint8(math.Round(Clamp(f, 0, 100) * 2.55))
						}
					} else if f, err := strconv.ParseFloat(s, 64); err == nil {
						alpha = uint8(math.Round(Clamp(f, 0, 1) * 255))
					}
				}
				return Color{R: r, G: g, B: bl, A: alpha, Set: true}, true
			}
		}
		return Color{}, false
	}
	if strings.HasPrefix(v, "hsl(") || strings.HasPrefix(v, "hsla(") {
		inner := v[strings.IndexByte(v, '(')+1:]
		inner = strings.TrimSuffix(inner, ")")
		parts := SplitTopLevel(inner, ',')
		if len(parts) >= 3 {
			h, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			s, err2 := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(parts[1]), "%"), 64)
			l, err3 := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(parts[2]), "%"), 64)
			if err1 == nil && err2 == nil && err3 == nil {
				r, g, b := hslToRGB(h, s/100, l/100)
				return Color{R: r, G: g, B: b, A: 255, Set: true}, true
			}
		}
	}
	if name, inner, ok := splitColorFunction(v); ok {
		switch name {
		case "oklch":
			return parseOKLCHColor(inner)
		case "oklab":
			return parseOKLabColor(inner)
		case "lab":
			return parseLabColor(inner)
		case "lch":
			return parseLCHColor(inner)
		case "hwb":
			return parseHWBColor(inner)
		case "color-mix":
			return parseColorMixColor(inner, current)
		case "light-dark":
			return parseLightDarkColor(inner, current)
		}
	}
	return Color{}, false
}

// splitColorFunction returns a lowercase function name and the text between
// its parentheses.
func splitColorFunction(v string) (string, string, bool) {
	i := strings.IndexByte(v, '(')
	if i <= 0 || !strings.HasSuffix(v, ")") {
		return "", "", false
	}
	return strings.TrimSpace(v[:i]), v[i+1 : len(v)-1], true
}

// splitColorArgs splits a modern colour function body on the optional alpha
// slash and accepts either comma-separated or space-separated components.
func splitColorArgs(inner string) ([]string, string) {
	parts := SplitTopLevel(inner, '/')
	body := strings.TrimSpace(parts[0])
	alpha := ""
	if len(parts) > 1 {
		alpha = strings.TrimSpace(parts[1])
	}
	var comps []string
	if strings.Contains(body, ",") {
		comps = SplitTopLevel(body, ',')
	} else {
		comps = SplitFields(body)
	}
	for i := range comps {
		comps[i] = strings.TrimSpace(comps[i])
	}
	return comps, alpha
}

// parseColorNumber parses a plain number, or a percentage scaled so 100%
// equals pctScale. L, chroma and alpha have different percentage ranges.
func parseColorNumber(s string, pctScale float64) (float64, bool) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
		if err != nil || !FiniteNumber(f) {
			return 0, false
		}
		return f / 100 * pctScale, true
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || !FiniteNumber(f) {
		return 0, false
	}
	return f, true
}

// parseHueValue parses an hue with the CSS angle units. Unitless values are
// degrees.
func parseHueValue(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	scale := 1.0
	switch {
	case strings.HasSuffix(s, "grad"):
		s, scale = strings.TrimSuffix(s, "grad"), 0.9
	case strings.HasSuffix(s, "rad"):
		s, scale = strings.TrimSuffix(s, "rad"), 180/math.Pi
	case strings.HasSuffix(s, "turn"):
		s, scale = strings.TrimSuffix(s, "turn"), 360
	case strings.HasSuffix(s, "deg"):
		s = strings.TrimSuffix(s, "deg")
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || !FiniteNumber(f) {
		return 0, false
	}
	return f * scale, true
}

// parseAlphaComponent parses the optional slash alpha, defaulting to opaque.
func parseAlphaComponent(s string) (uint8, bool) {
	if strings.TrimSpace(s) == "" {
		return 255, true
	}
	f, ok := parseColorNumber(s, 1)
	if !ok {
		return 0, false
	}
	return uint8(math.Round(Clamp(f, 0, 1) * 255)), true
}

func parseOKLabColor(inner string) (Color, bool) {
	comps, alphaStr := splitColorArgs(inner)
	if len(comps) != 3 {
		return Color{}, false
	}
	L, ok1 := parseColorNumber(comps[0], 1)
	a, ok2 := parseColorNumber(comps[1], 0.4)
	b, ok3 := parseColorNumber(comps[2], 0.4)
	alpha, ok4 := parseAlphaComponent(alphaStr)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return Color{}, false
	}
	r, g, bl := oklabToSRGB(L, a, b)
	return Color{R: r, G: g, B: bl, A: alpha, Set: true}, true
}

func parseOKLCHColor(inner string) (Color, bool) {
	comps, alphaStr := splitColorArgs(inner)
	if len(comps) != 3 {
		return Color{}, false
	}
	L, ok1 := parseColorNumber(comps[0], 1)
	c, ok2 := parseColorNumber(comps[1], 0.4)
	h, ok3 := parseHueValue(comps[2])
	alpha, ok4 := parseAlphaComponent(alphaStr)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return Color{}, false
	}
	rad := h * math.Pi / 180
	r, g, bl := oklabToSRGB(L, c*math.Cos(rad), c*math.Sin(rad))
	return Color{R: r, G: g, B: bl, A: alpha, Set: true}, true
}

func parseLabColor(inner string) (Color, bool) {
	comps, alphaStr := splitColorArgs(inner)
	if len(comps) != 3 {
		return Color{}, false
	}
	L, ok1 := parseColorNumber(comps[0], 100)
	a, ok2 := parseColorNumber(comps[1], 125)
	b, ok3 := parseColorNumber(comps[2], 125)
	alpha, ok4 := parseAlphaComponent(alphaStr)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return Color{}, false
	}
	r, g, bl := labToSRGB(L, a, b)
	return Color{R: r, G: g, B: bl, A: alpha, Set: true}, true
}

func parseLCHColor(inner string) (Color, bool) {
	comps, alphaStr := splitColorArgs(inner)
	if len(comps) != 3 {
		return Color{}, false
	}
	L, ok1 := parseColorNumber(comps[0], 100)
	c, ok2 := parseColorNumber(comps[1], 150)
	h, ok3 := parseHueValue(comps[2])
	alpha, ok4 := parseAlphaComponent(alphaStr)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return Color{}, false
	}
	rad := h * math.Pi / 180
	r, g, bl := labToSRGB(L, c*math.Cos(rad), c*math.Sin(rad))
	return Color{R: r, G: g, B: bl, A: alpha, Set: true}, true
}

func parseHWBColor(inner string) (Color, bool) {
	comps, alphaStr := splitColorArgs(inner)
	if len(comps) != 3 {
		return Color{}, false
	}
	h, ok1 := parseHueValue(comps[0])
	w, ok2 := parseColorNumber(comps[1], 1)
	b, ok3 := parseColorNumber(comps[2], 1)
	alpha, ok4 := parseAlphaComponent(alphaStr)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return Color{}, false
	}
	w, b = Clamp(w, 0, 1), Clamp(b, 0, 1)
	if w+b >= 1 {
		g := uint8(math.Round(w / (w + b) * 255))
		return Color{R: g, G: g, B: g, A: alpha, Set: true}, true
	}
	r0, g0, b0 := hslToRGB(h, 1, 0.5)
	f := 1 - w - b
	channel := func(v uint8) uint8 {
		return uint8(math.Round((float64(v)/255*f + w) * 255))
	}
	return Color{R: channel(r0), G: channel(g0), B: channel(b0), A: alpha, Set: true}, true
}

func parseLightDarkColor(inner string, current Color) (Color, bool) {
	parts := SplitTopLevel(inner, ',')
	if len(parts) != 2 {
		return Color{}, false
	}
	// color-scheme is not tracked, so the light argument is the page's scheme.
	return ParseColor(strings.TrimSpace(parts[0]), current)
}

func parseColorMixColor(inner string, current Color) (Color, bool) {
	parts := SplitTopLevel(inner, ',')
	if len(parts) != 3 {
		return Color{}, false
	}
	spec := strings.Fields(strings.ToLower(strings.TrimSpace(parts[0])))
	if len(spec) != 2 || spec[0] != "in" {
		return Color{}, false
	}
	space := spec[1]
	switch space {
	case "srgb", "srgb-linear", "oklab", "oklch":
	default:
		return Color{}, false
	}
	c1, p1, has1, ok1 := parseMixColor(parts[1], current)
	c2, p2, has2, ok2 := parseMixColor(parts[2], current)
	if !ok1 || !ok2 {
		return Color{}, false
	}
	switch {
	case !has1 && !has2:
		p1, p2 = 0.5, 0.5
	case !has1:
		p1 = 1 - p2
	case !has2:
		p2 = 1 - p1
	}
	p1, p2 = Clamp(p1, 0, 1), Clamp(p2, 0, 1)
	if sum := p1 + p2; sum > 1 {
		p1, p2 = p1/sum, p2/sum
	}
	a1 := float64(c1.A) / 255
	a2 := float64(c2.A) / 255
	outA := a1*p1 + a2*p2
	if outA <= 0 {
		return Transparent(), true
	}
	alpha := uint8(math.Round(Clamp(outA, 0, 1) * 255))
	premix := func(x, y float64) float64 {
		return (x*a1*p1 + y*a2*p2) / outA
	}
	switch space {
	case "oklab":
		l1, oa1, ob1 := srgbToOKLab(c1)
		l2, oa2, ob2 := srgbToOKLab(c2)
		r, g, b := oklabToSRGB(premix(l1, l2), premix(oa1, oa2), premix(ob1, ob2))
		return Color{R: r, G: g, B: b, A: alpha, Set: true}, true
	case "oklch":
		l1, ch1, h1 := srgbToOKLCH(c1)
		l2, ch2, h2 := srgbToOKLCH(c2)
		if ch1 < 1e-6 {
			h1 = h2
		}
		if ch2 < 1e-6 {
			h2 = h1
		}
		// Interpolate hue over the shorter arc. The weights are the colour
		// percentages, as CSS interpolation uses them for angles.
		share := 0.5
		if sum := p1 + p2; sum > 0 {
			share = p2 / sum
		}
		delta := math.Mod(h2-h1+540, 360) - 180
		h := math.Mod(h1+delta*share+360, 360)
		rad := h * math.Pi / 180
		L, c := premix(l1, l2), premix(ch1, ch2)
		r, g, b := oklabToSRGB(L, c*math.Cos(rad), c*math.Sin(rad))
		return Color{R: r, G: g, B: b, A: alpha, Set: true}, true
	case "srgb-linear":
		channel := func(x, y uint8) uint8 {
			return linearToSRGBByte(premix(srgbToLinear(float64(x)/255), srgbToLinear(float64(y)/255)))
		}
		return Color{R: channel(c1.R, c2.R), G: channel(c1.G, c2.G), B: channel(c1.B, c2.B), A: alpha, Set: true}, true
	default:
		channel := func(x, y uint8) uint8 {
			return uint8(math.Round(Clamp(premix(float64(x), float64(y)), 0, 255)))
		}
		return Color{R: channel(c1.R, c2.R), G: channel(c1.G, c2.G), B: channel(c1.B, c2.B), A: alpha, Set: true}, true
	}
}

// srgbToOKLab converts an sRGB colour to OKLab coordinates.
func srgbToOKLab(c Color) (float64, float64, float64) {
	r := srgbToLinear(float64(c.R) / 255)
	g := srgbToLinear(float64(c.G) / 255)
	b := srgbToLinear(float64(c.B) / 255)
	l := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	m := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	s := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b
	l, m, s = math.Cbrt(l), math.Cbrt(m), math.Cbrt(s)
	return 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s
}

// srgbToOKLCH converts an sRGB colour to OKLCH with hue in degrees.
func srgbToOKLCH(c Color) (float64, float64, float64) {
	L, a, b := srgbToOKLab(c)
	h := math.Atan2(b, a) * 180 / math.Pi
	if h < 0 {
		h += 360
	}
	return L, math.Hypot(a, b), h
}

// parseMixColor reads one color-mix operand and its optional trailing
// percentage.
func parseMixColor(s string, current Color) (Color, float64, bool, bool) {
	s = strings.TrimSpace(s)
	fields := SplitFields(s)
	if len(fields) > 1 && strings.HasSuffix(fields[len(fields)-1], "%") {
		if f, err := strconv.ParseFloat(strings.TrimSuffix(fields[len(fields)-1], "%"), 64); err == nil && FiniteNumber(f) {
			c, ok := ParseColor(strings.Join(fields[:len(fields)-1], " "), current)
			return c, Clamp(f, 0, 100) / 100, true, ok
		}
	}
	c, ok := ParseColor(s, current)
	return c, 0, false, ok
}

// srgbToLinear converts a gamma-encoded sRGB channel in 0..1 to linear light.
func srgbToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// linearToSRGBByte gamma-encodes a linear-light channel and clamps it to 8
// bits. Out-of-gamut components clamp to black or white.
func linearToSRGBByte(x float64) uint8 {
	if math.IsNaN(x) || x <= 0 {
		return 0
	}
	if x >= 1 {
		return 255
	}
	g := 12.92 * x
	if x > 0.0031308 {
		g = 1.055*math.Pow(x, 1/2.4) - 0.055
	}
	return uint8(math.Round(Clamp(g, 0, 1) * 255))
}

// oklabToSRGB converts OKLab coordinates to a gamma-encoded sRGB triple using
// the Ottosson matrices.
func oklabToSRGB(L, a, b float64) (uint8, uint8, uint8) {
	l := L + 0.3963377774*a + 0.2158037573*b
	m := L - 0.1055613458*a - 0.0638541728*b
	s := L - 0.0894841775*a - 1.2914855480*b
	l, m, s = l*l*l, m*m*m, s*s*s
	r := 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g := -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	bl := -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	return linearToSRGBByte(r), linearToSRGBByte(g), linearToSRGBByte(bl)
}

// labToSRGB converts CIE Lab (D50, as CSS defines it) to sRGB through XYZ with
// the Bradford D50-to-D65 adaptation.
func labToSRGB(L, a, b float64) (uint8, uint8, uint8) {
	fy := (L + 16) / 116
	fx := fy + a/500
	fz := fy - b/200
	f := func(t float64) float64 {
		if t3 := t * t * t; t3 > 0.008856 {
			return t3
		}
		return (116*t - 16) / 903.3
	}
	x := 0.96422 * f(fx)
	y := f(fy)
	z := 0.82521 * f(fz)
	// D50 to D65, then XYZ to linear sRGB.
	xd := 0.9554734*x - 0.0230985*y + 0.0632593*z
	yd := -0.0283697*x + 1.0099955*y + 0.0210414*z
	zd := 0.0123140*x - 0.0205077*y + 1.3303659*z
	r := 3.2404542*xd - 1.5371385*yd - 0.4985314*zd
	g := -0.9692660*xd + 1.8760108*yd + 0.0415560*zd
	bl := 0.0556434*xd - 0.2040259*yd + 1.0572252*zd
	return linearToSRGBByte(r), linearToSRGBByte(g), linearToSRGBByte(bl)
}

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func hslToRGB(h, s, l float64) (uint8, uint8, uint8) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	hp := h / 60
	x := c * (1 - math.Abs(math.Mod(hp, 2)-1))
	var r, g, b float64
	switch {
	case hp < 1:
		r, g, b = c, x, 0
	case hp < 2:
		r, g, b = x, c, 0
	case hp < 3:
		r, g, b = 0, c, x
	case hp < 4:
		r, g, b = 0, x, c
	case hp < 5:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	m := l - c/2
	return uint8(math.Round((r + m) * 255)), uint8(math.Round((g + m) * 255)), uint8(math.Round((b + m) * 255))
}

// Opaque reports whether a color is set and mostly opaque.
func Opaque(c Color) bool { return c.Opaque() }

// ReadableFG keeps text legible against its background.
func ReadableFG(fg, bg Color) Color {
	if !fg.Set || !bg.Set {
		return fg
	}
	lum := func(c Color) int {
		return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
	}
	lf, lb := lum(fg), lum(bg)
	diff := lf - lb
	if diff < 0 {
		diff = -diff
	}
	if diff >= 72 {
		return fg
	}
	if lb >= 128 {
		return activePalette.PageFG
	}
	return activePalette.White
}
