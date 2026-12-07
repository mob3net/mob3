package engine

import (
	"strconv"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/textwidth"
)

func TestSearchFieldMinimumWidth(t *testing.T) {
	input := &Node{Type: ElementNode, Tag: "input", Attrs: []Attr{
		{Key: "type", Value: "search"}, {Key: "placeholder", Value: "Search"},
	}}
	input.Style = &Style{Display: "inline", FontSize: 16, LineHeight: 1}
	if w := textwidth.StringWidth(FormLabel(input)); w < 34 {
		t.Fatalf("search field width = %d, want at least 34", w)
	}
	area := &Node{Type: ElementNode, Tag: "textarea", Attrs: []Attr{{Key: "placeholder", Value: "Search"}}}
	area.Style = &Style{Display: "inline", FontSize: 16, LineHeight: 1}
	if w := textwidth.StringWidth(FormLabel(area)); w < 34 {
		t.Fatalf("textarea width = %d, want at least 34", w)
	}
}

func TestInputFocusClearsPlaceholder(t *testing.T) {
	input := &Node{Type: ElementNode, Tag: "input", Attrs: []Attr{{Key: "placeholder", Value: "Search query"}}}
	focusStyle := func(n *Node) {
		n.Style = &Style{Display: "inline", FontSize: 16, LineHeight: 1, Color: RGB(0, 0, 0)}
	}
	focusStyle(input)
	if label := FormLabel(input); !strings.Contains(label, "Search query") {
		t.Fatalf("unfocused label = %q", label)
	}
	input.InputFocused = true
	if label := FormLabel(input); strings.Contains(label, "Search query") {
		t.Fatalf("focused field still shows placeholder: %q", label)
	}
}

func TestFocusedInputIsProminent(t *testing.T) {
	ly := build(`<input value="abc">`, 40)
	input := ly.Frags
	var node *Node
	for i := range input {
		if input[i].Kind == FragText && input[i].Node != nil && input[i].Node.Tag == "input" {
			node = input[i].Node
			break
		}
	}
	if node == nil {
		t.Fatal("input fragment not found")
	}
	node.InputFocused = true
	ly = build(`<input value="abc">`, 40)
	g := NewGrid(40, 4, RGB(0, 0, 0), RGB(255, 255, 255))
	PaintLayout(g, ly, 0, 0, 4, nil, RGB(0, 0, 0))
	// Rebuild with the focused node so the painting path sees the flag.
	doc := ParseHTML(`<input value="abc">`)
	doc.FindFirst("input").InputFocused = true
	ly = BuildLayout(doc, nil, 40)
	PaintLayout(g, ly, 0, 0, 4, nil, RGB(0, 0, 0))
	blue := RGB(0x2f, 0x6f, 0xbf)
	found := false
	for _, c := range g.Cells {
		if c.BG == blue {
			found = true
			if c.FG.R != 255 || c.FG.G != 255 || c.FG.B != 255 {
				t.Fatalf("focused field text color = %+v", c.FG)
			}
		}
	}
	if !found {
		t.Fatal("focused input background was not painted")
	}
}

func TestButtonSkipsStyleText(t *testing.T) {
	ly := build(`<button>Go<style>.x{display:none}</style></button>`, 40)
	found := false
	for _, f := range ly.Frags {
		if f.Kind == FragText && strings.Contains(f.Text, ".x{") {
			t.Fatal("style text leaked into button label")
		}
		if f.Kind == FragText && strings.Contains(f.Text, "Go") {
			found = true
		}
	}
	if !found {
		t.Fatal("button label missing")
	}
}

func TestActionControlLabels(t *testing.T) {
	cases := []struct {
		html string
		want string
	}{
		{`<button>Save</button>`, "[ Save ]"},
		{`<button type="submit"></button>`, "[ Submit ]"},
		{`<button type="reset"></button>`, "[ Reset ]"},
		{`<button type="button"></button>`, "[ Button ]"},
		{`<input type="button">`, "[ Button ]"},
		{`<input type="submit">`, "[ Submit ]"},
		{`<input type="reset">`, "[ Reset ]"},
		{`<input type="submit" value="Go">`, "[ Go ]"},
	}
	for _, c := range cases {
		root := ParseHTML(c.html)
		n := root.FindFirst("button")
		if n == nil {
			n = root.FindFirst("input")
		}
		if got := FormLabel(n); got != c.want {
			t.Errorf("FormLabel(%s) = %q, want %q", c.html, got, c.want)
		}
	}
}

