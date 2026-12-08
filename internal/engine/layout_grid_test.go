package engine

import (
	"strings"
	"testing"
)

func TestGridAutoTrackSizedToContent(t *testing.T) {
	// `auto 1fr` is the common thumbnail + text pattern. The auto track must
	// take the thumbnail's content width instead of collapsing to one cell for
	// the fr track to fill; otherwise images are squeezed into a vertical strip.
	ly := build(`<div style="display:grid;grid-template-columns:auto 1fr;gap:8px">`+
		`<span style="display:inline-block;width:100%">ABC</span>`+
		`<div>Story starts here</div></div>`, 40)
	find := func(text string) *Frag {
		for i := range ly.Frags {
			if ly.Frags[i].Kind == FragText && ly.Frags[i].Text == text {
				return &ly.Frags[i]
			}
		}
		return nil
	}
	thumb, story := find("ABC"), find("Story")
	if thumb == nil || story == nil {
		t.Fatalf("missing fragments: thumb=%v story=%v", thumb, story)
	}
	if thumb.W != 3 {
		t.Fatalf("thumbnail width = %d, want 3", thumb.W)
	}
	// Auto track (3) + gap (1) puts the text column at 4.
	if story.X != thumb.X+thumb.W+1 {
		t.Fatalf("story text x = %d, want %d (auto track must be content-sized)", story.X, thumb.X+thumb.W+1)
	}
}

func TestSplitGridTemplateShorthand(t *testing.T) {
	rows, cols, areas, ok := splitGridTemplate("min-content 1fr min-content / 12.25rem minmax(0,1fr)")
	if !ok || rows != "min-content 1fr min-content" || cols != "12.25rem minmax(0,1fr)" || areas != "" {
		t.Fatalf("plain shorthand = %q / %q / %q ok=%v", rows, cols, areas, ok)
	}
	rows, cols, areas, ok = splitGridTemplate(`"side main" 1fr / 12rem minmax(0,1fr)`)
	if !ok || rows != "" || cols != "12rem minmax(0,1fr)" || !strings.Contains(areas, `"side main"`) {
		t.Fatalf("area shorthand = %q / %q / %q ok=%v", rows, cols, areas, ok)
	}
	if rows, cols, areas, ok = splitGridTemplate("none"); !ok || rows != "" || cols != "" || areas != "" {
		t.Fatalf("none shorthand = %q / %q / %q ok=%v", rows, cols, areas, ok)
	}
	if rows, cols, areas, ok = splitGridTemplate(`"side main" "footer footer"`); !ok || rows != "" || cols != "" || !strings.Contains(areas, "footer") {
		t.Fatalf("area-only shorthand = %q / %q / %q ok=%v", rows, cols, areas, ok)
	}
}

func TestGridTemplateShorthandColumns(t *testing.T) {
	// The shorthand's fixed first track must stay 12rem wide instead of
	// leaving the engine to split the columns from grid-template-areas.
	ly := build(`<div style="display:grid;grid-template:auto / 12rem minmax(0,1fr);grid-template-areas:'side main'">`+
		`<div style="grid-area:side">Side</div>`+
		`<div style="grid-area:main">Main content</div></div>`, 80)
	var main *Frag
	for i := range ly.Frags {
		if ly.Frags[i].Kind == FragText && ly.Frags[i].Text == "Main" {
			main = &ly.Frags[i]
		}
	}
	if main == nil {
		t.Fatal("missing main content")
	}
	if main.X < 20 || main.X > 30 {
		t.Fatalf("main column x = %d, want it after the 12rem sidebar", main.X)
	}
}

func TestResolveGridTracksAutoContent(t *testing.T) {
	tracks := parseGridTracks("auto 1fr", 40, 16)
	widths := resolveGridTracks(tracks, 40, 1, []int{12, 0}, []int{4, 0})
	if widths[0] != 12 || widths[1] != 27 {
		t.Fatalf("widths = %v, want auto=12 fr=27", widths)
	}

	// A very wide auto item yields space instead of starving the fr track, and
	// the final scale keeps the row inside the container.
	widths = resolveGridTracks(tracks, 10, 1, []int{30, 0}, []int{30, 0})
	if widths[0]+widths[1] > 10 || widths[1] < 1 {
		t.Fatalf("narrow widths = %v, want the row to fit with a non-empty fr track", widths)
	}

	// Without a fr track, leftover space is still shared between auto tracks so
	// plain `auto auto` grids keep filling the row.
	tracks = parseGridTracks("auto auto", 20, 16)
	widths = resolveGridTracks(tracks, 20, 0, []int{2, 2}, []int{2, 2})
	if widths[0] != 10 || widths[1] != 10 {
		t.Fatalf("auto auto widths = %v, want an even split", widths)
	}
}

