package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// newTestAutomation wires a headless session to a fixed set of paths.
func newTestAutomation(t *testing.T, pages map[string]string) *Automation {
	return newTestAutomationSized(t, 80, 24, pages)
}

func newTestAutomationSized(t *testing.T, width, height int, pages map[string]string) *Automation {
	t.Helper()
	a := NewAutomationWithConfig(AutomationConfig{Loader: newTestLoader(), Width: width, Height: height})
	a.b.LoadFn = func(_ context.Context, _ string, target string, _ []byte, _ string) (*Page, error) {
		u, err := url.Parse(target)
		if err != nil {
			return nil, err
		}
		html, ok := pages[u.Path]
		if !ok {
			html = `<html><body>missing</body></html>`
		}
		title := "Page " + u.Path
		if i := strings.Index(html, "<title>"); i >= 0 {
			if j := strings.Index(html[i+7:], "</title>"); j >= 0 {
				title = html[i+7 : i+7+j]
			}
		}
		return &Page{URL: u, Base: u, Root: ParseHTML(html), RawHTML: html, Title: title, Status: 200}, nil
	}
	t.Cleanup(a.Close)
	return a
}

func TestAutomationNavigateAndSnapshot(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><head><title>Home</title></head><body>
			<h1>Welcome</h1>
			<p>Hello <a href="/next">Next page</a></p>
			<input name="q" value="">
		</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	snap := a.Snapshot()
	for _, want := range []string{
		"URL: https://example.com/",
		"Title: Home",
		"Welcome",
		"Next page",
	} {
		if !strings.Contains(snap, want) {
			t.Errorf("snapshot missing %q:\n%s", want, snap)
		}
	}
	if strings.Contains(snap, "\nLinks:\n") || strings.Contains(snap, "\nInputs:\n") {
		t.Errorf("snapshot still contains viewport link/input sections:\n%s", snap)
	}
}

func TestAutomationMasksPasswordValue(t *testing.T) {
	root := ParseHTML(`<form>
		<input type="password" name="pw" value="hunter2">
		<input type="password" name="empty">
		<input type="text" name="user" value="alice">
	</form>`)
	form := root.FindFirst("form")
	var lines []string
	for _, n := range form.FindAll(func(n *Node) bool { return IsFormControl(n) }) {
		if isHiddenInput(n) {
			continue
		}
		lines = append(lines, controlLine(root, n))
	}
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "hunter2") {
		t.Fatalf("password leaked:\n%s", joined)
	}
	if !strings.Contains(joined, `name="pw"`) || !strings.Contains(joined, "[redacted]") {
		t.Fatalf("password field not marked redacted:\n%s", joined)
	}
	if !strings.Contains(joined, `value="alice"`) {
		t.Fatalf("text value was masked too:\n%s", joined)
	}
}

