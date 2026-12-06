package theme

import (
	"html"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestEveryColorTokenDocumented(t *testing.T) {
	data, err := os.ReadFile("../../docs/themes.md")
	if err != nil {
		t.Fatalf("read themes docs: %v", err)
	}
	docs := string(data)
	for _, token := range colorTokens {
		if !strings.Contains(docs, "`"+token.name+"`") {
			t.Errorf("token %q is missing from docs/themes.md", token.name)
		}
	}
}

func TestGalleryThemesParse(t *testing.T) {
	data, err := os.ReadFile("../../docs/gallery.md")
	if err != nil {
		t.Fatalf("read theme gallery: %v", err)
	}
	blocks := regexp.MustCompile(`(?s)<pre class="theme-json"[^>]*>(.*?)</pre>`).
		FindAllStringSubmatch(string(data), -1)
	if len(blocks) < 6 {
		t.Fatalf("theme gallery has %d themes, want at least 6", len(blocks))
	}
	for i, block := range blocks {
		raw := html.UnescapeString(block[1])
		th, err := Parse([]byte(raw))
		if err != nil {
			t.Errorf("gallery theme %d: %v", i+1, err)
			continue
		}
		if d := colorBrightness(th.Palette.Chrome.White) - colorBrightness(th.Palette.Chrome.SelectedBG); d < 0.35 && d > -0.35 {
			t.Errorf("gallery theme %d selected-surface contrast is too low", i+1)
		}
	}
}

func colorBrightness(c protocol.Color) float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}