func TestGridNamedAreasAndAutoTrack(t *testing.T) {
	ly := build(`<div style="display:grid;grid-template-columns:minmax(0,1fr) auto;grid-template-areas:'heading cta' 'promos promos'">`+
		`<div style="grid-area:heading">head</div>`+
		`<div style="grid-area:promos">alpha beta gamma delta</div>`+
		`<a style="grid-area:cta">View more</a></div>`, 40)
	find := func(text string) *Frag {
		for i := range ly.Frags {
			if ly.Frags[i].Kind == FragText && ly.Frags[i].Text == text {
				return &ly.Frags[i]
			}
		}
		return nil
	}
	head, alpha, view, more := find("head"), find("alpha"), find("View"), find("more")
	if head == nil || alpha == nil || view == nil || more == nil {
		t.Fatalf("missing fragments: head=%v alpha=%v view=%v more=%v", head, alpha, view, more)
	}
	if alpha.Y <= head.Y {
		t.Fatalf("full-width area did not start a new row: head y=%d alpha y=%d", head.Y, alpha.Y)
	}
	if view.Y != more.Y {
		t.Fatalf("auto track collapsed: View y=%d more y=%d", view.Y, more.Y)
	}
}

func TestNamedGridLines(t *testing.T) {
	rules := ParseStylesheet(`.g{display:grid;grid-template-columns:[a] repeat(4,1fr) [b]}.item{grid-column:a/b}`)
	doc := ParseHTML(`<html><body><div class="g"><div class="item">` + strings.Repeat("word ", 30) + `</div></div></body></html>`)
	ly := BuildLayout(doc, rules, 40)
	lines := map[int]bool{}
	for _, f := range ly.Frags {
		if f.Kind == FragText {
			lines[f.Y] = true
		}
	}
	if len(lines) > 8 {
		t.Fatalf("named-line grid item wrapped to %d lines, want the four-track span", len(lines))
	}
}

func TestGridAutoItemStaysInItsTrack(t *testing.T) {
	doc := ParseHTML(`<div style="display:grid;grid-template-columns:120px 120px">` +
		`<div id="a">alpha alpha alpha alpha alpha</div>` +
		`<div id="b">beta beta beta beta beta</div></div>`)
	ly := BuildLayout(doc, nil, 80)
	var a, b *Node
	doc.FindAll(func(n *Node) bool {
		switch n.Attr("id") {
		case "a":
			a = n
		case "b":
			b = n
		}
		return false
	})
	if a == nil || b == nil {
		t.Fatal("grid items missing")
	}
	ra, rb := ly.Boxes[a], ly.Boxes[b]
	if ra.W != 15 || rb.W != 15 {
		t.Fatalf("auto grid item widths = %d and %d, want 15 each", ra.W, rb.W)
	}
	if rb.X-ra.X != 15 {
		t.Fatalf("second column x offset = %d, want 15", rb.X-ra.X)
	}
}

func TestGridDenseTracksJudgedByItemWidth(t *testing.T) {
	// A page grid uses many narrow tracks (24 of 3-4 cells) but its cards span
	// 6-12 tracks, so their text is wide. The dense-grid fallback must judge
	// the placed items, not the average track, or the whole grid collapses
	// into a single left-aligned column.
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:repeat(24,1fr);column-gap:16px">` +
		`<div id="center" style="grid-column:7/span 12">centre lead story</div>` +
		`<div id="left" style="grid-column:1/span 6;grid-row:1">left rail</div>` +
		`<div id="right" style="grid-column:19/span 6;grid-row:1">right rail</div>` +
		`</div></body></html>`)
	ly := BuildLayout(doc, nil, 120)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	center, left, right := box["center"], box["left"], box["right"]
	if center.W < 20 {
		t.Fatalf("lead card width = %d cells, want its 12-track span", center.W)
	}
	// The left and right rails are declared on row 1 after the lead card in
	// the DOM, so they must stay level with it instead of wrapping below.
	if left.Y != center.Y || right.Y != center.Y {
		t.Fatalf("rails not on the lead row: center y=%d left y=%d right y=%d", center.Y, left.Y, right.Y)
	}
	if !(left.X < center.X && center.X < right.X) {
		t.Fatalf("columns out of order: left x=%d center x=%d right x=%d", left.X, center.X, right.X)
	}
}

