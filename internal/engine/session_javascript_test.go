package engine

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func newJSPage(html, code string) *Page {
	doc := ParseHTML(html)
	u, _ := url.Parse("https://example.com/")
	return &Page{
		URL: u, Base: u, Root: doc, Title: "test",
		Scripts: []Script{{Code: code, Src: "inline script"}},
	}
}

func TestJSCustomElementUpgrade(t *testing.T) {
	page := newJSPage(`<html><body><my-widget id="parsed"></my-widget><p id="out"></p></body></html>`, `
		class MyWidget extends HTMLElement {
			constructor() {
				super();
				this.ready = "yes";
				this.setAttribute("data-built", "1");
			}
		}
		customElements.define("my-widget", MyWidget);
		var made = document.createElement("my-widget");
		var parsed = document.getElementById("parsed");
		document.getElementById("out").textContent = [
			made.ready,
			made.getAttribute("data-built"),
			made instanceof MyWidget,
			made instanceof HTMLElement,
			parsed.ready,
			customElements.get("my-widget") === MyWidget
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "yes:1:true:true:yes:true"
	if got := page.Root.FindFirst("p").TextContent(); got != want {
		t.Fatalf("custom element upgrade = %q, want %q (log: %s)", got, want, strings.Join(b.jsLog, "; "))
	}
}

func TestJSTemplateContent(t *testing.T) {
	page := newJSPage(`<html><body><div id="box"></div><p id="out"></p></body></html>`, `
		var t = document.createElement("template");
		t.innerHTML = "<b>built</b>";
		var span = document.createElement("span");
		span.textContent = "!";
		t.content.appendChild(span);
		var before = document.getElementById("box").childNodes.length;
		var frag = t.content.cloneNode(true);
		document.getElementById("box").appendChild(frag);
		var copy = document.importNode(t, true);
		document.getElementById("out").textContent = [
			before,
			t.content.children.length,
			document.getElementById("box").textContent,
			copy.content.children.length,
			copy.content.querySelector("b") ? "b" : "none",
			t.innerHTML
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "0:2:built!:2:b:<b>built</b><span>!</span>"
	if got := page.Root.FindFirst("p").TextContent(); got != want {
		t.Fatalf("template content = %q, want %q", got, want)
	}
}

func TestJSAwaitThenableAndPromise(t *testing.T) {
	// asyncRunner.step attaches directly to native promises; a thenable must
	// still be adopted through promiseResolve.
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		(async function () {
			var a = await { then: function (resolve) { resolve(42); } };
			var b = await Promise.resolve(8);
			document.getElementById("out").textContent = a + ":" + b;
		})();
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "42:8" {
		t.Fatalf("await = %q, want 42:8", got)
	}
}

func TestDocumentNodeMethods(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`,
		`var d = document.createElement("div"); d.id = "x"; document.appendChild(d);`+
			`document.getElementById("out").textContent =`+
			` document.contains(d) + ":" + (document.lastChild === d) + ":" +`+
			` document.hasChildNodes() + ":" + (d.parentNode === document);`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "true:true:true:true" {
		t.Fatalf("document node methods = %q, want true:true:true:true", got)
	}
}

func TestJSNamespaceURI(t *testing.T) {
	page := newJSPage(`<html><body><div id="plain"></div><svg id="root"><path id="p"></path></svg><p id="out"></p></body></html>`, `
		var plain = document.getElementById("plain");
		var path = document.getElementById("p");
		var made = document.createElementNS("http://www.w3.org/2000/svg", "circle");
		document.getElementById("out").textContent = [
			plain.namespaceURI === "http://www.w3.org/1999/xhtml",
			path.namespaceURI === made.namespaceURI,
			document.documentElement.namespaceURI === plain.namespaceURI
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "true:true:true" {
		t.Fatalf("namespaceURI = %q, want true:true:true", got)
	}
}

func TestDocumentElementChildren(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`,
		`var d = document.createElement("div"); document.appendChild(d);`+
			`document.getElementById("out").textContent = [`+
			`document.firstElementChild.tagName,`+
			`document.lastElementChild === d,`+
			`document.children.length,`+
			`document.childElementCount`+
			`].join(":");`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "HTML:true:2:2" {
		t.Fatalf("document element children = %q", got)
	}
}

func TestJSStorageConstructor(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`,
		`localStorage.setItem("k", "v");`+
			`document.getElementById("out").textContent =`+
			` typeof Storage + ":" + (localStorage instanceof Storage) + ":" + localStorage.getItem("k");`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "function:true:v" {
		t.Fatalf("Storage global = %q, want function:true:v", got)
	}
}

// scriptPage builds a page whose scripts each increment globalThis.count, for
// exercising the per-page script and time budgets.
func scriptPage(n int) *Page {
	doc := ParseHTML(`<html><body><p id="out"></p></body></html>`)
	u, _ := url.Parse("https://example.com/")
	scripts := make([]Script, n)
	for i := range scripts {
		scripts[i] = Script{
			Src:  "inline script",
			Code: "globalThis.count = (globalThis.count || 0) + 1;",
		}
	}
	return &Page{URL: u, Base: u, Root: doc, Title: "test", Scripts: scripts}
}

func TestJSScriptLimit(t *testing.T) {
	page := scriptPage(jsMaxScripts + 5)
	b := newTestSession(40, 10)
	b.JSMemLimit = 0
	b.startJS(page)
	n := int64(0)
	if v := b.JS.VM().Get("count"); v != nil {
		n = v.ToInteger()
	}
	if n != jsMaxScripts {
		t.Fatalf("executed %d scripts, want %d", n, jsMaxScripts)
	}
	if !strings.Contains(strings.Join(b.jsLog, "\n"), "script limit") {
		t.Fatalf("missing script limit notice: %s", strings.Join(b.jsLog, "; "))
	}
}

func TestJSPageBudgetSkipsScripts(t *testing.T) {
	page := scriptPage(3)
	b := newTestSession(40, 10)
	b.JSMemLimit = 0
	b.JSPageBudget = time.Nanosecond
	b.startJS(page)
	if v := b.JS.VM().Get("count"); v != nil && v.ToInteger() != 0 {
		t.Fatalf("executed %d scripts after the budget expired, want 0", v.ToInteger())
	}
	if !strings.Contains(strings.Join(b.jsLog, "\n"), "time limit") {
		t.Fatalf("missing time limit notice: %s", strings.Join(b.jsLog, "; "))
	}
}

func TestJSUserAbortInterruptsScript(t *testing.T) {
	b := newTestSession(40, 10)
	b.JSMemLimit = 0
	j := newJSRuntime(b, newJSPage(`<html><body></body></html>`, ""))
	j.SetTimeout(20 * time.Millisecond)
	go func() {
		time.Sleep(5 * time.Millisecond)
		b.abortGen.Add(1)
	}()
	if _, err := j.RunCode("loop", "while (true) {}"); err == nil {
		t.Fatal("aborted script returned no error")
	} else if !strings.Contains(err.Error(), "stopped by user") {
		t.Fatalf("abort error = %v, want a user-stop message", err)
	}
	// The escape request belonged to the previous call; a later call runs.
	if _, err := j.RunCode("after", "1 + 1"); err != nil {
		t.Fatalf("script after an abort failed: %v", err)
	}
}

func TestJSUserAbortSkipsRemainingScripts(t *testing.T) {
	b := newTestSession(40, 10)
	b.JSMemLimit = 0
	loader := newTestLoader()
	b.loader = loader
	// The first script makes a synchronous request; the transport stands in
	// for the user pressing Esc while it runs.
	testHTTP(loader).Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		b.abortGen.Add(1)
		h := make(http.Header)
		h.Set("Content-Type", "text/plain")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("ok")), Request: req,
		}, nil
	})
	page := newJSPage(`<html><body></body></html>`, `
		var x = new XMLHttpRequest();
		x.open("GET", "/hit");
		x.send();
	`)
	page.Scripts = append(page.Scripts, Script{
		Src:  "inline script",
		Code: "globalThis.afterAbort = 1;",
	})
	b.startJS(page)
	if v := b.JS.VM().Get("afterAbort"); v != nil && v.ToInteger() != 0 {
		t.Fatal("a script after the user abort still ran")
	}
}

func TestSelectorParseCache(t *testing.T) {
	page := &Page{Root: ParseHTML(`<html><body><p class="x">hi</p></body></html>`)}
	b := newTestSession(40, 10)
	j := newJSRuntime(b, page)
	a := j.ParsedSelectors(".x")
	c := j.ParsedSelectors(".x")
	if len(a) != 1 || len(c) != 1 || a[0] != c[0] {
		t.Fatal("selector parsing was not cached")
	}
}

