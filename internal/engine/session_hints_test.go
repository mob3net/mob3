package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func hintTestSession(t *testing.T, html string, width, height int) *Session {
	t.Helper()
	root := ParseHTML(html)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(width, height)
	b.Page = &Page{URL: u, Base: u, Root: root}
	b.Layout = BuildLayout(root, nil, width)
	return b
}

// A real page can put an accessibility skip link far off to the left with
// position:absolute. It must not make the whole hint event fail validation.
func TestLinkHintsAllowOffscreenSkipLink(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<a href="#content" style="position:absolute;left:-9999px;top:0">Skip to content</a>
<p><a href="/help">Help</a></p>
<div id="content">target</div>
</body></html>`, 50, 20)
	sink := &codecSink{}
	b.sessionOut = sink
	b.HandleKey("f")
	if !b.LinkHints {
		t.Fatalf("hints were rejected: %q", b.status)
	}
	if len(b.HintItems) < 1 {
		t.Fatalf("hint items = %d", len(b.HintItems))
	}
}

func TestLinkHintsPickLetterFromText(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<p><a href="#one">Documentation</a></p>
<div id="one">target</div>
</body></html>`, 50, 20)

	b.HandleKey("f")
	if !b.LinkHints || len(b.HintItems) != 1 {
		t.Fatalf("hints = %v, want one active hint", b.LinkHints)
	}
	if got := b.HintItems[0].Label; got != "d" {
		t.Fatalf("label = %q, want d from Documentation", got)
	}
	// The label is case-insensitive, even when the page uses an uppercase D.
	b.HandleKey("D")
	if b.LinkHints {
		t.Fatal("following a hint left hint mode on")
	}
	if b.Focus != 0 {
		t.Fatalf("focus = %d, want 0", b.Focus)
	}

	// Reopening and typing the lowercase form works too.
	b.HandleKey("f")
	b.HandleKey("d")
	if b.LinkHints || b.Focus != 0 {
		t.Fatalf("lowercase hint: active=%v focus=%d", b.LinkHints, b.Focus)
	}
}

func TestLinkHintsSkipUsedLetters(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<p><a href="#one">Documentation</a> <a href="#two">Dog</a></p>
</body></html>`, 50, 20)

	b.HandleKey("f")
	if len(b.HintItems) != 2 {
		t.Fatalf("hints = %d, want 2", len(b.HintItems))
	}
	if got := b.HintItems[0].Label; got != "d" {
		t.Fatalf("first label = %q, want d", got)
	}
	if got := b.HintItems[1].Label; got != "o" {
		t.Fatalf("second label = %q, want o because d is already used", got)
	}
	b.HandleKey("o")
	if b.LinkHints || b.Focus != 1 {
		t.Fatalf("following o: active=%v focus=%d", b.LinkHints, b.Focus)
	}
}

func TestLinkHintsTwoLettersAndFiltering(t *testing.T) {
	var doc strings.Builder
	doc.WriteString("<html><body>")
	for i := 0; i < 28; i++ {
		doc.WriteString(`<div><a href="#x">`)
		doc.WriteString(string(rune('a' + i%26)))
		doc.WriteString("link</a></div>")
	}
	doc.WriteString("</body></html>")
	b := hintTestSession(t, doc.String(), 40, 60)
	b.HandleKey("f")
	if len(b.HintItems) != 28 {
		t.Fatalf("hints = %d, want 28", len(b.HintItems))
	}
	seen := map[string]bool{}
	prefixes := map[byte]int{}
	for _, h := range b.HintItems {
		if len(h.Label) < 1 || len(h.Label) > 2 {
			t.Fatalf("label %q is not one or two letters", h.Label)
		}
		if seen[h.Label] {
			t.Fatalf("duplicate label %q", h.Label)
		}
		seen[h.Label] = true
		prefixes[h.Label[0]]++
		if len(h.Chars) != len(h.Label) {
			t.Fatalf("label %q highlights %d chars, want %d", h.Label, len(h.Chars), len(h.Label))
		}
	}
	for _, h := range b.HintItems {
		if prefixes[h.Label[0]] == 1 && len(h.Label) != 1 {
			t.Fatalf("label %q has a unique first letter but is not shortened", h.Label)
		}
	}
	h := b.HintItems[27]
	for _, r := range h.Label {
		b.HandleKey(string(r))
	}
	if b.LinkHints {
		t.Fatal("typing the hint did not follow the link")
	}
	if b.Focus != 27 {
		t.Fatalf("focus = %d, want link 27 for %q", b.Focus, h.Label)
	}
}

func TestLinkHintsIgnoreUnknownLetter(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<p><a href="#one">one</a> <a href="#two">two</a></p>
</body></html>`, 50, 20)
	b.HandleKey("f")
	b.HandleKey("z")
	if !b.LinkHints || b.HintPrefix != "" {
		t.Fatalf("unknown letter changed hint state: active=%v prefix=%q", b.LinkHints, b.HintPrefix)
	}
}