func TestGridExplicitRowBeatsDOMOrder(t *testing.T) {
	// A centre card written first and side cards with grid-row:1 later in the
	// DOM form one row, as they would in a browser.
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr 2fr 1fr;gap:8px">` +
		`<div id="mid" style="grid-column:2;grid-row:1">middle</div>` +
		`<div id="left" style="grid-column:1;grid-row:1">left side</div>` +
		`<div id="right" style="grid-column:3;grid-row:1">right side</div>` +
		`</div></body></html>`)
	ly := BuildLayout(doc, nil, 80)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	mid, left, right := box["mid"], box["left"], box["right"]
	if left.Y != mid.Y || right.Y != mid.Y {
		t.Fatalf("explicit row split: mid y=%d left y=%d right y=%d", mid.Y, left.Y, right.Y)
	}
	if !(left.X < mid.X && mid.X < right.X) {
		t.Fatalf("columns out of order: left x=%d mid x=%d right x=%d", left.X, mid.X, right.X)
	}
}

func TestGridAreaShorthandPlacesColumn(t *testing.T) {
	// `grid-area: 1/2` is the row/column shorthand, not a named area. A media
	// card written after the text card must land in the second column.
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr 2fr;gap:8px">` +
		`<div id="text" style="grid-area:1/1">headline</div>` +
		`<div id="media" style="grid-area:1/2">image</div>` +
		`</div></body></html>`)
	ly := BuildLayout(doc, nil, 90)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	text, media := box["text"], box["media"]
	if media.X <= text.X+text.W {
		t.Fatalf("media x=%d does not start after text (x=%d w=%d)", media.X, text.X, text.W)
	}
	if media.W < 2*text.W-1 {
		t.Fatalf("media width=%d, want the 2fr column, text=%d", media.W, text.W)
	}
}

func TestGridJoinedTrackValues(t *testing.T) {
	// var() substitution is textual, so `var(--w)minmax(0,1fr)` can arrive as
	// `389pxminmax(0,1fr)`. The CSS tokenizer keeps the dimension and the
	// function apart; the string parser must split them too.
	tracks := parseGridTracks("389pxminmax(0,1fr)", 151, 16)
	if len(tracks) != 2 {
		t.Fatalf("tracks = %d (%+v), want 2", len(tracks), tracks)
	}
	if tracks[0].Fixed == 0 || tracks[1].Flex == 0 {
		t.Fatalf("tracks = %+v, want a fixed column and a 1fr column", tracks)
	}
}

func TestGridMaxTrackExpression(t *testing.T) {
	// Page zones use `minmax(0,1fr)max(340px,calc(33.33% - 12px))`, joined by
	// var() substitution. The rail track never goes below 340px.
	tracks := parseGridTracks("minmax(0,1fr)max(340px,calc(33.33% - 12px))", 143, 16)
	if len(tracks) != 2 {
		t.Fatalf("tracks = %d (%+v), want 2", len(tracks), tracks)
	}
	if tracks[0].Flex == 0 {
		t.Fatalf("first track = %+v, want 1fr", tracks[0])
	}
	if tracks[1].Fixed < 43 {
		t.Fatalf("rail track = %+v, want at least the 340px (43 cell) minimum", tracks[1])
	}
}

