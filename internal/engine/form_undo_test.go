package engine

import "testing"

func undoTestInput(t *testing.T, html, name string) (*Session, *Node) {
	t.Helper()
	doc := ParseHTML(html)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	q := inputByName(doc, name)
	if q == nil {
		t.Fatalf("input %q not found", name)
	}
	b.setInputFocus(q)
	return b, q
}

func TestInputUndoCoalescesTyping(t *testing.T) {
	b, q := undoTestInput(t, `<html><body><form><input name="q"></form></body></html>`, "q")
	for _, k := range []string{"a", "b", "c"} {
		b.HandleKey(k)
	}
	if got := InputValue(q); got != "abc" {
		t.Fatalf("typed value = %q", got)
	}
	b.HandleKey("ctrl-z")
	if got := InputValue(q); got != "" {
		t.Fatalf("undo = %q, want empty", got)
	}
	b.HandleKey("ctrl-shift-z")
	if got := InputValue(q); got != "abc" {
		t.Fatalf("redo = %q, want abc", got)
	}
}

func TestInputUndoBreaksRunOnCaretMove(t *testing.T) {
	b, q := undoTestInput(t, `<html><body><form><input name="q"></form></body></html>`, "q")
	b.HandleKey("a")
	b.HandleKey("b")
	b.HandleKey("left")
	b.HandleKey("X")
	if got := InputValue(q); got != "aXb" {
		t.Fatalf("value = %q, want aXb", got)
	}
	b.HandleKey("ctrl-z")
	if got := InputValue(q); got != "ab" || q.InputCursor != 1 {
		t.Fatalf("first undo = %q at %d, want ab at 1", got, q.InputCursor)
	}
	b.HandleKey("ctrl-z")
	if got := InputValue(q); got != "" {
		t.Fatalf("second undo = %q, want empty", got)
	}
}

func TestInputUndoBackspaceRun(t *testing.T) {
	b, q := undoTestInput(t, `<html><body><form><input name="q" value="abcd"></form></body></html>`, "q")
	b.HandleKey("backspace")
	b.HandleKey("backspace")
	if got := InputValue(q); got != "ab" {
		t.Fatalf("after backspace = %q", got)
	}
	b.HandleKey("ctrl-z")
	if got := InputValue(q); got != "abcd" {
		t.Fatalf("undo = %q, want abcd", got)
	}
	b.HandleKey("ctrl-shift-z")
	if got := InputValue(q); got != "ab" {
		t.Fatalf("redo = %q, want ab", got)
	}
}

func TestInputUndoReplaceSelection(t *testing.T) {
	b, q := undoTestInput(t, `<html><body><form><input name="q" value="abc"></form></body></html>`, "q")
	b.HandleKey("ctrl-a")
	b.HandleKey("x")
	if got := InputValue(q); got != "x" {
		t.Fatalf("replace = %q", got)
	}
	b.HandleKey("ctrl-z")
	if got := InputValue(q); got != "abc" {
		t.Fatalf("undo replace = %q, want abc", got)
	}
}

func TestInputUndoPerField(t *testing.T) {
	doc := ParseHTML(`<html><body><form><input name="a"><input name="b"></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	a, other := inputByName(doc, "a"), inputByName(doc, "b")
	b.setInputFocus(a)
	b.HandleKey("x")
	b.setInputFocus(other)
	b.HandleKey("y")
	b.setInputFocus(a)
	b.HandleKey("ctrl-z")
	if got := InputValue(a); got != "" {
		t.Fatalf("field a undo = %q, want empty", got)
	}
	if got := InputValue(other); got != "y" {
		t.Fatalf("field b changed to %q", got)
	}
	b.setInputFocus(other)
	b.HandleKey("ctrl-z")
	if got := InputValue(other); got != "" {
		t.Fatalf("field b undo = %q, want empty", got)
	}
}

func TestInputUndoTextareaNewline(t *testing.T) {
	doc := ParseHTML(`<html><body><form><textarea name="q">ab</textarea></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	q := doc.FindFirst("textarea")
	b.setInputFocus(q)
	b.HandleKey("c")
	b.HandleKey("enter")
	if got := InputValue(q); got != "abc\n" {
		t.Fatalf("textarea = %q, want abc newline", got)
	}
	b.HandleKey("ctrl-z")
	if got := InputValue(q); got != "abc" {
		t.Fatalf("newline undo = %q, want abc", got)
	}
	b.HandleKey("ctrl-z")
	if got := InputValue(q); got != "ab" {
		t.Fatalf("typing undo = %q, want ab", got)
	}
}

func TestInputUndoClearsRedo(t *testing.T) {
	b, q := undoTestInput(t, `<html><body><form><input name="q"></form></body></html>`, "q")
	b.HandleKey("a")
	b.HandleKey("ctrl-z")
	b.HandleKey("b")
	if got := InputValue(q); got != "b" {
		t.Fatalf("value = %q, want b", got)
	}
	b.HandleKey("ctrl-shift-z")
	if got := InputValue(q); got != "b" {
		t.Fatalf("redo after new edit = %q, want b", got)
	}
}
