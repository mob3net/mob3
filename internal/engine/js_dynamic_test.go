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

func TestInsertedInlineScriptFiresLoad(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var s = document.createElement("script");
		s.onload = function() {
			globalThis.loadFired = true;
			globalThis.stateAtLoad = s.readyState;
		};
		s.onerror = function() { globalThis.errorFired = true; };
		s.textContent = "globalThis.inlineRan = true;";
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	vm := b.JS.VM()
	for name, want := range map[string]bool{"inlineRan": true, "loadFired": true} {
		if v := vm.Get(name); v == nil || v.ToBoolean() != want {
			t.Fatalf("%s = %v, want %v", name, v, want)
		}
	}
	if v := vm.Get("errorFired"); v != nil && v.ToBoolean() {
		t.Fatal("inline script fired error")
	}
	if v := vm.Get("stateAtLoad"); v == nil || v.String() != "loaded" {
		t.Fatalf("readyState at load = %v", v)
	}
}

func TestInsertedExternalScriptFiresLoad(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var s = document.createElement("script");
		s.src = "/dynamic.js";
		s.onload = function() {
			globalThis.loadFired = true;
			globalThis.sawGlobal = globalThis.extRan === true;
			globalThis.stateAtLoad = s.readyState;
		};
		s.onerror = function() { globalThis.errorFired = true; };
		document.body.appendChild(s);
		globalThis.stateAfterAppend = s.readyState;
	`)
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body := `globalThis.extRan = true;`
		h := make(http.Header)
		h.Set("Content-Type", "text/javascript")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader(body)), Request: req,
		}, nil
	})})
	b.startJS(page)
	vm := b.JS.VM()
	if v := vm.Get("stateAfterAppend"); v == nil || v.String() != "loading" {
		t.Fatalf("readyState after append = %v", v)
	}
	if v := vm.Get("extRan"); v != nil && v.ToBoolean() {
		t.Fatal("external script ran before its task")
	}
	if d, ok := b.JS.NextTimerDelay(); !ok || d != 0 {
		t.Fatalf("NextTimerDelay = %v, %v; want 0, true", d, ok)
	}
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("external script task did not run")
	}
	for name, want := range map[string]bool{"extRan": true, "loadFired": true, "sawGlobal": true} {
		if v := vm.Get(name); v == nil || v.ToBoolean() != want {
			t.Fatalf("%s = %v, want %v", name, v, want)
		}
	}
	if v := vm.Get("errorFired"); v != nil && v.ToBoolean() {
		t.Fatal("external script fired error after success")
	}
	if v := vm.Get("stateAtLoad"); v == nil || v.String() != "loaded" {
		t.Fatalf("readyState at load = %v", v)
	}
}

func TestInsertedExternalScriptFailureFiresError(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var s = document.createElement("script");
		s.src = "/missing.js";
		s.onload = function() { globalThis.loadFired = true; };
		s.onerror = function() { globalThis.errorFired = true; };
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 500, Status: "500 Internal Server Error", Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("")), Request: req,
		}, nil
	})})
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("external script task did not run")
	}
	vm := b.JS.VM()
	if v := vm.Get("errorFired"); v == nil || !v.ToBoolean() {
		t.Fatalf("errorFired = %v, want true", v)
	}
	if v := vm.Get("loadFired"); v != nil && v.ToBoolean() {
		t.Fatal("failed script fired load")
	}
}

func TestInsertedExternalScriptsKeepOrder(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var a = document.createElement("script");
		a.src = "/a.js";
		document.body.appendChild(a);
		var b = document.createElement("script");
		b.src = "/b.js";
		document.body.appendChild(b);
	`)
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		name := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/"), ".js")
		body := `globalThis.order = (globalThis.order || "") + "` + name + `";`
		h := make(http.Header)
		h.Set("Content-Type", "text/javascript")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader(body)), Request: req,
		}, nil
	})})
	b.startJS(page)
	for i := 0; i < 2; i++ {
		if !b.JS.Tick(time.Now().Add(time.Second)) {
			t.Fatalf("queued script %d did not run", i)
		}
	}
	if v := b.JS.VM().Get("order"); v == nil || v.String() != "ab" {
		t.Fatalf("order = %v, want ab", v)
	}
}