func TestGridTemplateRowsFixedHeight(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr;grid-template-rows:32px 48px">` +
		`<div id="a">a</div><div id="b">b</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 40)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	a, b := box["a"], box["b"]
	if b.Y-a.Y < 2 {
		t.Fatalf("row template height = %d, want the 32px first row", b.Y-a.Y)
	}
}

func TestGridRowSpanReservesCells(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr 1fr;grid-template-rows:32px 32px 32px">` +
		`<div id="span" style="grid-column:1;grid-row:1/span 2">span</div>` +
		`<div id="side" style="grid-column:2;grid-row:1">side</div>` +
		`<div id="auto">auto</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 60)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	span, side, auto := box["span"], box["side"], box["auto"]
	if auto.X != side.X {
		t.Fatalf("auto x=%d, want the free second column x=%d (span=%d)", auto.X, side.X, span.X)
	}
	if auto.Y <= side.Y {
		t.Fatalf("auto y=%d, want a row below side y=%d", auto.Y, side.Y)
	}
}

func TestGridNamedRowLines(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr;grid-template-rows:[top] 32px [middle] 32px [bottom]">` +
		`<div id="named" style="grid-row:middle">named</div>` +
		`<div id="auto">auto</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 40)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	named, auto := box["named"], box["auto"]
	if auto.Y >= named.Y {
		t.Fatalf("named row item y=%d, auto item y=%d; want the named item below the auto row", named.Y, auto.Y)
	}
}

func TestGridAreaRowSpan(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr 1fr;grid-template-rows:32px 32px;grid-template-areas:'hero side' 'hero .'">` +
		`<div id="hero" style="grid-area:hero">hero</div>` +
		`<div id="side" style="grid-area:side">side</div>` +
		`<div id="auto">auto</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 60)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	side, auto := box["side"], box["auto"]
	if auto.X != side.X || auto.Y <= side.Y {
		t.Fatalf("after hero row span, auto box=%+v side=%+v; want the second column below side", auto, side)
	}
}

func TestGridVerticalAlignment(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr;grid-template-rows:64px;align-items:center">` +
		`<div id="item">item</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 40)
	item, _ := findSelectorNode(doc, "#item")
	if box := ly.Boxes[item]; box.Y <= 0 {
		t.Fatalf("centered grid item y = %d, want below the row top", box.Y)
	}

	doc = ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr;grid-template-rows:64px;align-items:start">` +
		`<div id="item" style="align-self:end">item</div></div></body></html>`)
	ly = BuildLayout(doc, nil, 40)
	item, _ = findSelectorNode(doc, "#item")
	if box := ly.Boxes[item]; box.Y <= 0 {
		t.Fatalf("end-aligned grid item y = %d, want below the row top", box.Y)
	}
}

