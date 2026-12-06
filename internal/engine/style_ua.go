package engine

import (
	"fmt"

	"github.com/mob3net/mob3/v7/internal/theme"
)

// uaStylesheetFor returns the UA stylesheet for one engine palette. The
// template is rendered at startup and again when a theme changes.
func uaStylesheetFor(p enginePalette) string {
	return fmt.Sprintf(`
html { display:block; color:%s; font-size:16px; line-height:1; }
body { display:block; margin:8px; padding:0; color:%s; }
head, script, style, title, meta, link, base, template, param, source, track { display:none; }
[hidden] { display:none; }
div, p, h1, h2, h3, h4, h5, h6, ul, ol, li, dl, dt, dd, blockquote, pre,
table, thead, tbody, tfoot, tr, td, th, form, fieldset, legend, figure,
figcaption, header, footer, nav, main, section, article, aside, address,
hr, center, details, summary, hgroup, search { display:block; }
dialog { display:none; }
dialog[open] { display:block; }
p { margin:8px 0; }
h1 { font-size:32px; font-weight:bold; margin:8px 0; }
h2 { font-size:24px; font-weight:bold; margin:8px 0; }
h3 { font-size:19px; font-weight:bold; margin:8px 0 4px; }
h4, h5, h6 { font-size:16px; font-weight:bold; margin:8px 0 4px; }
b, strong, th { font-weight:bold; }
i, em, cite, var, q { font-style:italic; }
u, ins { text-decoration:underline; }
s, del, strike { text-decoration:line-through; }
a { display:inline; color:%s; text-decoration:underline; }
pre, code, kbd, samp, tt { font-family:monospace; }
pre { white-space:pre; margin:8px 0; padding:4px; background:%s; }
code { background:%s; }
blockquote { margin:8px 12px; border-left:3px solid %s; padding-left:8px; color:%s; }
ul, ol { margin:8px 0; padding-left:20px; }
ul { list-style-type:disc; }
ol { list-style-type:decimal; }
li { display:list-item; margin:2px 0; }
hr { display:block; border-top:1px solid %s; margin:8px 0; height:0; }
table { display:table; margin:4px 0; border-color:%s; }
thead, tbody, tfoot { display:block; }
tr { display:table-row; }
td, th { display:table-cell; padding:2px 4px; vertical-align:middle; }
th { text-align:center; background:%s; }
caption { display:block; font-weight:bold; text-align:center; }
img { display:inline-block; }
input, select, textarea, button { display:inline-block; border:1px solid %s; padding:0 1px; background:%s; color:%s; }
small { font-size:12px; }
big { font-size:20px; }
sub, sup { font-size:12px; }
center { text-align:center; }
center > * { margin-left:auto; margin-right:auto; }
`,
		hexColor(p.PageFG),
		hexColor(p.PageFG),
		hexColor(p.LinkFG),
		hexColor(p.CodeBG),
		hexColor(p.CodeBG),
		hexColor(p.Border),
		hexColor(p.MutedFG),
		hexColor(p.Border),
		hexColor(p.Border),
		hexColor(p.TableHeaderBG),
		hexColor(p.FormBorder),
		hexColor(p.FormBG),
		hexColor(p.FormFG),
	)
}

// uaRules is parsed once; rebuilding layout must not re-parse the UA sheet.
var uaRules = ParseStylesheet(uaStylesheetFor(enginePaletteFrom(theme.Default().Engine)))
