package engine

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

func TestToggleCheckbox(t *testing.T) {
	b := newTestSession(40, 10)
	n := &Node{Type: ElementNode, Tag: "input", Attrs: []Attr{{Key: "type", Value: "checkbox"}, {Key: "name", Value: "x"}}}
	b.toggleControl(n)
	if !n.HasAttr("checked") {
		t.Fatal("checkbox was not checked")
	}
	b.toggleControl(n)
	if n.HasAttr("checked") {
		t.Fatal("checkbox was not unchecked")
	}
}

func TestMultiSelectShowsAndTogglesAllOptions(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/submit">
		<select name="colours" multiple><option value="red">Red</option><option value="green" selected>Green</option><option value="blue">Blue</option></select>
	</form></body></html>`)
	u, _ := url.Parse("https://example.com/")
	b := newTestSession(60, 20)
	b.Page = &Page{URL: u, Base: u, Root: doc, Title: "form"}
	b.URL = u
	b.rebuild()
	sel := doc.FindFirst("select")
	rows := map[*Node]int{}
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Kind == FragText {
			for p := f.Node; p != nil; p = p.Parent {
				if p.Tag == "option" {
					rows[p] = f.Y
					break
				}
			}
		}
	}
	opts := SelectOptions(sel)
	if len(opts) != 3 {
		t.Fatalf("options = %d", len(opts))
	}
	if rows[opts[0]] == rows[opts[1]] || rows[opts[1]] == rows[opts[2]] {
		t.Fatalf("multi-select options are not on separate rows: %v", rows)
	}
	clickOption := func(opt *Node) {
		for i := range b.Layout.Frags {
			f := &b.Layout.Frags[i]
			if f.Kind == FragText && f.Node == opt {
				top, _ := b.viewport()
				b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: f.X + 1, Y: f.Y - b.Scroll + top + 1, Press: true})
				return
			}
		}
		t.Fatalf("option %q has no clickable row", OptionLabel(opt))
	}
	clickOption(opts[0])
	clickOption(opts[2])
	got := strings.Join(SelectedOptionValues(sel), ",")
	if got != "red,green,blue" {
		t.Fatalf("selected values = %q, want red,green,blue", got)
	}
	clickOption(opts[1])
	got = strings.Join(SelectedOptionValues(sel), ",")
	if got != "red,blue" {
		t.Fatalf("selected values after toggle = %q, want red,blue", got)
	}
}

func TestClickOutsideInputClearsFocus(t *testing.T) {
	u := mustParse(t, "https://example.com/")
	b := newTestSession(40, 10)
	b.Page = &Page{URL: u, Base: u, Root: ParseHTML(`<input name=q value="hello"><p>body text</p>`)}
	b.URL = u
	b.rebuild()
	q := b.Page.Root.FindFirst("input")
	if q == nil {
		t.Fatal("missing input")
	}
	b.setInputFocus(q)
	if b.Forms.InputFocus == nil {
		t.Fatal("input focus was not installed")
	}
	b.clickContent(0, 9999)
	if b.Forms.InputFocus != nil {
		t.Fatal("clicking away did not clear the input focus")
	}
}

func TestFocusPseudoClasses(t *testing.T) {
	u := mustParse(t, "https://example.com/form")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: ParseHTML(`<html><body>
	<a href="#main">skip</a>
	<div class="panel"><input name="q"><input name="r"></div>
	</body></html>`), Author: ParseStylesheet(`
		.panel:focus-within { background: #112233; }
		input:focus { background: #445566; }
		input:focus-visible { color: #778899; }
		a:focus { color: #aabbcc; }
	`)}
	b.URL = u
	b.rebuild()
	doc := b.Page.Root
	q := inputByName(doc, "q")
	r := inputByName(doc, "r")
	panel := doc.FindFirst("div")
	if q == nil || r == nil || panel == nil {
		t.Fatal("missing focus test nodes")
	}

	unfocused := b.Layout.Styles[q]
	if unfocused.Background.Set && unfocused.Background.R == 0x44 && unfocused.Background.G == 0x55 {
		t.Fatalf("input matched :focus before focus: %+v", unfocused.Background)
	}
	if bg := b.Layout.Styles[panel].Background; bg.Set && bg.R == 0x11 && bg.G == 0x22 {
		t.Fatal("panel matched :focus-within before focus")
	}

	b.setInputFocus(q)
	focused := b.Layout.Styles[q]
	if bg := focused.Background; !bg.Set || bg.R != 0x44 || bg.G != 0x55 || bg.B != 0x66 {
		t.Fatalf("input :focus background = %+v, want #445566", bg)
	}
	if focused.Color.R != 0x77 || focused.Color.G != 0x88 || focused.Color.B != 0x99 {
		t.Fatalf("input :focus-visible color = %+v, want #778899", focused.Color)
	}
	if bg := b.Layout.Styles[panel].Background; !bg.Set || bg.R != 0x11 || bg.G != 0x22 || bg.B != 0x33 {
		t.Fatalf("panel :focus-within background = %+v, want #112233", bg)
	}

	// Moving focus clears the old markers in the same rebuild.
	b.setInputFocus(r)
	if bg := b.Layout.Styles[q].Background; bg.Set && bg.R == 0x44 && bg.G == 0x55 && bg.B == 0x66 {
		t.Fatal("previous input kept its :focus style after focus moved")
	}
	if bg := b.Layout.Styles[r].Background; !bg.Set || bg.R != 0x44 || bg.G != 0x55 || bg.B != 0x66 {
		t.Fatalf("new input :focus background = %+v, want #445566", bg)
	}

	b.Forms.ClearInputFocus()
	b.rebuild()
	if bg := b.Layout.Styles[r].Background; bg.Set && bg.R == 0x44 && bg.G == 0x55 && bg.B == 0x66 {
		t.Fatal("input kept its :focus style after focus cleared")
	}
	if bg := b.Layout.Styles[panel].Background; bg.Set && bg.R == 0x11 && bg.G == 0x22 && bg.B == 0x33 {
		t.Fatal("panel kept its :focus-within style after focus cleared")
	}

	link := doc.FindFirst("a")
	if link == nil || len(b.Layout.Links) == 0 {
		t.Fatal("missing link focus target")
	}
	b.Focus = 0
	b.rebuild()
	if c := b.Layout.Styles[link].Color; c.R != 0xaa || c.G != 0xbb || c.B != 0xcc {
		t.Fatalf("focused link colour = %+v, want #aabbcc", c)
	}
	b.Focus = -1
	b.rebuild()
	if c := b.Layout.Styles[link].Color; c.R == 0xaa && c.G == 0xbb && c.B == 0xcc {
		t.Fatal("link kept its :focus style after focus cleared")
	}
}

func TestInputTypingAndSubmit(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/search" method="get">
		<input type="hidden" name="hl" value="en">
		<input name="q" value="" placeholder="try typing here">
		<input type="submit" value="Go">
	</form></body></html>`)
	u := mustParse(t, "https://www.google.com/")
	b := newTestSession(60, 10)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.rebuild()

	q := inputByName(doc, "q")
	if q == nil {
		t.Fatal("input not found")
	}
	var field *Frag
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Node == q {
			field = &b.Layout.Frags[i]
			break
		}
	}
	if field == nil {
		t.Fatal("input fragment not laid out")
	}
	if !strings.Contains(FormLabel(q), "try typing here") {
		t.Fatalf("unfocused label = %q", FormLabel(q))
	}
	top, _ := b.viewport()
	b.HandleMouse(MouseEvent{
		Button: 0, X: field.X + 1, Y: top + field.Y - b.Scroll + 1, Press: true,
	})
	b.HandleMouse(MouseEvent{
		Button: 0, X: field.X + 1, Y: top + field.Y - b.Scroll + 1, Press: false,
	})
	if b.Forms.InputFocus != q || !q.InputFocused {
		t.Fatal("clicking the input did not focus it")
	}
	if strings.Contains(FormLabel(q), "try typing here") {
		t.Fatalf("focused label still shows the placeholder: %q", FormLabel(q))
	}
	if b.Layout == nil || !b.Layout.HasCursor {
		t.Fatal("focused input has no caret")
	}
	b.HandleKey("h")
	b.HandleKey("i")
	if got := InputValue(q); got != "hi" {
		t.Fatalf("typed value = %q", got)
	}
	b.HandleKey("backspace")
	if got := InputValue(q); got != "h" {
		t.Fatalf("after backspace = %q", got)
	}
	b.HandleKey("i")

	targetCh := make(chan string, 1)
	b.LoadFn = func(ctx context.Context, method, target string, body []byte, contentType string) (*Page, error) {
		select {
		case targetCh <- target:
		default:
		}
		return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
	}
	b.HandleKey("enter")
	select {
	case target := <-targetCh:
		if !strings.Contains(target, "/search?") || !strings.Contains(target, "q=hi") ||
			!strings.Contains(target, "hl=en") {
			t.Fatalf("submitted URL = %q", target)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("form was not submitted")
	}
	if b.Forms.InputFocus != nil {
		t.Fatal("input focus was not cleared after submit")
	}
}

func TestFixedWidthInputPatchesFragments(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go">
<input name="q" style="width:24em" value=""></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	q := inputByName(doc, "q")
	b.setInputFocus(q)
	layout := b.Layout
	b.setInputValue(q, "wikipedia search")
	if b.Layout != layout {
		t.Fatal("fixed-width input triggered a full rebuild")
	}
	var frag *Frag
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Kind == FragText && b.Layout.Frags[i].Node == q {
			frag = &b.Layout.Frags[i]
			break
		}
	}
	if frag == nil {
		t.Fatal("fixed-width input fragment missing")
	}
	if !strings.Contains(frag.Text, "wikipedia search") {
		t.Fatalf("fragment not updated in place: %q", frag.Text)
	}
	if textwidth.StringWidth(frag.Text) != frag.W {
		t.Fatalf("fragment width changed: %d cells for %q", frag.W, frag.Text)
	}
}

func TestTabReachesAllFormControls(t *testing.T) {
	doc := ParseHTML(`<html><body>
<a href="#x">Link</a>
<form action="/go">
<input type="checkbox" name="check">
<input type="radio" name="pick" value="one" checked>
<input type="radio" name="pick" value="two">
<select name="single"><option>One</option><option>Two</option></select>
<select multiple name="multi"><option selected>Alpha</option><option>Beta</option></select>
<button type="button" name="btn">Press</button>
</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 20)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	check := doc.FindFirst("input")
	radios := doc.FindAll(func(n *Node) bool { return n.Tag == "input" && n.Attr("type") == "radio" })
	single := doc.FindFirst("select")
	multi := doc.FindAll(func(n *Node) bool { return n.Tag == "select" && n.HasAttr("multiple") })[0]
	btn := doc.FindFirst("button")
	if check == nil || len(radios) != 2 || single == nil || multi == nil || btn == nil {
		t.Fatal("test form is incomplete")
	}

	b.HandleKey("tab")
	if b.Focus != 0 {
		t.Fatalf("first tab focused link %d", b.Focus)
	}
	b.HandleKey("tab")
	if b.Forms.ControlFocus != check {
		t.Fatalf("tab did not reach checkbox: %v", b.Forms.ControlFocus)
	}
	b.HandleKey(" ")
	if !check.HasAttr("checked") {
		t.Fatal("space did not toggle the checkbox")
	}
	b.HandleKey("tab")
	if b.Forms.ControlFocus != radios[0] {
		t.Fatalf("tab did not reach radio group: %v", b.Forms.ControlFocus)
	}
	b.HandleKey("l")
	if !radios[1].HasAttr("checked") || b.Forms.ControlFocus != radios[1] {
		t.Fatal("l did not move the radio selection")
	}
	b.HandleKey("h")
	if !radios[0].HasAttr("checked") || b.Forms.ControlFocus != radios[0] {
		t.Fatal("h did not move the radio selection back")
	}
	b.HandleKey("right")
	if !radios[1].HasAttr("checked") {
		t.Fatal("arrow did not move the radio selection")
	}
	b.HandleKey("tab")
	if b.Forms.ControlFocus != single {
		t.Fatalf("tab from radio group reached %v", b.Forms.ControlFocus)
	}
	b.HandleKey("j")
	if !SelectOptions(single)[1].HasAttr("selected") {
		t.Fatal("j did not change the single select")
	}
	b.HandleKey("k")
	if !SelectOptions(single)[0].HasAttr("selected") {
		t.Fatal("k did not change the single select back")
	}
	b.HandleKey("right")
	if !SelectOptions(single)[1].HasAttr("selected") {
		t.Fatal("right arrow did not change the single select")
	}
	b.HandleKey("tab")
	if b.Forms.ControlFocus != multi {
		t.Fatalf("tab did not reach multi-select: %v", b.Forms.ControlFocus)
	}
	b.HandleKey("j")
	beta := SelectOptions(multi)[1]
	if b.Forms.ControlOption != beta {
		t.Fatalf("j did not move the active option: %v", b.Forms.ControlOption)
	}
	b.HandleKey(" ")
	if !beta.HasAttr("selected") {
		t.Fatal("space did not toggle the multi-select option")
	}
	b.HandleKey("tab")
	if b.Forms.ControlFocus != btn {
		t.Fatalf("tab did not reach button: %v", b.Forms.ControlFocus)
	}
	b.HandleKey("esc")
	if b.Forms.ControlFocus != nil {
		t.Fatal("escape did not clear control focus")
	}
}

func TestInputTabMovesFocus(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go">
<input name="a" value="one">
<input name="disabled" value="skip" disabled>
<input name="hidden" type="hidden" value="skip">
<input name="b" value="two">
<textarea name="c">three</textarea>
<input name="readonly" value="skip" readonly>
<input name="d" value="four">
</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	a := inputByName(doc, "a")
	b.setInputFocus(a)

	b.HandleKey("tab")
	if b.Forms.InputFocus == nil || b.Forms.InputFocus.Attr("name") != "b" {
		t.Fatalf("tab from a landed on %v", b.Forms.InputFocus)
	}
	b.HandleKey("tab")
	if b.Forms.InputFocus == nil || b.Forms.InputFocus.Attr("name") != "c" {
		t.Fatalf("tab from b landed on %v", b.Forms.InputFocus)
	}
	b.HandleKey("tab")
	if b.Forms.InputFocus != nil || b.Forms.ControlFocus == nil || b.Forms.ControlFocus.Attr("name") != "readonly" {
		t.Fatalf("tab from textarea landed on input=%v control=%v", b.Forms.InputFocus, b.Forms.ControlFocus)
	}
	b.HandleKey("tab")
	if b.Forms.InputFocus == nil || b.Forms.InputFocus.Attr("name") != "d" {
		t.Fatalf("tab from readonly landed on %v", b.Forms.InputFocus)
	}
	b.HandleKey("tab")
	if b.Forms.InputFocus == nil || b.Forms.InputFocus.Attr("name") != "a" {
		t.Fatalf("tab did not wrap to a: %v", b.Forms.InputFocus)
	}
	b.HandleKey("backtab")
	if b.Forms.InputFocus == nil || b.Forms.InputFocus.Attr("name") != "d" {
		t.Fatalf("backtab did not wrap to d: %v", b.Forms.InputFocus)
	}
}

func TestInputCtrlASelectsAll(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go"><input name="q" value="hello world"></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.color = true
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	q := inputByName(doc, "q")
	b.setInputFocus(q)

	b.HandleKey("ctrl-a")
	if !b.Forms.InputSelectAll {
		t.Fatal("ctrl-a did not select the field value")
	}
	drawQuiet(b)
	found := false
	wantBG := protoColor(RGB(0x1f, 0x4f, 0x9f))
	for _, cell := range b.frameBuf.Cells {
		if cell.BG == wantBG {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("selected field is not painted with the selection background")
	}

	// Typing replaces the whole selection.
	b.HandleKey("Z")
	if got := InputValue(q); got != "Z" {
		t.Fatalf("typing over selection = %q, want Z", got)
	}
	if b.Forms.InputSelectAll {
		t.Fatal("selection survived typing")
	}
	if q.InputCursor != 1 {
		t.Fatalf("cursor = %d, want 1", q.InputCursor)
	}

	// Backspace and Delete also clear the whole selection.
	b.setInputValue(q, "hello")
	q.InputCursor = 5
	b.HandleKey("ctrl-a")
	b.HandleKey("backspace")
	if got := InputValue(q); got != "" {
		t.Fatalf("backspace over selection = %q", got)
	}
	b.setInputValue(q, "hello")
	q.InputCursor = 5
	b.HandleKey("ctrl-a")
	b.HandleKey("delete")
	if got := InputValue(q); got != "" {
		t.Fatalf("delete over selection = %q", got)
	}

	// Moving the caret cancels the selection without editing.
	b.setInputValue(q, "hello")
	q.InputCursor = 5
	b.HandleKey("ctrl-a")
	b.HandleKey("left")
	if b.Forms.InputSelectAll {
		t.Fatal("cursor movement kept the selection")
	}
	if got := InputValue(q); got != "hello" {
		t.Fatalf("cursor movement edited the value: %q", got)
	}
}

func TestInputWordEditing(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go"><input name="q" value="https://en.wikipedia.org/wiki/Wyoming"></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	q := inputByName(doc, "q")
	b.setInputFocus(q)

	b.HandleKey("alt-backspace")
	if got := InputValue(q); got != "https://en.wikipedia.org/wiki/" {
		t.Fatalf("alt-backspace = %q", got)
	}
	b.HandleKey("ctrl-w")
	if got := InputValue(q); got != "https://en.wikipedia.org/" {
		t.Fatalf("ctrl-w = %q", got)
	}

	b.setInputValue(q, "https://example.com/a/b")
	q.InputCursor = len("https://example.com/a/b")
	b.HandleKey("alt-left")
	b.HandleKey("ctrl-left")
	b.HandleKey("Z")
	if got := InputValue(q); got != "https://example.com/Za/b" {
		t.Fatalf("word motion = %q", got)
	}

	b.setInputValue(q, "https://example.com/a")
	q.InputCursor = 0
	b.HandleKey("alt-d")
	if got := InputValue(q); got != "example.com/a" {
		t.Fatalf("alt-d = %q", got)
	}
}

func TestInputCursorMovementAndEditing(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go"><input name="q" value="abcd"></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	q := inputByName(doc, "q")
	if q == nil {
		t.Fatal("input not found")
	}
	b.setInputFocus(q)
	if q.InputCursor != 4 {
		t.Fatalf("focus cursor = %d, want 4", q.InputCursor)
	}
	if b.Layout == nil || !b.Layout.HasCursor {
		t.Fatal("focused input has no caret")
	}
	endX := b.Layout.Cursor.X
	b.HandleKey("left")
	b.HandleKey("left")
	if q.InputCursor != 2 {
		t.Fatalf("cursor after two lefts = %d, want 2", q.InputCursor)
	}
	if b.Layout.Cursor.X != endX-2 {
		t.Fatalf("caret did not move: x = %d, want %d", b.Layout.Cursor.X, endX-2)
	}
	b.HandleKey("X")
	if got := InputValue(q); got != "abXcd" {
		t.Fatalf("value = %q, want abXcd", got)
	}
	if q.InputCursor != 3 {
		t.Fatalf("cursor after typing = %d, want 3", q.InputCursor)
	}
	b.HandleKey("home")
	if q.InputCursor != 0 {
		t.Fatalf("home cursor = %d", q.InputCursor)
	}
	b.HandleKey("delete")
	if got := InputValue(q); got != "bXcd" {
		t.Fatalf("value after delete = %q, want bXcd", got)
	}
	b.HandleKey("end")
	if q.InputCursor != len(InputValue(q)) {
		t.Fatalf("end cursor = %d", q.InputCursor)
	}
}

func TestTextareaCursorMovesBetweenRows(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go"><textarea name="body">ab
cd</textarea></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	area := doc.FindFirst("textarea")
	if area == nil {
		t.Fatal("textarea not found")
	}
	b.setInputFocus(area)
	if area.InputCursor != len(InputValue(area)) {
		t.Fatalf("focus cursor = %d", area.InputCursor)
	}
	row2 := b.Layout.Cursor.Y
	b.HandleKey("up")
	if area.InputCursor != 2 {
		t.Fatalf("cursor after up = %d, want 2", area.InputCursor)
	}
	if b.Layout.Cursor.Y == row2 {
		t.Fatal("textarea caret did not move to the previous row")
	}
	b.HandleKey("left")
	if area.InputCursor != 1 {
		t.Fatalf("cursor after left = %d, want 1", area.InputCursor)
	}
	b.HandleKey("down")
	if area.InputCursor != len("ab\nc") {
		t.Fatalf("cursor after down = %d", area.InputCursor)
	}
}

func TestTextareaArrowKeysScrollTallValue(t *testing.T) {
	value := "Row 01\nRow 02\nRow 03\nRow 04\nRow 05\nRow 06\nRow 07\nRow 08\nRow 09\nRow 10\nRow 11\nRow 12\nRow 13\nRow 14\nRow 15\nRow 16"
	doc := ParseHTML(`<html><body><form action="/go"><textarea name="body">` + value + `</textarea></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	area := doc.FindFirst("textarea")
	if area == nil {
		t.Fatal("textarea not found")
	}
	b.setInputFocus(area)
	if area.TextareaScroll == 0 {
		t.Fatal("focus did not scroll the caret into view")
	}
	for i := 0; i < 16; i++ {
		b.HandleKey("up")
	}
	if area.TextareaScroll != 0 {
		t.Fatalf("scroll after moving to the first line = %d", area.TextareaScroll)
	}
}

func TestPaintInputCursor(t *testing.T) {
	b := newTestSession(20, 5)
	b.Layout = &Layout{HasCursor: true, Cursor: Rect{X: 2, Y: 1, W: 1, H: 1}}
	g := NewGrid(20, 5, RGB(0, 0, 0), RGB(0x11, 0x22, 0x33))
	b.paintInputCursor(g, 2, 5)
	cell := g.Cells[3*20+2]
	if cell.BG != RGB(0xff, 0xff, 0xff) || cell.FG != RGB(0x2f, 0x6f, 0xbf) {
		t.Fatalf("caret cell colors = %+v", cell)
	}
}

func TestFormValidationConstraints(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go">
		<input name="required-empty" required>
		<input name="pattern" pattern="[0-9]{3}" value="12a">
		<input name="date" type="date" value="2026-13-01">
		<input name="time" type="time" value="25:00">
		<input name="color" type="color" value="#zzzzzz">
		<input name="ok-date" type="date" value="2026-11-10">
		<input name="disabled-empty" required disabled>
	</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	form := doc.FindFirst("form")

	field, msg := b.validateForm(form)
	if field == nil || field.Attr("name") != "required-empty" || !strings.Contains(msg, "required") {
		t.Fatalf("first validation = %v %q", field, msg)
	}
	SetAttr(inputByName(doc, "required-empty"), "value", "ok")
	field, msg = b.validateForm(form)
	if field == nil || field.Attr("name") != "pattern" || !strings.Contains(msg, "pattern") {
		t.Fatalf("pattern validation = %v %q", field, msg)
	}
	SetAttr(inputByName(doc, "pattern"), "value", "123")
	field, msg = b.validateForm(form)
	if field == nil || field.Attr("name") != "date" || !strings.Contains(msg, "date") {
		t.Fatalf("date validation = %v %q", field, msg)
	}
	SetAttr(inputByName(doc, "date"), "value", "2026-11-10")
	field, msg = b.validateForm(form)
	if field == nil || field.Attr("name") != "time" || !strings.Contains(msg, "time") {
		t.Fatalf("time validation = %v %q", field, msg)
	}
	SetAttr(inputByName(doc, "time"), "value", "14:30")
	field, msg = b.validateForm(form)
	if field == nil || field.Attr("name") != "color" || !strings.Contains(msg, "color") {
		t.Fatalf("color validation = %v %q", field, msg)
	}
	SetAttr(inputByName(doc, "color"), "value", "#ff0000")
	if field, msg := b.validateForm(form); field != nil {
		t.Fatalf("valid form rejected: %v %q", field, msg)
	}
}

func TestMaxlengthReadonlyDisabled(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go">
		<input name="short" maxlength="3">
		<input name="ro" value="fixed" readonly>
		<input name="off" value="hidden" disabled>
		<textarea name="ro-area" readonly>fixed area</textarea>
		<input name="off-check" type="checkbox" checked disabled>
		<button type="submit" disabled>No</button>
	</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	short := inputByName(doc, "short")
	b.setInputFocus(short)
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		b.HandleKey(k)
	}
	if got := InputValue(short); got != "abc" {
		t.Fatalf("maxlength value = %q", got)
	}
	if IsTextInput(inputByName(doc, "ro")) || IsTextInput(doc.FindFirst("textarea")) {
		t.Fatal("readonly control is editable")
	}
	if IsTextInput(inputByName(doc, "off")) || isToggleControl(inputByName(doc, "off-check")) {
		t.Fatal("disabled control is interactive")
	}
	if isSubmitControl(doc.FindFirst("button")) {
		t.Fatal("disabled button is a submit control")
	}
	if field, msg := b.validateForm(doc.FindFirst("form")); field != nil {
		t.Fatalf("disabled controls affected validation: %v %q", field, msg)
	}
}

func TestRangeKeyboardControl(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go"><input name="r" type="range" min="0" max="10" step="2" value="4"></form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	r := inputByName(doc, "r")
	b.setInputFocus(r)
	if b.Forms.InputFocus != r {
		t.Fatal("range was not focused")
	}
	b.HandleKey("right")
	if got := InputValue(r); got != "6" {
		t.Fatalf("range after right = %q", got)
	}
	b.HandleKey("home")
	if got := InputValue(r); got != "0" {
		t.Fatalf("range home = %q", got)
	}
	b.HandleKey("end")
	if got := InputValue(r); got != "10" {
		t.Fatalf("range end = %q", got)
	}
	if label := FormLabel(r); !strings.Contains(label, "█") || !strings.Contains(label, "10") || !strings.Contains(label, "- ") || !strings.Contains(label, " + ") {
		t.Fatalf("range label = %q", label)
	}
	var frag *Frag
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Kind == FragText && b.Layout.Frags[i].Node == r {
			frag = &b.Layout.Frags[i]
			break
		}
	}
	if frag == nil {
		t.Fatal("range widget fragment not found")
	}
	top, _ := b.viewport()
	clickAt := func(rel int) {
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: frag.X + rel + 1, Y: frag.Y - b.Scroll + top + 1, Press: true})
	}
	minus := strings.Index(frag.Text, "-")
	clickAt(textwidth.StringWidth(frag.Text[:minus]))
	if got := InputValue(r); got != "8" {
		t.Fatalf("range after minus click = %q", got)
	}
	b.rebuild()
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Kind == FragText && b.Layout.Frags[i].Node == r {
			frag = &b.Layout.Frags[i]
			break
		}
	}
	plus := strings.LastIndex(frag.Text, "+")
	clickAt(textwidth.StringWidth(frag.Text[:plus]))
	if got := InputValue(r); got != "10" {
		t.Fatalf("range after plus click = %q", got)
	}
}

