package engine

import (
	"reflect"
	"strings"
	"testing"
)

func TestCascadeSpecificityAndInheritance(t *testing.T) {
	doc := ParseHTML(`<div class="box" id="b"><p>Hello <span class="hi">world</span></p></div>`)
	rules := ParseStylesheet(`
		.box p { color: #ff0000; }
		p span.hi { color: #0000ff; font-weight: bold; }
		#b { background: #eeeeee; }
		p { color: #00ff00; }
	`)
	newStyleEngine(rules, 0).computeAll(doc)
	span := doc.FindFirst("span")
	p := doc.FindFirst("p")
	div := doc.FindFirst("div")
	if span.Style.Color.R != 0 || span.Style.Color.B != 255 {
		t.Fatalf("span color = %+v, want blue", span.Style.Color)
	}
	if !span.Style.Bold {
		t.Fatal("span should be bold")
	}
	if p.Style.Color.R != 255 || p.Style.Color.G != 0 {
		t.Fatalf("p color = %+v, want red", p.Style.Color)
	}
	if !div.Style.Background.Set || div.Style.Background.R != 0xee {
		t.Fatalf("div background = %+v", div.Style.Background)
	}
	if div.Style.Display != "block" {
		t.Fatalf("div display = %q", div.Style.Display)
	}
}

func TestInlineStyleAndShorthands(t *testing.T) {
	doc := ParseHTML(`<p style="margin: 8px 0 16px 4px; padding: 4px; border: 1px solid #123456; background: #abcdef; font-size: 20px">x</p>`)
	st := newStyleEngine(nil, 0).computeAll(doc)[doc.FindFirst("p")]
	if st.Margin[0].V != 8 || st.Margin[3].V != 4 || st.Margin[2].V != 16 {
		t.Fatalf("margin = %+v", st.Margin)
	}
	if st.Padding[1].V != 4 {
		t.Fatalf("padding = %+v", st.Padding)
	}
	if st.Border[0].V != 1 || st.BorderColor.R != 0x12 {
		t.Fatalf("border = %+v color = %+v", st.Border, st.BorderColor)
	}
	if st.Background.R != 0xab || st.FontSize != 20 {
		t.Fatalf("background = %+v size = %v", st.Background, st.FontSize)
	}
}

func TestThreeValueBoxShorthand(t *testing.T) {
	doc := ParseHTML(`<p style="margin: 8px 12px 16px; padding: 2px 4px 6px">x</p>`)
	st := newStyleEngine(nil, 0).computeAll(doc)[doc.FindFirst("p")]
	if st.Margin[0].V != 8 || st.Margin[1].V != 12 || st.Margin[2].V != 16 || st.Margin[3].V != 12 {
		t.Fatalf("margin = %+v", st.Margin)
	}
	if st.Padding[0].V != 2 || st.Padding[1].V != 4 || st.Padding[2].V != 6 || st.Padding[3].V != 4 {
		t.Fatalf("padding = %+v", st.Padding)
	}
}

func TestLogicalBoxProperties(t *testing.T) {
	doc := ParseHTML(`<p style="margin-inline:4px 8px; margin-block-start:1px; ` +
		`padding-block:2px 6px; padding-inline-end:3px">x</p>`)
	st := newStyleEngine(nil, 0).computeAll(doc)[doc.FindFirst("p")]
	if st.Margin[3].V != 4 || st.Margin[1].V != 8 {
		t.Fatalf("margin-inline = %+v", st.Margin)
	}
	if st.Margin[0].V != 1 || st.Margin[2].V != 8 {
		t.Fatalf("margin-block-start = %+v", st.Margin)
	}
	if st.Padding[0].V != 2 || st.Padding[2].V != 6 {
		t.Fatalf("padding-block = %+v", st.Padding)
	}
	if st.Padding[1].V != 3 {
		t.Fatalf("padding-inline-end = %+v", st.Padding)
	}
}

