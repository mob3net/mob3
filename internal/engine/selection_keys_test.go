package engine

import (
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func selectionTestSession(t *testing.T, html string, width, height int) *Session {
	t.Helper()
	doc := ParseHTML(html)
	u := mustParse(t, "https://example.com/selection")
	b := newTestSession(width, height)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	return b
}

// keyboardCaretOn moves an active caret onto the first text fragment of n.
func keyboardCaretOn(t *testing.T, b *Session, n *Node) {
	t.Helper()
	if n == nil {
		t.Fatal("control not found")
	}
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Node == n && f.Kind == FragText && f.W > 0 {
			b.setSelectionCaret(CellPos{X: f.X, Y: f.Y})
			return
		}
	}
	t.Fatalf("no text fragment for <%s>", n.Tag)
}

func TestKeyboardSelectionVKeysStartCaret(t *testing.T) {
	for _, key := range []string{"v", "V"} {
		b := selectionTestSession(t, `<p style="margin:0">hello world</p>`, 40, 12)
		b.HandleKey(key)
		if b.Selection.Mode != SelectionCaret {
			t.Fatalf("%s mode = %v, want caret", key, b.Selection.Mode)
		}
		b.HandleKey(key)
		if b.Selection.Mode != SelectionSelect {
			t.Fatalf("%s again mode = %v, want select", key, b.Selection.Mode)
		}
	}
}

func TestKeyboardSelectionEscapeStages(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">hello world</p>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("right")
	b.HandleKey("v")
	b.HandleKey("right")
	if b.Selection.Mode != SelectionSelect || !b.Selection.Has() {
		t.Fatalf("selection did not start: %+v", b.Selection)
	}
	caret := b.Selection.Caret
	b.HandleKey("esc")
	if b.Selection.Mode != SelectionCaret {
		t.Fatalf("first esc mode = %v, want caret", b.Selection.Mode)
	}
	if b.Selection.Has() {
		t.Fatal("first esc kept the range")
	}
	if b.Selection.Caret != caret {
		t.Fatalf("first esc moved caret from %+v to %+v", caret, b.Selection.Caret)
	}
	b.HandleKey("esc")
	if b.Selection.Mode != SelectionOff {
		t.Fatalf("second esc mode = %v, want off", b.Selection.Mode)
	}
}

func TestKeyboardSelectionCaretAndRange(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">hello world</p>`, 40, 12)
	b.HandleKey("v")
	if b.Selection.Mode != SelectionCaret {
		t.Fatalf("mode = %v, want caret", b.Selection.Mode)
	}
	if b.Selection.Caret.Y < 0 {
		t.Fatal("caret was not placed")
	}
	startX := b.Selection.Caret.X
	b.HandleKey("right")
	b.HandleKey("right")
	if b.Selection.Caret.X != startX+2 {
		t.Fatalf("caret x = %d, want %d", b.Selection.Caret.X, startX+2)
	}

	b.HandleKey("v")
	if b.Selection.Mode != SelectionSelect {
		t.Fatalf("mode = %v, want select", b.Selection.Mode)
	}
	b.HandleKey("right")
	b.HandleKey("right")
	b.HandleKey("right")
	if !b.Selection.Has() {
		t.Fatal("range did not grow")
	}
	sink := &clipboardSink{}
	b.sessionOut = sink
	b.HandleKey("y")
	if sink.text != "llo" {
		t.Fatalf("copied %q, want llo", sink.text)
	}
	if b.Selection.Mode != SelectionOff {
		t.Fatal("copy did not leave selection mode")
	}
}

func TestKeyboardSelectionMovesAndScrolls(t *testing.T) {
	var body strings.Builder
	for i := 0; i < 24; i++ {
		body.WriteString(`<p style="margin:0">line `)
		body.WriteString(string(rune('a' + i%26)))
		body.WriteString(`</p>`)
	}
	b := selectionTestSession(t, `<html><body>`+body.String()+`</body></html>`, 40, 10)
	b.HandleKey("v")
	startY := b.Selection.Caret.Y
	b.HandleKey("j")
	if b.Selection.Caret.Y != startY+1 {
		t.Fatalf("after j caret y = %d, want %d", b.Selection.Caret.Y, startY+1)
	}
	b.HandleKey("G")
	if b.Selection.Caret.Y != b.Layout.Height-1 {
		t.Fatalf("G caret y = %d, want %d", b.Selection.Caret.Y, b.Layout.Height-1)
	}
	if b.Scroll == 0 {
		t.Fatal("moving past the viewport did not scroll")
	}
	b.HandleKey("g")
	if b.Selection.Caret.Y != 0 || b.Scroll != 0 {
		t.Fatalf("g = caret %d scroll %d, want 0/0", b.Selection.Caret.Y, b.Scroll)
	}
}

