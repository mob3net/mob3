package engine

import (
	"fmt"
	"net/url"
	"strings"
)

// appPageCSSFor builds the shared stylesheet for MOB3's own pages: help,
// history, the blocked page and the error pages. It gives them one centered
// reading column, heading scale, table, secondary-text and warning style.
func appPageCSSFor(p enginePalette) string {
	return fmt.Sprintf(`html, body { background: %s; color: %s; }
body { max-width: 900px; margin: 8px auto; }
a { color: %s; }
h1 { font-size: 32px; margin-bottom: 4px; }
h2 { margin: 16px 0 4px; }
table { border-collapse: collapse; margin: 12px 0; border-color: %s; }
th, td { padding: 5px 10px; text-align: left; border-bottom: 1px solid %s; vertical-align: top; }
th { color: %s; }
.muted { color: %s; }
.warn { background: %s; border: 1px solid %s; padding: 8px; color: %s; }
pre, code { background: %s; color: %s; }
input, select, textarea, button { border: 1px solid %s; background: %s; color: %s; }
`,
		hexColor(p.PageBG), hexColor(p.PageFG), hexColor(p.LinkFG),
		hexColor(p.Border), hexColor(p.Border), hexColor(p.MutedFG), hexColor(p.MutedFG),
		hexColor(p.WarnBG), hexColor(p.WarnBorder), hexColor(p.WarnFG),
		hexColor(p.CodeBG), hexColor(p.MutedFG),
		hexColor(p.FormBorder), hexColor(p.FormBG), hexColor(p.FormFG))
}

// AppPageCSS is the fixed stylesheet for MOB3's own pages. Built-in pages do
// not follow the user theme; page-specific rules are appended by AppPageHTML.
var AppPageCSS = appPageCSSFor(defaultEnginePalette)

// blankPageHTML keeps about:blank on the fixed built-in page palette.
func blankPageHTML() string {
	return fmt.Sprintf(`<html><head><style>html, body { background: %s; color: %s; }</style></head><body class="builtin-page"></body></html>`,
		hexColor(defaultEnginePalette.PageBG), hexColor(defaultEnginePalette.PageFG))
}

// AppPageHTML wraps body markup in the shell shared by the built-in pages.
// extraCSS is appended to AppPageCSS for page-specific rules. title and body
// are inserted as given; callers escape anything derived from a page or URL.
func AppPageHTML(title, extraCSS, body string) string {
	title, body = uiASCII(title), uiASCII(body)
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><head><title>")
	b.WriteString(EscapeHTML(title))
	b.WriteString("</title>\n<style>\n")
	b.WriteString(AppPageCSS)
	b.WriteString(extraCSS)
	b.WriteString("</style></head><body class=\"builtin-page\">\n")
	b.WriteString(body)
	b.WriteString("\n</body></html>")
	return b.String()
}

// CannotDisplayPageHTML renders the page shown for a response MOB3 cannot
// render, such as an image, an archive or a binary file.
func CannotDisplayPageHTML(mediaType string, u *url.URL) string {
	raw := ""
	if u != nil {
		raw = u.String()
	}
	title := strings.TrimSpace("Cannot display " + mediaType)
	body := `<h1>` + EscapeHTML(title) + `</h1>
<p>The browser only renders HTML pages. The URL was:</p><pre>` + EscapeHTML(raw) + `</pre>`
	return AppPageHTML(title, "", body)
}

// LoadErrorPageHTML renders the placeholder shown when navigation fails before
// any page could be applied.
func LoadErrorPageHTML(message string) string {
	return AppPageHTML("Error", "",
		`<h1>Could not load page</h1><p>`+EscapeHTML(message)+`</p>`)
}

// ApplyPageStyles copies a generated page's <style> element into the page's
// author rules. Pages built outside the loader (the load-error placeholder)
// use it; loader-built pages collect their styles through CollectStylesheets,
// which also handles linked sheets.
func ApplyPageStyles(root *Node, page *Page) {
	if root == nil || page == nil {
		return
	}
	if style := root.FindFirst("style"); style != nil {
		page.Author = ParseStylesheet(style.TextContent())
	}
}