func TestInsetShorthands(t *testing.T) {
	doc := ParseHTML(`<p id="a" style="inset: 4px 8px 12px 16px">a</p>` +
		`<p id="b" style="inset: 2px 3px">b</p>` +
		`<p id="c" style="inset-block: 5px 6px; inset-inline: 7px 8px">c</p>` +
		`<p id="d" style="inset-block-start: 9px; inset-inline-end: 10px">d</p>` +
		`<p id="e" style="inset: 1px; left: 11px">e</p>` +
		`<p id="f" style="inset: auto">f</p>`)
	styles := newStyleEngine(nil, 0).computeAll(doc)
	byID := map[string]*Style{}
	for _, n := range doc.FindAll(func(n *Node) bool { return n.HasAttr("id") }) {
		byID[n.Attr("id")] = styles[n]
	}
	get := func(id string) *Style { return byID[id] }
	if st := get("a"); st.Top.V != 4 || st.Right.V != 8 || st.Bottom.V != 12 || st.Left.V != 16 {
		t.Fatalf("inset four values = %+v", st)
	}
	if st := get("b"); st.Top.V != 2 || st.Right.V != 3 || st.Bottom.V != 2 || st.Left.V != 3 {
		t.Fatalf("inset two values = %+v", st)
	}
	if st := get("c"); st.Top.V != 5 || st.Right.V != 8 || st.Bottom.V != 6 || st.Left.V != 7 {
		t.Fatalf("logical inset shorthands = %+v", st)
	}
	if st := get("d"); st.Top.V != 9 || st.Right.V != 10 {
		t.Fatalf("logical inset longhands = %+v", st)
	}
	if st := get("e"); st.Left.V != 11 || st.Top.V != 1 {
		t.Fatalf("longhand did not override inset shorthand = %+v", st)
	}
	if st := get("f"); !st.Top.Auto || st.Top.Set {
		t.Fatalf("inset auto = %+v", st.Top)
	}
}

func TestTextOverflowProperties(t *testing.T) {
	doc := ParseHTML(`<div style="text-overflow:ellipsis;overflow-wrap:anywhere;word-break:break-all">` +
		`<span>child</span></div>`)
	styles := newStyleEngine(nil, 0).computeAll(doc)
	div := styles[doc.FindFirst("div")]
	if div.TextOverflow != "ellipsis" || div.OverflowWrap != "anywhere" || div.WordBreak != "break-all" {
		t.Fatalf("div text properties = %q/%q/%q", div.TextOverflow, div.OverflowWrap, div.WordBreak)
	}
	child := styles[doc.FindFirst("span")]
	if child.TextOverflow != "clip" {
		t.Fatalf("text-overflow inherited unexpectedly: %q", child.TextOverflow)
	}
	if child.OverflowWrap != "anywhere" || child.WordBreak != "break-all" {
		t.Fatalf("line-breaking hints did not inherit: %q/%q", child.OverflowWrap, child.WordBreak)
	}
}

func TestPointerEventsInheritance(t *testing.T) {
	doc := ParseHTML(`<div style="pointer-events:none"><span>inherited</span>` +
		`<b style="pointer-events:auto">restored</b></div>`)
	styles := newStyleEngine(nil, 0).computeAll(doc)
	if st := styles[doc.FindFirst("div")]; st.PointerEvents != "none" {
		t.Fatalf("div pointer-events = %q, want none", st.PointerEvents)
	}
	if st := styles[doc.FindFirst("span")]; st.PointerEvents != "none" {
		t.Fatalf("inherited pointer-events = %q, want none", st.PointerEvents)
	}
	if st := styles[doc.FindFirst("b")]; st.PointerEvents != "auto" {
		t.Fatalf("restored pointer-events = %q, want auto", st.PointerEvents)
	}
}

func TestCSSVariables(t *testing.T) {
	doc := ParseHTML(`<html><body>
<div id="a" class="a"></div>
<div class="b"><span id="s"></span></div>
<div id="c" class="c"></div>
<div id="d" class="d"></div>
</body></html>`)
	rules := ParseStylesheet(`
		html { --gap: 8px; --brand: #ff0000; }
		.a { margin-left: var(--gap); width: calc(100% - var(--gap)); color: var(--brand); }
		.b { --gap: 4px; }
		.b span { margin-left: var(--gap); }
		.c { margin-left: var(--missing, 3px); }
		.d { margin-left: var(--missing); }
	`)
	newStyleEngine(rules, 0).computeAll(doc)
	var a, s, c, d *Node
	doc.FindAll(func(n *Node) bool {
		switch n.Attr("id") {
		case "a":
			a = n
		case "s":
			s = n
		case "c":
			c = n
		case "d":
			d = n
		}
		return false
	})
	if a.Style.Margin[3].V != 8 {
		t.Fatalf("var margin = %+v, want 8px", a.Style.Margin[3])
	}
	if !a.Style.Width.Calc || a.Style.Width.CalcPct != 100 || a.Style.Width.CalcPx != -8 {
		t.Fatalf("var calc width = %+v", a.Style.Width)
	}
	if a.Style.Color.R != 255 {
		t.Fatalf("var color = %+v", a.Style.Color)
	}
	if s.Style.Margin[3].V != 4 {
		t.Fatalf("inherited override = %+v, want 4px", s.Style.Margin[3])
	}
	if c.Style.Margin[3].V != 3 {
		t.Fatalf("var fallback = %+v, want 3px", c.Style.Margin[3])
	}
	if d.Style.Margin[3].Set {
		t.Fatalf("unresolved var should drop the declaration: %+v", d.Style.Margin[3])
	}
}