func TestKeyboardSelectionCaretKeys(t *testing.T) {
	var body strings.Builder
	for i := 0; i < 30; i++ {
		body.WriteString(`<p style="margin:0">line</p>`)
	}
	b := selectionTestSession(t, `<html><body>`+body.String()+`</body></html>`, 40, 10)
	b.HandleKey("v")
	startY := b.Selection.Caret.Y
	b.HandleKey("space")
	if b.Selection.Mode != SelectionCaret {
		t.Fatal("space started selection; only v should")
	}
	if b.Selection.Caret.Y <= startY {
		t.Fatalf("space did not page the caret down: %d -> %d", startY, b.Selection.Caret.Y)
	}
	b.HandleKey("pgup")
	if b.Selection.Caret.Y >= startY+1 {
		t.Fatalf("pgup did not page the caret up: %d", b.Selection.Caret.Y)
	}
	b.HandleKey("g")
	if b.Selection.Caret.Y != 0 {
		t.Fatalf("g caret y = %d, want 0", b.Selection.Caret.Y)
	}
	b.HandleKey("G")
	if b.Selection.Caret.Y != b.Layout.Height-1 {
		t.Fatalf("G caret y = %d, want %d", b.Selection.Caret.Y, b.Layout.Height-1)
	}
	b.HandleKey("g")
	b.HandleKey("d")
	if b.Selection.Caret.Y == 0 {
		t.Fatal("d did not move half a page")
	}
	b.HandleKey("u")
	if b.Selection.Caret.Y != 0 {
		t.Fatalf("u caret y = %d, want 0", b.Selection.Caret.Y)
	}
	b.HandleKey("$")
	if b.Selection.Caret.X != b.Layout.Width-1 {
		t.Fatalf("$ caret x = %d, want %d", b.Selection.Caret.X, b.Layout.Width-1)
	}
	b.HandleKey("0")
	if b.Selection.Caret.X != 0 {
		t.Fatalf("0 caret x = %d, want 0", b.Selection.Caret.X)
	}
	b.HandleKey("end")
	if b.Selection.Caret.X != b.Layout.Width-1 {
		t.Fatalf("end caret x = %d, want %d", b.Selection.Caret.X, b.Layout.Width-1)
	}
	b.HandleKey("home")
	if b.Selection.Caret.X != 0 {
		t.Fatalf("home caret x = %d, want 0", b.Selection.Caret.X)
	}
	b.HandleKey("right")
	x := b.Selection.Caret.X
	b.HandleKey("l")
	if b.Selection.Caret.X != x+1 {
		t.Fatalf("l caret x = %d, want %d", b.Selection.Caret.X, x+1)
	}
	b.HandleKey("h")
	if b.Selection.Caret.X != x {
		t.Fatalf("h caret x = %d, want %d", b.Selection.Caret.X, x)
	}
}

func TestKeyboardSelectionWordMovement(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">alpha beta gamma</p>`, 40, 12)
	b.HandleKey("v")
	start := b.Selection.Caret.X
	b.HandleKey("w")
	if b.Selection.Caret.X <= start {
		t.Fatalf("w did not move to the next word: %d", b.Selection.Caret.X)
	}
	b.HandleKey("b")
	if b.Selection.Caret.X != start {
		t.Fatalf("b caret x = %d, want %d", b.Selection.Caret.X, start)
	}
}

func TestKeyboardSelectionDownExcludesNextLineStart(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">first line</p><p style="margin:0">second line</p>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("v")
	b.HandleKey("j")
	if got := b.selectedText(); got != "first line" {
		t.Fatalf("down selected %q, want the full line above only", got)
	}
}

func TestKeyboardSelectionMovesPastWord(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">alpha beta gamma</p>`, 40, 12)
	b.HandleKey("v")
	last := b.Selection.Caret.X
	for i := 0; i < 6; i++ {
		b.HandleKey("right")
		if b.Selection.Caret.X <= last {
			t.Fatalf("right press %d did not advance: %d -> %d", i+1, last, b.Selection.Caret.X)
		}
		last = b.Selection.Caret.X
	}
}

