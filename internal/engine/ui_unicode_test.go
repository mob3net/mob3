package engine

import (
	"strings"
	"testing"
)

func TestNoUnicodeFormGlyphs(t *testing.T) {
	SetNoUnicode(true)
	defer SetNoUnicode(false)
	doc := ParseHTML(`<form>
		<input type="checkbox" name="on" checked>
		<input type="checkbox" name="off">
		<input type="radio" name="r" checked>
		<input type="radio" name="r2">
		<input type="range" name="range" min="0" max="10" value="5">
		<input type="password" name="password" value="secret">
	</form>`)
	if got := FormLabel(byName(doc, "on")); got != "[x]" {
		t.Fatalf("checked checkbox = %q", got)
	}
	if got := FormLabel(byName(doc, "off")); got != "[ ]" {
		t.Fatalf("unchecked checkbox = %q", got)
	}
	if got := FormLabel(byName(doc, "r")); got != "(*)" {
		t.Fatalf("checked radio = %q", got)
	}
	if got := FormLabel(byName(doc, "r2")); got != "( )" {
		t.Fatalf("unchecked radio = %q", got)
	}
	rangeLabel := FormLabel(byName(doc, "range"))
	if !containsASCII(rangeLabel, '#') || !containsASCII(rangeLabel, '-') {
		t.Fatalf("range label = %q", rangeLabel)
	}
	password := FormLabel(byName(doc, "password"))
	if !containsASCII(password, '*') || containsRune(password, '•') {
		t.Fatalf("password label = %q", password)
	}
}

func TestNoUnicodeTableAndListGlyphs(t *testing.T) {
	SetNoUnicode(true)
	defer SetNoUnicode(false)
	if got := ruleGlyph(ruleUp | ruleDown); got != '|' {
		t.Fatalf("vertical rule = %q", got)
	}
	if got := ruleGlyph(ruleLeft | ruleRight); got != '-' {
		t.Fatalf("horizontal rule = %q", got)
	}
	if got := ruleGlyph(ruleUp | ruleDown | ruleLeft | ruleRight); got != '+' {
		t.Fatalf("junction rule = %q", got)
	}
	for _, tc := range []struct {
		style string
		want  string
	}{{"disc", "-"}, {"circle", "-"}, {"square", "-"}} {
		if got := listMarker(&Style{ListStyle: tc.style}, nil); got != tc.want {
			t.Fatalf("list marker %q = %q", tc.style, got)
		}
	}
}

func TestNoUnicodeGeneratedPage(t *testing.T) {
	SetNoUnicode(true)
	defer SetNoUnicode(false)
	html := AppPageHTML("Help — MOB3", "", "<p>MOB³ · ↑↓ &#8592;</p>")
	if containsRune(html, '—') || containsRune(html, '³') || containsRune(html, '·') || containsRune(html, '↑') {
		t.Fatalf("generated page still has Unicode: %q", html)
	}
	for _, want := range []string{"Help - MOB3", "MOB3 | ^v", "&lt;"} {
		if !strings.Contains(html, want) {
			t.Fatalf("generated page is missing %q: %q", want, html)
		}
	}
}

func byName(doc *Node, name string) *Node {
	nodes := doc.FindAll(func(n *Node) bool { return n.Attr("name") == name })
	if len(nodes) == 0 {
		return nil
	}
	return nodes[0]
}

func containsRune(s string, r rune) bool {
	for _, got := range s {
		if got == r {
			return true
		}
	}
	return false
}

func containsASCII(s string, want byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == want {
			return true
		}
	}
	return false
}
