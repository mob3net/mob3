package engine

import (
	"strings"
	"testing"
)

func hoverTestSession(t *testing.T, css string) (*Session, *Node, int) {
	t.Helper()
	root := ParseHTML(`<html><body><p><a href="/target">link</a></p><p id="plain">plain</p></body></html>`)
	u := mustParse(t, "https://example.com/page")
	b := newTestSession(40, 10)
	b.Page = &Page{URL: u, Base: u, Root: root, Author: ParseStylesheet(css)}
	b.emitFrames = true
	b.rebuild()
	if len(b.Layout.Links) == 0 {
		t.Fatal("no links")
	}
	top, _ := b.viewport()
	return b, root, top
}

func findHoverFrag(b *Session, text string) *Frag {
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Kind == FragText && f.Text == text {
			return f
		}
	}
	return nil
}

func findHoverFragSubstring(b *Session, text string) *Frag {
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Kind == FragText && strings.Contains(f.Text, text) {
			return f
		}
	}
	return nil
}

func TestHoverPaintFastPath(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { text-decoration: underline; color: #ff0000 }`)
	layout := b.Layout
	baseColor := findHoverFrag(b, "link").Style.Color
	r := b.Layout.Links[0].Rects[0]
	b.HandleMouse(MouseEvent{X: r.X + 1, Y: top + r.Y + 1, Motion: true})
	b.HandleKey("alt-h")
	if b.hoverRebuildPending {
		t.Fatal("paint-only hover scheduled a full rebuild")
	}
	if b.Layout != layout {
		t.Fatal("paint-only hover rebuilt the layout")
	}
	frag := findHoverFrag(b, "link")
	if frag == nil || frag.Style == nil {
		t.Fatal("link fragment missing")
	}
	if want := RGB(0xff, 0, 0); frag.Style.Color != want {
		t.Fatalf("hover color = %+v, want %+v", frag.Style.Color, want)
	}

	b.HandleMouse(MouseEvent{X: b.Width - 1, Y: top + 1, Motion: true})
	b.HandleKey("alt-h")
	if b.hoverRebuildPending {
		t.Fatal("leaving a paint-only hover scheduled a full rebuild")
	}
	frag = findHoverFrag(b, "link")
	if frag == nil || frag.Style == nil || frag.Style.Color != baseColor {
		t.Fatalf("hover color survived leaving the link: %+v, want %+v", frag, baseColor)
	}
}

func TestHoverBackgroundFastPathOnBox(t *testing.T) {
	root := ParseHTML(`<html><body><a id="box" class="box" href="/target">box</a></body></html>`)
	u := mustParse(t, "https://example.com/page")
	b := newTestSession(40, 10)
	b.Page = &Page{URL: u, Base: u, Root: root, Author: ParseStylesheet(`
		.box { display: block; padding: 4px; background: #ffffff; }
		a:hover { background: #ffee00; }
	`)}
	b.emitFrames = true
	b.rebuild()
	if len(b.Layout.Links) == 0 {
		t.Fatal("no links")
	}
	layout := b.Layout
	r := b.Layout.Links[0].Rects[0]
	top, _ := b.viewport()
	b.HandleMouse(MouseEvent{X: r.X + 1, Y: top + r.Y + 1, Motion: true})
	b.HandleKey("alt-h")
	if b.hoverRebuildPending {
		t.Fatal("boxed background hover scheduled a full rebuild")
	}
	if b.Layout != layout {
		t.Fatal("boxed background hover rebuilt the layout")
	}
	want := RGB(0xff, 0xee, 0)
	found := false
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Kind == FragFill && f.Color == want {
			found = true
		}
	}
	if !found {
		t.Fatal("hover background fill color was not repainted")
	}
}

