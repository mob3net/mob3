package engine

import (
	"os"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func newDismissSession(t *testing.T, html string) *Session {
	t.Helper()
	b := newTestSession(40, 10)
	b.Interactive = true
	u := mustParse(t, "https://example.com/overlay")
	b.Page = &Page{URL: u, Base: u, Root: ParseHTML(html)}
	b.URL = u
	b.rebuild()
	return b
}

const dismissPage = `<html><body>
<div id="sticky" style="position:sticky;top:0;height:32px;background:#eef">Sticky bar</div>
<div id="fixed" style="position:fixed;top:16px;right:0;width:80px;height:48px;background:#fee;z-index:5">Panel</div>
<div style="height:400px">Body text</div>
</body></html>`

func dismissLabelFor(b *Session, id string) string {
	for _, h := range b.HintItems {
		if t := b.HintTargetAt(h.Target); t.Node != nil && t.Node.Attr("id") == id {
			return h.Label
		}
	}
	return ""
}

func TestDismissHintsListAllOverlays(t *testing.T) {
	b := newDismissSession(t, dismissPage)
	b.HandleKey("x")
	if !b.LinkHints || b.HintMode != protocol.HintDismiss {
		t.Fatalf("dismiss hints active=%v mode=%v status=%q", b.LinkHints, b.HintMode, b.status)
	}
	if len(b.HintTargets) != 2 || len(b.HintItems) != 2 {
		t.Fatalf("targets=%d items=%d, want two overlays", len(b.HintTargets), len(b.HintItems))
	}
	if b.status != "Choose overlay to close (Esc cancels)" {
		t.Fatalf("status = %q", b.status)
	}
	seenLabels := map[string]bool{}
	seenCells := map[int]bool{}
	for _, h := range b.HintItems {
		tg := b.HintTargetAt(h.Target)
		if !tg.Dismiss || tg.Node == nil || tg.Link != -1 {
			t.Fatalf("target %d = %+v, want a dismiss node target", h.Target, tg)
		}
		if tg.Rect.W != 1 || tg.Rect.H != 1 {
			t.Fatalf("label rect = %+v, want one cell", tg.Rect)
		}
		key := tg.Rect.Y*b.Layout.Width + tg.Rect.X
		if seenCells[key] {
			t.Fatalf("label cells overlap at (%d,%d)", tg.Rect.X, tg.Rect.Y)
		}
		seenCells[key] = true
		if h.Label == "" || seenLabels[h.Label] {
			t.Fatalf("label %q is empty or duplicated", h.Label)
		}
		seenLabels[h.Label] = true
	}
	if !seenLabels["a"] || !seenLabels["b"] {
		t.Fatalf("labels = %v, want generated a and b instead of page text", seenLabels)
	}
	if dismissLabelFor(b, "fixed") == "" || dismissLabelFor(b, "sticky") == "" {
		t.Fatalf("missing overlay labels: %+v", b.HintItems)
	}
}

func TestDismissHintKeyRemovesOverlay(t *testing.T) {
	b := newDismissSession(t, dismissPage)
	fixed := findByID(b.Page.Root, "fixed")
	sticky := findByID(b.Page.Root, "sticky")
	if fixed == nil || sticky == nil {
		t.Fatal("fixture elements missing")
	}

	b.HandleKey("x")
	for _, ch := range dismissLabelFor(b, "fixed") {
		b.HandleKey(string(ch))
	}
	if fixed.Parent != nil || findByID(b.Page.Root, "fixed") != nil {
		t.Fatal("chosen overlay was not detached")
	}
	if b.LinkHints {
		t.Fatal("hint mode stayed active after closing the overlay")
	}
	if b.status != "Closed overlay" {
		t.Fatalf("status = %q", b.status)
	}

	b.HandleKey("x")
	if len(b.HintTargets) != 1 {
		t.Fatalf("remaining targets = %d, want the sticky bar", len(b.HintTargets))
	}
	for _, ch := range dismissLabelFor(b, "sticky") {
		b.HandleKey(string(ch))
	}
	if sticky.Parent != nil {
		t.Fatal("sticky bar was not detached")
	}

	b.HandleKey("x")
	if b.LinkHints || b.status != "No overlays to close" {
		t.Fatalf("empty dismiss mode: active=%v status=%q", b.LinkHints, b.status)
	}
}

func TestDismissHintEscCancels(t *testing.T) {
	b := newDismissSession(t, dismissPage)
	b.HandleKey("x")
	b.HandleKey("esc")
	if b.LinkHints {
		t.Fatal("Esc left dismiss hints active")
	}
	if findByID(b.Page.Root, "fixed") == nil || findByID(b.Page.Root, "sticky") == nil {
		t.Fatal("Esc removed an overlay")
	}
}

func TestDismissHintsIgnoreTinyOverlays(t *testing.T) {
	b := newDismissSession(t, `<html><body>
<div style="position:fixed;top:0;left:0;width:16px;height:16px;background:#f00"></div>
<div style="height:400px">Body text</div>
</body></html>`)
	b.HandleKey("x")
	if b.LinkHints || b.status != "No overlays to close" {
		t.Fatalf("tiny overlay: active=%v status=%q", b.LinkHints, b.status)
	}
}

func TestDismissHintsSurviveRebuild(t *testing.T) {
	b := newDismissSession(t, dismissPage)
	b.HandleKey("x")
	b.rebuild()
	if !b.LinkHints || b.HintMode != protocol.HintDismiss {
		t.Fatalf("rebuild dropped dismiss hints: active=%v mode=%v", b.LinkHints, b.HintMode)
	}
}

func TestDismissHintsSendFrontendEvent(t *testing.T) {
	b := newDismissSession(t, dismissPage)
	sink := &codecSink{}
	b.sessionOut = sink
	b.HandleKey("x")
	if !b.HintsFrontend || !b.LinkHints {
		t.Fatalf("frontend hints active=%v sent=%v status=%q", b.LinkHints, b.HintsFrontend, b.status)
	}
	ev, _, err := protocol.DecodeEvent(sink.buf, protocol.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	hints, ok := ev.Body.(protocol.Hints)
	if !ok || hints.Mode != protocol.HintDismiss || len(hints.Items) != 2 {
		t.Fatalf("event = %#v", ev.Body)
	}
	for _, item := range hints.Items {
		if item.Link || item.Href != "" {
			t.Fatalf("dismiss item carries link data: %+v", item)
		}
	}
}

func TestDismissHintsPaintNothingWhenIdle(t *testing.T) {
	b := newDismissSession(t, dismissPage)
	b.draw()
	for _, c := range b.frameBuf.Cells {
		if c.R == '×' {
			t.Fatal("idle frame painted a close control")
		}
	}
	b.HandleKey("x")
	b.draw()
	for _, c := range b.frameBuf.Cells {
		if c.R == '×' {
			t.Fatal("dismiss mode painted a close control into the page")
		}
	}
}

func TestDismissFixtureCandidates(t *testing.T) {
	data, err := os.ReadFile("testdata/pages/overlay-dismiss.html")
	if err != nil {
		t.Fatal(err)
	}
	root := ParseHTML(string(data))
	ly := BuildLayoutViewportDeadline(root, fixtureAuthorRules(root), 80, 24, false, time.Time{})
	found := map[string]bool{}
	for i := range ly.dismisses {
		found[ly.dismisses[i].node.Attr("class")] = true
	}
	for _, want := range []string{"banner", "notice"} {
		if !found[want] {
			t.Fatalf("fixture dismiss candidates = %v, missing %q", found, want)
		}
	}
}
