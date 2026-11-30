package engine

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func insertedText(t *testing.T, b *Session, id string) string {
	t.Helper()
	if b.JS == nil {
		t.Fatal("runtime not created")
	}
	v, err := b.JS.RunCode("read", `document.getElementById("`+id+`").textContent`)
	if err != nil {
		t.Fatalf("read #%s: %v", id, err)
	}
	return v.String()
}

func TestInsertedInlineScriptRuns(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		var s = document.createElement("script");
		s.id = "dyn";
		s.textContent = 'globalThis.currentIsScript = document.currentScript === document.getElementById("dyn"); document.getElementById("out").textContent = "inserted";';
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("currentIsScript"); v == nil || !v.ToBoolean() {
		t.Fatalf("document.currentScript = %v", v)
	}
	if got := insertedText(t, b, "out"); got != "inserted" {
		t.Fatalf("text = %q", got)
	}
}

func TestInsertedInlineModuleRuns(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var s = document.createElement("script");
		s.type = "module";
		s.textContent = "globalThis.dynamicModule = 42;";
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("dynamicModule"); v == nil || v.ToInteger() != 42 {
		t.Fatalf("module result = %v", v)
	}
}

func TestInsertedScriptTypeReflectsAttribute(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var s = document.createElement("script");
		s.type = "module";
		globalThis.typeAttr = s.getAttribute("type");
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("typeAttr"); v == nil || v.String() != "module" {
		t.Fatalf("type attribute = %v", v)
	}
}

func TestDetachedInsertedScriptWaitsForDocument(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		var s = document.createElement("script");
		s.textContent = 'document.getElementById("out").textContent = "ran";';
		var held = document.createElement("div");
		held.appendChild(s);
		window.__detachedRan = document.getElementById("out").textContent;
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("__detachedRan"); v == nil || v.String() != "" {
		t.Fatalf("detached script ran: %v", v)
	}
	if got := insertedText(t, b, "out"); got != "ran" {
		t.Fatalf("text = %q", got)
	}
}

func TestInsertedExternalScriptRuns(t *testing.T) {
	page := newJSPage(`<html><body><p id="out"></p></body></html>`, `
		var s = document.createElement("script");
		s.src = "/dynamic.js";
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body := `document.getElementById("out").textContent = "external";`
		h := make(http.Header)
		h.Set("Content-Type", "text/javascript")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader(body)), Request: req,
		}, nil
	})})
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("external script task did not run")
	}
	if got := insertedText(t, b, "out"); got != "external" {
		t.Fatalf("text = %q", got)
	}
}

func TestInsertedScriptCap(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var s = document.createElement("script");
		s.textContent = "globalThis.overCap = 1;";
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if v := b.JS.VM().Get("overCap"); v == nil || v.ToInteger() != 1 {
		t.Fatal("setup script did not run")
	}
	b.JS.dynScripts = jsMaxScripts
	page2 := newJSPage(`<html><body></body></html>`, `
		var s = document.createElement("script");
		s.textContent = "globalThis.blockedByCap = 1;";
		document.body.appendChild(s);
	`)
	b.JS.StartPage(page2)
	if v := b.JS.VM().Get("blockedByCap"); v != nil && v.ToInteger() != 0 {
		t.Fatal("script ran past the per-page cap")
	}
}