func TestMousePlacesFormCaret(t *testing.T) {
	doc := ParseHTML(`<html><body>
		<input id="q" name="q" value="abcdef">
		<textarea id="t" name="t" rows="2">hello
world</textarea>
	</body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(40, 20)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	top, _ := b.viewport()
	frags := func(n *Node) []*Frag {
		var out []*Frag
		for i := range b.Layout.Frags {
			f := &b.Layout.Frags[i]
			if f.Kind == FragText && f.Node == n {
				out = append(out, f)
			}
		}
		return out
	}
	click := func(f *Frag, col int) {
		b.HandleMouse(MouseEvent{
			Button: MouseButtonLeft,
			X:      f.X + 2 + col + 1,
			Y:      f.Y - b.Scroll + top + 1,
			Press:  true,
		})
	}

	q := inputByName(doc, "q")
	if got := frags(q); len(got) != 1 {
		t.Fatalf("input fragments = %d", len(got))
	} else {
		click(got[0], 3)
	}
	if b.Forms.InputFocus != q || q.InputCursor != 3 {
		t.Fatalf("input cursor = %d focus=%v, want 3", q.InputCursor, b.Forms.InputFocus == q)
	}
	click(frags(q)[0], 1)
	if q.InputCursor != 1 {
		t.Fatalf("second input cursor = %d, want 1", q.InputCursor)
	}

	area := doc.FindFirst("textarea")
	rows := frags(area)
	if len(rows) < 2 {
		t.Fatalf("textarea rows = %d", len(rows))
	}
	click(rows[0], 2)
	if b.Forms.InputFocus != area || area.InputCursor != 2 {
		t.Fatalf("textarea row 1 cursor = %d focus=%v, want 2", area.InputCursor, b.Forms.InputFocus == area)
	}
	click(rows[1], 2)
	if want := len("hello\n") + 2; area.InputCursor != want {
		t.Fatalf("textarea row 2 cursor = %d, want %d", area.InputCursor, want)
	}
}

func TestLabelAssociations(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go">
		<label for="query">Query label</label>
		<input id="query" name="q">
		<p><label><input id="agree" type="checkbox" name="agree"> Accept terms</label></p>
		<label for="off">Disabled label</label>
		<input id="off" name="off" disabled>
	</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(70, 20)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	clickText := func(text string) {
		for i := range b.Layout.Frags {
			f := &b.Layout.Frags[i]
			if f.Kind != FragText || !strings.Contains(f.Text, text) {
				continue
			}
			top, _ := b.viewport()
			x, y := f.X+1, f.Y-b.Scroll+top+1
			b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: true})
			b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y})
			return
		}
		t.Fatalf("label text %q not found", text)
	}
	query := inputByName(doc, "q")
	clickText("Query")
	if b.Forms.InputFocus != query {
		t.Fatal("label for= did not focus the input")
	}
	agree := inputByName(doc, "agree")
	clickText("Accept")
	if !agree.HasAttr("checked") {
		t.Fatal("wrapping label did not toggle the checkbox")
	}
	b.HandleKey("esc")
	clickText("Disabled")
	if b.Forms.InputFocus != nil {
		t.Fatal("label focused a disabled control")
	}
}

func TestNonSubmitButtonClickRunsHandler(t *testing.T) {
	page := newJSPage(`<html><body><p>intro</p><button id="b" type="button">Got it</button><p id="out">visible</p></body></html>`,
		`document.getElementById("b").addEventListener("click", function () {
			document.getElementById("out").textContent = "hidden";
		});`)
	b := newTestSession(60, 10)
	b.Page = page
	withQuietStdout(t, func() { b.startJS(page) })
	b.rebuild()

	btn := page.Root.FindFirst("button")
	if btn == nil {
		t.Fatal("button not found")
	}
	var field *Frag
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Node == btn {
			field = &b.Layout.Frags[i]
			break
		}
	}
	if field == nil {
		t.Fatal("button fragment not laid out")
	}
	top, _ := b.viewport()
	x := field.X + 1
	y := top + field.Y - b.Scroll + 1
	withQuietStdout(t, func() {
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: true})
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: false})
	})
	if got := findElementByID(page.Root, "out"); got != nil {
		if got.TextContent() != "hidden" {
			t.Fatalf("click handler did not run, text = %q", got.TextContent())
		}
	} else {
		t.Fatal("output paragraph missing")
	}
}

func TestMouseClickSubmitButton(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go" method="get">
		<input name="q" value="x"><button type="submit">Go</button>
	</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 10)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.rebuild()
	btn := doc.FindFirst("button")
	if btn == nil {
		t.Fatal("button not found")
	}
	var field *Frag
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Node == btn {
			field = &b.Layout.Frags[i]
			break
		}
	}
	if field == nil {
		t.Fatal("button fragment not laid out")
	}
	targetCh := make(chan string, 1)
	b.LoadFn = func(ctx context.Context, method, target string, body []byte, contentType string) (*Page, error) {
		select {
		case targetCh <- target:
		default:
		}
		return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
	}
	top, _ := b.viewport()
	x := field.X + 1
	y := top + field.Y - b.Scroll + 1
	withQuietStdout(t, func() {
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: true})
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: false})
	})
	select {
	case target := <-targetCh:
		if !strings.Contains(target, "/go?") || !strings.Contains(target, "q=x") {
			t.Fatalf("submitted URL = %q", target)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("clicking the submit button did not submit the form")
	}
}

func TestClickTallInputTopRowFocuses(t *testing.T) {
	doc := ParseHTML(`<html><body><input id="q" style="height:56px;width:20ch" value="x"></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(40, 20)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.rebuild()
	input := doc.FindFirst("input")
	if input == nil {
		t.Fatal("input not found")
	}
	var box *Frag
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Node == input && f.Kind == FragText && f.Text == "" && f.H > 1 {
			box = f
			break
		}
	}
	if box == nil {
		t.Fatal("tall input hit box missing")
	}
	top, _ := b.viewport()
	x := box.X + 2
	y := top + box.Y - b.Scroll + 1
	withQuietStdout(t, func() {
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: true})
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: false})
	})
	if b.Forms.InputFocus != input {
		t.Fatal("clicking the top row did not focus the tall input")
	}
}