func TestHoverDoesNotRepaintFormControls(t *testing.T) {
	root := ParseHTML(`<html><body>
	<form id="form">
		<input id="field" value="value">
		<button id="go" class="go">Go</button>
		<p><a id="link" href="/next">next</a></p>
	</form>
	</body></html>`)
	u := mustParse(t, "https://example.com/page")
	b := newTestSession(40, 10)
	b.Page = &Page{URL: u, Base: u, Root: root, Author: ParseStylesheet(`
		.go { background: #3298dc; color: #ffffff; }
		a:hover { color: #ff0000; }
	`)}
	b.emitFrames = true
	b.rebuild()
	var button, link *Node
	root.FindAll(func(n *Node) bool {
		switch n.Attr("id") {
		case "go":
			button = n
		case "link":
			link = n
		}
		return false
	})
	if button == nil || link == nil {
		t.Fatal("fixture nodes missing")
	}
	buttonFrag := findHoverFrag(b, "[ Go ]")
	inputFrag := findHoverFragSubstring(b, "[ value")
	if buttonFrag == nil || inputFrag == nil {
		t.Fatal("form control fragments missing")
	}
	buttonStyle, inputStyle := buttonFrag.Style, inputFrag.Style
	// Enter the form from outside, then move from the button to the link. The
	// old non-link subtree is part of the paint-only pass; its controls must
	// keep the widget paint styles instead of picking up their CSS backgrounds.
	b.setPageHover(button)
	b.setPageHover(link)
	if findHoverFrag(b, "[ Go ]").Style != buttonStyle {
		t.Fatal("hover replaced the form button's paint style")
	}
	if findHoverFragSubstring(b, "[ value").Style != inputStyle {
		t.Fatal("hover replaced the form input's paint style")
	}
}

func TestHoverLayoutChangeFallsBack(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { display: block }`)
	r := b.Layout.Links[0].Rects[0]
	b.HandleMouse(MouseEvent{X: r.X + 1, Y: top + r.Y + 1, Motion: true})
	b.HandleKey("alt-h")
	if !b.hoverRebuildPending {
		t.Fatal("layout-changing hover did not schedule a rebuild")
	}
}

func TestHoverBackgroundFallsBack(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { background: #ffee00 }`)
	r := b.Layout.Links[0].Rects[0]
	b.HandleMouse(MouseEvent{X: r.X + 1, Y: top + r.Y + 1, Motion: true})
	b.HandleKey("alt-h")
	if !b.hoverRebuildPending {
		t.Fatal("background-changing hover did not schedule a rebuild")
	}
}

func TestHoverNonLinkFallsBack(t *testing.T) {
	b, root, top := hoverTestSession(t, `p:hover { color: #ff0000 }`)
	var plain *Node
	root.FindAll(func(n *Node) bool {
		if n.Attr("id") == "plain" {
			plain = n
		}
		return false
	})
	if plain == nil {
		t.Fatal("plain paragraph missing")
	}
	if _, ok := b.Layout.Boxes[plain]; !ok {
		t.Fatal("plain paragraph was not laid out")
	}
	box := b.Layout.Boxes[plain]
	b.HandleMouse(MouseEvent{X: box.X + 1, Y: top + box.Y + 1, Motion: true})
	b.HandleKey("alt-h")
	if !b.hoverRebuildPending {
		t.Fatal("non-link hover did not schedule a rebuild")
	}
}

func TestWheelDoesNotHoverUntilRequested(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { color: #ff0000 }`)
	r := b.Layout.Links[0].Rects[0]
	x, y := r.X+1, top+r.Y+1
	b.HandleMouse(MouseEvent{X: x, Y: y, Wheel: 1})
	if b.Hover != -1 || b.HoverNode != nil {
		t.Fatalf("wheel resolved hover without a request: link=%d node=%v", b.Hover, b.HoverNode)
	}
	b.HandleKey("alt-h")
	if b.Hover != 0 || b.HoverNode == nil {
		t.Fatalf("Alt-h hover = %d, node %v", b.Hover, b.HoverNode)
	}
}

func TestMotionDoesNotHoverUntilRequested(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { color: #ff0000 }`)
	r := b.Layout.Links[0].Rects[0]
	x, y := r.X+1, top+r.Y+1
	b.HandleMouse(MouseEvent{X: x, Y: y, Motion: true})
	if b.Hover != -1 || b.HoverNode != nil {
		t.Fatalf("motion resolved hover without a request: link=%d node=%v", b.Hover, b.HoverNode)
	}
	b.HandleKey("alt-h")
	if b.Hover != 0 || b.HoverNode == nil {
		t.Fatalf("Alt-h hover = %d, node %v", b.Hover, b.HoverNode)
	}
}