func TestNarrowButtonCollapsesToMarker(t *testing.T) {
	labels := []struct {
		width int
		want  string
	}{
		{40, "[·]"},
		{16, "·"},
	}
	for _, c := range labels {
		doc := ParseHTML(`<div style="width: ` + strconv.Itoa(c.width) + `px"><button>Button</button></div>`)
		button := doc.FindFirst("button")
		ly := BuildLayout(doc, nil, 40)
		var got string
		for _, f := range ly.Frags {
			if f.Kind == FragText && f.Node == button {
				got = f.Text
			}
		}
		if got != c.want {
			t.Errorf("button in %dpx box = %q, want %q", c.width, got, c.want)
		}
	}
}

func TestTextareaLargeValueBounded(t *testing.T) {
	doc := ParseHTML(`<textarea name="t">` + strings.Repeat("word ", 50000) + `</textarea>`)
	ly := BuildLayout(doc, nil, 80)
	area := doc.FindFirst("textarea")
	if area == nil {
		t.Fatal("textarea not found")
	}
	ys := map[int]bool{}
	for _, f := range ly.Frags {
		if f.Kind == FragText && f.Node == area {
			ys[f.Y] = true
		}
	}
	if len(ys) == 0 || len(ys) > 12 {
		t.Fatalf("large textarea rendered %d rows, want 1-12", len(ys))
	}
}

func TestTextareaRendersAtLeastTwoRows(t *testing.T) {
	doc := ParseHTML(`<textarea name="t">hello</textarea>`)
	ly := BuildLayout(doc, nil, 60)
	area := doc.FindFirst("textarea")
	if area == nil {
		t.Fatal("textarea not found")
	}
	ys := map[int]bool{}
	for _, f := range ly.Frags {
		if f.Kind == FragText && f.Node == area {
			ys[f.Y] = true
		}
	}
	if len(ys) < 2 {
		t.Fatalf("textarea rendered %d row(s), want at least 2", len(ys))
	}
}

func TestTextareaWrapsAndHonoursRows(t *testing.T) {
	doc := ParseHTML(`<textarea name="t" rows="4">` + strings.Repeat("word ", 40) + `</textarea>`)
	ly := BuildLayout(doc, nil, 60)
	area := doc.FindFirst("textarea")
	ys := map[int]bool{}
	for _, f := range ly.Frags {
		if f.Kind == FragText && f.Node == area {
			ys[f.Y] = true
		}
	}
	if len(ys) < 4 {
		t.Fatalf("textarea rendered %d row(s), want at least 4 rows", len(ys))
	}
}

func TestTextareaScrollWindowFollowsCaret(t *testing.T) {
	value := "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\neleven\ntwelve\nthirteen\nfourteen\nfifteen\nsixteen"
	doc := ParseHTML(`<textarea name="t" rows="2">` + value + `</textarea>`)
	area := doc.FindFirst("textarea")
	if area == nil {
		t.Fatal("textarea not found")
	}
	area.InputFocused = true
	area.InputCursor = strings.Index(InputValue(area), "fourteen")
	rows, cursorRow, _, hasCursor := TextareaLayoutFor(area, 20)
	if !hasCursor || cursorRow < 0 || cursorRow >= len(rows) {
		t.Fatalf("caret row = %d hasCursor=%v rows=%v", cursorRow, hasCursor, rows)
	}
	if area.TextareaScroll == 0 {
		t.Fatalf("scroll = %d, want the window to follow the caret", area.TextareaScroll)
	}
	if !strings.Contains(rows[cursorRow], "fourteen") {
		t.Fatalf("caret row = %q, want fourteen", rows[cursorRow])
	}
	area.InputCursor = len(InputValue(area))
	rows, cursorRow, _, hasCursor = TextareaLayoutFor(area, 20)
	if !hasCursor || !strings.Contains(rows[cursorRow], "sixteen") {
		t.Fatalf("bottom window = %v caret row %d", rows, cursorRow)
	}
}