func TestJSScriptMutatesDOM(t *testing.T) {
	page := newJSPage(`<html><body><p id="out">before</p></body></html>`,
		`document.getElementById("out").textContent = "after";`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if b.JS == nil {
		t.Fatal("runtime not created")
	}
	if got := page.Root.FindFirst("p").TextContent(); got != "after" {
		t.Fatalf("text = %q", got)
	}
}

func TestJSInputValue(t *testing.T) {
	page := newJSPage(`<html><body><input id="q" value="before"></body></html>`,
		`document.getElementById("q").value = "after";`)
	b := newTestSession(40, 10)
	b.startJS(page)
	input := page.Root.FindFirst("input")
	if got := InputValue(input); got != "after" {
		t.Fatalf("value = %q", got)
	}
}

func TestJSWindowIsGlobal(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		window.fromWindow = 41;
		var fromVar = 1;
		document.title = String(fromWindow + fromVar) + ":" +
			String(window.fromVar) + ":" + String(window === globalThis);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "42:1:true" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSClientWidthBeforeLayout(t *testing.T) {
	// Carousels read clientWidth while scripts run, before the first layout.
	// A block box with auto width fills its containing block, so it must report
	// that width (bounded by ancestor max-widths) instead of 0.
	page := newJSPage(`<html><body><div style="max-width:200px"><div id="b">x</div></div></body></html>`, `
		var b = document.getElementById("b");
		document.title = String(b.clientWidth) + ":" + String(document.body.clientWidth);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if want := "200:320"; page.Title != want {
		t.Fatalf("pre-layout clientWidth = %q, want %q", page.Title, want)
	}
}

func TestJSElementPropertiesShared(t *testing.T) {
	// DOM properties live on the prototypes, not on every wrapper. Accessors
	// must still resolve the receiver's node, tag prototypes must keep working
	// for instanceof, and a getter called with a foreign receiver must not
	// panic.
	page := newJSPage(`<html><body><div id="a" class="x" data-role="news">A</div><div id="b">B</div><img id="c" src="x.png"></body></html>`, `
		var a = document.getElementById("a");
		var b = document.getElementById("b");
		var img = document.getElementById("c");
		a.className = "y";
		a.dataset.role = "story";
		a.hidden = true;
		var getter = Object.getOwnPropertyDescriptor(Element.prototype, "id").get;
		var detached = getter.call({});
		document.title = [
			Object.getOwnPropertyNames(a).length <= 5,
			a.id === "a",
			b.id === "b",
			a.className,
			a.getAttribute("data-role"),
			a.dataset === a.dataset,
			a.hidden,
			a instanceof HTMLElement,
			img instanceof HTMLImageElement,
			typeof detached
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "true:true:true:y:story:true:true:true:true:undefined"
	if page.Title != want {
		t.Fatalf("shared element properties = %q, want %q", page.Title, want)
	}
}

func TestJSSVGElementHasDOMMethods(t *testing.T) {
	// SVG elements extend Element, not HTMLElement, so the DOM API must be
	// installed on Element.prototype for React-style SVG nodes to be usable.
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		var svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
		var path = document.createElementNS("http://www.w3.org/2000/svg", "path");
		svg.appendChild(path);
		svg.setAttribute("viewBox", "0 0 10 10");
		path.setAttribute("d", "M0 0");
		document.getElementById("out").textContent = [
			typeof svg.appendChild,
			svg.contains(path),
			svg.getAttribute("viewBox"),
			svg instanceof SVGElement,
			svg instanceof HTMLElement,
			path.parentNode === svg
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "function:true:0 0 10 10:true:false:true" {
		t.Fatalf("SVG DOM methods = %q", got)
	}
}

func TestJSTextNodeIsANode(t *testing.T) {
	// jQuery's wrapAll/wrapInner reads `this[0].ownerDocument` even when the
	// collection holds text nodes. A missing ownerDocument (and the other Node
	// members) made custom-scrollbar's wrapInner throw after it had already
	// moved part of the DOM, leaving the page's markup half-wrapped.
	page := newJSPage(`<html><body><div id="box">lead text<span>x</span></div></body></html>`, `
		var box = document.getElementById("box");
		var first = box.firstChild;
		var doc = first.ownerDocument;
		var frag = doc.createDocumentFragment();
		var wrapper = doc.createElement("div");
		wrapper.appendChild(frag);
		wrapper.appendChild(first);
		document.title = [
			first.nodeType,
			first.ownerDocument === document,
			first.childNodes.length,
			first.hasChildNodes(),
			first.getRootNode() === document,
			first.parentElement === null ? "rooted" : "parent",
			wrapper.childNodes.length,
			frag.nodeType
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.JSMemLimit = 0
	b.startJS(page)
	want := "3:true:0:false:true:parent:1:11"
	if page.Title != want {
		t.Fatalf("text node shape = %q, want %q", page.Title, want)
	}
	box := page.Root.FindFirst("div")
	if box == nil || len(box.Children) == 0 || box.Children[0].Type != ElementNode {
		t.Fatalf("wrapper was not inserted: %+v", box)
	}
	wrapper := box.Children[0]
	if len(wrapper.Children) == 0 || wrapper.Children[0].Type != TextNode {
		t.Fatalf("text node was not moved into the wrapper: %+v", wrapper)
	}
}

func TestJSDOMInsertBefore(t *testing.T) {
	page := newJSPage(`<html><body><div id="a"><span id="b">b</span><span id="c">c</span></div></body></html>`, `
		var a = document.getElementById("a");
		var b = document.getElementById("b");
		var c = document.getElementById("c");
		var n = document.createElement("i");
		n.textContent = "x";
		a.insertBefore(n, c);
		var frag = document.createDocumentFragment();
		var em = document.createElement("em");
		frag.appendChild(em);
		a.appendChild(frag);
		var clone = a.cloneNode(true);
		document.title = a.children.length + ":" + a.children[1].tagName + ":" +
			clone.children.length + ":" + a.contains(b) + ":" + b.matches("span#b");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "4:I:4:true:true"
	if page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestJSDialogElement(t *testing.T) {
	page := newJSPage(`<html><body><dialog id="d"><p>body</p></dialog></body></html>`, `
		var d = document.getElementById("d");
		var closes = 0;
		d.addEventListener("close", function () { closes++; });
		var initiallyOpen = d.open;
		d.showModal();
		var opened = d.open;
		d.close("dismissed");
		var closed = d.open;
		var returnValue = d.returnValue;
		d.show();
		var reopened = d.open;
		d.removeAttribute("open");
		document.title = [initiallyOpen, opened, closed, returnValue,
			reopened, closes, d.open, d.returnValue].join("|");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "false|true|false|dismissed|true|1|false|dismissed"
	if page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestJSWebAPIs(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var u = new URL("/search?q=x", "https://example.com/base");
		var p = new URLSearchParams(u.search);
		document.cookie = "a=1";
		document.write("<p id='w'>written</p>");
		localStorage.setItem("k", "v");
		document.title = [
			u.hostname, u.pathname, p.get("q"), document.cookie,
			document.getElementById("w").textContent, localStorage.getItem("k")
		].join("|");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "example.com|/search|x|a=1|written|v"
	if page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestJSElementConstructors(t *testing.T) {
	page := newJSPage(`<html><body><script id="s"></script></body></html>`, `
		var s = document.getElementById("s");
		var made = document.createElement("script");
		document.title = [
			s instanceof HTMLScriptElement,
			made instanceof HTMLScriptElement,
			document.body instanceof HTMLBodyElement,
			document.body instanceof HTMLElement,
			document.body instanceof Element,
			document.body instanceof Node,
			document instanceof HTMLDocument,
			s.constructor === HTMLScriptElement
		].join("|");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "true|true|true|true|true|true|true|true"
	if page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestJSFetch(t *testing.T) {
	loader := newTestLoader()
	var gotMethod, gotPath, gotBody, gotHeader string
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotMethod = req.Method
		gotPath = req.URL.Path
		gotHeader = req.Header.Get("X-Test")
		b, _ := io.ReadAll(req.Body)
		gotBody = string(b)
		h := make(http.Header)
		h.Set("Content-Type", "application/json")
		h.Set("X-Answer", "42")
		return &http.Response{
			StatusCode: 201, Status: "201 Created", Header: h,
			Body: io.NopCloser(strings.NewReader(`{"ok":true}`)), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch("/api", {method: "POST", headers: {"X-Test": "yes"}, body: "abc"})
			.then(function (r) {
				var meta = [r.status, r.ok, r.headers.get("X-Answer")].join("|");
				return r.json().then(function (j) { return meta + "|" + j.ok; });
			})
			.then(function (s) { document.title = s; })
			.catch(function (e) { document.title = "error:" + e; });
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if want := "201|true|42|true"; page.Title != want {
		t.Fatalf("title = %q, want %q (logs %v, status %q)", page.Title, want, b.jsLog, b.status)
	}
	if gotMethod != "POST" || gotPath != "/api" || gotBody != "abc" || gotHeader != "yes" {
		t.Fatalf("request = %s %s body %q header %q", gotMethod, gotPath, gotBody, gotHeader)
	}
}

func TestJSFetchFormDataFile(t *testing.T) {
	loader := newTestLoader()
	hostSession, ok := loader.Host.(*host.Session)
	if !ok {
		t.Fatal("test loader host is not a host session")
	}
	dir := t.TempDir()
	path := dir + "/upload.txt"
	if err := os.WriteFile(path, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := hostSession.RegisterUpload("token", file, 10); err != nil {
		t.Fatal(err)
	}
	var gotContentType, gotBody string
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotContentType = req.Header.Get("Content-Type")
		data, _ := io.ReadAll(req.Body)
		gotBody = string(data)
		h := make(http.Header)
		h.Set("Content-Type", "application/json")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader(`{"ok":true}`)), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body><input id="pick" type="file"></body></html>`, `
		const input = document.getElementById("pick");
		const form = new FormData();
		form.append("title", "demo");
		form.append("file", input.files[0].slice(2, 5), "part.bin");
		fetch("/upload", {method: "POST", body: form})
			.then(function (r) { return r.json(); })
			.then(function (j) { document.title = String(j.ok); })
			.catch(function (e) { document.title = "error:" + e; });
	`)
	input := page.Root.FindFirst("input")
	input.FileName = "upload.txt"
	input.FileType = "text/plain"
	input.FileSize = 10
	input.FileToken = "token"
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if page.Title != "true" {
		t.Fatalf("title = %q (logs %v, status %q)", page.Title, b.jsLog, b.status)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data; boundary=") {
		t.Fatalf("content type = %q", gotContentType)
	}
	for _, want := range []string{`name="title"`, "demo", "name=file", "filename=part.bin", "234"} {
		if !strings.Contains(gotBody, want) {
			t.Fatalf("multipart body is missing %q: %q", want, gotBody)
		}
	}
}

func TestJSFetchURLObject(t *testing.T) {
	loader := newTestLoader()
	var gotPath string
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotPath = req.URL.Path
		h := make(http.Header)
		h.Set("Content-Type", "text/plain")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("url-ok")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch(new URL("/api/item", location.href))
			.then(function (r) { return r.text(); })
			.then(function (s) { document.title = s; })
			.catch(function (e) { document.title = "error:" + e; });
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if gotPath != "/api/item" {
		t.Fatalf("fetch path = %q, want /api/item", gotPath)
	}
	if want := "url-ok"; page.Title != want {
		t.Fatalf("title = %q, want %q (logs %v, status %q)", page.Title, want, b.jsLog, b.status)
	}
}

// Set-Cookie must stay invisible to script even on a same-origin response, so
// fetch/XHR cannot defeat HttpOnly.
func TestJSFetchSameOriginHidesSetCookie(t *testing.T) {
	loader := newTestLoader()
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "text/plain")
		h.Add("Set-Cookie", "sid=SECRET; Path=/; HttpOnly")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("ok")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch("/api").then(function (r) {
			var x = new XMLHttpRequest();
			x.open("GET", "/api");
			x.onload = function () {
				document.title = [
					r.headers.get("set-cookie") || "none",
					(r.headers.getSetCookie() || []).length,
					x.getResponseHeader("Set-Cookie") || "none",
					x.getAllResponseHeaders().toLowerCase().indexOf("set-cookie") >= 0
				].join("|");
			};
			x.send();
		}).catch(function (e) { document.title = "error:" + e; });
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if want := "none|0|none|false"; page.Title != want {
		t.Fatalf("title = %q, want %q (logs %v, status %q)", page.Title, want, b.jsLog, b.status)
	}
}

func TestJSFetchCrossOriginBlocked(t *testing.T) {
	loader := newTestLoader()
	calls := 0
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("secret")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch("https://other.example/account")
			.then(function () { document.title = "leaked"; })
			.catch(function () { document.title = "blocked"; });
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if calls != 1 {
		t.Fatalf("cross-origin fetch made %d requests, want 1", calls)
	}
	if page.Title != "blocked" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSFetchCrossOriginCORS(t *testing.T) {
	loader := newTestLoader()
	calls := 0
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		h := make(http.Header)
		h.Set("Access-Control-Allow-Origin", "*")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("allowed")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch("https://other.example/api")
			.then(function (r) { return r.text(); })
			.then(function (t) { document.title = t; })
			.catch(function (e) { document.title = "error:" + e; });
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if calls != 1 {
		t.Fatalf("CORS fetch made %d requests", calls)
	}
	if page.Title != "allowed" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSIntl(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var n = new Intl.NumberFormat("en-US", {style: "currency", currency: "USD"});
		var d = new Intl.DateTimeFormat("en-US", {
			year: "numeric", month: "2-digit", day: "2-digit", timeZone: "UTC"
		});
		var date = new Date(Date.UTC(2020, 0, 2, 3, 4, 5));
		var rel = new Intl.RelativeTimeFormat("en-US");
		var list = new Intl.ListFormat("en-US");
		var plural = new Intl.PluralRules("en-US");
		document.title = [
			n.format(1234.5), d.format(date), rel.format(-3, "day"),
			list.format(["a", "b", "c"]), plural.select(1), plural.select(2)
		].join("|");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "$1,234.50|01/02/2020|3 days ago|a, b, and c|one|other"
	if page.Title != want {
		t.Fatalf("title = %q, want %q (logs %v, status %q)", page.Title, want, b.jsLog, b.status)
	}
}

func TestJSIntlSegmenter(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var sentences = new Intl.Segmenter("en", {granularity: "sentence"});
		var words = new Intl.Segmenter("en", {granularity: "word"});
		var chars = new Intl.Segmenter("en");
		var s = sentences.segment("One. Two! Three");
		var sent = [];
		for (var part of s) sent.push(part.segment);
		var w = words.segment("hi there!");
		var wl = [];
		for (var part of w) wl.push(part.segment + ":" + part.isWordLike);
		var g = chars.segment("a\ud83d\ude00b");
		var gl = [];
		for (var part of g) gl.push(part.segment);
		var hit = s.containing(6);
		document.title = [
			sent.join("/"), wl.join(","), gl.length, hit ? hit.segment : "none",
			sentences.resolvedOptions().granularity
		].join("|");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "One./ Two!/ Three|hi:true, :false,there:true,!:false|3| Two!|sentence"
	if page.Title != want {
		t.Fatalf("title = %q, want %q (logs %v)", page.Title, want, b.jsLog)
	}
}

func TestJSXMLHTTPRequest(t *testing.T) {
	loader := newTestLoader()
	var gotMethod, gotPath, gotBody string
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotMethod = req.Method
		gotPath = req.URL.Path
		b, _ := io.ReadAll(req.Body)
		gotBody = string(b)
		h := make(http.Header)
		h.Set("Content-Type", "text/plain")
		h.Set("X-Test", "yes")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("ok")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		var x = new XMLHttpRequest();
		x.open("POST", "/api");
		x.setRequestHeader("Content-Type", "text/plain");
		x.onload = function () {
			document.title = x.status + "|" + x.responseText + "|" + x.getResponseHeader("X-Test");
		};
		x.send("abc");
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if page.Title != "200|ok|yes" {
		t.Fatalf("title = %q", page.Title)
	}
	if gotMethod != "POST" || gotPath != "/api" || gotBody != "abc" {
		t.Fatalf("request = %s %s body %q", gotMethod, gotPath, gotBody)
	}
}

func TestJSLiveChildrenCollection(t *testing.T) {
	page := newJSPage(`<html><body><div id="a"><span>1</span><span>2</span></div></body></html>`, `
		var source = document.getElementById("a");
		var target = document.createElement("div");
		var kids = source.children;
		var iterated = 0;
		for (var child of source.children) iterated++;
		var spread = Array.from(source.children).length;
		var moved = 0;
		while (kids[0] && moved < 10) {
			target.appendChild(kids[0]);
			moved++;
		}
		document.title = moved + ":" + source.children.length + ":" + target.children.length + ":" + iterated + ":" + spread;
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "2:0:2:2:2" {
		t.Fatalf("title = %q, want 2:0:2:2:2", page.Title)
	}
}

func TestJSScriptCreatedInlineSVGIsRasterized(t *testing.T) {
	loader := newTestLoader()
	loader.NoImages = false
	page := newJSPage(`<html><body></body></html>`, `
		document.body.innerHTML = '<svg width="40" height="20"><rect width="40" height="20" fill="#ff0000"></rect></svg>';
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.Page = page
	b.URL = page.URL
	b.startJS(page)
	b.rebuild()
	svg := page.Root.FindFirst("svg")
	if svg == nil || svg.Img == nil {
		t.Fatalf("script-created SVG was not rasterized: %+v", svg)
	}
}

func TestJSXMLHttpRequestJSONResponseIsNative(t *testing.T) {
	loader := newTestLoader()
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "application/json")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader(`{"layers":[1,2]}`)), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		var x = new XMLHttpRequest();
		x.open("GET", "/anim.json");
		x.responseType = "json";
		x.onload = function () {
			var layers = x.response.layers;
			layers.__used = true;
			document.title = Array.isArray(layers) + "|" + layers.__used + "|" + layers.length;
		};
		x.send();
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if page.Title != "true|true|2" {
		t.Fatalf("title = %q (logs %v)", page.Title, b.jsLog)
	}
}

func TestJSXMLHttpRequestEventTarget(t *testing.T) {
	// DOM shims feature-detect these methods on XMLHttpRequest.prototype.
	// When they are missing the shim wraps the constructor and copies
	// window's event methods onto every XHR, so XHR events are dispatched on
	// window and can feed recursive load handlers.
	page := newJSPage(`<html><body></body></html>`, `
		var x = new XMLHttpRequest();
		var seen = "";
		x.addEventListener("custom", function (e) {
			seen = e.type + ":" + e.detail + ":" + (e.target === x);
		});
		x.dispatchEvent(new CustomEvent("custom", { detail: 3 }));
		document.title = [
			x instanceof XMLHttpRequest,
			typeof XMLHttpRequest.prototype.addEventListener,
			typeof XMLHttpRequest.prototype.removeEventListener,
			typeof XMLHttpRequest.prototype.dispatchEvent,
			seen
		].join("|");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "true|function|function|function|custom:3:true"
	if page.Title != want {
		t.Fatalf("title = %q, want %q (logs %v)", page.Title, want, b.jsLog)
	}
}

func TestJSXHRCrossOriginBlocked(t *testing.T) {
	loader := newTestLoader()
	calls := 0
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		h := make(http.Header)
		h.Set("Content-Type", "text/plain")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("secret")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		var x = new XMLHttpRequest();
		x.open("GET", "https://other.example/account");
		x.onerror = function () { document.title = "blocked:" + x.status; };
		x.send();
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if calls != 1 {
		t.Fatalf("cross-origin XHR made %d requests, want 1", calls)
	}
	if page.Title != "blocked:0" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSXHRCrossOriginRedirectBlocked(t *testing.T) {
	loader := newTestLoader()
	calls := 0
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		h := make(http.Header)
		h.Set("Location", "https://other.example/secret")
		return &http.Response{
			StatusCode: 302, Status: "302 Found", Header: h,
			Body: io.NopCloser(strings.NewReader("")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		var x = new XMLHttpRequest();
		x.open("GET", "/start");
		x.onerror = function () { document.title = "blocked:" + x.status; };
		x.send();
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if calls != 1 {
		t.Fatalf("redirect was followed: %d requests", calls)
	}
	if page.Title != "blocked:0" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestRuntimeWithoutScripts(t *testing.T) {
	page := &Page{URL: mustParse(t, "https://example.com/"), Root: ParseHTML(`<html><body><a href="#" onclick="alert('x'); return false;">x</a></body></html>`)}
	b := newTestSession(40, 10)
	b.Page = page
	b.startJS(page)
	if b.JS == nil {
		t.Fatal("runtime was not created for a page with only inline handlers")
	}
}

func TestJSNavigator(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`,
		`document.title = navigator.userAgent + "|" + navigator.language;`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if !strings.HasPrefix(page.Title, "MOB3/1.0") ||
		!strings.HasSuffix(page.Title, "|en-US") {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSLocationRedirect(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `location.href = "/next";`)
	b := newTestSession(40, 10)
	b.Page = page
	b.startJS(page)
	if b.JS == nil || b.JS.PendingNav() != "https://example.com/next" {
		t.Fatalf("pending navigation = %q", func() string {
			if b.JS == nil {
				return "<nil>"
			}
			return b.JS.PendingNav()
		}())
	}
}

func TestJSDocumentTypeGlobal(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		document.title = typeof DocumentType + ":" + (document.doctype === null) +
			":" + (Object.getPrototypeOf(DocumentType.prototype) === Node.prototype);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "function:true:true" {
		t.Fatalf("DocumentType global = %q", page.Title)
	}
}

func TestJSDocumentDomain(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `document.title = document.domain;`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "example.com" {
		t.Fatalf("document.domain = %q", page.Title)
	}
}

func TestJSFormSubmitQueuesPost(t *testing.T) {
	page := newJSPage(`<html><body><form id="f" method="POST" action="/access_keys">
		<input type="hidden" name="authenticity_token" value="abc">
		<input type="hidden" name="_method" value="POST">
		<input name="try_url" value="https://example.com">
	</form></body></html>`, `document.getElementById("f").submit();`)
	b := newTestSession(40, 10)
	b.Page = page
	b.startJS(page)
	if b.JS == nil || b.JS.PendingForm() == nil {
		t.Fatal("form.submit() did not queue a submission")
	}
	pf := b.JS.PendingForm()
	if pf.Method != http.MethodPost || pf.Target != "https://example.com/access_keys" {
		t.Fatalf("queued form = %s %s", pf.Method, pf.Target)
	}
	body := string(pf.Body)
	for _, want := range []string{"authenticity_token=abc", "_method=POST", "try_url=https%3A%2F%2Fexample.com"} {
		if !strings.Contains(body, want) {
			t.Fatalf("form body %q is missing %q", body, want)
		}
	}
	if pf.ContentType != "application/x-www-form-urlencoded" {
		t.Fatalf("content type = %q", pf.ContentType)
	}
}

func TestMetaRefreshTarget(t *testing.T) {
	u := mustParse(t, "https://example.com/old")
	page := &Page{URL: u, Base: u, Root: ParseHTML(`<html><head><meta http-equiv="refresh" content="0; url=/next"></head></html>`)}
	if got := metaRefreshTarget(page); got != "https://example.com/next" {
		t.Fatalf("meta refresh target = %q", got)
	}
}

func TestJSSessionGlobals(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var img = new Image();
		img.src = "x.png";
		document.title = typeof performance.now() + ":" + img.tagName + ":" +
			img.src + ":" + location.hostname + ":" + typeof requestAnimationFrame;
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "number:IMG:https://example.com/x.png:example.com:function"
	if page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestStorageNamedProperties(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		localStorage.theirValue = "hello";
		var read = localStorage.theirValue;
		var viaGet = localStorage.getItem("theirValue");
		delete localStorage.theirValue;
		var afterDelete = localStorage.theirValue;
		sessionStorage.setItem("k", "v");
		var named = sessionStorage.k;
		document.title = [read, viaGet, afterDelete === undefined, named].join("|");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "hello|hello|true|v"
	if page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
	if _, ok := b.JS.StorageLocalData()["theirValue"]; ok {
		t.Fatal("deleted storage key is still present")
	}
}

func TestJSAbortCancelsBusyFetchLoop(t *testing.T) {
	loader := newTestLoader()
	started := make(chan struct{}, 1)
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-req.Context().Done()
		return nil, req.Context().Err()
	})})
	// The ready-state callback runs nested guarded calls from inside send().
	// They must not clear the outer call's abort or replace its request
	// context.
	page := newJSPage(`<html><body></body></html>`, `
		while (true) {
			var x = new XMLHttpRequest();
			x.onreadystatechange = function () {};
			x.open("GET", "/slow");
			x.send();
		}
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	done := make(chan struct{})
	go func() {
		b.startJS(page)
		close(done)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("script did not start its request")
	}
	b.AbortSession()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("abort did not stop the busy script")
	}

	// The aborted request must not poison later script calls.
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "text/plain")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("ok")), Request: req,
		}, nil
	})})
	if _, err := b.JS.RunCode("after abort", `
		var x = new XMLHttpRequest();
		x.open("GET", "/ok");
		x.send();
		document.title = x.status;
	`); err != nil {
		t.Fatalf("script after abort failed: %v", err)
	}
	if page.Title != "200" {
		t.Fatalf("title after abort = %q, want 200", page.Title)
	}
}

func TestJSConsoleLogAndView(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `console.error("navigator is not defined");`)
	b := newTestSession(40, 10)
	b.Page = page
	b.startJS(page)
	if len(b.jsLog) != 1 || !strings.Contains(b.jsLog[0], "navigator is not defined") {
		t.Fatalf("log = %v", b.jsLog)
	}
	if !strings.Contains(strings.Join(b.consoleLines(40), "\n"), "navigator is not defined") {
		t.Fatal("console lines did not show the log")
	}
}

func TestJSDOMContentLoaded(t *testing.T) {
	page := newJSPage(`<html><body><p id="out">x</p></body></html>`,
		`document.addEventListener("DOMContentLoaded", function () {
			document.body.appendChild(document.createElement("p")).textContent = "loaded";
		});`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("body").TextContent(); !strings.Contains(got, "loaded") {
		t.Fatalf("body text = %q", got)
	}
}

func TestJSBodyOnLoad(t *testing.T) {
	page := newJSPage(`<html><body onload="document.body.setAttribute('data-load', this === window ? 'window' : 'element')"></body></html>`, "")
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := AttrValue(page.Root.FindFirst("body"), "data-load"); got != "window" {
		t.Fatalf("body onload this = %q, want window", got)
	}
}

func TestJSBodyOnLoadQueuesNavigation(t *testing.T) {
	page := newJSPage(`<html><body onload="location.href='/next'"></body></html>`, "")
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := b.JS.PendingNav(); !strings.HasSuffix(got, "/next") {
		t.Fatalf("pending navigation = %q, want /next", got)
	}
}

func TestJSWindowLocationAssignmentStringifies(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		window.location = { toString: function () { return "/assigned"; } };
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := b.JS.PendingNav(); !strings.HasSuffix(got, "/assigned") {
		t.Fatalf("pending navigation = %q, want /assigned", got)
	}
}

func TestJSDocumentLocationAssignmentStringifies(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		document.location = { toString: function () { return "/doc-assigned"; } };
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := b.JS.PendingNav(); !strings.HasSuffix(got, "/doc-assigned") {
		t.Fatalf("pending navigation = %q, want /doc-assigned", got)
	}
}

func TestJSBodyOnLoadReplacedByWindowOnLoad(t *testing.T) {
	page := newJSPage(`<html><body onload="document.body.setAttribute('data-body', 'ran')"></body></html>`,
		`window.onload = function () { document.body.setAttribute("data-window", "ran"); };`)
	b := newTestSession(40, 10)
	b.startJS(page)
	body := page.Root.FindFirst("body")
	if body.HasAttr("data-body") {
		t.Fatal("body onload ran after window.onload replaced it")
	}
	if got := AttrValue(body, "data-window"); got != "ran" {
		t.Fatalf("window.onload = %q, want ran", got)
	}
}

func TestJSDisabledPropertyReflectsAttribute(t *testing.T) {
	page := newJSPage(`<html><body><button id="b" disabled>Allow</button></body></html>`,
		`var b = document.getElementById("b");
		 b.setAttribute("data-read", b.disabled ? "true" : "false");
		 b.disabled = false;`)
	b := newTestSession(40, 10)
	b.startJS(page)
	btn := page.Root.FindFirst("button")
	if btn == nil {
		t.Fatal("button not found")
	}
	if got := AttrValue(btn, "data-read"); got != "true" {
		t.Fatalf("disabled read = %q, want true", got)
	}
	if btn.HasAttr("disabled") {
		t.Fatal("disabled attribute was not removed")
	}
	if IsDisabledControl(btn) {
		t.Fatal("control still disabled after the property was cleared")
	}

	page = newJSPage(`<html><body><input id="i"></body></html>`,
		`document.getElementById("i").disabled = true;`)
	b.startJS(page)
	input := page.Root.FindFirst("input")
	if input == nil || !input.HasAttr("disabled") {
		t.Fatal("disabled attribute was not set from the property")
	}
}

func TestJSFormControlReflection(t *testing.T) {
	page := newJSPage(`<html><body><form>
		<input id="i" name="q" type="bogus" placeholder="Find" maxlength="7" required readonly>
		<button id="b">Send</button>
	</form></body></html>`, `
		var i = document.getElementById("i"), b = document.getElementById("b");
		i.setAttribute("data-type", i.type);
		i.type = "password";
		i.setAttribute("data-set", i.type);
		i.setAttribute("data-name", i.name);
		i.setAttribute("data-placeholder", i.placeholder);
		i.setAttribute("data-max", String(i.maxLength));
		i.setAttribute("data-readonly", String(i.readOnly));
		i.setAttribute("data-required", String(i.required));
		b.setAttribute("data-type", b.type);
	`)
	b := newTestSession(60, 10)
	b.startJS(page)
	inp := page.Root.FindFirst("input")
	if inp == nil {
		t.Fatal("input not found")
	}
	for name, want := range map[string]string{
		"data-type":        "text",
		"data-set":         "password",
		"data-name":        "q",
		"data-placeholder": "Find",
		"data-max":         "7",
		"data-readonly":    "true",
		"data-required":    "true",
	} {
		if got := AttrValue(inp, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if got := AttrValue(page.Root.FindFirst("button"), "data-type"); got != "submit" {
		t.Errorf("button type = %q, want submit", got)
	}
}

func TestJSSelectIDL(t *testing.T) {
	page := newJSPage(`<html><body>
		<select id="s"><option value="a">Alpha</option><option value="b">Beta</option><option>Gamma</option></select>
		<select id="m" multiple><option selected>One</option><option selected>Two</option></select>
	</body></html>`, `
		var s = document.getElementById("s"), m = document.getElementById("m");
		s.value = "b";
		s.setAttribute("data-idx", String(s.selectedIndex));
		s.setAttribute("data-len", String(s.options.length));
		s.setAttribute("data-second", String(s.options[1].selected));
		s.setAttribute("data-fallback", s.options[2].value);
		s.options[2].selected = true;
		s.setAttribute("data-picked", String(s.selectedIndex));
		m.value = "Two";
		m.setAttribute("data-midx", String(m.selectedIndex));
		m.setAttribute("data-mfirst", String(m.options[0].selected));
	`)
	b := newTestSession(60, 10)
	b.startJS(page)
	sel := page.Root.FindFirst("select")
	if sel == nil {
		t.Fatal("select not found")
	}
	for name, want := range map[string]string{
		"data-idx":      "1",
		"data-len":      "3",
		"data-second":   "true",
		"data-fallback": "Gamma",
		"data-picked":   "2",
	} {
		if got := AttrValue(sel, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	opts := SelectOptions(sel)
	if opts[0].HasAttr("selected") || opts[1].HasAttr("selected") || !opts[2].HasAttr("selected") {
		t.Errorf("single select options: selected = %v,%v,%v", opts[0].HasAttr("selected"), opts[1].HasAttr("selected"), opts[2].HasAttr("selected"))
	}
	multi := page.Root.FindAll(func(n *Node) bool { return n.Tag == "select" })[1]
	if got := AttrValue(multi, "data-midx"); got != "1" {
		t.Errorf("multiple selectedIndex = %q, want 1", got)
	}
	if got := AttrValue(multi, "data-mfirst"); got != "false" {
		t.Errorf("first multiple option selected = %q, want false", got)
	}
}

func TestJSFormAndLabelIDL(t *testing.T) {
	page := newJSPage(`<html><body>
		<form id="f" action="/go" method="POST" target="side"><input id="i" name="q"></form>
		<label id="l" for="i">Query</label>
	</body></html>`, `
		var f = document.getElementById("f"), l = document.getElementById("l");
		f.setAttribute("data-action", f.action);
		f.setAttribute("data-method", f.method);
		f.setAttribute("data-target", f.target);
		f.action = "/next";
		f.setAttribute("data-set", f.getAttribute("action"));
		f.method = "POST";
		f.setAttribute("data-mset", f.getAttribute("method"));
		l.setAttribute("data-for", l.htmlFor);
		l.setAttribute("data-control", l.control && l.control.id);
	`)
	b := newTestSession(60, 10)
	b.startJS(page)
	form := page.Root.FindFirst("form")
	if form == nil {
		t.Fatal("form not found")
	}
	for name, want := range map[string]string{
		"data-action": "https://example.com/go",
		"data-method": "post",
		"data-target": "side",
		"data-set":    "/next",
		"data-mset":   "post",
	} {
		if got := AttrValue(form, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	label := page.Root.FindFirst("label")
	for name, want := range map[string]string{
		"data-for":     "i",
		"data-control": "i",
	} {
		if got := AttrValue(label, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestJSFormElementsCollection(t *testing.T) {
	page := newJSPage(`<html><body>
		<form id="f" name="account">
			<input name="a" value="1">
			<input name="b" value="2">
			<input type="radio" name="choice" value="one" checked>
			<input type="radio" name="choice" value="two">
		</form>
		<input name="outside" value="x">
	</body></html>`, `
		var f = document.getElementById("f"), e = f.elements;
		f.setAttribute("data-len", String(e.length));
		f.setAttribute("data-first", e[0].name);
		f.setAttribute("data-string-index", e["1"].name);
		f.setAttribute("data-named", e.namedItem("b").name);
		f.setAttribute("data-prop", e.b.name);
		f.setAttribute("data-group-len", String(e.choice.length));
		f.setAttribute("data-group-value", e.choice.value);
		e.choice.value = "two";
		f.setAttribute("data-checked", e.choice[1].checked ? "two" : "one");
		var late = document.createElement("input");
		late.name = "late";
		f.appendChild(late);
		f.setAttribute("data-live", String(e.length));
	`)
	b := newTestSession(60, 10)
	b.startJS(page)
	form := page.Root.FindFirst("form")
	if form == nil {
		t.Fatal("form not found")
	}
	for name, want := range map[string]string{
		"data-len":          "4",
		"data-first":        "a",
		"data-string-index": "b",
		"data-named":        "b",
		"data-prop":         "b",
		"data-group-len":    "2",
		"data-group-value":  "one",
		"data-checked":      "two",
		"data-live":         "5",
	} {
		if got := AttrValue(form, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestJSDocumentFormsNamed(t *testing.T) {
	page := newJSPage(`<html><body>
		<form id="login" name="signin"></form>
		<form name="search"></form>
	</body></html>`, `
		var f = document.forms;
		document.body.setAttribute("data-len", String(f.length));
		document.body.setAttribute("data-index", f[1].name);
		document.body.setAttribute("data-name", f["signin"].id);
		document.body.setAttribute("data-id", f.login.name);
		document.body.setAttribute("data-item", f.namedItem("search").name);
		var late = document.createElement("form");
		late.name = "late";
		document.body.appendChild(late);
		document.body.setAttribute("data-live", String(f.length));
	`)
	b := newTestSession(60, 10)
	b.startJS(page)
	body := page.Root.FindFirst("body")
	for name, want := range map[string]string{
		"data-len":   "2",
		"data-index": "search",
		"data-name":  "login",
		"data-id":    "signin",
		"data-item":  "search",
		"data-live":  "3",
	} {
		if got := AttrValue(body, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestJSClickSubmitsForm(t *testing.T) {
	page := newJSPage(`<html><body><form id="f" method="POST" action="/go">
		<input name="q" value="x">
		<button id="save" name="action" value="save">Save</button>
	</form></body></html>`, `document.getElementById("save").click();`)
	b := newTestSession(60, 10)
	b.Page = page
	type request struct {
		method, target string
		body           []byte
	}
	ch := make(chan request, 1)
	b.LoadFn = func(_ context.Context, method, target string, body []byte, _ string) (*Page, error) {
		select {
		case ch <- request{method, target, body}:
		default:
		}
		u := mustParse(t, "https://example.com/")
		return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
	}
	b.startJS(page)
	select {
	case got := <-ch:
		if got.method != http.MethodPost {
			t.Fatalf("method = %s", got.method)
		}
		if got.target != "https://example.com/go" {
			t.Fatalf("target = %s", got.target)
		}
		vals, err := url.ParseQuery(string(got.body))
		if err != nil {
			t.Fatal(err)
		}
		if vals.Get("action") != "save" || vals.Get("q") != "x" {
			t.Fatalf("body = %q", got.body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("element.click() did not submit the form")
	}
}

func TestJSClickPreventedSkipsDefault(t *testing.T) {
	page := newJSPage(`<html><body><form id="f" method="POST" action="/go">
		<button id="save" name="action" value="save">Save</button>
	</form></body></html>`, `
		document.getElementById("save").addEventListener("click", function (e) { e.preventDefault(); });
		document.getElementById("save").click();
	`)
	b := newTestSession(60, 10)
	b.Page = page
	ch := make(chan string, 1)
	b.LoadFn = func(_ context.Context, method, target string, _ []byte, _ string) (*Page, error) {
		select {
		case ch <- method + " " + target:
		default:
		}
		u := mustParse(t, "https://example.com/")
		return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
	}
	b.startJS(page)
	select {
	case got := <-ch:
		t.Fatalf("prevented click still submitted: %s", got)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestJSClickTogglesCheckbox(t *testing.T) {
	page := newJSPage(`<html><body><input id="cb" type="checkbox"><p id="out"></p></body></html>`, `
		var cb = document.getElementById("cb"), changes = 0;
		cb.addEventListener("change", function () { changes++; });
		cb.click();
		document.getElementById("out").textContent = (cb.checked ? "on" : "off") + ":" + changes;
	`)
	b := newTestSession(60, 10)
	b.startJS(page)
	out := page.Root.FindFirst("p")
	if out == nil || out.TextContent() != "on:1" {
		t.Fatalf("checkbox state = %q", out.TextContent())
	}
}

func TestJSClickFollowsLink(t *testing.T) {
	page := newJSPage(`<html><body><a id="a" href="/next">next</a></body></html>`,
		`document.getElementById("a").click();`)
	b := newTestSession(60, 10)
	b.Page = page
	ch := make(chan string, 1)
	b.LoadFn = func(_ context.Context, _ string, target string, _ []byte, _ string) (*Page, error) {
		select {
		case ch <- target:
		default:
		}
		u := mustParse(t, "https://example.com/")
		return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
	}
	b.startJS(page)
	select {
	case target := <-ch:
		if target != "https://example.com/next" {
			t.Fatalf("link target = %s", target)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("element.click() did not follow the link")
	}
}

func TestJSFormReset(t *testing.T) {
	page := newJSPage(`<html><body><form id="f">
		<input id="text" value="default">
		<textarea id="area">original</textarea>
		<input id="cb" type="checkbox" checked>
		<input id="r1" type="radio" name="r" checked>
		<input id="r2" type="radio" name="r">
		<select id="sel"><option id="a" selected>A</option><option id="b">B</option></select>
		<button id="reset" type="reset">Reset</button>
	</form></body></html>`, `
		var f = document.getElementById("f");
		document.getElementById("text").value = "typed";
		document.getElementById("area").value = "edited";
		document.getElementById("cb").checked = false;
		document.getElementById("r1").checked = false;
		document.getElementById("r2").checked = true;
		document.getElementById("sel").value = "b";
		f.addEventListener("reset", function () { f.setAttribute("data-reset", "yes"); });
		f.reset();
		f.setAttribute("data-text", document.getElementById("text").value);
		f.setAttribute("data-area", document.getElementById("area").value);
		f.setAttribute("data-cb", document.getElementById("cb").checked ? "on" : "off");
		f.setAttribute("data-r", document.getElementById("r1").checked ? "one" : (document.getElementById("r2").checked ? "two" : "none"));
		f.setAttribute("data-sel", document.getElementById("sel").value);
		f.setAttribute("data-reset-event", f.getAttribute("data-reset") || "no");
		document.getElementById("reset").click();
		f.setAttribute("data-reset-click", f.getAttribute("data-reset") || "no");
	`)
	b := newTestSession(60, 10)
	b.startJS(page)
	form := page.Root.FindFirst("form")
	for name, want := range map[string]string{
		"data-text":        "default",
		"data-area":        "original",
		"data-cb":          "on",
		"data-r":           "one",
		"data-sel":         "A",
		"data-reset-event": "no",
		"data-reset-click": "yes",
	} {
		if got := AttrValue(form, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestJSRequestSubmit(t *testing.T) {
	t.Run("submitter", func(t *testing.T) {
		page := newJSPage(`<html><body><form id="f" method="POST" action="/go">
			<input name="q" value="x">
			<button id="save" name="action" value="save">Save</button>
			<button id="other" name="action" value="other">Other</button>
		</form></body></html>`, `document.getElementById("f").requestSubmit(document.getElementById("save"));`)
		b := newTestSession(60, 10)
		b.Page = page
		ch := make(chan string, 1)
		b.LoadFn = func(_ context.Context, method, target string, body []byte, _ string) (*Page, error) {
			select {
			case ch <- method + " " + target + " " + string(body):
			default:
			}
			u := mustParse(t, "https://example.com/")
			return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
		}
		b.startJS(page)
		select {
		case got := <-ch:
			if !strings.HasPrefix(got, http.MethodPost+" https://example.com/go ") {
				t.Fatalf("request = %s", got)
			}
			vals, err := url.ParseQuery(got[strings.LastIndexByte(got, ' ')+1:])
			if err != nil {
				t.Fatal(err)
			}
			if vals.Get("action") != "save" || vals.Get("q") != "x" {
				t.Fatalf("body = %q", got)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("requestSubmit did not submit")
		}
	})

	t.Run("no submitter", func(t *testing.T) {
		page := newJSPage(`<html><body><form id="f" method="POST" action="/go">
			<input name="q" value="x">
			<button name="action" value="save">Save</button>
		</form></body></html>`, `document.getElementById("f").requestSubmit();`)
		b := newTestSession(60, 10)
		b.Page = page
		ch := make(chan string, 1)
		b.LoadFn = func(_ context.Context, _ string, _ string, body []byte, _ string) (*Page, error) {
			select {
			case ch <- string(body):
			default:
			}
			u := mustParse(t, "https://example.com/")
			return &Page{URL: u, Base: u, Root: ParseHTML("<html></html>")}, nil
		}
		b.startJS(page)
		select {
		case body := <-ch:
			vals, err := url.ParseQuery(body)
			if err != nil {
				t.Fatal(err)
			}
			if vals.Get("action") != "" || vals.Get("q") != "x" {
				t.Fatalf("body = %q", body)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("requestSubmit without a submitter did not submit")
		}
	})

	t.Run("invalid submitter", func(t *testing.T) {
		page := newJSPage(`<html><body><form id="f" action="/go">
			<input id="q" name="q" value="x">
			<button name="action" value="save">Save</button>
		</form></body></html>`, `
			try {
				document.getElementById("f").requestSubmit(document.getElementById("q"));
				document.body.setAttribute("data-error", "no");
			} catch (e) {
				document.body.setAttribute("data-error", "yes");
			}
		`)
		b := newTestSession(60, 10)
		b.startJS(page)
		if got := AttrValue(page.Root.FindFirst("body"), "data-error"); got != "yes" {
			t.Fatalf("invalid submitter error = %q, want yes", got)
		}
	})
}

func TestJSClassStyleAndInnerHTML(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var d = document.createElement("div");
		d.innerHTML = "<b>hi</b>";
		d.className = "one";
		d.classList.add("two");
		d.style.color = "red";
		document.body.appendChild(d);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	body := page.Root.FindFirst("body")
	d := body.FindFirst("div")
	if d == nil {
		t.Fatal("div was not appended")
	}
	if !strings.Contains(AttrValue(d, "class"), "two") {
		t.Errorf("class = %q", AttrValue(d, "class"))
	}
	if !strings.Contains(AttrValue(d, "style"), "color: red") {
		t.Errorf("style = %q", AttrValue(d, "style"))
	}
	if d.FindFirst("b") == nil {
		t.Error("innerHTML did not create <b>")
	}
	if got := d.FindFirst("b").TextContent(); got != "hi" {
		t.Errorf("innerHTML text = %q", got)
	}
}

func TestJSClassListToggleForce(t *testing.T) {
	page := newJSPage(`<html><body><div id="d">x</div></body></html>`, `
		var d = document.getElementById("d");
		d.classList.add("one");
		d.classList.toggle("one", true);
		d.classList.toggle("two", true);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	div := page.Root.FindFirst("div")
	if got := AttrValue(div, "class"); got != "one two" {
		t.Fatalf("class = %q, want %q", got, "one two")
	}
}

func TestJSClickHandlerPreventsDefault(t *testing.T) {
	page := newJSPage(`<html><body><a id="l" href="/next">go</a></body></html>`, `
		var link = document.getElementById("l");
		link.addEventListener("click", function (e) {
			e.preventDefault();
			link.textContent = "clicked";
		});
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	link := page.Root.FindFirst("a")
	if !b.JS.DispatchClick(link) {
		t.Fatal("click default was not prevented")
	}
	if got := link.TextContent(); got != "clicked" {
		t.Fatalf("link text = %q", got)
	}
}

func TestSelectChangeFiresJavaScript(t *testing.T) {
	page := newJSPage(`<html><body><select id="s" name="choice">
		<option value="one" selected>One</option><option value="two">Two</option>
	</select></body></html>`, `
		var sel = document.getElementById("s");
		sel.addEventListener("input", function () {
			document.title = "input:" + sel.value;
		});
		sel.addEventListener("change", function () {
			document.title = "change:" + sel.value;
		});
	`)
	b := newTestSession(40, 10)
	b.Page = page
	b.URL = page.URL
	b.startJS(page)
	b.rebuild()
	sel := page.Root.FindFirst("select")
	b.StepSingleSelect(sel, 1, b)
	if page.Title != "change:two" {
		t.Fatalf("title = %q, want change:two", page.Title)
	}
}

func TestClickContentRunsLivePageJavaScript(t *testing.T) {
	page := newJSPage(`<html><body><a id="l" href="/next">go</a></body></html>`, `
		var link = document.getElementById("l");
		link.addEventListener("click", function (e) {
			e.preventDefault();
			link.textContent = "clicked";
		});
	`)
	b := newTestSession(40, 10)
	b.Page = page
	b.URL = page.URL
	b.startJS(page)
	b.rebuild()
	link := page.Root.FindFirst("a")
	if len(b.Layout.Links) == 0 || len(b.Layout.Links[0].Rects) == 0 {
		t.Fatal("link has no click rectangle")
	}
	r := b.Layout.Links[0].Rects[0]
	b.clickContent(r.X, r.Y)
	if got := link.TextContent(); got != "clicked" {
		t.Fatalf("live page click handler did not run, text = %q", got)
	}
}

func TestJSListenerOnce(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var n = 0;
		document.addEventListener("tick", function () {
			n++;
			document.title = "n" + n;
		}, { once: true });
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	b.JS.FireDocumentEvent("tick")
	b.JS.FireDocumentEvent("tick")
	if page.Title != "n1" {
		t.Fatalf("title = %q, want n1", page.Title)
	}
}

func TestJSTimers(t *testing.T) {
	page := newJSPage(`<html><body><p id="out">before</p></body></html>`, `
		setTimeout(function () {
			document.getElementById("out").textContent = "timer";
		}, 10);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if b.JS.Tick(time.Now()) {
		t.Fatal("timer fired immediately")
	}
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("timer did not fire")
	}
	if got := page.Root.FindFirst("p").TextContent(); got != "timer" {
		t.Fatalf("text = %q", got)
	}
	if b.JS.TimerCount() != 0 {
		t.Error("one-shot timer was not removed")
	}
}

func TestJSTimersRunOnePerTick(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		setTimeout(function () { document.title = "one"; }, 10);
		setTimeout(function () { document.title = "two"; }, 10);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("first timer did not fire")
	}
	if page.Title != "one" {
		t.Fatalf("title after one tick = %q, want one", page.Title)
	}
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("second timer did not fire")
	}
	if page.Title != "two" {
		t.Fatalf("title after two ticks = %q, want two", page.Title)
	}
}

func TestJSLoadScriptsChunked(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		document.title = "one";
	`)
	page.Scripts = append(page.Scripts, Script{Code: `document.title = "two";`, Src: "second"})
	b := newTestSession(40, 10)
	b.sessionIn = make(chan protocol.Command)
	b.startJS(page)
	if page.Title != "test" {
		t.Fatalf("scripts ran synchronously: title = %q", page.Title)
	}
	if !b.RunJSTimers(b) {
		t.Fatal("first load script did not run")
	}
	if page.Title != "one" {
		t.Fatalf("title after first script = %q, want one", page.Title)
	}
	if !b.RunJSTimers(b) {
		t.Fatal("second load script did not run")
	}
	if page.Title != "two" {
		t.Fatalf("title after second script = %q, want two", page.Title)
	}
}

func TestJSLoadScriptsDeferredAfterInput(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `document.title = "load";`)
	b := newTestSession(40, 10)
	b.sessionIn = make(chan protocol.Command)
	b.startJS(page)
	b.lastUserInput = time.Now()
	if b.RunJSTimers(b) {
		t.Fatal("load script ran inside the input defer window")
	}
	if page.Title != "test" {
		t.Fatalf("title during defer = %q", page.Title)
	}
	b.lastUserInput = time.Time{}
	if !b.RunJSTimers(b) {
		t.Fatal("load script did not run after the defer window")
	}
	if page.Title != "load" {
		t.Fatalf("title after defer = %q, want load", page.Title)
	}
}

func TestJSTimersDeferredAfterInput(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		setTimeout(function () { document.title = "timer"; }, 0);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	b.lastUserInput = time.Now()
	if b.RunJSTimers(b) {
		t.Fatal("timer ran inside the input defer window")
	}
	if page.Title != "test" {
		t.Fatalf("title during defer = %q", page.Title)
	}
	b.lastUserInput = time.Time{}
	if !b.RunJSTimers(b) {
		t.Fatal("timer did not run after the defer window")
	}
	if page.Title != "timer" {
		t.Fatalf("title after defer = %q, want timer", page.Title)
	}
}

func TestNoscriptHiddenWhenJSEnabled(t *testing.T) {
	page := &Page{Root: ParseHTML(`<html><body><noscript>fallback</noscript><p>ok</p></body></html>`)}
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Root.FindFirst("noscript") != nil {
		t.Fatal("noscript should be removed when JS is enabled")
	}
	page2 := &Page{Root: ParseHTML(`<html><body><noscript>fallback</noscript></body></html>`)}
	b2 := newTestSession(40, 10)
	b2.NoJS = true
	b2.startJS(page2)
	if page2.Root.FindFirst("noscript") == nil {
		t.Fatal("noscript should remain visible with -no-js")
	}
}

func TestNoJSDisablesRuntime(t *testing.T) {
	page := newJSPage(`<html><body><p id="out">before</p></body></html>`,
		`document.getElementById("out").textContent = "after";`)
	b := newTestSession(40, 10)
	b.NoJS = true
	b.startJS(page)
	if b.JS != nil {
		t.Fatal("runtime created despite -no-js")
	}
	if got := page.Root.FindFirst("p").TextContent(); got != "before" {
		t.Fatalf("text = %q", got)
	}
}

func TestJSMemoryLimitDefault(t *testing.T) {
	b := newTestSession(40, 10)
	if want := jsHeapBudget(effectiveMemoryLimit()); b.JSMemLimit != want {
		t.Fatalf("jsMemLimit = %d, want %d", b.JSMemLimit, want)
	}
}

func TestJSMemoryLimitExceeded(t *testing.T) {
	b := newTestSession(40, 10)
	b.JSMemLimit = 1
	j := newJSRuntime(b, newJSPage(`<html><body></body></html>`, ""))
	_, err := j.RunCode("alloc", `var a = []; for (;;) { a.push(new Array(4096).fill("x")); }`)
	if err == nil || !strings.Contains(err.Error(), "memory limit exceeded") {
		t.Fatalf("err = %v, want memory limit exceeded", err)
	}
}

func TestJSMemoryLimitZeroDisables(t *testing.T) {
	b := newTestSession(40, 10)
	b.JSMemLimit = 0
	j := newJSRuntime(b, newJSPage(`<html><body></body></html>`, ""))
	_, err := j.RunCode("alloc", `var a = []; for (var i = 0; i < 1000; i++) { a.push(new Array(1024).fill(i)); }`)
	if err != nil {
		t.Fatalf("runCode with watchdog disabled: %v", err)
	}
}

func TestJSListenerOptionsWithoutOnce(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var n = 0;
		function bump() { n++; }
		document.addEventListener("tick", bump, { capture: true });
		document.dispatchEvent(new Event("tick"));
		document.title = "n" + n;
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "n1" {
		t.Fatalf("title = %q, want n1", page.Title)
	}
}

func TestJSCreateEvent(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var e = document.createEvent("Event");
		e.initEvent("foo", true, true);
		e.preventDefault();
		var d = document.createEvent("CustomEvent");
		d.initCustomEvent("bar", false, false, 42);
		var m = document.createEvent("MouseEvent");
		m.initMouseEvent("click", true, true, null, 0, 1, 2, 3, 4, false, false, false, false, 0, null);
		var t = document.createTextNode("x");
		document.title = [
			e.defaultPrevented ? "1" : "0",
			e instanceof Event ? "1" : "0",
			d.detail,
			m.clientX + ":" + m.clientY,
			t instanceof CharacterData ? "1" : "0"
		].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "1,1,42,3:4,1" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSDispatchEventBubbles(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var log = "";
		document.addEventListener("custom", function (e) { log += "d" + e.detail; });
		document.body.addEventListener("custom", function () { log += "b"; });
		var el = document.createElement("div");
		document.body.appendChild(el);
		el.addEventListener("custom", function () { log += "t"; });
		el.dispatchEvent(new CustomEvent("custom", { bubbles: true, detail: 3 }));
		el.dispatchEvent(new CustomEvent("custom", { bubbles: false, detail: 4 }));
		document.title = log;
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "tbd3t" {
		t.Fatalf("title = %q, want tbd3t", page.Title)
	}
}

func TestJSCanvasGetContext(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var c = document.createElement("canvas");
		var ctx = c.getContext("2d");
		var img = ctx.getImageData(0, 0, 2, 3);
		var missing = c.getContext("webgl");
		ctx.fillStyle = "red";
		ctx.fillRect(0, 0, 1, 1);
		document.title = [!!ctx, missing === null, img.width, img.height, img.data.length, c.width, ctx.fillStyle].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "true,true,2,3,24,300,red" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSMessageChannel(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var mc = new MessageChannel();
		mc.port2.onmessage = function (e) { document.title = "got" + e.data; };
		mc.port1.postMessage(7);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "got" && !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("message timer did not fire")
	}
	if page.Title != "got7" {
		t.Fatalf("title = %q, want got7", page.Title)
	}
}

func TestJSPerformanceTiming(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		document.title = typeof performance.timing.responseStart + ":" +
			typeof performance.navigation.type + ":" + performance.timing.responseStart;
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if !strings.HasPrefix(page.Title, "number:number:") {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSStyleFeatureDetection(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var s = document.documentElement.style;
		document.title = ["transition", "transform", "WebkitTransition", "WebkitTransform"].map(function (k) {
			return k + ":" + (k in s);
		}).join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "transition:true,transform:true,WebkitTransition:true,WebkitTransform:true" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSDocumentImplementation(t *testing.T) {
	page := newJSPage(`<html><body><p id="keep">x</p></body></html>`, `
		var d = document.implementation.createHTMLDocument("made");
		d.body.innerHTML = "<form></form><form></form>";
		var feature = document.implementation.hasFeature(
			"http://www.w3.org/TR/SVG11/feature#BasicStructure", "1.1");
		document.title = [
			feature,
			d.body.childNodes.length,
			d.documentElement.ownerDocument.defaultView === window,
			document.defaultView === window,
			d.title
		].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "true,2,true,true,made" {
		t.Fatalf("title = %q", page.Title)
	}
	if page.Root.FindFirst("p") == nil {
		t.Fatal("detached document mutated the page")
	}
}

func TestJSGetComputedStyle(t *testing.T) {
	page := newJSPage(`<html><body style="margin:8px;font-size:20px"><p id="p">x</p></body></html>`, `
		var el = document.getElementById("p");
		var s = document.defaultView.getComputedStyle(el);
		document.title = [
			typeof window.getComputedStyle,
			typeof s.getPropertyValue,
			s.display,
			s.getPropertyValue("display"),
			s.getPropertyValue("font-size"),
			s.fontSize,
			typeof s.marginTop,
			s.getPropertyValue("font-weight")
		].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if !strings.HasPrefix(page.Title, "function,function,block,block,") {
		t.Fatalf("title = %q", page.Title)
	}
	if !strings.HasSuffix(page.Title, ",400") {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSDOMCompatTier(t *testing.T) {
	page := newJSPage(`<html><body><p id="t">hello world</p></body></html>`, `
		var el = document.createElement("div");
		el.dataset.userId = "42";
		var read = el.dataset.userId;
		el.setAttribute("data-x", "y");
		var names = el.getAttributeNames().sort().join("|");
		el.toggleAttribute("hidden");
		var added = el.hasAttribute("hidden");
		el.toggleAttribute("hidden");
		var removed = !el.hasAttribute("hidden");
		document.body.appendChild(el);
		var s = document.createElement("span");
		el.insertAdjacentElement("beforebegin", s);
		var b = document.createElement("b");
		b.textContent = "t";
		el.insertAdjacentElement("beforeend", b);
		var html = el.outerHTML;
		var pos = el.compareDocumentPosition(s);
		el.appendChild(document.createTextNode("a"));
		el.appendChild(document.createTextNode("b"));
		el.normalize();
		var kids = el.childNodes.length;
		document.title = [
			read, names, added, removed, pos,
			html.indexOf("<b>t</b>") >= 0, kids,
			el.getClientRects().length
		].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "42,data-user-id|data-x,true,true,2,true,2,1" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSTreeWalkerAndRange(t *testing.T) {
	page := newJSPage(`<html><body><p id="t">hello world</p></body></html>`, `
		var root = document.createElement("div");
		root.innerHTML = "<p>a</p><span>b</span>";
		document.body.appendChild(root);
		var names = [];
		var w = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT);
		var n;
		while ((n = w.nextNode())) names.push(n.tagName);
		var names2 = [];
		var it = document.createNodeIterator(root, NodeFilter.SHOW_ELEMENT);
		while ((n = it.nextNode())) names2.push(n.tagName);
		var r = document.createRange();
		r.selectNodeContents(document.getElementById("t"));
		var sel = document.getSelection();
		sel.removeAllRanges();
		sel.addRange(r);
		document.title = [
			names.join("|"), names2.join("|"),
			r.toString(), sel.rangeCount, sel.isCollapsed, sel.toString()
		].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "P|SPAN,DIV|P|SPAN,hello world,1,false,hello world" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSTextCryptoAndClone(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var enc = new TextEncoder();
		var dec = new TextDecoder();
		var bytes = enc.encode("héllo");
		var back = dec.decode(bytes);
		var arr = new Uint8Array(4);
		crypto.getRandomValues(arr);
		var uuid = crypto.randomUUID();
		var src = { a: 1, b: [1, 2] };
		src.self = src;
		var c = structuredClone(src);
		var distinct = !crypto.getRandomValues(new Uint8Array(4)).every(function (v, i) { return v === arr[i]; });
		document.title = [
			back, bytes.length, uuid.length, c.a, c.b[1], c.self === c, distinct
		].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "héllo,6,36,1,2,true,true" && page.Title != "héllo,6,36,1,2,true,false" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSNativeLengthCaps(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var cryptoThrew = false;
		try { crypto.getRandomValues({length: 1e12}); } catch (e) { cryptoThrew = true; }

		var decodeLen = new TextDecoder().decode({length: 1e12}).length;
		var headerCount = new Headers({length: 1e12}).keys().length;

		var imageThrew = false;
		try { new ImageData(1e9, 1e9); } catch (e) { imageThrew = true; }

		var canvasThrew = false;
		try {
			document.createElement("canvas").getContext("2d").createImageData(1e9, 1e9);
		} catch (e) { canvasThrew = true; }

		var deepThrew = false;
		var root = {}, p = root;
		for (var i = 0; i < 100; i++) { p.next = {}; p = p.next; }
		try { structuredClone(root); } catch (e) { deepThrew = true; }

		document.title = [cryptoThrew, decodeLen, headerCount, imageThrew, canvasThrew, deepThrew].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "true,0,0,true,true,true" {
		t.Fatalf("native length cap title = %q", page.Title)
	}
}

func TestJSBase64(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var enc = btoa("hello");
		var dec = atob(enc);
		var bin = "";
		for (var i = 0; i < 256; i++) bin += String.fromCharCode(i);
		var round = atob(btoa(bin)) === bin;
		var forgiving = atob(" aGVs\nbG8 ") + "," + atob("aGVsbG8");
		var thrown = false;
		try { btoa("\u0100"); } catch (e) { thrown = true; }
		document.title = [enc, dec, round, forgiving, thrown].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "aGVsbG8=,hello,true,hello,hello,true"
	if page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestJSAbortController(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var ac = new AbortController();
		var fired = "";
		ac.signal.addEventListener("abort", function (e) { fired = e.type; });
		var before = ac.signal.aborted;
		ac.abort();
		document.title = [before, ac.signal.aborted, fired, ac.signal.reason.name].join(",");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "false,true,abort,AbortError" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSFetchAborted(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var ac = new AbortController();
		ac.abort();
		fetch("/never", { signal: ac.signal }).then(
			function () { document.title = "resolved"; },
			function (e) { document.title = "rejected:" + e.name; }
		);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "rejected:AbortError" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSBlobFileReaderFormData(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var blob = new Blob(["hi"], { type: "text/plain" });
		var fd = new FormData();
		fd.append("a", "1");
		fd.append("b", "2");
		fd.set("a", "3");
		var entries = [];
		fd.forEach(function (v, k) { entries.push(k + "=" + v); });
		var url = URL.createObjectURL(blob);
		var fr = new FileReader();
		fr.onload = function () {
			document.title = [
				blob.size, blob.type, fd.get("a"), fd.getAll("a").length,
				fd.has("b"), entries.join("|"),
				url.indexOf("blob:mob3/") === 0, fr.result,
				blob.slice(0, 1).size
			].join(",");
		};
		fr.readAsText(blob);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	b.JS.Tick(time.Now().Add(time.Second))
	if page.Title != "2,text/plain,3,1,true,a=3|b=2,true,hi,1" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSFocusAndMicrotask(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var input = document.createElement("input");
		document.body.appendChild(input);
		input.focus();
		var focused = document.activeElement === input;
		input.blur();
		var blurred = document.activeElement !== input;
		queueMicrotask(function () { document.title = [focused, blurred].join(","); });
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	b.JS.Tick(time.Now().Add(time.Second))
	if page.Title != "true,true" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestJSRequestLog(t *testing.T) {
	loader := newTestLoader()
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "text/plain")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("ok")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch("/f");
		var x = new XMLHttpRequest();
		x.open("GET", "/x");
		x.send();
	`)
	b := newTestSession(40, 10)
	b.setLoader(loader)
	b.startJS(page)
	records := loader.RequestSnapshot()
	kinds := map[string]bool{}
	for _, r := range records {
		if r.Done && r.Status == 200 {
			kinds[r.Kind] = true
		}
	}
	if !kinds["fetch"] || !kinds["xhr"] {
		t.Fatalf("request log = %+v", records)
	}
}

func TestExternalScriptCollected(t *testing.T) {
	files := map[string]string{
		"https://fixture.test/page.html": `<html><body><p id="out">before</p><script src="app.js"></script></body></html>`,
		"https://fixture.test/app.js":    `document.getElementById("out").textContent = "external";`,
	}
	loader := newTestLoader()
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, ok := files[req.URL.String()]
		if !ok {
			return nil, errors.New("unexpected request " + req.URL.String())
		}
		h := make(http.Header)
		if strings.HasSuffix(req.URL.Path, ".js") {
			h.Set("Content-Type", "text/javascript")
		} else {
			h.Set("Content-Type", "text/html")
		}
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader(body)), Request: req,
		}, nil
	})})
	page, err := loader.Load("https://fixture.test/page.html", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Scripts) != 1 {
		t.Fatalf("scripts = %d", len(page.Scripts))
	}
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "external" {
		t.Fatalf("text = %q", got)
	}
}

func TestPlatformStubs(t *testing.T) {
	page := newJSPage(`<html><head><title>t</title></head><body>
<div id="wrap" class="box"><p class="c" name="x">one</p><p class="c">two</p>
<a id="lnk" href="/a">link</a><iframe id="f"></iframe></div>
</body></html>`, ``)
	b := newTestSession(60, 20)
	b.startJS(page)
	if b.JS == nil {
		t.Fatal("runtime not created")
	}
	j := b.JS
	check := func(expr, want string) {
		t.Helper()
		v, err := j.RunCode("stub check", expr)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if got := v.String(); got != want {
			t.Fatalf("%s = %q, want %q", expr, got, want)
		}
	}

	check(`String(location)`, "https://example.com/")
	check(`new URL(location).origin`, "https://example.com")
	check(`typeof IntersectionObserver`, "function")
	check(`typeof ResizeObserver`, "function")
	check(`typeof PerformanceObserver`, "function")
	check(`typeof NodeList`, "function")
	check(`typeof HTMLCollection`, "function")
	check(`typeof EventTarget`, "function")
	check(`typeof CSS`, "object")
	check(`typeof CSS.escape`, "function")
	check(`CSS.escape("a b")`, `a\ b`)
	check(`typeof customElements.define`, "function")
	check(`typeof Path2D`, "function")
	check(`typeof ReadableStream`, "function")
	check(`typeof Worker`, "function")
	check(`typeof Element.prototype.animate`, "function")
	check(`typeof Element.prototype.matches`, "function")
	check(`Element.prototype.matches.call(document.querySelector("p"), "p")`, "true")
	check(`Element.prototype.closest.call(document.querySelector("p"), "div") !== null`, "true")
	check(`Element.prototype.msMatchesSelector === Element.prototype.matches`, "true")
	check(`document.body.dataset instanceof DOMStringMap`, "true")
	check(`document.getElementsByName("x").length`, "1")
	check(`document.getElementById("wrap").getElementsByClassName("c").length`, "2")
	check(`document.forms.length`, "0")
	check(`document.images.length`, "0")
	check(`document.links.length`, "1")
	check(`document.getElementById("wrap").style.getPropertyPriority("color")`, "")
	check(`document.querySelector("p").attributes.length`, "2")
	check(`document.querySelector("p").attributes[0].name`, "class")
	check(`document.querySelector("p").attributes.getNamedItem("name").value`, "x")
	check(`document.querySelector("p").attributes.name.value`, "x")
	check(`document.querySelector("p").attributes.class.value`, "c")
	check(`(function () { var p = document.querySelector("p"); p.setAttribute("onsubmit", "t"); return p.attributes.onsubmit ? p.attributes.onsubmit.name : "missing"; })()`, "onsubmit")
	check(`(function () { var p = document.querySelector("p"); p.attributes.removeNamedItem("name"); return p.getAttribute("name"); })()`, "null")
	check(`document.querySelector("p").getAttribute("missing") === null`, "true")
	check(`new URLSearchParams("b=2&a=1").size`, "2")
	check(`new URLSearchParams("b=2&a=1").entries().length`, "2")
	check(`Array.from(new URLSearchParams("b=2&a=1")).map(function (p) { return p[0]; }).join(",")`, "a,b")
	check(`(function () { var p = new URLSearchParams("b=2&a=1"); p.sort(); return p.toString(); })()`, "a=1&b=2")
	check(`document.getElementById("f").contentDocument !== null`, "true")
	check(`document.getElementById("f").contentWindow.document === document.getElementById("f").contentDocument`, "true")
	check(`document.getElementById("f").contentDocument.body !== document.body`, "true")

	check(`document.getElementById("lnk").tabIndex`, "0")
	check(`document.getElementById("wrap").tabIndex`, "-1")
	check(`(function () { var d = document.createElement("div"); d.hidden = true; return d.hasAttribute("hidden") + ":" + d.hidden; })()`, "true:true")
	check(`(function () { var d = document.createElement("div"); d.title = "t"; d.lang = "fr"; d.dir = "rtl"; return [d.getAttribute("title"), d.getAttribute("lang"), d.getAttribute("dir")].join(","); })()`, "t,fr,rtl")
	check(`(function () { var d = document.createElement("div"); d.contentEditable = "true"; return d.contentEditable + ":" + d.isContentEditable; })()`, "true:true")
	check(`document.getElementById("lnk").hasAttributes()`, "true")
	check(`document.getElementById("lnk").getAttributeNode("href").value`, "/a")
	check(`document.getElementById("lnk").isSameNode(document.getElementById("lnk"))`, "true")
	check(`document.getElementById("lnk").isEqualNode(document.getElementById("lnk"))`, "true")
	check(`document.getElementById("lnk").baseURI`, "https://example.com/")
	check(`document.getElementById("lnk").nodeValue`, "null")
	check(`document.getElementById("lnk").shadowRoot`, "null")
	check(`document.getElementById("lnk").clientTop + ":" + document.getElementById("lnk").clientLeft`, "0:0")
	check(`document.getElementById("lnk").checkVisibility()`, "true")
	check(`document.characterSet + ":" + document.contentType`, "UTF-8:text/html")
	check(`document.adoptedStyleSheets.length`, "0")
	check(`document.embeds.length + ":" + document.plugins.length`, "0:0")
	check(`document.designMode`, "off")
	check(`document.fullscreenEnabled`, "true")
	check(`typeof document.elementFromPoint`, "function")
	check(`document.querySelector("p").requestFullscreen() !== null`, "true")
	check(`document.exitFullscreen() !== null`, "true")
	check(`document.startViewTransition(function () {}).finished instanceof Promise`, "true")
	check(`document.getElementById("wrap").classList instanceof DOMTokenList`, "true")
	check(`document.getElementById("wrap").style instanceof CSSStyleDeclaration`, "true")
	check(`window.matchMedia("(min-width:1px)") instanceof MediaQueryList`, "true")
	check(`window.scrollY`, "0")
	check(`window.origin`, "https://example.com")
	check(`window.isSecureContext`, "true")
	check(`window.outerWidth === window.innerWidth`, "true")
	check(`navigator.sendBeacon("/x", "data")`, "true")
	check(`new DragEvent("dragstart", { bubbles: true }).type`, "dragstart")
	check(`(function () { var d = new DataTransfer(); d.setData("text/plain", "hi"); return d.getData("text/plain") + ":" + d.types.length; })()`, "hi:1")
	check(`(function () { var d = new DOMParser().parseFromString("<p class=x>hi</p>", "text/html"); return d.querySelector("p").textContent; })()`, "hi")
	check(`(function () { var d = document.createElement("div"); d.textContent = "x"; return new XMLSerializer().serializeToString(d); })()`, "<div>x</div>")

	// A ReadableStream reader consumes queued chunks.
	check(`(function () {
		var s = new ReadableStream({ start: function (c) { c.enqueue("a"); c.close(); } });
		var r = s.getReader(), out = [];
		r.read().then(function (x) { out.push(x.value); return r.read(); }).then(function (x) { out.push(String(x.done)); window.__stream = out.join(":"); });
		return "started";
	})()`, "started")
	for i := 0; i < 10 && j.VM().Get("__stream") == nil; i++ {
		j.Tick(time.Now().Add(time.Second))
	}
	if v := j.VM().Get("__stream"); v == nil || v.String() != "a:true" {
		t.Fatalf("ReadableStream result = %v", v)
	}

	// A read that outruns the producer stays pending until a chunk arrives.
	check(`(function () {
		var c, s = new ReadableStream({ start: function (x) { c = x; } });
		var r = s.getReader();
		r.read().then(function (x) { window.__late = x.value; });
		setTimeout(function () { c.enqueue("late"); }, 0);
		return "started";
	})()`, "started")
	for i := 0; i < 10 && j.VM().Get("__late") == nil; i++ {
		j.Tick(time.Now().Add(time.Second))
	}
	if v := j.VM().Get("__late"); v == nil || v.String() != "late" {
		t.Fatalf("pending ReadableStream read = %v", v)
	}

	// IntersectionObserver reports one synthetic intersecting entry.
	_, err := j.RunCode("observer", `window.__seen = 0; new IntersectionObserver(function (entries) { window.__seen = entries.length; }).observe(document.body);`)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	j.Tick(time.Now().Add(time.Second))
	if v := j.VM().Get("__seen"); v == nil || v.String() != "1" {
		t.Fatalf("IntersectionObserver entries = %v", v)
	}
}

func TestJSFetchRequestObjectWithoutURL(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		fetch({ method: "GET" }).then(
			function () { document.title = "resolved"; },
			function (e) { document.title = "rejected:" + e.name; }
		);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "rejected:TypeError" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestWindowScrollAliases(t *testing.T) {
	page := newJSPage(`<html><body><p>x</p></body></html>`, ``)
	b := newTestSession(40, 10)
	b.startJS(page)
	b.Layout = &Layout{Height: 100}
	if _, err := b.JS.RunCode("scroll", `window.scrollTo(0, 32); window.scrollBy(0, 16);`); err != nil {
		t.Fatal(err)
	}
	if b.Scroll != 3 {
		t.Fatalf("scroll row = %d, want 3", b.Scroll)
	}
	v, err := b.JS.RunCode("scrollY", `String(window.scrollY) + ":" + String(window.pageYOffset)`)
	if err != nil {
		t.Fatal(err)
	}
	if v.String() != "48:48" {
		t.Fatalf("scroll aliases = %q", v.String())
	}
}

func TestElementMetricsReadInlineStyle(t *testing.T) {
	page := newJSPage(`<html><body><div id="d" style="width:320px;height:100px"></div></body></html>`, ``)
	b := newTestSession(80, 24)
	b.Page = page
	b.URL = page.URL
	b.startJS(page)
	if b.JS == nil {
		t.Fatal("no JS runtime")
	}
	v, err := b.JS.VM().RunString(`(function(){var d=document.getElementById("d");return d.offsetWidth+","+d.offsetHeight+","+Math.round(d.getBoundingClientRect().width)})()`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "320,100,320" {
		t.Fatalf("metrics = %q, want 320,100,320", got)
	}
}

func TestJSConsoleKeepsErrorStack(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`,
		`try { console.error("i18n init failed", new Error("boom")); } catch (e) {}`)
	b := newTestSession(40, 10)
	b.Page = page
	b.startJS(page)
	if len(b.jsLog) != 1 {
		t.Fatalf("log = %v", b.jsLog)
	}
	log := b.jsLog[0]
	if !strings.Contains(log, "i18n init failed") || !strings.Contains(log, "boom") {
		t.Fatalf("log = %q", log)
	}
	if !strings.Contains(log, "at ") {
		t.Fatalf("console log dropped the error stack: %q", log)
	}
}

func TestDocumentBaseURIUsesBaseElement(t *testing.T) {
	// A page opened at "#/" must still expose the <base> the server declared,
	// without the fragment, so script-built API URLs do not become ".../#/api".
	u, _ := url.Parse("https://example.com/#/files")
	base, _ := url.Parse("https://example.com/")
	doc := ParseHTML(`<html><head><base href="/"></head><body></body></html>`)
	page := &Page{URL: u, Base: base, Root: doc, Title: "test",
		Scripts: []Script{{Code: `
			document.title = document.baseURI + "|" + new URL("api/i18n", document.baseURI).href;
		`, Src: "inline script"}}}
	b := newTestSession(40, 10)
	b.Page = page
	b.startJS(page)
	want := "https://example.com/|https://example.com/api/i18n"
	if page.Title != want {
		t.Fatalf("baseURI resolution = %q, want %q", page.Title, want)
	}
}

func TestGetBoundingClientRectUsesLayoutFragments(t *testing.T) {
	u, _ := url.Parse("https://example.com/")
	doc := ParseHTML(`<html><body><div id="box">hello</div></body></html>`)
	page := &Page{URL: u, Base: u, Root: doc, Title: "test",
		Scripts: []Script{{Code: `
			var r = document.getElementById("box").getBoundingClientRect();
			document.title = [r.width > 0, r.height > 0, r.left >= 0, r.top >= 0].join(",");
		`, Src: "inline script"}}}
	b := newTestSession(60, 20)
	b.Page = page
	b.rebuild()
	b.startJS(page)
	if page.Title != "true,true,true,true" {
		t.Fatalf("rect = %q, want a non-empty viewport rect", page.Title)
	}
}

func TestScriptCreatedElementGetsStyleAndMinWidth(t *testing.T) {
	u, _ := url.Parse("https://example.com/")
	doc := ParseHTML(`<html><head><style>.menu { position: fixed; min-width: 11rem; }</style></head>` +
		`<body><p>text</p></body></html>`)
	page := &Page{URL: u, Base: u, Root: doc, Author: ParseStylesheet(`.menu { position: fixed; min-width: 11rem; }`),
		Title: "test",
		Scripts: []Script{{Code: `
			var d = document.createElement("div");
			d.className = "menu";
			document.body.append(d);
			document.title = getComputedStyle(d).position + "|" + d.offsetWidth;
		`, Src: "inline script"}}}
	b := newTestSession(60, 20)
	b.Page = page
	b.rebuild()
	b.startJS(page)
	// 11rem at 16px is 176px; a fixed box must not be guessed as a full-width
	// block, or menus centre themselves against the page corner.
	if page.Title != "fixed|176" {
		t.Fatalf("script-created style/width = %q, want fixed|176", page.Title)
	}
}

func TestProgrammaticFileInputClickShowsUploadNotice(t *testing.T) {
	page := newJSPage(`<html><body><input id="pick" type="file"></body></html>`,
		`document.getElementById("pick").click();`)
	b := newTestSession(40, 10)
	b.Page = page
	b.startJS(page)
	if b.notice == nil || !strings.Contains(b.notice.title, "Upload") {
		t.Fatalf("file input click left no upload notice: %+v", b.notice)
	}
	if !strings.Contains(b.status, "Upload not supported") {
		t.Fatalf("status = %q, want an upload warning", b.status)
	}
}

func TestStopPropagationKeepsSiblingListeners(t *testing.T) {
	page := newJSPage(`<html><body><div id="anc"><button id="b">x</button></div></body></html>`,
		`var log = [];
		 document.getElementById("b").addEventListener("click", function (e) {
			log.push("first");
			e.stopPropagation();
		 });
		 document.getElementById("b").addEventListener("click", function () { log.push("second"); });
		 document.getElementById("anc").addEventListener("click", function () { log.push("ancestor"); });
		 document.getElementById("b").click();
		 document.title = log.join(",");`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "first,second" {
		t.Fatalf("listener log = %q, want first,second (ancestor suppressed)", page.Title)
	}
}

func TestNativeEventComposedPath(t *testing.T) {
	page := newJSPage(`<html><body><div id="anc"><button id="b">x</button></div></body></html>`,
		`document.getElementById("b").addEventListener("click", function (e) {
			var p = e.composedPath();
			document.title = p[0].id + ":" + p.includes(document) + ":" + (p.length >= 4);
		 });
		 document.getElementById("b").click();`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "b:true:true" {
		t.Fatalf("composedPath = %q, want b:true:true", page.Title)
	}
}

func TestStopImmediatePropagationSkipsSiblingListeners(t *testing.T) {
	page := newJSPage(`<html><body><button id="b">x</button></body></html>`,
		`var log = [];
		 document.getElementById("b").addEventListener("click", function (e) {
			log.push("first");
			e.stopImmediatePropagation();
		 });
		 document.getElementById("b").addEventListener("click", function () { log.push("second"); });
		 document.getElementById("b").click();
		 document.title = log.join(",");`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if page.Title != "first" {
		t.Fatalf("listener log = %q, want only first", page.Title)
	}
}

// TestScriptInjectedStyleApplies checks the full path: a page script adds a
// <style> element, the next rebuild collects it, and the layout uses it.
func TestScriptInjectedStyleApplies(t *testing.T) {
	root := ParseHTML(`<html><head><style>body{margin:0}</style></head>` +
		`<body><div id="x">BOX</div></body></html>`)
	u := mustParse(t, "https://example.com/")
	page := &Page{
		URL: u, Base: u, Root: root, Author: ParseStylesheet(`body{margin:0}`),
		Scripts: []Script{{Src: "inline", Code: `var s=document.createElement('style');
			s.textContent='#x{padding-left:40px}';
			document.head.appendChild(s);`}},
	}
	b := newTestSession(40, 10)
	b.Page = page
	b.URL = u
	b.startJS(page)
	b.rebuild()
	for i := range b.Layout.Frags {
		if f := &b.Layout.Frags[i]; f.Kind == FragText && f.Text == "BOX" {
			if f.X != 5 {
				t.Fatalf("BOX at X=%d, want 5 after the script-injected rule", f.X)
			}
			return
		}
	}
	t.Fatal("BOX text not found")
}

func TestJSScriptInnerHTMLIsRawText(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		var s = document.createElement("script");
		s.innerHTML = "for (var r = 0; r < n; r++) { total += r; }";
		var d = document.createElement("div");
		d.innerHTML = "<b>bold</b>";
		document.getElementById("out").textContent =
			s.textContent + "|" + d.querySelector("b").textContent;
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	want := "for (var r = 0; r < n; r++) { total += r; }|bold"
	if got := page.Root.FindFirst("p").TextContent(); got != want {
		t.Fatalf("innerHTML = %q, want %q (log: %s)", got, want, strings.Join(b.jsLog, "; "))
	}
}

func TestJSFetchNoCORSReturnsOpaque(t *testing.T) {
	loader := newTestLoader()
	calls := 0
	gotOrigin := ""
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		gotOrigin = req.Header.Get("Origin")
		return &http.Response{
			StatusCode: 204, Status: "204 No Content", Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("ignored")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch("https://other.example/ping", {mode: "no-cors"})
			.then(function (r) {
				return r.text().then(function (text) {
					document.title = [r.type, r.status, r.ok, r.url, r.headers.get("X-Test") || "", text].join("|");
				});
			})
			.catch(function (e) { document.title = "error:" + e; });
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if calls != 1 {
		t.Fatalf("no-cors fetch made %d requests, want 1", calls)
	}
	if gotOrigin != "" {
		t.Fatalf("no-cors request sent Origin %q", gotOrigin)
	}
	if want := "opaque|0|false|||"; page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestJSFetchRequestObjectNoCORS(t *testing.T) {
	loader := newTestLoader()
	calls := 0
	testSetHTTPClient(loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("ignored")), Request: req,
		}, nil
	})})
	page := newJSPage(`<html><body></body></html>`, `
		fetch(new Request("https://other.example/ping", {mode: "no-cors"}))
			.then(function (r) { document.title = r.type + "|" + r.status; })
			.catch(function (e) { document.title = "error:" + e; });
	`)
	b := newTestSession(40, 10)
	b.loader = loader
	b.startJS(page)
	if calls != 1 {
		t.Fatalf("request-object no-cors fetch made %d requests, want 1", calls)
	}
	if want := "opaque|0"; page.Title != want {
		t.Fatalf("title = %q, want %q", page.Title, want)
	}
}

func TestWindowOpenNeedsUserActivation(t *testing.T) {
	page := newJSPage(`<html><body><button id="go" onclick="window.open('/from-click')">go</button></body></html>`, "")
	b := newTestSession(80, 24)
	sink := &openTabSink{}
	b.sessionOut = sink
	b.Page = page
	b.startJS(page)

	v, err := b.JS.RunCode("blocked", `window.open("/blocked") === null`)
	if err != nil || !v.ToBoolean() {
		t.Fatalf("unactivated window.open = %v, %v", v, err)
	}
	if sink.url != "" {
		t.Fatalf("blocked popup opened %q", sink.url)
	}

	btn := page.Root.FindFirst("button")
	if btn == nil {
		t.Fatal("button missing")
	}
	b.JS.DispatchClick(btn)
	if sink.url != "https://example.com/from-click" || !sink.foreground {
		t.Fatalf("click popup = %q foreground=%v", sink.url, sink.foreground)
	}

	// One gesture opens one tab.
	v, err = b.JS.RunCode("again", `window.open("/again") === null`)
	if err != nil || !v.ToBoolean() {
		t.Fatalf("second unactivated window.open = %v, %v", v, err)
	}
	if sink.url != "https://example.com/from-click" {
		t.Fatalf("second popup replaced the first: %q", sink.url)
	}
}

func TestWindowOpenReturnsLiveStub(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, "")
	b := newTestSession(80, 24)
	sink := &openTabSink{}
	b.sessionOut = sink
	b.Page = page
	b.startJS(page)
	b.JS.NoteUserActivation()
	v, err := b.JS.RunCode("open", `(function(){var w = window.open("/next"); return w !== null && w.closed === false && w.location.href;})()`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "https://example.com/next" {
		t.Fatalf("window.open result = %q", got)
	}
	if sink.url != "https://example.com/next" || !sink.foreground {
		t.Fatalf("opened %q foreground=%v", sink.url, sink.foreground)
	}
}

func TestWindowOpenTargets(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, "")
	b := newTestSession(80, 24)
	sink := &openTabSink{}
	b.sessionOut = sink
	b.Page = page
	b.startJS(page)

	b.JS.NoteUserActivation()
	v, err := b.JS.RunCode("self", `window.open("/same", "_self") === window`)
	if err != nil || !v.ToBoolean() {
		t.Fatalf("window.open _self = %v, %v", v, err)
	}
	if got := b.JS.PendingNav(); got != "https://example.com/same" {
		t.Fatalf("_self navigation = %q", got)
	}
	if sink.url != "" {
		t.Fatalf("_self opened a tab: %q", sink.url)
	}

	for _, raw := range []string{"javascript:alert(1)", "about:home", "data:text/html,x"} {
		b.JS.NoteUserActivation()
		v, err := b.JS.RunCode("bad", `window.open("`+raw+`") === null`)
		if err != nil || !v.ToBoolean() {
			t.Fatalf("%s accepted: %v, %v", raw, v, err)
		}
	}
	if sink.url != "" {
		t.Fatalf("unsafe target opened %q", sink.url)
	}

	b.JS.NoteUserActivation()
	v, err = b.JS.RunCode("blank", `window.open("about:blank") !== null`)
	if err != nil || !v.ToBoolean() {
		t.Fatalf("about:blank = %v, %v", v, err)
	}
	if sink.url != "about:blank" {
		t.Fatalf("about:blank opened %q", sink.url)
	}
}

func TestAnchorTargetReflectsAttribute(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var a = document.createElement("a");
		a.target = "_blank";
		globalThis.targetAttr = a.getAttribute("target");
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("targetAttr"); v == nil || v.String() != "_blank" {
		t.Fatalf("anchor target = %v", v)
	}
}

func TestAttributesShrinkOnRemoveAttributeNode(t *testing.T) {
	page := newJSPage(`<html><body><div id="d" class="a" title="b"></div></body></html>`, `
		var d = document.getElementById("d");
		var attrs = d.attributes;
		globalThis.before = attrs.length;
		var loops = 0;
		while (attrs.length && loops < 10) {
			d.removeAttributeNode(attrs[0]);
			loops++;
		}
		globalThis.after = attrs.length;
		globalThis.nodeAfter = d.attributes.length;
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("before"); v == nil || v.ToInteger() == 0 {
		t.Fatal("test element has no attributes")
	}
	if v := b.JS.VM().Get("after"); v == nil || v.ToInteger() != 0 {
		t.Fatalf("attributes array length = %v", v)
	}
	if v := b.JS.VM().Get("nodeAfter"); v == nil || v.ToInteger() != 0 {
		t.Fatalf("element attributes = %v", v)
	}
}

func TestWindowOpenSelfNeedsNoUserActivation(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, "")
	b := newTestSession(80, 24)
	sink := &openTabSink{}
	b.sessionOut = sink
	b.Page = page
	b.startJS(page)

	v, err := b.JS.RunCode("self", `window.open("/same", "_self") === window`)
	if err != nil || !v.ToBoolean() {
		t.Fatalf("window.open _self = %v, %v", v, err)
	}
	if got := b.JS.PendingNav(); got != "https://example.com/same" {
		t.Fatalf("_self navigation = %q", got)
	}
	if sink.url != "" {
		t.Fatalf("_self opened a tab: %q", sink.url)
	}
}

func TestCSSSupportsReflectsEngine(t *testing.T) {
	page := newJSPage(`<html><body><p>x</p></body></html>`, ``)
	b := newTestSession(40, 10)
	b.startJS(page)
	if b.JS == nil {
		t.Fatal("runtime not created")
	}
	check := func(expr, want string) {
		t.Helper()
		v, err := b.JS.RunCode("supports check", expr)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if got := v.String(); got != want {
			t.Fatalf("%s = %q, want %q", expr, got, want)
		}
	}
	check(`CSS.supports("display", "grid")`, "true")
	check(`CSS.supports("display: grid")`, "true")
	check(`CSS.supports("hyphens", "auto")`, "false")
	check(`CSS.supports("(display: grid) and (not (hyphens: auto))")`, "true")
	check(`CSS.supports("selector(a:hover)")`, "true")
	check(`CSS.supports("--brand", "red")`, "true")
}

func TestRightClickDispatchesContextMenu(t *testing.T) {
	page := newJSPage(`<html><body><p>body</p></body></html>`, `
		globalThis.got = "none";
		document.addEventListener("contextmenu", function (e) {
			globalThis.got = e.button + ":" + e.clientX + ":" + e.shiftKey;
			e.preventDefault();
		});
	`)
	b := newTestSession(40, 10)
	b.Page = page
	b.URL = page.URL
	b.startJS(page)
	b.rebuild()
	top, _ := b.viewport()
	b.HandleMouse(MouseEvent{Button: MouseButtonRight, X: 3, Y: top + 2, Press: true})
	v, err := b.JS.RunCode("contextmenu", `String(globalThis.got)`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "2:16:false" {
		t.Fatalf("contextmenu = %q, want button 2 at client x 16", got)
	}
	// Shift is not an override: the page sees a modified contextmenu.
	b.HandleMouse(MouseEvent{Button: MouseButtonRight, Shift: true, X: 3, Y: top + 2, Press: true})
	v, err = b.JS.RunCode("contextmenu shift", `String(globalThis.got)`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "2:16:true" {
		t.Fatalf("shift+right-click did not reach the page: %q", got)
	}
	// Ctrl+right-click is the primary browser override and must stay off the page.
	b.HandleMouse(MouseEvent{Button: MouseButtonRight, Ctrl: true, X: 3, Y: top + 2, Press: true})
	v, err = b.JS.RunCode("contextmenu ctrl", `String(globalThis.got)`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "2:16:true" {
		t.Fatalf("ctrl+right-click reached the page: %q", got)
	}
}

func TestJSSVGPathElementConstructor(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		var kind = typeof SVGPathElement;
		SVGPathElement.prototype.testSegment = function () { return "seg"; };
		var path = document.createElementNS("http://www.w3.org/2000/svg", "path");
		document.getElementById("out").textContent = [
			kind,
			path instanceof SVGPathElement,
			path instanceof SVGElement,
			path.testSegment()
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "function:true:true:seg" {
		t.Fatalf("SVGPathElement surface = %q", got)
	}
}

func TestJSWindowConstructor(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		document.getElementById("out").textContent = [
			typeof Window,
			window instanceof Window,
			globalThis instanceof Window
		].join(":");
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	if got := page.Root.FindFirst("p").TextContent(); got != "function:true:true" {
		t.Fatalf("Window surface = %q", got)
	}
}
