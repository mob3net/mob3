package engine

import (
	"sort"
	"strings"
	"testing"
)

func TestSelectionJoinsSoftWrappedLines(t *testing.T) {
	layout := &Layout{Frags: []Frag{
		{Kind: FragText, X: 0, Y: 0, W: 5, Text: "hello", SoftWrap: true, WrapSpace: true},
		{Kind: FragText, X: 0, Y: 1, W: 5, Text: "world"},
	}}
	s := Selection{Anchor: CellPos{X: 0, Y: 0}, Cursor: CellPos{X: 4, Y: 1}}
	if got := s.Text(layout); got != "hello world" {
		t.Fatalf("text = %q, want a joined wrapped line", got)
	}

	// A wrapped word is split without a space; joining must not invent one.
	layout.Frags[0].Text = "long"
	layout.Frags[0].W = 4
	layout.Frags[0].WrapSpace = false
	if got := s.Text(layout); got != "longworld" {
		t.Fatalf("broken-word text = %q", got)
	}

	// A space already at the end of the previous line is not duplicated.
	layout.Frags[0].Text = "hello "
	layout.Frags[0].W = 6
	layout.Frags[0].WrapSpace = true
	if got := s.Text(layout); got != "hello world" {
		t.Fatalf("trailing-space text = %q", got)
	}
}

func TestSelectionPreservesHardBreaks(t *testing.T) {
	layout := &Layout{Frags: []Frag{
		{Kind: FragText, X: 0, Y: 0, W: 3, Text: "one"},
		{Kind: FragText, X: 0, Y: 1, W: 3, Text: "two"},
	}}
	s := Selection{Anchor: CellPos{X: 0, Y: 0}, Cursor: CellPos{X: 2, Y: 1}}
	if got := s.Text(layout); got != "one\ntwo" {
		t.Fatalf("text = %q, want a hard break", got)
	}
}

func TestLayoutMarksSoftWrap(t *testing.T) {
	doc := ParseHTML(`<p>` + strings.Repeat("alpha beta ", 12) + `</p>`)
	ly := BuildLayout(doc, nil, 20)
	byRow := map[int][]*Frag{}
	for i := range ly.Frags {
		f := &ly.Frags[i]
		if f.Kind == FragText && strings.TrimSpace(f.Text) != "" {
			byRow[f.Y] = append(byRow[f.Y], f)
		}
	}
	rows := make([]int, 0, len(byRow))
	for y := range byRow {
		rows = append(rows, y)
	}
	if len(rows) < 2 {
		t.Fatalf("paragraph did not wrap: rows=%v", rows)
	}
	sort.Ints(rows)
	first, second := byRow[rows[0]], byRow[rows[1]]
	last := first[len(first)-1]
	if !last.SoftWrap || !last.WrapSpace {
		t.Fatalf("first wrapped line end = %+v, want soft wrap at a space", last)
	}
	s := Selection{
		Anchor: CellPos{X: first[0].X, Y: first[0].Y},
		Cursor: CellPos{X: second[len(second)-1].X + second[len(second)-1].W - 1, Y: second[len(second)-1].Y},
	}
	if got := s.Text(ly); strings.Contains(got, "\n") {
		t.Fatalf("wrapped selection contains a newline: %q", got)
	}
}

func TestLayoutHardBreaksAreNotSoftWrap(t *testing.T) {
	doc := ParseHTML(`<p>one<br>two</p><p>three</p>`)
	ly := BuildLayout(doc, nil, 20)
	one, two, three := textFrag(ly, "one"), textFrag(ly, "two"), textFrag(ly, "three")
	if one == nil || two == nil || three == nil {
		t.Fatalf("missing fragments: %v %v %v", one, two, three)
	}
	if one.SoftWrap || two.SoftWrap {
		t.Fatal("a hard line break was marked as a soft wrap")
	}
	if got := (Selection{Anchor: CellPos{X: one.X, Y: one.Y}, Cursor: CellPos{X: two.X + two.W - 1, Y: two.Y}}).Text(ly); got != "one\ntwo" {
		t.Fatalf("br text = %q", got)
	}
	if got := (Selection{Anchor: CellPos{X: two.X, Y: two.Y}, Cursor: CellPos{X: three.X + three.W - 1, Y: three.Y}}).Text(ly); got != "two\nthree" {
		t.Fatalf("paragraph text = %q", got)
	}
}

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
