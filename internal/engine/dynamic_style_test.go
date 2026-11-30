package engine

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestInsertedStylesheetLoadsAndFiresLoad(t *testing.T) {
	page := newJSPage(`<html><head></head><body><p>hi</p></body></html>`, `
		globalThis.loaded = false;
		var link = document.createElement("link");
		link.rel = "stylesheet";
		link.href = "/dyn.css";
		link.addEventListener("load", function () { globalThis.loaded = true; });
		document.head.appendChild(link);
	`)
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "text/css")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("body{color:red}")), Request: req,
		}, nil
	})})
	b.Page = page
	b.startJS(page)
	if len(page.Author) == 0 {
		t.Fatal("dynamic stylesheet rules were not added")
	}
	if v := b.JS.VM().Get("loaded"); v != nil && v.ToBoolean() {
		t.Fatal("load fired before the listener could attach")
	}
	if !b.JS.Tick(time.Now().Add(time.Second)) {
		t.Fatal("load timer did not fire")
	}
	if v := b.JS.VM().Get("loaded"); v == nil || !v.ToBoolean() {
		t.Fatal("load event was not dispatched")
	}
}

func TestDetachedInsertedStylesheetWaitsForDocument(t *testing.T) {
	page := newJSPage(`<html><head></head><body></body></html>`, `
		var link = document.createElement("link");
		link.rel = "stylesheet";
		link.href = "/dyn.css";
		var held = document.createElement("div");
		held.appendChild(link);
		document.body.appendChild(link);
	`)
	b := newTestSession(80, 24)
	testSetHTTPClient(b.loader, &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "text/css")
		return &http.Response{
			StatusCode: 200, Status: "200 OK", Header: h,
			Body: io.NopCloser(strings.NewReader("p{margin:0}")), Request: req,
		}, nil
	})})
	b.Page = page
	b.startJS(page)
	if len(page.Author) == 0 {
		t.Fatal("connected stylesheet did not load")
	}
}
