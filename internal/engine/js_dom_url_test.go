package engine

import "testing"

func TestJSDOMURLAttributesResolveAgainstBase(t *testing.T) {
	page := newJSPage(`<html><head>
<link id="css" href="/assets/site.css">
<script id="js" src="/_next/chunk.js"></script>
</head><body>
<a id="a" href="docs/page?q=1">link</a>
<img id="img" src="../pics/p.png">
<p id="out"></p>
</body></html>`, `
		var out = [];
		out.push(document.getElementById("a").href);
		out.push(document.getElementById("css").href);
		out.push(document.getElementById("js").src);
		out.push(document.getElementById("img").src);
		out.push(document.getElementById("a").getAttribute("href"));
		out.push(document.getElementById("img").getAttribute("src"));
		document.getElementById("out").textContent = out.join("|");
	`)
	b := newTestSession(60, 12)
	b.startJS(page)
	want := "https://example.com/docs/page?q=1" +
		"|https://example.com/assets/site.css" +
		"|https://example.com/_next/chunk.js" +
		"|https://example.com/pics/p.png" +
		"|docs/page?q=1" +
		"|../pics/p.png"
	if got := page.Root.FindFirst("p").TextContent(); got != want {
		t.Fatalf("URL properties = %q, want %q (log: %v)", got, want, b.jsLog)
	}
}