func TestMouseClickNamedSubmitButtonIncludesValue(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/approve" method="post">
		<input type="hidden" name="state" value="s1">
		<button type="submit" name="chooser[select]" value="0">Account</button>
		<button type="submit" name="chooser[select]" value="1">Other</button>
	</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 10)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.rebuild()
	btn := doc.FindFirst("button")
	if btn == nil {
		t.Fatal("button not found")
	}
	var field *Frag
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Node == btn {
			field = &b.Layout.Frags[i]
			break
		}
	}
	if field == nil {
		t.Fatal("button fragment not laid out")
	}
	type captured struct {
		method, target, contentType string
		body                        []byte
	}
	reqCh := make(chan captured, 1)
	b.LoadFn = func(ctx context.Context, method, target string, body []byte, contentType string) (*Page, error) {
		select {
		case reqCh <- captured{method, target, contentType, body}:
		default:
		}
		return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
	}
	top, _ := b.viewport()
	x := field.X + 1
	y := top + field.Y - b.Scroll + 1
	withQuietStdout(t, func() {
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: true})
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: false})
	})
	select {
	case got := <-reqCh:
		if got.method != protocol.MethodPost {
			t.Fatalf("method = %q", got.method)
		}
		vals, err := url.ParseQuery(string(got.body))
		if err != nil {
			t.Fatalf("body %q: %v", got.body, err)
		}
		if v := vals.Get("chooser[select]"); v != "0" {
			t.Fatalf("submitter pair = %q", v)
		}
		if v := vals.Get("state"); v != "s1" {
			t.Fatalf("hidden control = %q", v)
		}
		if n := len(vals["chooser[select]"]); n != 1 {
			t.Fatalf("submitter pairs = %d", n)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("clicking the named submit button did not submit the form")
	}
}