func TestLinkHintsClearOnEscapeAndScroll(t *testing.T) {
	var doc strings.Builder
	doc.WriteString(`<html><body><p><a href="#one">one</a></p>`)
	for i := 0; i < 40; i++ {
		doc.WriteString("<p>filler line</p>")
	}
	doc.WriteString("</body></html>")
	b := hintTestSession(t, doc.String(), 50, 10)
	b.HandleKey("f")
	b.HandleKey("esc")
	if b.LinkHints || len(b.HintItems) != 0 {
		t.Fatal("Esc did not clear link hints")
	}
	if b.status != exitHint {
		t.Fatalf("status = %q, want the exit hint", b.status)
	}

	b.HandleKey("f")
	b.HandleMouse(MouseEvent{X: 5, Y: 5, Wheel: 1})
	if b.LinkHints {
		t.Fatal("mouse wheel scrolling did not clear link hints")
	}
	if b.Scroll != 3 {
		t.Fatalf("scroll = %d, want the wheel scroll to still happen", b.Scroll)
	}
}

func TestLinkHintsOnlyVisibleLinks(t *testing.T) {
	var doc strings.Builder
	doc.WriteString(`<html><body><p><a href="#top">top</a></p>`)
	for i := 0; i < 40; i++ {
		doc.WriteString("<p>filler line</p>")
	}
	doc.WriteString(`<p><a href="#bottom">bottom</a></p></body></html>`)
	b := hintTestSession(t, doc.String(), 40, 8)
	if len(b.Layout.Links) != 2 {
		t.Fatalf("page links = %d, want 2", len(b.Layout.Links))
	}
	b.HandleKey("f")
	if len(b.HintItems) != 1 || b.HintItems[0].Target != 0 {
		t.Fatalf("visible hints = %+v, want only the top link", b.HintItems)
	}
}

func TestLinkHintsDisableInlineImages(t *testing.T) {
	b := newTestSession(40, 10)
	b.caps |= protocol.CapKittyGraphics
	if !b.inlineImagesEnabled() {
		t.Fatal("inline images should be enabled outside hint mode")
	}
	b.LinkHints = true
	if b.inlineImagesEnabled() {
		t.Fatal("inline images should be disabled while hints are shown")
	}
}

func TestModalsDisableInlineImages(t *testing.T) {
	b := newTestSession(40, 10)
	b.caps |= protocol.CapKittyGraphics
	modals := []struct {
		name  string
		set   func()
		clear func()
	}{
		{"dialog", func() { b.dialog = &jsDialog{} }, func() { b.dialog = nil }},
		{"download", func() { b.download = &downloadDialog{} }, func() { b.download = nil }},
		{"notice", func() { b.notice = &noticeDialog{} }, func() { b.notice = nil }},
		{"select", func() { b.selectMenu = &selectMenuDialog{} }, func() { b.selectMenu = nil }},
		{"frontend overlay", func() { b.frontendOverlay = true }, func() { b.frontendOverlay = false }},
	}
	for _, m := range modals {
		m.set()
		if b.inlineImagesEnabled() {
			t.Fatalf("%s: inline images should be disabled while a modal is open", m.name)
		}
		m.clear()
		if !b.inlineImagesEnabled() {
			t.Fatalf("%s: inline images should resume after the modal closes", m.name)
		}
	}
}

