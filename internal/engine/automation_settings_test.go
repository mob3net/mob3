package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestAutomationSettings(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>settings page</p></body></html>`,
	})
	if err := a.Navigate(context.Background(), "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	got, err := a.RunCommand(context.Background(), "settings", json.RawMessage(
		`{"user_agent":"TestAgent/1.0","ignore_blocks":true,"layout_budget":"high","graphics":"blocks"}`))
	if err != nil {
		t.Fatal(err)
	}
	var result automationSettingsResult
	if err := json.Unmarshal([]byte(got), &result); err != nil {
		t.Fatalf("result is not JSON: %v: %s", err, got)
	}
	if result.Graphics != "blocks" || result.UserAgent != "TestAgent/1.0" ||
		!result.IgnoreBlocks || result.LayoutBudget != "high" || !result.ReloadRequired {
		t.Fatalf("result = %+v", result)
	}
	if a.b.loader.NoImages {
		t.Fatal("images stayed disabled in blocks mode")
	}
	if a.b.loader.RequestUserAgent() != "TestAgent/1.0" {
		t.Fatalf("user agent = %q", a.b.loader.RequestUserAgent())
	}
	if !a.b.loader.IgnoreBlocks {
		t.Fatal("ignore_blocks was not applied")
	}
	if a.b.LayoutBudget.Name != "high" {
		t.Fatalf("layout budget = %q", a.b.LayoutBudget.Name)
	}

	got, err = a.RunCommand(context.Background(), "settings", nil)
	if err != nil {
		t.Fatal(err)
	}
	result = automationSettingsResult{}
	if err := json.Unmarshal([]byte(got), &result); err != nil {
		t.Fatal(err)
	}
	if result.ReloadRequired || result.Graphics != "blocks" || result.LayoutBudget != "high" {
		t.Fatalf("read-back = %+v", result)
	}

	if _, err := a.RunCommand(context.Background(), "settings", json.RawMessage(`{"graphics":"none"}`)); err != nil {
		t.Fatal(err)
	}
	if !a.b.loader.NoImages {
		t.Fatal("images were not disabled again")
	}
}

func TestAutomationSettingsValidation(t *testing.T) {
	a := newTestAutomation(t, map[string]string{"/": `<html><body><p>x</p></body></html>`})
	if err := a.Navigate(context.Background(), "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	oldUA := a.b.loader.RequestUserAgent()
	for _, args := range []string{
		`{"graphics":"auto"}`,
		`{"graphics":"kitty"}`,
		`{"layout_budget":"huge"}`,
		`{"user_agent":"Changed/1","layout_budget":"huge"}`,
	} {
		if _, err := a.RunCommand(context.Background(), "settings", json.RawMessage(args)); err == nil {
			t.Fatalf("settings accepted %s", args)
		}
	}
	if got := a.b.loader.RequestUserAgent(); got != oldUA {
		t.Fatalf("invalid settings changed the user agent to %q", got)
	}
}

func TestAutomationSettingsReportsTruncation(t *testing.T) {
	a := newTestAutomation(t, map[string]string{"/": `<html><body><p>x</p></body></html>`})
	if err := a.Navigate(context.Background(), "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if a.b.Layout == nil {
		t.Fatal("no layout")
	}
	a.b.Layout.Truncated = true
	got, err := a.RunCommand(context.Background(), "settings", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"truncated":true`) {
		t.Fatalf("result = %s", got)
	}
}
