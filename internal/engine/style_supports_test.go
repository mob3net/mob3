package engine

import "testing"

func TestSupportsCondition(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{`(display: grid)`, true},
		{`(display: grid) and (position: sticky)`, true},
		{`(display: grid) or (display: -moz-box)`, true},
		{`not (display: grid)`, false},
		{`not (text-overflow: ellipsis)`, true},
		{`((display: grid) and (not (text-overflow: ellipsis)))`, true},
		{`(display: grid) and ((position: sticky) or (position: nonsense))`, true},
		{`selector(a:hover)`, true},
		{`selector(::::)`, false},
		{`(--brand: red)`, true},
		{`(text-overflow: ellipsis)`, false},
		{`(display: grid) and`, false},
		{`screen`, false},
		{`not`, false},
	}
	for _, tc := range cases {
		if got := supportsCondition(tc.in); got != tc.want {
			t.Errorf("supportsCondition(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestSupportsBlocksApplyConditionally(t *testing.T) {
	doc := ParseHTML(`<p class="x">text</p>`)
	rules := ParseStylesheet(`
		.x { color: #111111 }
		@supports not (display: grid) { .x { color: #ff0000 } }
		@supports (display: grid) { .x { color: #222222 } }
	`)
	if len(rules) != 2 {
		t.Fatalf("rules = %d, want 2: %+v", len(rules), rules)
	}
	styles := newStyleEngine(rules, 100).computeAll(doc)
	if got := styles[doc.FindFirst("p")].Color; got != RGB(0x22, 0x22, 0x22) {
		t.Fatalf("color = %+v, want the supported block to win", got)
	}
}

func TestSupportsInvalidConditionDropsBlock(t *testing.T) {
	rules := ParseStylesheet(`
		@supports garbage { p { color: #ff0000 } }
		@supports (display: grid) { p { color: #00ff00 } }
		p { color: #0000ff }
	`)
	if len(rules) != 2 {
		t.Fatalf("rules = %d, want 2: %+v", len(rules), rules)
	}
	if got := rules[0].Decls[0].Value; got != "#00ff00" {
		t.Fatalf("first surviving block value = %q, want the supported block", got)
	}
}