func TestHomeSearchFormUsesURLResolution(t *testing.T) {
	newHome := func(value string) (*Session, *Node, chan string) {
		u := mustParse(t, "about:home")
		page := &Page{URL: u, Base: u, Root: ParseHTML(StartPageHTML), Title: "MOB3"}
		b := newTestSession(80, 20)
		b.Page = page
		b.URL = u
		b.loader.SetSearchURL("https://search.example/?q=%s")
		input := page.Root.FindFirst("input")
		if input == nil || input.Attr("name") != "q" {
			t.Fatal("home page has no search input")
		}
		input.Value = value
		input.ValueSet = true
		form := page.Root.FindFirst("form")
		if form == nil {
			t.Fatal("home page has no search form")
		}
		ch := make(chan string, 1)
		b.LoadFn = func(ctx context.Context, method, target string, body []byte, contentType string) (*Page, error) {
			ch <- target
			return &Page{URL: mustParse(t, "https://example.com/"), Base: u, Root: ParseHTML("<html></html>")}, nil
		}
		return b, form, ch
	}
	submit := func(b *Session, form *Node, ch chan string) string {
		t.Helper()
		b.submitForm(form)
		select {
		case target := <-ch:
			return target
		case <-time.After(2 * time.Second):
			t.Fatal("home search form did not navigate")
			return ""
		}
	}

	b, form, ch := newHome("golang tutorial")
	if got := submit(b, form, ch); got != "https://search.example/?q=golang+tutorial" {
		t.Fatalf("search target = %q", got)
	}

	b, form, ch = newHome("example.com")
	if got := submit(b, form, ch); got != "https://example.com" {
		t.Fatalf("URL target = %q", got)
	}

	b, form, ch = newHome("   ")
	b.submitForm(form)
	if b.status != "Enter a URL or search query" {
		t.Fatalf("empty status = %q", b.status)
	}
	select {
	case target := <-ch:
		t.Fatalf("empty search navigated to %q", target)
	default:
	}
}