func TestAutomationClickLinkAndBack(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/":     `<html><body><a href="/next">Next page</a></body></html>`,
		"/next": `<html><body><h1>Second page</h1></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if err := a.Click(ctx, ClickTarget{Link: 1}); err != nil {
		t.Fatal(err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/next" {
		t.Fatalf("link click landed on %v", a.b.URL)
	}
	if !strings.Contains(a.Snapshot(), "Second page") {
		t.Fatal("snapshot does not show the second page")
	}
	if err := a.Back(ctx); err != nil {
		t.Fatal(err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/" {
		t.Fatalf("back landed on %v", a.b.URL)
	}
}

func TestAutomationTargetBlankClickReportsNoTab(t *testing.T) {
	pages := map[string]string{
		"/": `<html><body><script>window.__ready = true</script>
			<p><a href="/next" target="_blank">next</a></p>
			<p><a href="/other">plain</a></p></body></html>`,
		"/next":  `<html><body>next page</body></html>`,
		"/other": `<html><body>other page</body></html>`,
	}
	cases := []struct {
		name   string
		target func(*Automation) ClickTarget
	}{
		{"link", func(*Automation) ClickTarget { return ClickTarget{Link: 1} }},
		{"text", func(*Automation) ClickTarget { return ClickTarget{Text: "next"} }},
		{"selector", func(*Automation) ClickTarget { return ClickTarget{Selector: `a[target="_blank"]`} }},
		{"coords", func(a *Automation) ClickTarget {
			r := a.b.Layout.Links[0].Rects[0]
			return ClickTarget{X: r.X, Y: r.Y, HasCoords: true}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestAutomation(t, pages)
			ctx := context.Background()
			if err := a.Navigate(ctx, "https://example.com/"); err != nil {
				t.Fatal(err)
			}
			if err := a.Click(ctx, tc.target(a)); err != nil {
				t.Fatalf("click: %v", err)
			}
			if a.b.URL == nil || a.b.URL.String() != "https://example.com/" {
				t.Fatalf("new-tab click navigated to %v", a.b.URL)
			}
			snap := a.Snapshot()
			if !strings.Contains(snap, "Status: "+newTabUnavailable) {
				t.Fatalf("snapshot does not report the unfollowed new-tab link:\n%s", snap)
			}
			// A later load replaces the note with the new page's own status.
			if err := a.Navigate(ctx, "https://example.com/other"); err != nil {
				t.Fatal(err)
			}
			if snap := a.Snapshot(); strings.Contains(snap, newTabUnavailable) {
				t.Fatalf("new-tab note survived a navigation:\n%s", snap)
			}
		})
	}
}

func TestAutomationClickSelectorAndType(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><input name="q" value=""></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if err := a.Click(ctx, ClickTarget{Selector: `input[name="q"]`}); err != nil {
		t.Fatal(err)
	}
	if a.b.Forms.InputFocus == nil {
		t.Fatal("clicking the selector did not focus the input")
	}
	if err := a.Type(ctx, "hello"); err != nil {
		t.Fatal(err)
	}
	if got := InputValue(a.b.Forms.InputFocus); got != "hello" {
		t.Fatalf("typed value = %q", got)
	}
	if err := a.Press(ctx, "Backspace"); err != nil {
		t.Fatal(err)
	}
	if got := InputValue(a.b.Forms.InputFocus); got != "hell" {
		t.Fatalf("after Backspace = %q", got)
	}
}

func TestAutomationEvaluate(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>calc</p></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	got, err := a.Evaluate(ctx, "1 + 1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "2" {
		t.Fatalf("evaluate = %q, want 2", got)
	}
}

func TestAutomationScrollAndHistory(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>` + strings.Repeat("<p>line</p>", 40) + `</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	a.Scroll(0, 0, false, true)
	if a.b.Scroll != a.b.maxScroll() || a.b.Scroll == 0 {
		t.Fatalf("bottom scroll = %d, max %d", a.b.Scroll, a.b.maxScroll())
	}
	if h := a.History(); !strings.Contains(h, "* https://example.com/") {
		t.Fatalf("history = %q", h)
	}
}

func TestAutomationScreenshot(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><h1>shot</h1></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	data, err := a.Screenshot(1)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	top, bottom := a.b.viewport()
	if got, want := img.Bounds().Dy(), (bottom-top)*pngCellH; got != want {
		t.Fatalf("height = %d, want %d", got, want)
	}
	scaled, err := a.Screenshot(2)
	if err != nil {
		t.Fatal(err)
	}
	img2, err := png.Decode(bytes.NewReader(scaled))
	if err != nil {
		t.Fatal(err)
	}
	if img2.Bounds().Dx() != 2*img.Bounds().Dx() {
		t.Fatalf("scaled width = %d, want %d", img2.Bounds().Dx(), 2*img.Bounds().Dx())
	}
}

func TestAutomationRunCommand(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>command page</p></body></html>`,
	})
	ctx := context.Background()
	if _, err := a.RunCommand(ctx, "navigate", json.RawMessage(`{"url":"https://example.com/"}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := a.RunCommand(ctx, "snapshot", nil); err != nil || !strings.Contains(got, "command page") {
		t.Fatalf("snapshot = %q, %v", got, err)
	}
	if got, err := a.RunCommand(ctx, "evaluate", json.RawMessage(`{"expression":"1+1"}`)); err != nil || got != "2" {
		t.Fatalf("evaluate = %q, %v", got, err)
	}
	if _, err := a.RunCommand(ctx, "nope", nil); err == nil {
		t.Fatal("unknown command was accepted")
	}
}

func TestAutomationClearSiteData(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>site page</p></body></html>`,
	})
	ctx := context.Background()
	if _, err := a.RunCommand(ctx, "navigate", json.RawMessage(`{"url":"https://example.com/"}`)); err != nil {
		t.Fatal(err)
	}
	u := a.b.URL
	origin := protocol.OriginOf(u)
	local := a.b.storageFor(StorageLocal, origin)
	session := a.b.storageFor(StorageSession, origin)
	local.Set("a", "1")
	session.Set("b", "2")
	otherOrigin := protocol.OriginOf(mustParse(t, "https://other.example/"))
	other := a.b.storageFor(StorageLocal, otherOrigin)
	other.Set("c", "3")

	host := a.b.loader.Host
	if !host.SetDocumentCookieRaw(u, "sid=1; Path=/") {
		t.Fatal("set cookie")
	}
	if !host.SetDocumentCookieRaw(mustParse(t, "https://other.example/"), "sid=2; Path=/") {
		t.Fatal("set other cookie")
	}
	cache, ok := host.(protocol.ImageCache)
	if !ok {
		t.Fatalf("host %T has no image cache", host)
	}
	cache.PutCachedImage("https://example.com/a.png", image.NewRGBA(image.Rect(0, 0, 2, 2)), 8, false)
	cache.PutCachedImage("https://other.example/b.png", image.NewRGBA(image.Rect(0, 0, 2, 2)), 8, false)

	got, err := a.RunCommand(ctx, "clear_site_data", nil)
	if err != nil || !strings.Contains(got, "example.com") {
		t.Fatalf("clear_site_data = %q, %v", got, err)
	}
	if data := local.Snapshot(); len(data) != 0 {
		t.Fatalf("localStorage = %+v", data)
	}
	if data := session.Snapshot(); len(data) != 0 {
		t.Fatalf("sessionStorage = %+v", data)
	}
	if data := other.Snapshot(); data["c"] != "3" {
		t.Fatalf("other localStorage = %+v", data)
	}
	if cookies := host.CookieViews(u); len(cookies) != 0 {
		t.Fatalf("cookies = %+v", cookies)
	}
	if cookies := host.CookieViews(mustParse(t, "https://other.example/")); len(cookies) != 1 {
		t.Fatalf("other cookies = %+v", cookies)
	}
	if _, _, _, ok := cache.GetCachedImage("https://example.com/a.png"); ok {
		t.Fatal("current site image survived")
	}
	if _, _, _, ok := cache.GetCachedImage("https://other.example/b.png"); !ok {
		t.Fatal("other site image was removed")
	}
	if _, err := a.RunCommand(ctx, "clear_site_data", nil); err != nil {
		t.Fatalf("second clear: %v", err)
	}
}

