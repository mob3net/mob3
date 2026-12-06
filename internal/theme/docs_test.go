package theme

import (
	"os"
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