func TestExpandVarsBoundsOutputAndSubstitutions(t *testing.T) {
	if _, ok := expandVars(strings.Repeat("x", maxVarExpandBytes+1), nil, 0, nil); ok {
		t.Fatal("oversized input value was accepted")
	}

	vars := map[string]string{"--tile": strings.Repeat("x", 1024)}
	value := strings.Repeat("var(--tile) ", 2048)
	if _, ok := expandVars(value, vars, 0, nil); ok {
		t.Fatal("expansion past the byte cap was accepted")
	}

	many := strings.Repeat("var(--x)", maxVarSubstitutions+1)
	if _, ok := expandVars(many, map[string]string{"--x": "x"}, 0, nil); ok {
		t.Fatal("expansion past the substitution cap was accepted")
	}
}

func TestExpandVarsHonoursAbort(t *testing.T) {
	calls := 0
	abort := func() bool {
		calls++
		return true
	}
	if _, ok := expandVars(strings.Repeat("var(--x) ", varAbortCheckSubstitutions+1), map[string]string{"--x": "x"}, 0, abort); ok {
		t.Fatal("expansion ignored the abort callback")
	}
	if calls == 0 {
		t.Fatal("abort callback was not checked")
	}
}

func TestCSSVariablesDropsBombDeclaration(t *testing.T) {
	vars := map[string]string{"--leaf": "red"}
	for i := 0; i < 7; i++ {
		vars["--a"+string(rune('0'+i))] = strings.Repeat("var(--a"+string(rune('0'+i+1))+") ", 8)
	}
	vars["--a7"] = "var(--leaf)"
	st := defaultStyle()
	want := st.Color
	st.Vars = vars
	st.varsOwned = true
	applyDecl(st, "color", "var(--a0)", nil)
	if st.Color != want {
		t.Fatalf("bomb var() chain should drop the declaration, got %+v", st.Color)
	}
}

func TestCSSVariablesInlineOverrideAuthorUse(t *testing.T) {
	doc := ParseHTML(`<html><body>
<div class="root">
  <div id="pane" class="pane" style="--pane-size:var(--pane-large)"></div>
</div>
</body></html>`)
	rules := ParseStylesheet(`
		@media screen and (width>=1012px) { .root { --pane-large: 320px; } }
		.root { --pane-size: 0; }
		.pane { width: var(--pane-size); }
	`)
	newStyleEngine(rules, 1704).computeAll(doc)
	var pane *Node
	doc.FindAll(func(n *Node) bool {
		if n.Attr("id") == "pane" {
			pane = n
		}
		return false
	})
	if pane == nil || pane.Style == nil {
		t.Fatal("pane style was not computed")
	}
	if !pane.Style.Width.Set || pane.Style.Width.U != UnitPX || pane.Style.Width.V != 320 {
		t.Fatalf("inline custom property width = %+v, want 320px", pane.Style.Width)
	}
}

func TestCSSVariablesCascadePrecedence(t *testing.T) {
	doc := ParseHTML(`<html><body>
<div id="a" class="pane" style="--width: 20px"></div>
<div id="b" class="pane" style="--width: 20px !important"></div>
</body></html>`)
	rules := ParseStylesheet(`
		.pane { --width: 10px !important; width: var(--width); }
	`)
	newStyleEngine(rules, 1704).computeAll(doc)
	check := func(id string, want float64) {
		var n *Node
		doc.FindAll(func(c *Node) bool {
			if c.Attr("id") == id {
				n = c
			}
			return false
		})
		if n == nil || n.Style == nil {
			t.Fatalf("%s style was not computed", id)
		}
		if !n.Style.Width.Set || n.Style.Width.U != UnitPX || n.Style.Width.V != want {
			t.Fatalf("%s width = %+v, want %gpx", id, n.Style.Width, want)
		}
	}
	check("a", 10)
	check("b", 20)
}