func TestFormPOSTSubmission(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/submit" method="post">
		<input type="hidden" name="hl" value="en">
		<input name="q" value="hi">
	</form></body></html>`)
	u := mustParse(t, "https://example.com/form")
	b := newTestSession(40, 10)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()

	type req struct {
		method, target, ctype, body, origin, initiator string
	}
	ch := make(chan req, 1)
	b.LoadFn = func(ctx context.Context, method, target string, body []byte, contentType string) (*Page, error) {
		meta := protocol.RequestMetaFrom(ctx)
		ch <- req{
			method: method, target: target, ctype: contentType, body: string(body),
			origin: meta.Origin, initiator: meta.PageURL,
		}
		return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
	}
	b.submitForm(doc.FindFirst("form"))
	select {
	case got := <-ch:
		if got.method != "POST" {
			t.Errorf("method = %q", got.method)
		}
		if got.target != "https://example.com/submit" {
			t.Errorf("target = %q", got.target)
		}
		if got.body != "hl=en&q=hi" {
			t.Errorf("body = %q", got.body)
		}
		if got.ctype != "application/x-www-form-urlencoded" {
			t.Errorf("content type = %q", got.ctype)
		}
		if got.origin != "https://example.com" {
			t.Errorf("origin = %q", got.origin)
		}
		if got.initiator != "https://example.com/form" {
			t.Errorf("initiator = %q", got.initiator)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("POST form was not submitted")
	}
}

func TestFileInputClickShowsUnsupportedNotice(t *testing.T) {
	u := mustParse(t, "https://example.com/form")
	doc := ParseHTML(`<form action="/upload" method="post"><input type="file" name="f"><button>Send</button></form>`)
	b := newTestSession(60, 15)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	file := inputByName(doc, "f")
	if file == nil {
		t.Fatal("file input not found")
	}
	var field *Frag
	for i := range b.Layout.Frags {
		if b.Layout.Frags[i].Node == file {
			field = &b.Layout.Frags[i]
			break
		}
	}
	if field == nil {
		t.Fatal("file input fragment not laid out")
	}
	top, _ := b.viewport()
	x := field.X + 1
	y := top + field.Y - b.Scroll + 1
	withQuietStdout(t, func() {
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: true})
		b.HandleMouse(MouseEvent{Button: MouseButtonLeft, X: x, Y: y, Press: false})
	})
	if b.notice == nil {
		t.Fatal("clicking the file input did not open a notice")
	}
	if !strings.Contains(b.notice.title, "not supported") ||
		!strings.Contains(b.notice.message, "not supported") {
		t.Fatalf("notice = %+v", b.notice)
	}
}

func TestTextareaEnterInsertsNewlineAndEscExits(t *testing.T) {
	u := mustParse(t, "https://example.com/form")
	doc := ParseHTML(`<form action="/submit" method="post"><textarea name="t"></textarea></form>`)
	b := newTestSession(60, 15)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	area := doc.FindFirst("textarea")
	if area == nil {
		t.Fatal("textarea not found")
	}
	b.setInputFocus(area)
	b.HandleKey("a")
	b.HandleKey("enter")
	b.HandleKey("b")
	if got := InputValue(area); got != "a\nb" {
		t.Fatalf("value = %q, want %q", got, "a\nb")
	}
	if b.Forms.InputFocus != area {
		t.Fatal("Enter left the textarea")
	}
	if b.URL.String() != "https://example.com/form" {
		t.Fatalf("Enter navigated to %s", b.URL)
	}
	b.HandleKey("esc")
	if b.Forms.InputFocus != nil || area.InputFocused {
		t.Fatal("Esc did not exit the textarea")
	}
}

func TestTextareaTypingPatchesLayout(t *testing.T) {
	u := mustParse(t, "https://example.com/form")
	doc := ParseHTML(`<form action="/submit"><textarea name="t">` + strings.Repeat("a", 50) + `</textarea></form>`)
	b := newTestSession(60, 15)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()
	area := doc.FindFirst("textarea")
	b.setInputFocus(area)
	before := b.Layout
	b.HandleKey("x")
	if b.Layout != before {
		t.Fatal("typing triggered a full relayout")
	}
	found := false
	for _, f := range b.Layout.Frags {
		if f.Kind == FragText && f.Node == area && strings.Contains(f.Text, "x") {
			found = true
		}
	}
	if !found {
		t.Fatal("patched layout does not show the typed character")
	}
}

// TestLongSelectMenuScrolls pins the shared choice-menu painter's scroll
// window: a long option list follows the active row, and a click maps to the
// option actually drawn under the pointer rather than the first one.

func TestPasteIntoInputAndTextarea(t *testing.T) {
	doc := ParseHTML(`<html><body><form action="/go">
<input name="q" value="old">
<textarea name="body"></textarea>
</form></body></html>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 12)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.rebuild()

	q := inputByName(doc, "q")
	b.setInputFocus(q)
	b.Forms.InputSelectAll = true
	b.PasteInput("a\nb\tc", b)
	if got := InputValue(q); got != "a b c" {
		t.Fatalf("input paste = %q", got)
	}

	area := doc.FindFirst("textarea")
	b.setInputFocus(area)
	b.PasteInput("a\nb\tc", b)
	if got := InputValue(area); got != "a\nb    c" {
		t.Fatalf("textarea paste = %q", got)
	}
}