func TestTextareaWheelScrollsControlNotPage(t *testing.T) {
	value := "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\neleven\ntwelve\nthirteen\nfourteen\nfifteen\nsixteen"
	doc := ParseHTML(`<html><body><textarea name="t" rows="2">` + value + `</textarea></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	area := doc.FindFirst("textarea")
	if area == nil {
		t.Fatal("textarea not found")
	}
	var frag *Frag
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Node == area && f.Kind == FragText {
			frag = f
			break
		}
	}
	if frag == nil {
		t.Fatal("textarea fragment not found")
	}
	top, _ := b.viewport()
	pageScroll := b.Scroll
	b.HandleMouse(MouseEvent{X: frag.X + 2, Y: frag.Y - b.Scroll + top + 1, Wheel: 1})
	if area.TextareaScroll == 0 {
		t.Fatal("wheel did not scroll the textarea")
	}
	if b.Scroll != pageScroll {
		t.Fatalf("page scroll = %d, want %d", b.Scroll, pageScroll)
	}
	var first string
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Node == area && f.Kind == FragText {
			first = f.Text
			break
		}
	}
	if !strings.Contains(first, "four") {
		t.Fatalf("first visible row = %q, want the scrolled window", first)
	}
}

func TestFormControlGlyphs(t *testing.T) {
	control := func(typ string, checked bool) *Node {
		attrs := []Attr{{Key: "type", Value: typ}}
		if checked {
			attrs = append(attrs, Attr{Key: "checked"})
		}
		return &Node{Type: ElementNode, Tag: "input", Attrs: attrs}
	}
	cases := []struct {
		node *Node
		want string
	}{
		{control("checkbox", true), GlyphCheckboxOn},
		{control("checkbox", false), GlyphCheckboxOff},
		{control("radio", true), GlyphRadioOn},
		{control("radio", false), GlyphRadioOff},
	}
	for _, c := range cases {
		if got := FormLabel(c.node); got != c.want {
			t.Errorf("FormLabel(%s) = %q, want %q", c.node.Attr("type"), got, c.want)
		}
		if w := textwidth.StringWidth(c.want); w != 1 {
			t.Errorf("glyph %q width = %d, want 1 cell", c.want, w)
		}
	}
}

func TestBorderBoxCalcPaddingKeepsContentRowAtZoom(t *testing.T) {
	SetZoom(0.67)
	defer SetZoom(1)
	rules := ParseStylesheet(`.button{display:inline-flex;height:44px;line-height:1.5;font-size:16px;` +
		`border:1px solid #333;box-sizing:border-box;padding:calc(0.5em - 1px) 1em}`)
	doc := ParseHTML(`<a class="button" href="/x">Source Code</a>`)
	ly := BuildLayout(doc, rules, 152)
	top, bottom, textY := -1, -1, -1
	for _, f := range ly.Frags {
		switch {
		case f.Kind == FragRule && strings.HasPrefix(f.Text, "┌"):
			top = f.Y
		case f.Kind == FragRule && strings.HasPrefix(f.Text, "└"):
			bottom = f.Y
		case f.Kind == FragText && strings.Contains(f.Text, "Source"):
			textY = f.Y
		}
	}
	if top < 0 || bottom < 0 || textY < 0 {
		t.Fatalf("button fragments missing: top=%d bottom=%d text=%d", top, bottom, textY)
	}
	if !(top < textY && textY < bottom) {
		t.Fatalf("button text row %d is not between borders %d and %d", textY, top, bottom)
	}
}

func TestTightBorderBoxDropsBordersAndPadding(t *testing.T) {
	SetZoom(0.25)
	defer SetZoom(1)
	rules := ParseStylesheet(`.button{display:inline-flex;height:44px;line-height:1.5;font-size:16px;` +
		`border:1px solid #333;box-sizing:border-box;padding:calc(0.5em - 1px) 1em}`)
	doc := ParseHTML(`<a class="button" href="/x">Source Code</a>`)
	ly := BuildLayout(doc, rules, 152)
	foundText := false
	for _, f := range ly.Frags {
		if f.Kind == FragText && strings.Contains(f.Text, "Source") {
			foundText = true
		}
		if f.Kind == FragRule {
			t.Fatalf("tight control kept a border rule: %q at row %d", f.Text, f.Y)
		}
	}
	if !foundText {
		t.Fatal("tight control lost its text")
	}
}

func TestBlockStyledButtonStacksAsMenuItem(t *testing.T) {
	ly := build(`<div style="width:160px">`+
		`<button style="display:flex;width:100%">Copy</button>`+
		`<button style="display:flex;width:100%">Move</button>`+
		`<button style="display:flex;width:100%">Rename</button>`+
		`</div>`, 20)
	copy := textFrag(ly, "Copy")
	move := textFrag(ly, "Move")
	rename := textFrag(ly, "Rename")
	if copy == nil || move == nil || rename == nil {
		t.Fatalf("missing button labels: copy=%v move=%v rename=%v", copy, move, rename)
	}
	if copy.Y >= move.Y || move.Y >= rename.Y {
		t.Fatalf("block buttons did not stack: copy y=%d move y=%d rename y=%d", copy.Y, move.Y, rename.Y)
	}
	if strings.Contains(copy.Text, "[") {
		t.Fatalf("block button kept the inline widget decoration: %q", copy.Text)
	}
}