func TestAutomationClearSiteDataNeedsWebPage(t *testing.T) {
	a := newTestAutomation(t, nil)
	if _, err := a.RunCommand(context.Background(), "clear_site_data", nil); err == nil {
		t.Fatal("clear_site_data accepted a page with no URL")
	}
	if err := a.Navigate(context.Background(), "about:home"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.RunCommand(context.Background(), "clear_site_data", nil); err == nil {
		t.Fatal("clear_site_data accepted about:home")
	}
}

func TestAutomationCoordinatesOutsideViewport(t *testing.T) {
	a := newTestAutomation(t, map[string]string{"/": `<html><body><p>x</p></body></html>`})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if err := a.Click(ctx, ClickTarget{X: 999, Y: 0, HasCoords: true}); err == nil {
		t.Fatal("out-of-range click was accepted")
	}
}

func TestAutomationFormFields(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>
			<form id="search" action="/find" method="get">
				<input name="q" value="old">
				<select name="lang"><option value="en">English</option><option value="fr" selected>French</option></select>
				<input type="checkbox" name="safe" checked>
				<textarea name="notes">hi there</textarea>
				<input type="hidden" name="token" value="secret">
				<button type="submit">Go</button>
			</form>
			<form action="/second">
				<input name="q" value="two">
				<input type="radio" name="r" value="a" checked>
				<input type="radio" name="r" value="b">
			</form>
			<input name="loose" value="z">
		</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	out, err := a.FormFields("")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Forms: 2",
		`[1] form method="GET" action="/find"`,
		`#search`,
		`name="q"`,
		`#search input[name=`,
		`value="fr"`,
		`options=["en" "fr"]`,
		`state=checked`,
		`value="hi there"`,
		`type="submit"`,
		`text="Go"`,
		"Controls outside any form: 1",
		`name="loose"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("form listing missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, `name="token"`) {
		t.Errorf("hidden input should not be listed:\n%s", out)
	}
	scoped, err := a.FormFields("form#search")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(scoped, "Forms: 1") || strings.Contains(scoped, "/second") {
		t.Fatalf("scoped listing = %q", scoped)
	}
	if _, err := a.FormFields("#nope"); err == nil {
		t.Fatal("unknown form selector was accepted")
	}
}

func TestAutomationFillAndSubmit(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>
			<form action="/find" method="get">
				<input name="q" value="old">
				<input name="empty" value="x">
				<textarea name="notes">old notes</textarea>
				<input type="checkbox" name="safe">
			</form>
		</body></html>`,
		"/find": `<html><body><h1>Results</h1></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	n, err := a.Fill(map[string]string{
		`input[name="q"]`:        "new value",
		`input[name="empty"]`:    "",
		`textarea[name="notes"]`: "fresh notes",
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("filled = %d, want 3", n)
	}
	for sel, want := range map[string]string{
		`input[name="q"]`:        "new value",
		`input[name="empty"]`:    "",
		`textarea[name="notes"]`: "fresh notes",
	} {
		node, err := findSelectorNode(a.b.Page.Root, sel)
		if err != nil {
			t.Fatal(err)
		}
		if got := InputValue(node); got != want {
			t.Errorf("%s = %q, want %q", sel, got, want)
		}
	}
	yes := true
	if _, err := a.Toggle(`input[name="safe"]`, &yes); err != nil {
		t.Fatal(err)
	}
	if err := a.Submit(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/find" {
		t.Fatalf("submitted to %v", a.b.URL)
	}
	q := a.b.URL.Query()
	if got := q.Get("q"); got != "new value" {
		t.Errorf("q = %q", got)
	}
	if got := q.Get("empty"); got != "" || !q.Has("empty") {
		t.Errorf("empty field missing from submission: %v", q)
	}
	if got := q.Get("notes"); got != "fresh notes" {
		t.Errorf("notes = %q", got)
	}
	if got := q.Get("safe"); got != "on" {
		t.Errorf("safe = %q", got)
	}
}

func TestAutomationFillRejectsNonTextControls(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>
			<input type="checkbox" name="cb">
			<select name="sel"><option value="a">A</option></select>
			<input name="ro" value="fixed" readonly>
			<input name="dis" value="x" disabled>
		</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	for sel, want := range map[string]string{
		`input[name="cb"]`:   "use toggle",
		`select[name="sel"]`: "use select",
		`input[name="ro"]`:   "read-only",
		`input[name="dis"]`:  "disabled",
	} {
		if _, err := a.Fill(map[string]string{sel: "x"}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("fill %s error = %v, want %q", sel, err, want)
		}
	}
}

func TestAutomationSelectAndToggle(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>
			<select name="one">
				<option value="a">Alpha</option>
				<option value="b">Beta</option>
				<option value="c">Gamma</option>
			</select>
			<select name="multi" multiple>
				<option value="x">Xray</option>
				<option value="y">Yankee</option>
				<option value="z">Zulu</option>
			</select>
			<input id="cb" type="checkbox">
			<input id="r1" type="radio" name="r" value="1" checked>
			<input id="r2" type="radio" name="r" value="2">
		</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	selectNode := func(sel string) *Node {
		t.Helper()
		n, err := findSelectorNode(a.b.Page.Root, sel)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	selected := func(sel, value string) bool {
		t.Helper()
		for _, o := range SelectOptions(selectNode(sel)) {
			if OptionValue(o) == value {
				return o.HasAttr("selected")
			}
		}
		t.Fatalf("option %q not found", value)
		return false
	}
	beta := "b"
	if _, err := a.Select(`select[name="one"]`, &beta, nil, "", nil); err != nil {
		t.Fatal(err)
	}
	if !selected(`select[name="one"]`, "b") || selected(`select[name="one"]`, "a") {
		t.Fatal("value selection did not replace the selected option")
	}
	if _, err := a.Select(`select[name="one"]`, nil, nil, "Gamma", nil); err != nil {
		t.Fatal(err)
	}
	if !selected(`select[name="one"]`, "c") {
		t.Fatal("label selection failed")
	}
	zero := 0
	if _, err := a.Select(`select[name="one"]`, nil, nil, "", &zero); err != nil {
		t.Fatal(err)
	}
	if !selected(`select[name="one"]`, "a") {
		t.Fatal("index selection failed")
	}
	if _, err := a.Select(`select[name="multi"]`, nil, []string{"x", "z"}, "", nil); err != nil {
		t.Fatal(err)
	}
	if got := SelectedOptionValues(selectNode(`select[name="multi"]`)); len(got) != 2 || got[0] != "x" || got[1] != "z" {
		t.Fatalf("multi selection = %v", got)
	}
	if _, err := a.Select(`select[name="one"]`, nil, []string{"a", "b"}, "", nil); err == nil {
		t.Fatal("multi-value selection on a single select was accepted")
	}
	missing := "nope"
	if _, err := a.Select(`select[name="one"]`, &missing, nil, "", nil); err == nil {
		t.Fatal("unknown option value was accepted")
	}

	// Checkbox flips, explicit state is idempotent.
	if _, err := a.Toggle("#cb", nil); err != nil {
		t.Fatal(err)
	}
	if !selectNode("#cb").HasAttr("checked") {
		t.Fatal("checkbox did not toggle on")
	}
	yes := true
	if _, err := a.Toggle("#cb", &yes); err != nil {
		t.Fatal(err)
	}
	if !selectNode("#cb").HasAttr("checked") {
		t.Fatal("explicit checked state changed the checkbox")
	}
	// Radio selection unchecks its sibling.
	if _, err := a.Toggle("#r2", &yes); err != nil {
		t.Fatal(err)
	}
	if selectNode("#r1").HasAttr("checked") || !selectNode("#r2").HasAttr("checked") {
		t.Fatal("radio group state is wrong")
	}
	if _, err := a.Toggle("#r2", new(bool)); err == nil {
		t.Fatal("unchecking a checked radio was accepted")
	}
	// Multi-select option toggles.
	if _, err := a.Toggle(`option[value="x"]`, &yes); err != nil {
		t.Fatal(err)
	}
	if !selected(`select[name="multi"]`, "x") {
		t.Fatal("option toggle failed")
	}
}

func TestAutomationSubmitValidationAndPrevented(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>
			<form action="/find"><input name="q" required></form>
		</body></html>`,
		"/find": `<html><body>ok</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	err := a.Submit(ctx, "")
	if err == nil || !strings.Contains(err.Error(), "required") {
		t.Fatalf("submit error = %v, want a required-field error", err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/" {
		t.Fatalf("invalid form navigated to %v", a.b.URL)
	}

	prevented := newTestAutomation(t, map[string]string{
		"/":     `<html><body><form action="/find"><input name="q" value="x"></form></body></html>`,
		"/find": `<html><body>ok</body></html>`,
	})
	if err := prevented.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if _, err := prevented.Evaluate(ctx, `document.querySelector('form').addEventListener('submit', function (e) { e.preventDefault(); })`); err != nil {
		t.Fatal(err)
	}
	err = prevented.Submit(ctx, "form")
	if err == nil || !strings.Contains(err.Error(), "prevented") {
		t.Fatalf("prevented submit error = %v", err)
	}
	if prevented.b.URL == nil || prevented.b.URL.Path != "/" {
		t.Fatalf("prevented form navigated to %v", prevented.b.URL)
	}
}

func TestAutomationSubmitPOST(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><form action="/post" method="post"><input name="q" value="old"></form></body></html>`,
	})
	var gotMethod, gotBody string
	baseLoad := a.b.LoadFn
	a.b.LoadFn = func(ctx context.Context, method, target string, body []byte, contentType string) (*Page, error) {
		u, err := url.Parse(target)
		if err != nil {
			return nil, err
		}
		if u.Path != "/post" {
			return baseLoad(ctx, method, target, body, contentType)
		}
		gotMethod, gotBody = method, string(body)
		return &Page{URL: u, Base: u, Root: ParseHTML(`<html><body>posted</body></html>`), Title: "posted", Status: 200}, nil
	}
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Fill(map[string]string{`input[name="q"]`: "new"}); err != nil {
		t.Fatal(err)
	}
	if err := a.Submit(ctx, "form"); err != nil {
		t.Fatal(err)
	}
	if gotMethod != "POST" {
		t.Fatalf("method = %q", gotMethod)
	}
	vals, err := url.ParseQuery(gotBody)
	if err != nil {
		t.Fatal(err)
	}
	if got := vals.Get("q"); got != "new" {
		t.Fatalf("posted q = %q", got)
	}
}