func TestInsertedBlobScriptRuns(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var blob = new Blob(["globalThis.blobRan = true;"], { type: "text/javascript" });
		var s = document.createElement("script");
		s.src = URL.createObjectURL(blob);
		s.onload = function() { globalThis.blobLoad = true; };
		s.onerror = function() { globalThis.blobError = true; };
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("blob script task did not run")
	}
	vm := b.JS.VM()
	for name, want := range map[string]bool{"blobRan": true, "blobLoad": true} {
		if v := vm.Get(name); v == nil || v.ToBoolean() != want {
			t.Fatalf("%s = %v, want %v", name, v, want)
		}
	}
	if v := vm.Get("blobError"); v != nil && v.ToBoolean() {
		t.Fatal("blob script fired error")
	}
}

func TestInsertedBlobModuleRuns(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var blob = new Blob(["globalThis.blobModule = 7;"], { type: "text/javascript" });
		var s = document.createElement("script");
		s.type = "module";
		s.src = URL.createObjectURL(blob);
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("blob module task did not run")
	}
	if v := b.JS.VM().Get("blobModule"); v == nil || v.ToInteger() != 7 {
		t.Fatalf("blobModule = %v, want 7", v)
	}
}

func TestInsertedTypelessBlobScriptRuns(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var blob = new Blob(["globalThis.typelessBlob = true;"]);
		var s = document.createElement("script");
		s.src = URL.createObjectURL(blob);
		s.onerror = function() { globalThis.typelessError = true; };
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("blob script task did not run")
	}
	vm := b.JS.VM()
	if v := vm.Get("typelessBlob"); v == nil || !v.ToBoolean() {
		t.Fatalf("typelessBlob = %v, want true", v)
	}
	if v := vm.Get("typelessError"); v != nil && v.ToBoolean() {
		t.Fatal("typeless classic blob fired error")
	}
}

func TestInsertedRevokedBlobScriptFails(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var url = URL.createObjectURL(new Blob(["globalThis.revokedRan = true;"], { type: "text/javascript" }));
		URL.revokeObjectURL(url);
		var s = document.createElement("script");
		s.src = url;
		s.onload = function() { globalThis.revokedLoad = true; };
		s.onerror = function() { globalThis.revokedError = true; };
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("revoked blob script task did not run")
	}
	vm := b.JS.VM()
	if v := vm.Get("revokedRan"); v != nil && v.ToBoolean() {
		t.Fatal("revoked blob script ran")
	}
	if v := vm.Get("revokedError"); v == nil || !v.ToBoolean() {
		t.Fatalf("revokedError = %v, want true", v)
	}
	if v := vm.Get("revokedLoad"); v != nil && v.ToBoolean() {
		t.Fatal("revoked blob script fired load")
	}
}

func TestInsertedTypelessBlobModuleFails(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var blob = new Blob(["globalThis.typelessModule = 1;"]);
		var s = document.createElement("script");
		s.type = "module";
		s.src = URL.createObjectURL(blob);
		s.onload = function() { globalThis.typelessModuleLoad = true; };
		s.onerror = function() { globalThis.typelessModuleError = true; };
		document.body.appendChild(s);
	`)
	b := newTestSession(80, 24)
	b.startJS(page)
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("blob module task did not run")
	}
	vm := b.JS.VM()
	if v := vm.Get("typelessModule"); v != nil && v.ToBoolean() {
		t.Fatal("typeless blob module ran")
	}
	if v := vm.Get("typelessModuleError"); v == nil || !v.ToBoolean() {
		t.Fatalf("typelessModuleError = %v, want true", v)
	}
	if v := vm.Get("typelessModuleLoad"); v != nil && v.ToBoolean() {
		t.Fatal("typeless blob module fired load")
	}
}
