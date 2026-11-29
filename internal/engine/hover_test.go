package engine

import (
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

func TestHoverPaintFastPath(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { text-decoration: underline; color: #ff0000 }`)
	layout := b.Layout
	baseColor := findHoverFrag(b, "link").Style.Color
	r := b.Layout.Links[0].Rects[0]
	b.HandleMouse(MouseEvent{X: r.X + 1, Y: top + r.Y + 1, Motion: true})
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

func TestHoverLayoutChangeFallsBack(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { display: block }`)
	r := b.Layout.Links[0].Rects[0]
	b.HandleMouse(MouseEvent{X: r.X + 1, Y: top + r.Y + 1, Motion: true})
	if !b.hoverRebuildPending {
		t.Fatal("layout-changing hover did not schedule a rebuild")
	}
}

func TestHoverBackgroundFallsBack(t *testing.T) {
	b, _, top := hoverTestSession(t, `a:hover { background: #ffee00 }`)
	r := b.Layout.Links[0].Rects[0]
	b.HandleMouse(MouseEvent{X: r.X + 1, Y: top + r.Y + 1, Motion: true})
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
	if !b.hoverRebuildPending {
		t.Fatal("non-link hover did not schedule a rebuild")
	}
}
