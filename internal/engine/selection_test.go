package engine

import (
	"strings"
	"testing"
)

func TestSelectionOrderTextAndSummary(t *testing.T) {
	layout := &Layout{Frags: []Frag{
		{Kind: FragText, X: 0, Y: 0, W: 5, Text: "hello"},
		{Kind: FragText, X: 0, Y: 1, W: 5, Text: "world"},
	}}
	s := Selection{Anchor: CellPos{X: 0, Y: 0}, Cursor: CellPos{X: 4, Y: 1}}
	if !s.Has() {
		t.Fatal("selection is empty")
	}
	a, c := s.Order()
	if a != (CellPos{X: 0, Y: 0}) || c != (CellPos{X: 4, Y: 1}) {
		t.Fatalf("order = %+v %+v", a, c)
	}
	if got := s.Text(layout); got != "hello\nworld" {
		t.Fatalf("text = %q", got)
	}
	if got := s.Summary(layout); !strings.Contains(got, "11 chars") {
		t.Fatalf("summary = %q", got)
	}
	s.Clear()
	if s.Has() || s.Text(layout) != "" {
		t.Fatal("clear did not reset the selection")
	}
}

func TestSelectionBackwardWithinFragment(t *testing.T) {
	layout := &Layout{Frags: []Frag{{Kind: FragText, X: 0, Y: 0, W: 5, Text: "hello"}}}
	forward := Selection{Anchor: CellPos{X: 1, Y: 0}, Cursor: CellPos{X: 4, Y: 0}}
	backward := Selection{Anchor: CellPos{X: 4, Y: 0}, Cursor: CellPos{X: 1, Y: 0}}
	if got := forward.Text(layout); got != "ello" {
		t.Fatalf("forward text = %q", got)
	}
	if got := backward.Text(layout); got != "ello" {
		t.Fatalf("backward text = %q", got)
	}
}

func TestSelectionStaysInColumn(t *testing.T) {
	// A sidebar and the article share rows. Dragging within the article must
	// not sweep the sidebar into the selection just because the rows overlap.
	layout := &Layout{Frags: []Frag{
		{Kind: FragText, X: 0, Y: 0, W: 3, Text: "nav"},
		{Kind: FragText, X: 0, Y: 1, W: 3, Text: "nav"},
		{Kind: FragText, X: 10, Y: 0, W: 10, Text: "main one"},
		{Kind: FragText, X: 10, Y: 1, W: 10, Text: "main two"},
	}}
	s := Selection{Anchor: CellPos{X: 10, Y: 0}, Cursor: CellPos{X: 19, Y: 1}}
	if got := s.Text(layout); got != "main one\nmain two" {
		t.Fatalf("text = %q", got)
	}

	g := NewGrid(40, 4, RGB(0, 0, 0), RGB(255, 255, 255))
	s.Paint(g, layout, 0, 0, 4)
	selBG := RGB(0x2f, 0x6f, 0xbf)
	if got := g.Cells[0].BG; got == selBG {
		t.Fatal("sidebar text was highlighted")
	}
	if got := g.Cells[10].BG; got != selBG {
		t.Fatalf("main text was not highlighted: %+v", got)
	}
}

func TestSelectionSkipsSidebarInLayout(t *testing.T) {
	doc := ParseHTML(`<html><body>
		<div style="position:absolute;left:0;top:0;width:80px">
			<p style="margin:0">NAV ONE</p><p style="margin:0">NAV TWO</p><p style="margin:0">NAV THREE</p><p style="margin:0">NAV FOUR</p>
		</div>
		<div style="position:absolute;left:160px;top:0;width:320px">
			<p style="margin:0">MAIN ONE</p><p style="margin:0">MAIN TWO</p><p style="margin:0">MAIN THREE</p><p style="margin:0">MAIN FOUR</p>
		</div>
	</body></html>`)
	ly := BuildLayout(doc, nil, 60)
	var navRow, mainFirst, mainLast *Frag
	for i := range ly.Frags {
		f := &ly.Frags[i]
		if f.Kind != FragText {
			continue
		}
		switch {
		case f.Text == "NAV" && f.X == 0:
			if navRow == nil || f.Y < navRow.Y {
				navRow = f
			}
		case f.Text == "MAIN" && f.X >= 20:
			if mainFirst == nil || f.Y < mainFirst.Y {
				mainFirst = f
			}
		case f.Text == "FOUR" && f.X >= 20:
			if mainLast == nil || f.Y > mainLast.Y {
				mainLast = f
			}
		}
	}
	if navRow == nil || mainFirst == nil || mainLast == nil {
		for i := range ly.Frags {
			f := &ly.Frags[i]
			if f.Kind == FragText {
				t.Logf("frag %d: x=%d y=%d w=%d %q", i, f.X, f.Y, f.W, f.Text)
			}
		}
		t.Fatalf("missing fragments: nav=%v first=%v last=%v", navRow, mainFirst, mainLast)
	}
	if navRow.Y != mainFirst.Y {
		t.Fatalf("sidebar and article did not share a row: nav y=%d main y=%d", navRow.Y, mainFirst.Y)
	}
	s := Selection{
		Anchor: CellPos{X: mainFirst.X, Y: mainFirst.Y},
		Cursor: CellPos{X: mainLast.X + mainLast.W - 1, Y: mainLast.Y},
	}
	got := s.Text(ly)
	if got != "MAIN ONE\nMAIN TWO\nMAIN THREE\nMAIN FOUR" {
		t.Fatalf("selection = %q", got)
	}
}