func TestKeyboardSelectionStatusShowsLink(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><a href="/next">next</a></p>`, 40, 12)
	b.HandleKey("v")
	if !strings.Contains(b.status, "https://example.com/next") {
		t.Fatalf("caret status = %q, missing link target", b.status)
	}
	b.HandleKey("end")
	if strings.Contains(b.status, "https://example.com/next") {
		t.Fatalf("status after leaving the link = %q", b.status)
	}

	b = selectionTestSession(t, `<p style="margin:0"><a href="/next">next</a></p>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("v")
	if strings.Contains(b.status, "https://example.com/next") {
		t.Fatalf("range status unexpectedly shows a link: %q", b.status)
	}
}

func TestKeyboardSelectionEnterFollowsLinkUnderCaret(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><a href="#section">jump</a></p><div id="section"><p style="margin:0">target</p></div>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("enter")
	if b.Selection.Mode != SelectionOff {
		t.Fatal("enter left selection mode on")
	}
	if b.URL == nil || b.URL.Fragment != "section" {
		t.Fatalf("followed URL = %v, want #section", b.URL)
	}
}

func TestKeyboardSelectionEnterWithoutLink(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">plain text</p>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("enter")
	if b.status != "No link here" {
		t.Fatalf("status = %q, want no-link status", b.status)
	}
	if b.Selection.Mode != SelectionCaret {
		t.Fatal("enter without a link left caret mode")
	}
}

func TestKeyboardSelectionEnterFocusesTextInput(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><input type="text" name="q" value="abc"></p>`, 40, 12)
	input := b.Page.Root.FindFirst("input")
	b.HandleKey("v")
	keyboardCaretOn(t, b, input)
	b.HandleKey("enter")
	if b.Forms.InputFocus != input {
		t.Fatal("enter did not focus the text input under the caret")
	}
	if b.Selection.Mode != SelectionOff {
		t.Fatal("caret mode stayed active over a focused input")
	}
	if !strings.Contains(b.status, "Typing") {
		t.Fatalf("status = %q, want the input hint", b.status)
	}
	b.HandleKey("z")
	if got := InputValue(input); got != "zabc" {
		t.Fatalf("typed value = %q, want zabc", got)
	}
}

func TestKeyboardSelectionEnterTogglesCheckbox(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><input type="checkbox" name="c"> Check</p>`, 40, 12)
	box := b.Page.Root.FindFirst("input")
	b.HandleKey("v")
	keyboardCaretOn(t, b, box)
	b.HandleKey("enter")
	if !box.HasAttr("checked") {
		t.Fatal("enter did not check the box under the caret")
	}
	if b.Selection.Mode != SelectionCaret {
		t.Fatal("toggling a checkbox left caret mode")
	}
	b.HandleKey("enter")
	if box.HasAttr("checked") {
		t.Fatal("second enter did not uncheck the box")
	}
}

func TestKeyboardSelectionEnterOpensSelect(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><select name="s"><option>One</option><option>Two</option></select></p>`, 40, 12)
	sel := b.Page.Root.FindFirst("select")
	b.HandleKey("v")
	keyboardCaretOn(t, b, sel)
	b.HandleKey("enter")
	if b.selectMenu == nil || b.selectMenu.node != sel {
		t.Fatal("enter did not open the select menu under the caret")
	}
	if b.Selection.Mode != SelectionCaret {
		t.Fatal("opening a select menu left caret mode")
	}
}

func TestKeyboardSelectionFollowsLinkUnderCaret(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><a href="#section">jump</a></p><div id="section"><p style="margin:0">target</p></div>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("f")
	if b.Selection.Mode != SelectionOff {
		t.Fatal("following a link left selection mode on")
	}
	if b.URL == nil || b.URL.Fragment != "section" {
		t.Fatalf("followed URL = %v, want #section", b.URL)
	}
}

func TestKeyboardSelectionOpensLinkUnderCaret(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><a href="/next">next</a></p>`, 40, 12)
	sink := &openTabSink{}
	b.sessionOut = sink
	b.HandleKey("v")
	caret := b.Selection.Caret
	b.HandleKey("F")
	if sink.url != "https://example.com/next" {
		t.Fatalf("opened URL = %q", sink.url)
	}
	if b.Selection.Mode != SelectionCaret {
		t.Fatalf("opening a link changed mode to %v", b.Selection.Mode)
	}
	if b.Selection.Caret != caret {
		t.Fatalf("opening a link moved caret from %+v to %+v", caret, b.Selection.Caret)
	}
}

