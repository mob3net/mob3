package engine

import "testing"

func TestJSAttachShadow(t *testing.T) {
	page := newJSPage(`<html><body><div id="host"></div><div id="closed"></div><p id="out"></p></body></html>`, `
		var host = document.getElementById("host");
		var root = host.attachShadow({ mode: "open" });
		var child = document.createElement("span");
		child.id = "inside";
		child.textContent = "inside";
		root.appendChild(child);
		var closedHost = document.getElementById("closed");
		var closed = closedHost.attachShadow({ mode: "closed" });
		document.getElementById("out").textContent = [
			host.shadowRoot === root,
			host.shadowRoot.childNodes.length,
			host.shadowRoot.childNodes[0].textContent,
			closedHost.shadowRoot === null,
			closed === null ? "null" : "root",
			typeof root.querySelector,
			document.getElementById("inside") === null
		].join(":");
	`)
	b := newTestSession(40, 12)
	b.startJS(page)
	want := "true:1:inside:true:root:function:true"
	if got := page.Root.FindFirst("p").TextContent(); got != want {
		t.Fatalf("attachShadow = %q, want %q (log: %v)", got, want, b.jsLog)
	}
}