func TestLinkHintsOperateFormControls(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<form action="/go">
<input type="checkbox" name="check">
<input type="radio" name="pick" value="one" checked>
<input type="radio" name="pick" value="two">
<select multiple name="multi"><option selected>Alpha</option><option>Beta</option></select>
<select name="one"><option>Gamma</option><option>Delta</option></select>
<button type="button">Press</button>
</form></body></html>`, 60, 30)
	doc := b.Page.Root
	check := doc.FindFirst("input")
	radios := doc.FindAll(func(n *Node) bool { return n.Tag == "input" && n.Attr("type") == "radio" })
	multi := doc.FindFirst("select")
	single := doc.FindAll(func(n *Node) bool { return n.Tag == "select" && !n.HasAttr("multiple") })
	if len(radios) != 2 || multi == nil || len(single) != 1 || check == nil {
		t.Fatal("test form is incomplete")
	}
	beta := SelectOptions(multi)[1]
	choose := func(match func(*Node) bool) {
		t.Helper()
		b.HandleKey("f")
		if !b.LinkHints {
			t.Fatal("f did not open hints")
		}
		label := ""
		for _, h := range b.HintItems {
			if target := b.hintTargetAt(h.Target); target.Node != nil && match(target.Node) {
				label = h.Label
				break
			}
		}
		if label == "" {
			t.Fatalf("no hint for control")
		}
		for _, ch := range label {
			b.HandleKey(string(ch))
		}
	}

	choose(func(n *Node) bool { return n == check })
	if !check.HasAttr("checked") {
		t.Fatal("checkbox hint did not toggle it")
	}
	if b.Forms.ControlFocus != check {
		t.Fatalf("checkbox hint did not focus it: %v", b.Forms.ControlFocus)
	}
	b.HandleKey(" ")
	if check.HasAttr("checked") {
		t.Fatal("space did not toggle the focused checkbox")
	}
	choose(func(n *Node) bool { return n == radios[1] })
	if !radios[1].HasAttr("checked") || radios[0].HasAttr("checked") {
		t.Fatal("radio hint did not select it")
	}
	if b.Forms.ControlFocus != radios[1] {
		t.Fatalf("radio hint did not focus it: %v", b.Forms.ControlFocus)
	}
	choose(func(n *Node) bool { return n == beta })
	if !beta.HasAttr("selected") {
		t.Fatal("multi-select hint did not toggle the option")
	}
	if b.Forms.ControlFocus != multi || b.Forms.ControlOption != beta {
		t.Fatalf("multi-select hint did not focus the option: control=%v option=%v", b.Forms.ControlFocus, b.Forms.ControlOption)
	}
	choose(func(n *Node) bool { return n == single[0] })
	if b.selectMenu == nil {
		t.Fatal("select hint did not open the option popup")
	}
	if b.Forms.ControlFocus != single[0] {
		t.Fatalf("select hint did not focus it: %v", b.Forms.ControlFocus)
	}
}

func TestLinkHintsFocusInputFields(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<p><a href="#one">Documentation</a></p>
<form action="/go"><input name="q" value="Search here"></form>
</body></html>`, 50, 20)

	b.HandleKey("f")
	if !b.LinkHints {
		t.Fatal("f did not open hints")
	}
	var input *Node
	label := ""
	for _, h := range b.HintItems {
		if target := b.hintTargetAt(h.Target); target.Node != nil {
			input = target.Node
			label = h.Label
			break
		}
	}
	if input == nil || label == "" {
		t.Fatalf("input field has no hint: %+v", b.HintItems)
	}
	for _, ch := range label {
		b.HandleKey(string(ch))
	}
	if b.Forms.InputFocus != input {
		t.Fatalf("hint did not focus the input: %v", b.Forms.InputFocus)
	}
	if b.LinkHints {
		t.Fatal("hint mode stayed active after focusing a field")
	}
}

