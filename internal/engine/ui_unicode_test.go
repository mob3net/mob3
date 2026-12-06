package engine

import "testing"

func TestNoUnicodeFormGlyphs(t *testing.T) {
	SetNoUnicode(true)
	defer SetNoUnicode(false)
	doc := ParseHTML(`<form>
		<input type="checkbox" name="on" checked>
		<input type="checkbox" name="off">
		<input type="radio" name="r" checked>
		<input type="radio" name="r2">
		<input type="range" name="range" min="0" max="10" value="5">
	</form>`)
	byName := func(name string) *Node {
		return doc.FindAll(func(n *Node) bool { return n.Attr("name") == name })[0]
	}
	if got := FormLabel(byName("on")); got != "[x]" {
		t.Fatalf("checked checkbox = %q", got)
	}
	if got := FormLabel(byName("off")); got != "[ ]" {
		t.Fatalf("unchecked checkbox = %q", got)
	}
	if got := FormLabel(byName("r")); got != "(*)" {
		t.Fatalf("checked radio = %q", got)
	}
	if got := FormLabel(byName("r2")); got != "( )" {
		t.Fatalf("unchecked radio = %q", got)
	}
	rangeLabel := FormLabel(byName("range"))
	if !containsASCII(rangeLabel, '#') || !containsASCII(rangeLabel, '-') {
		t.Fatalf("range label = %q", rangeLabel)
	}
}

func containsASCII(s string, want byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == want {
			return true
		}
	}
	return false
}
