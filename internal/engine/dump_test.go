package engine

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestDumpRendersClassifiedDownload(t *testing.T) {
	loader, target := downloadFixtureLoader(t, "audio/mpeg", "track.mp3")
	h := NewDumpHandler(DumpConfig{
		Loader: loader, Target: target, Width: 80, ViewportH: 20,
		NoJS: true, Budget: DefaultLayoutBudget, Zoom: 1,
	})
	session, err := (&protocol.InProc{Limits: DumpLimits(80, false), EventQueue: 4}).
		Open(context.Background(), 1, h)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	frames := 0
	for ev := range session.Events() {
		if _, ok := ev.Body.(protocol.Frame); ok {
			frames++
		}
	}
	if frames == 0 {
		t.Fatal("dump produced no frame for a classified download")
	}
}

func TestDownloadPlaceholderPage(t *testing.T) {
	u, _ := url.Parse("https://example.test/track.mp3")
	page := downloadPlaceholderPage(&Page{URL: u, Download: true, DownloadName: "track.mp3"})
	if page == nil || page.Root == nil || page.Download {
		t.Fatalf("placeholder = %+v", page)
	}
	if got := page.Title; got != "Download track.mp3" {
		t.Fatalf("title = %q", got)
	}
	if got := page.Root.TextContent(); !strings.Contains(got, "track.mp3") || !strings.Contains(got, u.String()) {
		t.Fatalf("placeholder text = %q", got)
	}
}

func TestDumpWarnsOnBlockedPage(t *testing.T) {
	u, err := url.Parse("https://fixture.test/blocked")
	if err != nil {
		t.Fatal(err)
	}
	fh := &fixtureHost{
		Session: host.NewSession(),
		docs: map[string]fixtureDoc{
			u.String(): {
				data:   []byte(`<html><head><title>Just a moment...</title></head><body>cf_chl_opt challenge-platform</body></html>`),
				ctype:  "text/html; charset=utf-8",
				status: 403,
			},
		},
	}
	h := NewDumpHandler(DumpConfig{
		Loader: NewLoader(fh), Target: u.String(), Width: 80, ViewportH: 20,
		NoJS: true, Budget: DefaultLayoutBudget, Zoom: 1,
	})
	session, err := (&protocol.InProc{Limits: DumpLimits(80, false), EventQueue: 8}).
		Open(context.Background(), 1, h)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	var texts []string
	for ev := range session.Events() {
		if c, ok := ev.Body.(protocol.Console); ok {
			texts = append(texts, c.Text)
		}
	}
	joined := strings.Join(texts, "\n")
	if !strings.Contains(joined, "blocked: challenge (HTTP 403) — Cloudflare browser challenge") ||
		!strings.Contains(joined, "retry with -ignore-blocks") {
		t.Fatalf("console = %q", joined)
	}
}