func TestHintsDisableScaledText(t *testing.T) {
	b := newTestSession(60, 15)
	b.Interactive = true
	b.caps |= protocol.CapKittyText | protocol.CapKittyGraphics
	b.graphicsMode = GraphicsKitty
	u := mustParse(t, "https://example.com/big")
	b.Page = &Page{URL: u, Base: u, Root: ParseHTML(`<html><body>
<h1 style="font-size:32px"><a href="/big">Big heading link</a></h1>
</body></html>`)}
	b.URL = u
	b.rebuild()
	if !b.BigText {
		t.Fatal("test session did not enable scaled text")
	}

	b.HandleKey("f")
	if !b.LinkHints {
		t.Fatalf("hints did not open: %q", b.status)
	}
	b.draw()
	if !b.LinkHints || len(b.HintItems) == 0 {
		t.Fatalf("hints were dropped by the scaled-text rebuild: active=%v items=%d", b.LinkHints, len(b.HintItems))
	}
	if b.BigText || b.ScaledLayout || len(b.frameBuf.Runs) != 0 {
		t.Fatalf("hints kept scaled text: big=%v scaled=%v runs=%d", b.BigText, b.ScaledLayout, len(b.frameBuf.Runs))
	}

	b.HandleKey("esc")
	b.draw()
	if !b.BigText || !b.ScaledLayout {
		t.Fatalf("scaled text did not return after hints: big=%v scaled=%v", b.BigText, b.ScaledLayout)
	}
}

func TestHintModesFromKeys(t *testing.T) {
	html := `<html><body><p><a href="/one">One</a> <a href="/two">Two</a></p></body></html>`
	cases := []struct {
		key  string
		mode protocol.HintMode
	}{
		{"f", protocol.HintFollow},
		{"F", protocol.HintNewTab},
		{"p", protocol.HintPreview},
	}
	for _, tc := range cases {
		b := hintTestSession(t, html, 50, 20)
		b.HandleKey(tc.key)
		if !b.LinkHints || b.HintMode != tc.mode {
			t.Fatalf("%q hints active=%v mode=%v", tc.key, b.LinkHints, b.HintMode)
		}
	}
}

