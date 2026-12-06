package theme

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

const (
	// Version is the theme schema version this build understands.
	Version = 1
	// MaxBytes caps one serialized theme.
	MaxBytes = 64 << 10
	// MaxArtLines caps the start-page art block.
	MaxArtLines = 32
	// MaxArtColumns caps one art line in runes.
	MaxArtColumns = 200
	// MaxArtBytes caps the whole art block.
	MaxArtBytes = 8 << 10
)

// Theme is one parsed theme document.
type Theme struct {
	Version int
	Name    string
	Author  string
	Palette Palette
	Start   StartPage
}

// DefaultTheme is the built-in theme with its document metadata.
func DefaultTheme() Theme {
	return Theme{
		Version: Version,
		Name:    "Default",
		Author:  "mob3",
		Palette: Default(),
		Start:   StartPage{FG: rgb(0x2f, 0x6f, 0xbf)},
	}
}

type document struct {
	Version int                        `json:"version"`
	Author  string                     `json:"author,omitempty"`
	Name    string                     `json:"name,omitempty"`
	Colors  map[string]json.RawMessage `json:"colors"`
	Start   *startDocument             `json:"start,omitempty"`
}

type startDocument struct {
	Align string   `json:"align,omitempty"`
	FG    string   `json:"fg,omitempty"`
	BG    string   `json:"bg,omitempty"`
	Art   []string `json:"art,omitempty"`
}

type outputDocument struct {
	Version int               `json:"version"`
	Author  string            `json:"author,omitempty"`
	Name    string            `json:"name,omitempty"`
	Colors  map[string]string `json:"colors"`
	Start   *startDocument    `json:"start,omitempty"`
}

// Parse reads one theme document. Missing values keep the default palette,
// unknown tokens are ignored and an invalid known token rejects the document.
func Parse(data []byte) (Theme, error) {
	t := DefaultTheme()
	if len(data) == 0 {
		return t, fmt.Errorf("theme is empty")
	}
	if len(data) > MaxBytes {
		return t, fmt.Errorf("theme is larger than %d bytes", MaxBytes)
	}
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		return t, fmt.Errorf("theme JSON: %w", err)
	}
	if doc.Version == 0 {
		doc.Version = Version
	}
	if doc.Version != Version {
		return t, fmt.Errorf("unsupported theme version %d", doc.Version)
	}
	t.Version = doc.Version
	if author := cleanName(doc.Author); author != "" {
		t.Author = author
	}
	if name := cleanName(doc.Name); name != "" {
		t.Name = name
	}
	for token, raw := range doc.Colors {
		field, ok := colorTokenIndex[token]
		if !ok {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return t, fmt.Errorf("theme token %q must be a string", token)
		}
		color, err := parseHex(value)
		if err != nil {
			return t, fmt.Errorf("theme token %q: %w", token, err)
		}
		*field(&t.Palette) = color
	}
	if doc.Start != nil {
		start, err := parseStart(*doc.Start)
		if err != nil {
			return t, err
		}
		t.Start = start
	}
	return t, nil
}

func parseStart(doc startDocument) (StartPage, error) {
	align, ok := normalizeAlign(doc.Align)
	if !ok {
		return StartPage{}, fmt.Errorf("theme start align must be one of top-left, top, top-right, left, center, right, bottom-left, bottom, bottom-right")
	}
	start := StartPage{Align: align, FG: rgb(0x2f, 0x6f, 0xbf)}
	if doc.FG != "" {
		fg, err := parseHex(doc.FG)
		if err != nil {
			return StartPage{}, fmt.Errorf("theme start fg: %w", err)
		}
		start.FG = fg
	}
	if doc.BG != "" {
		bg, err := parseHex(doc.BG)
		if err != nil {
			return StartPage{}, fmt.Errorf("theme start bg: %w", err)
		}
		start.BG = bg
	}
	if len(doc.Art) > MaxArtLines {
		return StartPage{}, fmt.Errorf("theme art has %d lines, maximum is %d", len(doc.Art), MaxArtLines)
	}
	total := 0
	lines := make([]string, 0, len(doc.Art))
	for i, raw := range doc.Art {
		if strings.ContainsAny(raw, "\r\n") {
			return StartPage{}, fmt.Errorf("theme art line %d contains a newline", i+1)
		}
		line := protocol.StripControls(raw)
		if len([]rune(line)) > MaxArtColumns {
			return StartPage{}, fmt.Errorf("theme art line %d is wider than %d cells", i+1, MaxArtColumns)
		}
		total += len(line)
		if total > MaxArtBytes {
			return StartPage{}, fmt.Errorf("theme art is larger than %d bytes", MaxArtBytes)
		}
		lines = append(lines, line)
	}
	start.Art = lines
	return start, nil
}

