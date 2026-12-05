package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestAutomationResize(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>` + strings.Repeat("resize ", 40) + `</p></body></html>`,
	})
	ctx := context.Background()
	if _, err := a.RunCommand(ctx, "navigate", json.RawMessage(`{"url":"https://example.com/"}`)); err != nil {
		t.Fatal(err)
	}
	got, err := a.RunCommand(ctx, "resize", json.RawMessage(`{"width":100,"height":40}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Page: 100x") || !strings.Contains(got, "Viewport: 100x") {
		t.Fatalf("snapshot after resize = %q", got)
	}
	if a.b.Width != 100 || a.b.Height != 40 {
		t.Fatalf("size = %dx%d", a.b.Width, a.b.Height)
	}
	for _, args := range []string{
		`{"width":19,"height":40}`,
		`{"width":100,"height":4}`,
	} {
		if _, err := a.RunCommand(ctx, "resize", json.RawMessage(args)); err == nil {
			t.Fatalf("resize accepted %s", args)
		}
	}
}