func TestAutomationFormCommands(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><form id="f" action="/find">
			<input name="q" value="old">
			<input type="checkbox" name="safe">
			<select name="lang"><option value="en">English</option><option value="fr">French</option></select>
		</form></body></html>`,
		"/find": `<html><body><h1>Found</h1></body></html>`,
	})
	ctx := context.Background()
	if _, err := a.RunCommand(ctx, "navigate", json.RawMessage(`{"url":"https://example.com/"}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := a.RunCommand(ctx, "form", nil); err != nil || !strings.Contains(got, "Forms: 1") {
		t.Fatalf("form = %q, %v", got, err)
	}
	if got, err := a.RunCommand(ctx, "fill", json.RawMessage(`{"fields":{"input[name=\"q\"]":"new"}}`)); err != nil || !strings.Contains(got, "filled 1") {
		t.Fatalf("fill = %q, %v", got, err)
	}
	if _, err := a.RunCommand(ctx, "toggle", json.RawMessage(`{"selector":"input[name=\"safe\"]","checked":true}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := a.RunCommand(ctx, "select", json.RawMessage(`{"selector":"select[name=\"lang\"]","value":"fr"}`)); err != nil || !strings.Contains(got, "selected") {
		t.Fatalf("select = %q, %v", got, err)
	}
	if got, err := a.RunCommand(ctx, "submit", json.RawMessage(`{"selector":"#f"}`)); err != nil || !strings.Contains(got, "Found") {
		t.Fatalf("submit = %q, %v", got, err)
	}
	q := a.b.URL.Query()
	if q.Get("q") != "new" || q.Get("safe") != "on" || q.Get("lang") != "fr" {
		t.Fatalf("submitted query = %v", q)
	}
}

func TestAutomationClickSelectorScrollsIntoView(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>` + strings.Repeat("<p>filler line</p>", 60) + `<input name="q" value=""></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if err := a.Click(ctx, ClickTarget{Selector: `input[name="q"]`}); err != nil {
		t.Fatal(err)
	}
	if a.b.Scroll == 0 {
		t.Fatal("selector click did not scroll the field into view")
	}
	if a.b.Forms.InputFocus == nil {
		t.Fatal("selector click did not focus the off-screen field")
	}
}

func TestAutomationWaitPumpsTimers(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>start</p></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Evaluate(ctx, `setTimeout(function () {
		var p = document.createElement('p');
		p.id = 'late';
		p.textContent = 'late content';
		document.body.appendChild(p);
	}, 30)`); err != nil {
		t.Fatal(err)
	}
	if snap := a.Snapshot(); strings.Contains(snap, "late content") {
		t.Fatalf("timer ran before wait:\n%s", snap)
	}
	waited, err := a.Wait(ctx, 80)
	if err != nil {
		t.Fatal(err)
	}
	if waited != 80 {
		t.Fatalf("waited = %d", waited)
	}
	if snap := a.Snapshot(); !strings.Contains(snap, "late content") {
		t.Fatalf("wait did not apply the timer's DOM change:\n%s", snap)
	}
}

func TestAutomationWaitAppliesTimerNavigation(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/":     `<html><body><p>first</p></body></html>`,
		"/next": `<html><body><p>second</p></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Evaluate(ctx, `setTimeout(function () { location.href = "https://example.com/next"; }, 20)`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Wait(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/next" {
		t.Fatalf("timer navigation landed on %v", a.b.URL)
	}
}

func TestAutomationWaitFor(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>start</p></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Evaluate(ctx, `setTimeout(function () {
		var d = document.createElement('div');
		d.id = 'ready';
		d.textContent = 'ready now';
		document.body.appendChild(d);
	}, 30)`); err != nil {
		t.Fatal(err)
	}
	msg, err := a.WaitFor(ctx, "#ready", "", 2000)
	if err != nil || !strings.Contains(msg, "found") {
		t.Fatalf("wait_for selector = %q, %v", msg, err)
	}
	if msg, err := a.WaitFor(ctx, "", "READY NOW", 2000); err != nil || !strings.Contains(msg, "found") {
		t.Fatalf("wait_for text = %q, %v", msg, err)
	}
	if _, err := a.WaitFor(ctx, "#missing", "", 40); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("timeout error = %v", err)
	}
	if _, err := a.WaitFor(ctx, "input[", "", 50); err == nil || !strings.Contains(err.Error(), "bad selector") {
		t.Fatalf("invalid selector error = %v", err)
	}
	if _, err := a.WaitFor(ctx, "", "", 50); err == nil {
		t.Fatal("wait_for without a target was accepted")
	}
}

func TestAutomationWaitCommands(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p>start</p></body></html>`,
	})
	ctx := context.Background()
	if _, err := a.RunCommand(ctx, "navigate", json.RawMessage(`{"url":"https://example.com/"}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := a.RunCommand(ctx, "wait", json.RawMessage(`{"ms":10}`)); err != nil || got != "waited 10ms" {
		t.Fatalf("wait = %q, %v", got, err)
	}
	if got, err := a.RunCommand(ctx, "wait_for", json.RawMessage(`{"selector":"p","timeout_ms":500}`)); err != nil || !strings.Contains(got, "found") {
		t.Fatalf("wait_for = %q, %v", got, err)
	}
}

func TestAutomationLinksListsOffscreen(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>` + strings.Repeat("<p>filler</p>", 40) + `
			<a href="/next">Far link</a>
			<a href="/other"><span>Other</span></a>
		</body></html>`,
		"/next":  `<html><body>next page</body></html>`,
		"/other": `<html><body>other page</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	snap := a.Snapshot()
	if !strings.Contains(snap, "Far link") {
		t.Fatalf("full-page snapshot missing off-screen link text:\n%s", snap)
	}
	if strings.Contains(snap, "\nLinks:\n") {
		t.Fatalf("snapshot still contains a links section:\n%s", snap)
	}
	out, err := a.Links("")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Links: 2",
		"[1] Far link -> https://example.com/next",
		"[2] Other -> https://example.com/other",
		"selector=",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("links missing %q:\n%s", want, out)
		}
	}
	filtered, err := a.Links(`a[href="/other"]`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(filtered, "Links: 1") || strings.Contains(filtered, "Far link") {
		t.Fatalf("filtered links = %q", filtered)
	}
	if _, err := a.Links("a["); err == nil {
		t.Fatal("invalid filter selector was accepted")
	}
	if err := a.Click(ctx, ClickTarget{Link: 1}); err != nil {
		t.Fatal(err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/next" {
		t.Fatalf("off-screen link click landed on %v", a.b.URL)
	}
}

func TestAutomationLinksPaging(t *testing.T) {
	var body strings.Builder
	for i := 0; i < 1000; i++ {
		body.WriteString(`<p><a href="/page/`)
		body.WriteString(strconv.Itoa(i))
		body.WriteString(`">Link `)
		body.WriteString(strconv.Itoa(i))
		body.WriteString(`</a></p>`)
	}
	a := newTestAutomation(t, map[string]string{"/": "<html><body>" + body.String() + "</body></html>"})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	first, err := a.Links("")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(first, "Links: 1000") || !strings.Contains(first, "Next:") {
		t.Fatalf("first link page has no total or continuation:\n%s", first[:min(len(first), 300)])
	}
	const marker = "Next: "
	i := strings.Index(first, marker)
	if i < 0 {
		t.Fatal("first link page has no next offset")
	}
	next, err := strconv.Atoi(strings.Fields(first[i+len(marker):])[0])
	if err != nil || next <= 0 {
		t.Fatalf("next link offset = %d, %v", next, err)
	}
	args, _ := json.Marshal(map[string]int{"offset": next, "limit": 25})
	second, err := a.RunCommand(ctx, "links", args)
	if err != nil {
		t.Fatal(err)
	}
	want := "Showing: " + strconv.Itoa(next+1) + "-" + strconv.Itoa(next+25) + " of 1000"
	if !strings.Contains(second, want) {
		t.Fatalf("second link page range missing %q:\n%s", want, second[:min(len(second), 300)])
	}
	if _, err := a.RunCommand(ctx, "links", json.RawMessage(`{"offset":999999}`)); err == nil {
		t.Fatal("offset past the last link was accepted")
	}
	if _, err := a.RunCommand(ctx, "links", json.RawMessage(`{"limit":-1}`)); err == nil {
		t.Fatal("negative link limit was accepted")
	}
}

func TestAutomationFormPaging(t *testing.T) {
	var body strings.Builder
	body.WriteString(`<form action="/go">`)
	for i := 0; i < 10; i++ {
		body.WriteString(`<input name="f`)
		body.WriteString(strconv.Itoa(i))
		body.WriteString(`" value="v`)
		body.WriteString(strconv.Itoa(i))
		body.WriteString(`">`)
	}
	body.WriteString(`</form>`)
	a := newTestAutomation(t, map[string]string{"/": "<html><body>" + body.String() + "</body></html>"})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	first, err := a.RunCommand(ctx, "form", json.RawMessage(`{"limit":2}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Controls: 10  Showing: 1-2 of 10  Next: 2",
		`[1] form method="GET" action="/go"`,
		`name="f0"`,
	} {
		if !strings.Contains(first, want) {
			t.Errorf("first form page missing %q:\n%s", want, first)
		}
	}
	second, err := a.RunCommand(ctx, "form", json.RawMessage(`{"offset":2,"limit":2}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Showing: 3-4 of 10  Next: 4",
		`[1] form method="GET" action="/go"`,
		`name="f2"`,
	} {
		if !strings.Contains(second, want) {
			t.Errorf("second form page missing %q:\n%s", want, second)
		}
	}
	if _, err := a.RunCommand(ctx, "form", json.RawMessage(`{"offset":999}`)); err == nil {
		t.Fatal("offset past the last control was accepted")
	}
	if _, err := a.RunCommand(ctx, "form", json.RawMessage(`{"limit":-1}`)); err == nil {
		t.Fatal("negative control limit was accepted")
	}
}

func TestAutomationSnapshotCoversFullPage(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body>` + strings.Repeat("<p>filler</p>", 80) +
			`<p>Last row</p></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	snap := a.Snapshot()
	if !strings.Contains(snap, "Last row") {
		t.Fatalf("snapshot stopped at the viewport:\n%s", snap)
	}
	if !strings.Contains(snap, "Page: 80x") || !strings.Contains(snap, "Viewport:") {
		t.Fatalf("snapshot has no page/viewport header:\n%s", snap)
	}
}

func TestAutomationSnapshotBoundsWidePage(t *testing.T) {
	a := newTestAutomationSized(t, 400, 24, map[string]string{
		"/": `<html><body>` + strings.Repeat("<p>filler</p>", 400) +
			`<p>Last row</p></body></html>`,
	})
	if err := a.Navigate(context.Background(), "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	snap := a.Snapshot()
	if len(snap) > 21000 {
		t.Fatalf("snapshot is %d bytes", len(snap))
	}
	if !strings.Contains(snap, "Next:") {
		t.Fatalf("wide-page snapshot has no continuation:\n%s", snap[:min(len(snap), 200)])
	}
	if strings.Contains(snap, "Last row") {
		t.Fatal("snapshot painted beyond the text budget")
	}
}

func TestAutomationSnapshotPaging(t *testing.T) {
	var body strings.Builder
	for i := 0; i < 300; i++ {
		body.WriteString("<p>Row ")
		body.WriteString(strconv.Itoa(i))
		body.WriteString(" ")
		body.WriteString(strings.Repeat("x", 120))
		body.WriteString("</p>")
	}
	body.WriteString(`<a href="/next">Far link</a>`)
	a := newTestAutomation(t, map[string]string{"/": "<html><body>" + body.String() + "</body></html>"})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	first := a.Snapshot()
	if !strings.Contains(first, "Rows: 0-") || !strings.Contains(first, "Next:") {
		t.Fatalf("first snapshot has no page range or continuation:\n%s", first[:min(len(first), 300)])
	}
	const marker = "Next: "
	i := strings.Index(first, marker)
	if i < 0 {
		t.Fatal("first snapshot has no next offset")
	}
	next, err := strconv.Atoi(strings.Fields(first[i+len(marker):])[0])
	if err != nil || next <= 0 {
		t.Fatalf("next offset = %d, %v", next, err)
	}
	args, _ := json.Marshal(map[string]int{"offset": next, "rows": 20})
	second, err := a.RunCommand(ctx, "snapshot", args)
	if err != nil {
		t.Fatal(err)
	}
	wantRange := "Rows: " + strconv.Itoa(next) + "-" + strconv.Itoa(next+20) + " of "
	if !strings.Contains(second, wantRange) {
		t.Fatalf("second snapshot range missing %q:\n%s", wantRange, second[:min(len(second), 300)])
	}
	if strings.Contains(second, "\nLinks:\n") {
		t.Fatalf("offset > 0 repeated the viewport links section:\n%s", second[:min(len(second), 300)])
	}
	if _, err := a.RunCommand(ctx, "snapshot", json.RawMessage(`{"offset":999999}`)); err == nil {
		t.Fatal("offset past the end of the page was accepted")
	}
	if _, err := a.RunCommand(ctx, "snapshot", json.RawMessage(`{"rows":-1}`)); err == nil {
		t.Fatal("negative row count was accepted")
	}
}

func TestAutomationClickByText(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/":     `<html><body><p>Intro text</p><a href="/next">Next Page</a></body></html>`,
		"/next": `<html><body>second</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if err := a.Click(ctx, ClickTarget{Text: "next page"}); err != nil {
		t.Fatal(err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/next" {
		t.Fatalf("text click landed on %v", a.b.URL)
	}
	if err := a.Click(ctx, ClickTarget{Text: "missing text"}); err == nil {
		t.Fatal("text click without a match was accepted")
	}
}

func TestAutomationClickTextSubmitButton(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/":     `<html><body><form action="/find"><input name="q" value="hi"><input type="submit" value="Send"></form></body></html>`,
		"/find": `<html><body>found</body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}
	if err := a.Click(ctx, ClickTarget{Text: "Send"}); err != nil {
		t.Fatal(err)
	}
	if a.b.URL == nil || a.b.URL.Path != "/find" {
		t.Fatalf("submit button click landed on %v", a.b.URL)
	}
	if got := a.b.URL.Query().Get("q"); got != "hi" {
		t.Fatalf("submitted q = %q", got)
	}
}

func TestAutomationLinksAndTextCommands(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/":     `<html><body><a href="/next">Next Page</a></body></html>`,
		"/next": `<html><body>second</body></html>`,
	})
	ctx := context.Background()
	if _, err := a.RunCommand(ctx, "navigate", json.RawMessage(`{"url":"https://example.com/"}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := a.RunCommand(ctx, "links", nil); err != nil || !strings.Contains(got, "Next Page") {
		t.Fatalf("links = %q, %v", got, err)
	}
	if got, err := a.RunCommand(ctx, "click", json.RawMessage(`{"text":"next page"}`)); err != nil || !strings.Contains(got, "second") {
		t.Fatalf("click text = %q, %v", got, err)
	}
	if _, err := a.RunCommand(ctx, "click", json.RawMessage(`{"link":1,"text":"Next Page"}`)); err == nil {
		t.Fatal("click with two targets was accepted")
	}
}

func TestAutomationDiagnostics(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p id="x">hello source</p></body></html>`,
	})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatal(err)
	}

	a.b.logJS("input", "1+1")
	a.b.logJS("error", "boom\x1b[31m")
	logs := a.Logs(0)
	for _, want := range []string{"JS logs: 2", "· error", "[input] 1+1", "[error] boom"} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs missing %q:\n%s", want, logs)
		}
	}
	if strings.ContainsRune(logs, 0x1b) {
		t.Errorf("logs contain a terminal escape: %q", logs)
	}
	if limited := a.Logs(1); !strings.Contains(limited, "showing last 1") || strings.Contains(limited, "1+1") {
		t.Errorf("limited logs = %q", limited)
	}

	full, err := a.Source("")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(full, "hello source") || !strings.Contains(full, "<html>") {
		t.Errorf("full source = %q", full)
	}
	elem, err := a.Source("#x")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(elem, `<p id="x">`) || strings.Contains(elem, "<body") {
		t.Errorf("element source = %q", elem)
	}
	if _, err := a.Source("#nope"); err == nil {
		t.Fatal("unknown source selector was accepted")
	}

	testHost(a.b.loader).Requests().SetRecords([]requestRecord{
		{
			ID: 1, Method: "GET", URL: "https://example.com/first.css", Kind: "css",
			Status: 200, Size: 100, Elapsed: 5 * time.Millisecond, Done: true,
			FinalURL: "https://example.com/first.css", ContentType: "text/css",
			Headers: []protocol.Header{{Name: "Cache-Control", Value: "max-age=60"}},
		},
		{ID: 2, Method: "GET", URL: "https://example.com/second.js", Kind: "js", Status: 404, Size: 0, Done: true},
	})
	reqs := a.Requests(0)
	for _, want := range []string{"Requests: 2", "[1]", "first.css", "second.js", "404", "Cache:"} {
		if !strings.Contains(reqs, want) {
			t.Errorf("requests missing %q:\n%s", want, reqs)
		}
	}
	limited := a.Requests(1)
	if !strings.Contains(limited, "showing last 1") || strings.Contains(limited, "first.css") {
		t.Errorf("limited requests = %q", limited)
	}
	detail, err := a.Request(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"id":1`, `"content_type":"text/css"`, `"elapsed_ms":5`, `"Cache-Control"`, `"max-age=60"`} {
		if !strings.Contains(detail, want) {
			t.Errorf("request detail missing %q: %s", want, detail)
		}
	}
	if _, err := a.Request(99); err == nil {
		t.Fatal("unknown request id was accepted")
	}
}

func TestAutomationDiagnosticCommands(t *testing.T) {
	a := newTestAutomation(t, map[string]string{
		"/": `<html><body><p id="x">hello source</p></body></html>`,
	})
	ctx := context.Background()
	if _, err := a.RunCommand(ctx, "navigate", json.RawMessage(`{"url":"https://example.com/"}`)); err != nil {
		t.Fatal(err)
	}
	a.b.logJS("info", "diagnostic message")
	if got, err := a.RunCommand(ctx, "logs", nil); err != nil || !strings.Contains(got, "diagnostic message") {
		t.Fatalf("logs = %q, %v", got, err)
	}
	if got, err := a.RunCommand(ctx, "source", json.RawMessage(`{"selector":"#x"}`)); err != nil || !strings.Contains(got, "hello source") {
		t.Fatalf("source = %q, %v", got, err)
	}
	if got, err := a.RunCommand(ctx, "requests", nil); err != nil || !strings.Contains(got, "Requests:") {
		t.Fatalf("requests = %q, %v", got, err)
	}
}

func TestPageTextMatchesMonoEncoding(t *testing.T) {
	g := NewGrid(8, 1, RGB(0, 0, 0), RGB(255, 255, 255))
	g.Put(0, 0, 'A', nil, RGB(0, 0, 0), Color{})
	g.Put(1, 0, 'B', nil, RGB(0, 0, 0), Color{})
	g.Cells[2].Img = true
	g.Cells[2].R = 'C'
	g.Cells[3].Run = 1
	for i := 4; i <= 6; i++ {
		g.Cells[i].Skip = true
	}
	g.Put(7, 0, 'Z', nil, RGB(0, 0, 0), Color{})
	g.Runs = []ScaledRun{{X: 3, Y: 0, Cells: 3, Scale: 2, Text: "Hi"}}
	want := gridLines(g, false)
	got := GridLines(g)
	if len(got) != len(want) {
		t.Fatalf("rows = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("row %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestAutomationStatusReportsBlock(t *testing.T) {
	a := newTestAutomation(t, nil)
	a.b.LoadFn = func(_ context.Context, _ string, target string, _ []byte, _ string) (*Page, error) {
		u, err := url.Parse(target)
		if err != nil {
			return nil, err
		}
		return &Page{
			URL: u, Base: u, Root: ParseHTML(`<html><body>blocked</body></html>`),
			Title: "Site blocked", Status: 403, Blocked: true,
			BlockKind: "challenge", BlockReason: "Cloudflare browser challenge",
		}, nil
	}
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	var got automationStatus
	if err := json.Unmarshal([]byte(a.Status()), &got); err != nil {
		t.Fatalf("status JSON: %v", err)
	}
	if !got.Loaded || got.URL != "https://example.com/" || got.HTTPStatus != 403 || !got.Blocked {
		t.Fatalf("status = %+v", got)
	}
	if got.BlockKind != "challenge" || got.BlockReason != "Cloudflare browser challenge" || got.Status != "Site blocked — Cloudflare browser challenge" {
		t.Fatalf("block = %+v", got)
	}
	text, err := a.RunCommand(ctx, "status", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("run status: %v", err)
	}
	if !strings.Contains(text, `"blocked":true`) || !strings.Contains(text, `"block_kind":"challenge"`) {
		t.Fatalf("status command = %q", text)
	}
}

func TestAutomationStatusUnblocked(t *testing.T) {
	a := newTestAutomation(t, map[string]string{"/": `<html><body>hello</body></html>`})
	ctx := context.Background()
	if err := a.Navigate(ctx, "https://example.com/"); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	var got automationStatus
	if err := json.Unmarshal([]byte(a.Status()), &got); err != nil {
		t.Fatalf("status JSON: %v", err)
	}
	if !got.Loaded || got.Blocked || got.BlockReason != "" || got.HTTPStatus != 200 {
		t.Fatalf("status = %+v", got)
	}
}