func TestCapitalFConfirmsBeforeFollowing(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<p><a href="#one">Documentation</a></p>
<div id="one">target</div>
</body></html>`, 50, 20)
	b.HandleKey("F")
	if !b.LinkHints || !b.HintAsk {
		t.Fatal("F did not open confirmation hint mode")
	}
	b.HandleKey("d")
	if b.LinkHints || !b.HintConfirm {
		t.Fatalf("choosing a hint: active=%v confirm=%v", b.LinkHints, b.HintConfirm)
	}
	if b.Focus != -1 {
		t.Fatalf("focus = %d, want no navigation before confirmation", b.Focus)
	}
	if strings.HasPrefix(b.status, "Follow ") {
		t.Fatalf("status still starts with Follow: %q", b.status)
	}
	if !strings.Contains(b.status, "https://example.com/#one") {
		t.Fatalf("status = %q, want the resolved target", b.status)
	}

	// Timer-driven rebuilds must not discard the pending confirmation.
	b.rebuild()
	if !b.HintConfirm {
		t.Fatal("rebuild cleared the confirmation")
	}
	if !strings.Contains(b.status, "https://example.com/#one") {
		t.Fatalf("status after rebuild = %q, want the resolved target", b.status)
	}

	b.HandleKey("enter")
	if b.HintConfirm {
		t.Fatal("Enter did not confirm the link")
	}
	if b.Focus != 0 {
		t.Fatalf("focus = %d, want 0 after confirmation", b.Focus)
	}
}

func TestCapitalFConfirmationCancel(t *testing.T) {
	b := hintTestSession(t, `<html><body>
<p><a href="#one">Documentation</a></p>
<div id="one">target</div>
</body></html>`, 50, 20)
	b.HandleKey("F")
	b.HandleKey("d")
	b.HandleKey("esc")
	if b.HintConfirm {
		t.Fatal("Esc left the confirmation open")
	}
	if b.Focus != -1 {
		t.Fatalf("focus = %d, want no navigation after cancel", b.Focus)
	}
	if b.status != exitHint {
		t.Fatalf("status = %q, want the exit hint", b.status)
	}
}

func TestLinkHintsSurviveRebuild(t *testing.T) {
	var doc strings.Builder
	doc.WriteString("<html><body>")
	for i := 0; i < 27; i++ {
		doc.WriteString(`<div><a href="#x">Upgrading</a></div>`)
	}
	doc.WriteString("</body></html>")
	b := hintTestSession(t, doc.String(), 40, 60)
	b.HandleKey("f")
	if !b.LinkHints {
		t.Fatal("f did not open hint mode")
	}
	b.rebuild()
	if !b.LinkHints || len(b.HintItems) != 27 {
		t.Fatalf("rebuild dismissed hints: active=%v hints=%d", b.LinkHints, len(b.HintItems))
	}

	b.HandleKey("a")
	if !b.LinkHints || b.HintPrefix != "a" {
		t.Fatalf("typing a: active=%v prefix=%q", b.LinkHints, b.HintPrefix)
	}
	b.rebuild()
	if !b.LinkHints || b.HintPrefix != "a" {
		t.Fatalf("rebuild lost the typed prefix: active=%v prefix=%q", b.LinkHints, b.HintPrefix)
	}

	// Scrolling is still an explicit dismissal.
	b.scrollBy(1)
	if b.LinkHints {
		t.Fatal("scrolling did not dismiss the hints")
	}
}

func TestHintsIncludeFixedBarControls(t *testing.T) {
	doc := ParseHTML(`<div style="height:400px">tall content</div>
		<div style="position:fixed;bottom:0;right:0"><button id="ok">Got it</button>
		<a href="/docs">Docs</a></div>`)
	u := mustParse(t, "https://example.com/")
	b := newTestSession(60, 15)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.Layout = BuildLayoutViewportDeadline(doc, nil, 60, 12, false, time.Time{})

	find := func() (button, link bool) {
		b.openLinkHints(protocol.HintFollow)
		for _, tgt := range b.HintTargets {
			if tgt.Node != nil && tgt.Node.Attr("id") == "ok" {
				button = true
			}
			if tgt.Node == nil && tgt.Link >= 0 {
				link = true
			}
		}
		return button, link
	}
	if button, link := find(); !button || !link {
		t.Fatalf("fixed bar hints: button=%v link=%v", button, link)
	}
	// The same must hold once the page is scrolled.
	b.Scroll = 40
	if button, link := find(); !button || !link {
		t.Fatalf("scrolled fixed bar hints: button=%v link=%v", button, link)
	}
}

// TestColumnFlexButtonIsHintable covers controls blockified by a column flex
// container: they must keep the inline widget fragment, or link hints have no
// target for the button and the widget's own rendering is lost.
func TestColumnFlexButtonIsHintable(t *testing.T) {
	u := mustParse(t, "https://example.com/")
	root := ParseHTML(`<html><head><style>
	#bar { display: flex; flex-direction: column; position: fixed; right: 0; bottom: 0; }
	#bar .text { width: 100%; }
	</style></head><body>
	<p>page text</p>
	<div id="bar"><div class="text">Cookies are used here.</div>
	<button id="ok" type="button">Got it</button></div>
	</body></html>`)
	b := newTestSession(60, 24)
	b.Page = &Page{URL: u, Base: u, Root: root}
	b.URL = u
	b.rebuild()

	var btn *Node
	for _, n := range root.FindAll(func(n *Node) bool { return n.Attr("id") == "ok" }) {
		btn = n
		break
	}
	if btn == nil {
		t.Fatal("button not found")
	}
	top, bottom := b.viewport()
	if _, ok := VisibleInputRect(b.Layout, btn, b.Scroll, top, bottom); !ok {
		t.Fatal("fixed column-flex button has no widget fragment")
	}
	b.openLinkHints(protocol.HintFollow)
	for _, target := range b.HintTargets {
		if target.Node == btn {
			return
		}
	}
	t.Fatal("fixed column-flex button is not a link-hint target")
}
