package engine

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDocumentWriteInlineScriptRunsBeforeNextParserScript(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		document.write('<script>globalThis.order = (globalThis.order || "") + "written";<\/script>');
		globalThis.order = (globalThis.order || "") + "writer";
	`)
	page.Scripts = append(page.Scripts, Script{Code: `globalThis.order += "parser";`, Src: "second"})
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("order"); v == nil || v.String() != "writerwrittenparser" {
		t.Fatalf("order = %v, want writerwrittenparser", v)
	}
}

func TestDocumentWriteExternalScriptRunsBeforeNextParserScript(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		document.write('<script src="/written.js"><\/script>');
		globalThis.order = (globalThis.order || "") + "writer";
	`)
	page.Scripts = append(page.Scripts, Script{Code: `globalThis.order += "parser";`, Src: "second"})
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "text/javascript")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader(`globalThis.order += "external";`)), Request: req,
		}, nil
	})})
	b.startJS(page)
	if v := b.JS.VM().Get("order"); v == nil || v.String() != "writerexternalparser" {
		t.Fatalf("order = %v, want writerexternalparser", v)
	}
}

func TestDocumentWriteHTMLOnlyKeepsDocument(t *testing.T) {
	page := newJSPage(`<html><body><p id="old">old</p></body></html>`, `
		document.write('<p id="wrote">hi</p>');
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v, err := b.JS.RunCode("read", `document.getElementById("wrote").textContent`); err != nil || v.String() != "hi" {
		t.Fatalf("written node = %v, err %v", v, err)
	}
	if v, err := b.JS.RunCode("read", `document.getElementById("old").textContent`); err != nil || v.String() != "old" {
		t.Fatalf("old node = %v, err %v", v, err)
	}
}

func TestDocumentWriteAfterLoadReopensThenAppends(t *testing.T) {
	page := newJSPage(`<html><body><p id="old">old</p></body></html>`, ``)
	b := newTestSession(80, 24)
	b.startJS(page)
	if _, err := b.JS.RunCode("write", `document.write('<p id="new">new</p>')`); err != nil {
		t.Fatal(err)
	}
	if v, err := b.JS.RunCode("old", `document.getElementById("old")`); err != nil || !isNullish(v) {
		t.Fatalf("old node = %v, want null", v)
	}
	if v, err := b.JS.RunCode("new", `document.getElementById("new").textContent`); err != nil || v.String() != "new" {
		t.Fatalf("new node = %v, err %v", v, err)
	}
	if v, err := b.JS.RunCode("tree", `document.body && document.documentElement ? "ok" : "missing"`); err != nil || v.String() != "ok" {
		t.Fatalf("document tree = %v, err %v", v, err)
	}
	if _, err := b.JS.RunCode("write2", `document.write('<p id="second">second</p>')`); err != nil {
		t.Fatal(err)
	}
	if v, err := b.JS.RunCode("new2", `document.getElementById("new").textContent`); err != nil || v.String() != "new" {
		t.Fatalf("second write reset the document: %v, err %v", v, err)
	}
	if _, err := b.JS.RunCode("close", `document.close()`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.JS.RunCode("write3", `document.write('<p id="third">third</p>')`); err != nil {
		t.Fatal(err)
	}
	if v, err := b.JS.RunCode("second", `document.getElementById("second")`); err != nil || !isNullish(v) {
		t.Fatalf("write after close did not reopen: %v", v)
	}
	if v, err := b.JS.RunCode("third", `document.getElementById("third").textContent`); err != nil || v.String() != "third" {
		t.Fatalf("third node = %v, err %v", v, err)
	}
}

func TestDocumentWriteExternalFailureContinues(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		document.write('<script src="/bad.js" onerror="globalThis.writeError = true"><\/script>');
		globalThis.order = (globalThis.order || "") + "writer";
	`)
	page.Scripts = append(page.Scripts, Script{Code: `globalThis.order += "parser";`, Src: "second"})
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 500, Status: "500 Internal Server Error", Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("")), Request: req,
		}, nil
	})})
	b.startJS(page)
	if v := b.JS.VM().Get("order"); v == nil || v.String() != "writerparser" {
		t.Fatalf("order = %v, want writerparser", v)
	}
	if v := b.JS.VM().Get("writeError"); v == nil || !v.ToBoolean() {
		t.Fatalf("writeError = %v, want true", v)
	}
}

func isNullish(v interface{ String() string }) bool {
	if v == nil {
		return true
	}
	s := v.String()
	return s == "null" || s == "undefined"
}