func TestKeyboardSelectionRangeIgnoresLinkKeys(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><a href="/next">next</a></p>`, 40, 12)
	sink := &openTabSink{}
	b.sessionOut = sink
	b.HandleKey("v")
	b.HandleKey("v")
	b.HandleKey("right")
	if !b.Selection.Has() {
		t.Fatal("range did not grow")
	}
	caret := b.Selection.Caret
	b.HandleKey("F")
	if b.Selection.Mode != SelectionSelect || !b.Selection.Has() {
		t.Fatal("F left range mode")
	}
	if b.Selection.Caret != caret {
		t.Fatalf("F moved caret from %+v to %+v", caret, b.Selection.Caret)
	}
	if sink.url != "" {
		t.Fatalf("F opened %q in range mode", sink.url)
	}
	b.HandleKey("f")
	if b.Selection.Mode != SelectionSelect || !b.Selection.Has() {
		t.Fatal("f left range mode")
	}
}

func TestKeyboardSelectionDrivesHover(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">one</p><p style="margin:0">two</p>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("alt-h")
	if b.HoverNode == nil {
		t.Fatal("caret mode did not set a hover target")
	}
	first := b.HoverNode
	b.HandleKey("j")
	b.HandleKey("alt-h")
	if b.HoverNode == nil || b.HoverNode == first {
		t.Fatalf("moving the caret did not change the hover target: %v", b.HoverNode)
	}
	b.HandleKey("v")
	if b.HoverNode != nil {
		t.Fatal("range mode kept a hover target")
	}
	b.HandleKey("esc")
	b.HandleKey("alt-h")
	if b.HoverNode == nil {
		t.Fatal("returning to caret mode did not restore hover")
	}
	b.HandleKey("esc")
	if b.HoverNode != nil {
		t.Fatal("leaving caret mode kept a hover target")
	}
}

func TestKeyboardSelectionHintsLinkKeys(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">plain text</p>`, 40, 12)
	b.HandleKey("v")
	if !strings.Contains(b.status, "f/F") {
		t.Fatalf("caret hint = %q, missing f/F", b.status)
	}
	b.HandleKey("v")
	if strings.Contains(b.status, "f/F") {
		t.Fatalf("selecting hint = %q, should not mention links", b.status)
	}
}

func TestKeyboardSelectionFollowWithoutLink(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">plain text</p>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("f")
	if b.status != "No link here" {
		t.Fatalf("status = %q, want no-link status", b.status)
	}
	if b.Selection.Mode != SelectionCaret {
		t.Fatal("a failed follow left caret mode")
	}
}

func TestKeyboardSelectionCaretPaint(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">paint me</p>`, 40, 12)
	b.Selection = Selection{Caret: CellPos{X: 1, Y: 0}, Mode: SelectionCaret}
	top, bottom := b.viewport()
	g := NewGrid(40, 12, RGB(0, 0, 0), RGB(255, 255, 255))
	b.paintSelection(g, top, bottom)
	y := b.Selection.Caret.Y - b.Scroll + top
	if y < 0 || y >= g.H {
		t.Fatalf("caret row %d outside grid", y)
	}
	if got := g.Cells[y*g.W+b.Selection.Caret.X].BG; got != caretBG {
		t.Fatalf("caret background = %+v, want %+v", got, caretBG)
	}
}

func TestKeyboardSelectionRangeAndCaretPaintDiffer(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">paint me</p>`, 40, 12)
	var textFragIndex int
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Kind == FragText && b.Layout.Frags[i].Text != "" {
			textFragIndex = i
			break
		}
	}
	f := &b.Layout.Frags[textFragIndex]
	b.Selection = Selection{
		Mode:   SelectionSelect,
		Anchor: CellPos{X: f.X, Y: f.Y},
		Cursor: CellPos{X: f.X + 3, Y: f.Y},
		Caret:  CellPos{X: f.X + 3, Y: f.Y},
	}
	top, bottom := b.viewport()
	g := NewGrid(40, 12, RGB(0, 0, 0), RGB(255, 255, 255))
	b.paintSelection(g, top, bottom)
	y := f.Y - b.Scroll + top
	row := g.Cells[y*g.W : (y+1)*g.W]
	if got := row[f.X].BG; got != selectionBG {
		t.Fatalf("selection background = %+v, want %+v", got, selectionBG)
	}
	if got := row[b.Selection.Caret.X].BG; got != caretBG {
		t.Fatalf("caret background = %+v, want %+v", got, caretBG)
	}
}

