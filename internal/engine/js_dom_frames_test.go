package engine

import (
	"testing"
	"time"
)

func TestJSIframeLoadEvent(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		var f = document.createElement("iframe");
		f.src = "/frame.html";
		window.__loaded = 0;
		f.addEventListener("load", function () { window.__loaded = 1; });
		document.body.appendChild(f);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	for i := 0; i < 10; i++ {
		if v := b.JS.VM().Get("__loaded"); v != nil && v.String() == "1" {
			break
		}
		b.JS.Tick(time.Now().Add(time.Second))
	}
	if got := b.JS.VM().Get("__loaded"); got == nil || got.String() != "1" {
		t.Fatalf("iframe load handler = %v, want 1 (logs %v)", got, b.jsLog)
	}
}

func TestJSIframeLoadDoesNotBubble(t *testing.T) {
	page := newJSPage(`<html><body></body></html>`, `
		window.__docLoad = 0;
		document.addEventListener("load", function () { window.__docLoad++; }, true);
		var f = document.createElement("iframe");
		f.src = "/frame.html";
		f.addEventListener("load", function () { window.__frameLoad = 1; });
		document.body.appendChild(f);
	`)
	b := newTestSession(40, 10)
	b.startJS(page)
	for i := 0; i < 10 && b.JS.VM().Get("__frameLoad") == nil; i++ {
		b.JS.Tick(time.Now().Add(time.Second))
	}
	if got := b.JS.VM().Get("__frameLoad"); got == nil || got.String() != "1" {
		t.Fatalf("frame load handler = %v, want 1", got)
	}
	if got := b.JS.VM().Get("__docLoad"); got != nil && got.String() != "0" {
		t.Fatalf("frame load bubbled to document: %v", got)
	}
}