// sameVarsMap reports whether two styles share one custom-property map. Map
// headers are compared because sharing is the memory optimization itself.
func sameVarsMap(a, b map[string]string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return reflect.ValueOf(a).UnsafePointer() == reflect.ValueOf(b).UnsafePointer()
}

func TestCustomPropertiesCopyOnWrite(t *testing.T) {
	doc := ParseHTML(`<html><body>
		<div id="plain"><span id="plain-child" class="use">a</span></div>
		<div id="alt" class="alt"><span id="alt-child" class="use">b</span></div>
	</body></html>`)
	rules := ParseStylesheet(`
		:root { --brand: #112233; --accent: #cc3300; }
		body { color: var(--brand); }
		.alt { --brand: #ff8800; }
		.alt .use { color: var(--brand); }
	`)
	styles := newStyleEngine(rules, 0).computeAll(doc)

	root := styles[doc.FindFirst("html")]
	plain := styles[findByID(doc, "plain")]
	plainChild := styles[findByID(doc, "plain-child")]
	alt := styles[findByID(doc, "alt")]
	altChild := styles[findByID(doc, "alt-child")]
	for name, st := range map[string]*Style{"root": root, "plain": plain, "plainChild": plainChild, "alt": alt, "altChild": altChild} {
		if st == nil {
			t.Fatalf("%s has no computed style", name)
		}
	}

	// Elements that declare nothing share the inherited map instead of
	// copying it; the subtree that overrides --brand owns a private map.
	if !sameVarsMap(root.Vars, plainChild.Vars) {
		t.Fatal("inherited custom properties were copied per element")
	}
	if sameVarsMap(plain.Vars, alt.Vars) {
		t.Fatal("overriding a custom property must not reuse the ancestor map")
	}
	if !sameVarsMap(alt.Vars, altChild.Vars) {
		t.Fatal("a descendant of an override should share the override map")
	}

	// The override is visible down its own subtree and nowhere else.
	if got := plainChild.Vars["--brand"]; got != "#112233" {
		t.Fatalf("plain subtree --brand = %q", got)
	}
	if got := altChild.Vars["--brand"]; got != "#ff8800" {
		t.Fatalf("override subtree --brand = %q", got)
	}
	if got := root.Vars["--brand"]; got != "#112233" {
		t.Fatalf("root --brand was mutated by a descendant: %q", got)
	}
	if got := plain.Vars["--accent"]; got != "#cc3300" {
		t.Fatalf("sibling --accent = %q", got)
	}

	// var() resolution follows the same maps.
	if want := RGB(0x11, 0x22, 0x33); plainChild.Color != want {
		t.Fatalf("plain child color = %+v, want %+v", plainChild.Color, want)
	}
	if want := RGB(0xff, 0x88, 0x00); altChild.Color != want {
		t.Fatalf("override child color = %+v, want %+v", altChild.Color, want)
	}
}

func TestParseContentValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{`""`, "", true},
		{`"→ "`, "→ ", true},
		{`'a' 'b'`, "ab", true},
		{`"\2192"`, "→", true},
		{`"\f101"`, "", true},   // private-use icon glyph
		{`"\2605 "`, "★", true}, // the space ends the hex escape
		{`"\""`, `"`, true},
		{`attr(data-label)`, "", false},
		{`counter(items)`, "", false},
		{`url(icon.png)`, "", false},
		{`none`, "", false},
		{`normal`, "", false},
		{`"unterminated`, "", false},
		{`"a" junk`, "", false},
	}
	for _, tc := range cases {
		got, ok := parseContentValue(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("parseContentValue(%q) = %q,%v; want %q,%v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestTransformCenteringIsNotHidden(t *testing.T) {
	cases := []struct {
		value  string
		hidden bool
	}{
		{"translateX(-50%)", false},
		{"translateY(-50%)", false},
		{"translate(-50%, -50%)", false},
		{"translateY(-100%)", true},
		{"translateX(-100%)", true},
		{"translate3d(-120%, 0, 0)", true},
		{"scale(0)", true},
		{"scale(1, 0)", true},
		{"scale(0, 1)", true},
		{"scale3d(1, 1, 0)", true},
		{"scale(1, 0.5)", false},
		{"scale(0.5)", false},
	}
	for _, tc := range cases {
		for _, prop := range []string{"transform", "-webkit-transform", "-ms-transform"} {
			st := defaultStyle()
			applyDecl(st, prop, tc.value, nil)
			if st.Hidden != tc.hidden {
				t.Errorf("%s: %q hidden = %v, want %v", prop, tc.value, st.Hidden, tc.hidden)
			}
		}
	}
}