// normalizeAlign accepts the nine positions and the common side aliases.
func normalizeAlign(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "center", "middle", "center-center":
		return "center", true
	case "top", "top-center", "top-middle":
		return "top", true
	case "bottom", "bottom-center", "bottom-middle":
		return "bottom", true
	case "left", "center-left", "middle-left":
		return "left", true
	case "right", "center-right", "middle-right":
		return "right", true
	case "top-left", "left-top":
		return "top-left", true
	case "top-right", "right-top":
		return "top-right", true
	case "bottom-left", "left-bottom":
		return "bottom-left", true
	case "bottom-right", "right-bottom":
		return "bottom-right", true
	}
	return "", false
}

// Marshal emits the complete canonical theme document.
func (t Theme) Marshal() ([]byte, error) {
	version := t.Version
	if version == 0 {
		version = Version
	}
	name := cleanName(t.Name)
	if name == "" {
		name = "Custom"
	}
	author := cleanName(t.Author)
	if author == "" {
		author = "mob3"
	}
	doc := outputDocument{
		Version: version,
		Author:  author,
		Name:    name,
		Colors:  make(map[string]string, len(colorTokens)),
	}
	for _, token := range colorTokens {
		c := *token.field(&t.Palette)
		if c.Set {
			doc.Colors[token.name] = themeHex(c)
		}
	}
	if len(t.Start.Art) > 0 {
		align := t.Start.Align
		if align == "" {
			align = "center"
		}
		start := &startDocument{Align: align, Art: append([]string(nil), t.Start.Art...)}
		if t.Start.FG.Set {
			start.FG = themeHex(t.Start.FG)
		}
		if t.Start.BG.Set {
			start.BG = themeHex(t.Start.BG)
		}
		doc.Start = start
	}
	return json.MarshalIndent(doc, "", "  ")
}

// DefaultJSON returns the built-in theme as canonical JSON.
func DefaultJSON() ([]byte, error) {
	return DefaultTheme().Marshal()
}

func cleanName(value string) string {
	value = protocol.StripControls(strings.TrimSpace(value))
	runes := []rune(value)
	if len(runes) > 80 {
		runes = runes[:80]
	}
	return string(runes)
}

func parseHex(value string) (protocol.Color, error) {
	s := strings.TrimSpace(value)
	if len(s) == 4 && s[0] == '#' {
		s = string([]byte{'#', s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	if len(s) != 7 || s[0] != '#' {
		return protocol.Color{}, fmt.Errorf("want #rgb or #rrggbb, got %q", value)
	}
	var rgb [3]uint8
	for i := 0; i < 3; i++ {
		hi, ok := hexNibble(s[1+i*2])
		if !ok {
			return protocol.Color{}, fmt.Errorf("want #rgb or #rrggbb, got %q", value)
		}
		lo, ok := hexNibble(s[2+i*2])
		if !ok {
			return protocol.Color{}, fmt.Errorf("want #rgb or #rrggbb, got %q", value)
		}
		rgb[i] = hi<<4 | lo
	}
	return protocol.Color{R: rgb[0], G: rgb[1], B: rgb[2], A: 255, Set: true}, nil
}

func hexNibble(b byte) (uint8, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}

func themeHex(c protocol.Color) string {
	const digits = "0123456789abcdef"
	return string([]byte{
		'#',
		digits[c.R>>4], digits[c.R&0xf],
		digits[c.G>>4], digits[c.G&0xf],
		digits[c.B>>4], digits[c.B&0xf],
	})
}
