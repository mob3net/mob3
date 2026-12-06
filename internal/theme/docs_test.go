package theme

import (
	"html"
	"os"
	"regexp"
	"strings"
	"testing"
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
		if _, err := Parse([]byte(raw)); err != nil {
			t.Errorf("gallery theme %d: %v", i+1, err)
		}
	}
}