func TestGridDefaultStretch(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr;grid-template-rows:64px">` +
		`<div id="item">item</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 40)
	item, _ := findSelectorNode(doc, "#item")
	if box := ly.Boxes[item]; box.H < 2 {
		t.Fatalf("stretched grid item height = %d, want the row track height", box.H)
	}
}

func TestGridAutoFlowColumn(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr 1fr;grid-template-rows:32px 32px;grid-auto-flow:column">` +
		`<div id="a">a</div><div id="b">b</div><div id="c">c</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 60)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	a, b, c := box["a"], box["b"], box["c"]
	if a.X != b.X || b.Y <= a.Y {
		t.Fatalf("column flow first column: a=%+v b=%+v", a, b)
	}
	if c.X <= a.X || c.Y != a.Y {
		t.Fatalf("column flow second column: a=%+v c=%+v", a, c)
	}
}

func TestGridOrder(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:1fr 1fr">` +
		`<div id="a">a</div><div id="b" style="order:-1">b</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 40)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	if box["b"].X >= box["a"].X {
		t.Fatalf("order did not move b before a: a=%+v b=%+v", box["a"], box["b"])
	}
}

func TestGridFrTracksKeepMinContent(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:repeat(4,1fr);width:20px">` +
		`<div>hello</div><div>world</div><div>alpha</div><div>beta</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 20)
	for _, want := range []string{"hello", "world", "alpha", "beta"} {
		if textFrag(ly, want) == nil {
			t.Fatalf("fr track collapsed %q into a vertical column", want)
		}
	}
}

func TestGridMinmaxZeroAllowsShrink(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:repeat(4,minmax(0,1fr));width:20px">` +
		`<div>hello</div><div>world</div><div>alpha</div><div>beta</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 20)
	if textFrag(ly, "hello") != nil {
		t.Fatal("minmax(0,1fr) kept a min-content floor")
	}
}

func TestGridItemMinWidthZeroAllowsShrink(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-columns:repeat(4,1fr);width:20px">` +
		`<div style="min-width:0;overflow:hidden">hello</div><div>world</div><div>alpha</div><div>beta</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 20)
	if textFrag(ly, "hello") != nil {
		t.Fatal("min-width:0/overflow:hidden item kept a min-content floor")
	}
	for _, want := range []string{"world", "alpha"} {
		if textFrag(ly, want) == nil {
			t.Fatalf("other column collapsed %q", want)
		}
	}
}

func TestGridAreasWithoutExplicitColumns(t *testing.T) {
	doc := ParseHTML(`<html><body style="margin:0"><div style="display:grid;grid-template-areas:'a b' 'c d'">` +
		`<div id="a" style="grid-area:a">a</div><div id="b" style="grid-area:b">b</div>` +
		`<div id="c" style="grid-area:c">c</div><div id="d" style="grid-area:d">d</div></div></body></html>`)
	ly := BuildLayout(doc, nil, 40)
	box := map[string]Rect{}
	doc.FindAll(func(n *Node) bool {
		if id := n.Attr("id"); id != "" {
			box[id] = ly.Boxes[n]
		}
		return false
	})
	a, b, c, d := box["a"], box["b"], box["c"], box["d"]
	if b.X <= a.X || d.X != b.X {
		t.Fatalf("area columns: a=%+v b=%+v c=%+v d=%+v", a, b, c, d)
	}
	if c.Y <= a.Y || d.Y != c.Y {
		t.Fatalf("area rows: a=%+v b=%+v c=%+v d=%+v", a, b, c, d)
	}
}

func TestParseGridRowsAndAreas(t *testing.T) {
	tracks, lines := parseGridRows("[head] 16px [body] 1fr [foot]", 16)
	if len(tracks) != 2 || lines["head"][0] != 0 || lines["body"][0] != 1 || lines["foot"][0] != 2 {
		t.Fatalf("tracks=%+v lines=%+v", tracks, lines)
	}
	repeatTracks, repeatLines := parseGridRows("repeat(2, [row] 16px)", 16)
	if len(repeatTracks) != 2 || len(repeatLines["row"]) != 2 || repeatLines["row"][0] != 0 || repeatLines["row"][1] != 1 {
		t.Fatalf("repeat tracks=%+v lines=%+v", repeatTracks, repeatLines)
	}
	areas := parseGridAreas("'hero side' 'hero .'")
	hero, ok := areas["hero"]
	if !ok || hero.start != 0 || hero.span != 1 || hero.rowStart != 0 || hero.rowSpan != 2 {
		t.Fatalf("hero area = %+v", hero)
	}
}

// TestGridJustifyItemsCenter covers horizontal grid item alignment, including
// the implicit single-column grid used by max-width page wrappers.
func TestGridJustifyItemsCenter(t *testing.T) {
	root := ParseHTML(`<html><head><style>
	body { margin: 0; }
	.stack { display: grid; justify-items: center; }
	.card { width: 40px; }
	.row { display: grid; grid-template-columns: 1fr 1fr; }
	.end { width: 40px; justify-self: end; }
	</style></head><body>
	<div class="stack"><div class="card">center</div></div>
	<div class="row"><div class="end">end</div></div>
	</body></html>`)
	ly := BuildLayout(root, fixtureAuthorRules(root), 40)
	card, _ := findSelectorNode(root, ".card")
	if box := ly.Boxes[card]; box.X != 17 || box.W != 5 {
		t.Fatalf("centered card box = %+v, want X=17 W=5", box)
	}
	end, _ := findSelectorNode(root, ".end")
	// The first 20-column track ends at column 20; a 5-cell item at its end
	// starts at 15.
	if box := ly.Boxes[end]; box.X != 15 || box.W != 5 {
		t.Fatalf("end-aligned item box = %+v, want X=15 W=5", box)
	}
}

func TestGridColumnGapLegacyAlias(t *testing.T) {
	doc := ParseHTML(`<div style="display:grid;grid-template-columns:1fr 1fr;grid-column-gap:18px">` +
		`<div id="a">A</div><div id="b">B</div></div>`)
	ly := BuildLayout(doc, nil, 20)
	a, b := nodeByID(doc, "a"), nodeByID(doc, "b")
	if a == nil || b == nil {
		t.Fatal("missing grid items")
	}
	ab, bb := ly.Boxes[a], ly.Boxes[b]
	if gap := bb.X - (ab.X + ab.W); gap < 1 {
		t.Fatalf("grid-column-gap ignored: A ends at %d, B starts at %d", ab.X+ab.W, bb.X)
	}
}
