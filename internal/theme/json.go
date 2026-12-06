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
)

// Theme is one parsed theme document.
type Theme struct {
	Version int
	Name    string
	Palette Palette
}

// DefaultTheme is the built-in theme with its document metadata.
func DefaultTheme() Theme {
	return Theme{Version: Version, Name: "Default", Palette: Default()}
}

type document struct {
	Version int                        `json:"version"`
	Name    string                     `json:"name,omitempty"`
	Colors  map[string]json.RawMessage `json:"colors"`
}

type outputDocument struct {
	Version int               `json:"version"`
	Name    string            `json:"name,omitempty"`
	Colors  map[string]string `json:"colors"`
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
	return t, nil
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
	doc := outputDocument{
		Version: version,
		Name:    name,
		Colors:  make(map[string]string, len(colorTokens)),
	}
	for _, token := range colorTokens {
		doc.Colors[token.name] = themeHex(*token.field(&t.Palette))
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