func TestKeyboardSelectionDoesNotStartInInput(t *testing.T) {
	doc := ParseHTML(`<html><body><form><input name="q"></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(40, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	q := inputByName(doc, "q")
	b.setInputFocus(q)
	b.HandleKey("v")
	if b.Selection.Mode != SelectionOff {
		t.Fatal("v started page selection while a form input was focused")
	}
	if got := InputValue(q); got != "v" {
		t.Fatalf("input value = %q, want v", got)
	}
}

func TestKeyboardSelectionVerticalStaysInColumn(t *testing.T) {
	doc := ParseHTML(`<html><body>
		<div style="position:absolute;left:0;top:0;width:80px">
			<p style="margin:0">NAV ONE</p><p style="margin:0">NAV TWO</p>
		</div>
		<div style="position:absolute;left:160px;top:0;width:320px">
			<p style="margin:0">MAIN ONE</p><p style="margin:0">MAIN TWO</p>
		</div>
	</body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	main := textFrag(b.Layout, "MAIN")
	if main == nil {
		t.Fatal("main text not laid out")
	}
	b.Selection = Selection{Caret: CellPos{X: main.X, Y: main.Y}, Mode: SelectionCaret}
	b.HandleKey("j")
	if b.Selection.Caret.X < main.X {
		t.Fatalf("vertical move left the article column: %+v", b.Selection.Caret)
	}
}

func TestSelectionKeysUseActiveKeymap(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">hello world</p>`, 40, 12)
	b.HandleKey("v")
	parsed, err := keymap.Parse([]byte(`{"bindings":{"selection.move.right":"x"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var bindings []protocol.KeyBinding
	for _, ctx := range []keymap.Context{keymap.ContextPage, keymap.ContextSelection, keymap.ContextHintConfirm} {
		for _, binding := range parsed.Map.ContextBindings(ctx) {
			bindings = append(bindings, protocol.KeyBinding{
				Action: string(binding.Action), Keys: binding.Keys,
			})
		}
	}
	b.ApplyKeymap(protocol.Keymap{Bindings: bindings})
	before := b.Selection.Caret
	b.HandleKey("x")
	if b.Selection.Caret.X != before.X+1 {
		t.Fatalf("x moved caret to %+v, want %+v", b.Selection.Caret, CellPos{X: before.X + 1, Y: before.Y})
	}
	before = b.Selection.Caret
	b.HandleKey("l")
	if b.Selection.Caret != before {
		t.Fatalf("old l still moved caret to %+v", b.Selection.Caret)
	}
}

func TestKeyboardSelectionCopyLinkUnderCaret(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><a id="story" href="/story">Story link</a></p>`, 40, 12)
	b.HandleKey("v")
	sink := &clipboardSink{}
	b.sessionOut = sink
	b.HandleKey("y")
	if sink.text != "https://example.com/story" {
		t.Fatalf("clipboard text = %q, want the link address", sink.text)
	}
	if b.status != "Copied link" {
		t.Fatalf("status = %q, want Copied link", b.status)
	}
	if b.Selection.Mode != SelectionCaret {
		t.Fatal("copying a link left caret mode")
	}
}

func TestKeyboardSelectionCopyWithoutLinkKeepsURLCopy(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">plain text</p>`, 40, 12)
	b.HandleKey("v")
	sink := &clipboardSink{}
	b.sessionOut = sink
	b.HandleKey("y")
	if sink.text != "https://example.com/selection" {
		t.Fatalf("clipboard text = %q, want the page URL", sink.text)
	}
	if b.status != "Copied URL" {
		t.Fatalf("status = %q, want Copied URL", b.status)
	}
}

func TestKeyboardSelectionAltPPreviewsCaretLink(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0"><a href="/story">Story link</a></p>`, 40, 12)
	b.HandleKey("v")
	sink := &openTabSink{}
	b.sessionOut = sink
	b.HandleKey("alt-p")
	if sink.previewURL != "https://example.com/story" {
		t.Fatalf("preview URL = %q", sink.previewURL)
	}
	if b.Selection.Mode != SelectionCaret {
		t.Fatal("alt-p left caret mode")
	}
	if b.LinkHints {
		t.Fatal("alt-p opened link hints instead of a direct preview")
	}
}

func TestKeyboardSelectionAltPWithoutLink(t *testing.T) {
	b := selectionTestSession(t, `<p style="margin:0">plain text</p>`, 40, 12)
	b.HandleKey("v")
	b.HandleKey("alt-p")
	if b.status != "No link here" {
		t.Fatalf("status = %q, want no-link status", b.status)
	}
}
