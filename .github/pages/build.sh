#!/usr/bin/env bash
# Build the GitHub Pages site from README.md and docs/*.md.
#
# Usage: .github/pages/build.sh [output-directory]
#
# Each page is converted to GitHub-flavored HTML with the pinned `marked`
# release and wrapped in the styled template next to this script. Relative
# .md links are rewritten to .html so the same Markdown works on GitHub and on
# the site.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
out="${1:-"$root/_site"}"
template="$root/.github/pages/template.html"

if ! command -v npx >/dev/null 2>&1; then
  echo "npx (Node.js) is required to build the Pages site." >&2
  exit 1
fi

mkdir -p "$out/docs"

render_page() {
  local src="$1" dst="$2" title="$3" description="$4" canonical="$5" relroot="$6"
  local layout_start="$7" sidebar="$8" layout_end="$9" body_class="${10:-}"
  local body
  body="$(mktemp)"
  npx --yes marked@15.0.12 --gfm "$src" >"$body"
  node - "$template" "$body" "$dst" "$title" "$description" "$canonical" "$relroot" \
    "$layout_start" "$sidebar" "$layout_end" "$body_class" <<'NODE'
const fs = require("fs");
const [
  templatePath, bodyPath, outputPath, title, description, canonical, root,
  layoutStart, sidebar, layoutEnd, bodyClass,
] = process.argv.slice(2);
const template = fs.readFileSync(templatePath, "utf8");
let body = fs.readFileSync(bodyPath, "utf8");

const SITE = "https://mob3.net/";
const isDocs = bodyClass === "docs-page";
const fullTitle =
  isDocs && !title.includes("MOB3") ? `${title} — MOB3 documentation` : title;
const ogType = isDocs ? "article" : "website";
const docsPath = isDocs ? canonical.replace(/^https:\/\/mob3\.net\/docs\/(.+)\.html$/, "$1") : "";
const editUrl = docsPath
  ? `https://github.com/mob3net/mob3/edit/main/docs/${docsPath}.md`
  : "";
const editHtml = editUrl
  ? `<p class="edit-page"><a href="${editUrl}">Edit this page on GitHub</a></p>`
  : "";

// Structured data: the landing page describes the software itself, docs pages
// describe one article inside the site.
const ogImage = "https://mob3.net/assets/og-image.png";
let graph;
if (isDocs) {
  const items = [
    { "@type": "ListItem", position: 1, name: "Home", item: SITE },
    { "@type": "ListItem", position: 2, name: "Documentation", item: `${SITE}docs/index.html` },
  ];
  if (canonical !== `${SITE}docs/index.html`) {
    items.push({ "@type": "ListItem", position: 3, name: title, item: canonical });
  }
  graph = [
    { "@type": "BreadcrumbList", itemListElement: items },
    {
      "@type": "TechArticle",
      headline: title,
      description,
      url: canonical,
      mainEntityOfPage: canonical,
      inLanguage: "en",
      image: ogImage,
      isPartOf: { "@type": "WebSite", "@id": `${SITE}#website` },
      publisher: { "@type": "Organization", name: "MOB³", url: SITE },
      author: { "@type": "Person", name: "Milos Stojanovic" },
    },
  ];
} else {
  graph = [
    {
      "@type": "WebSite",
      "@id": `${SITE}#website`,
      url: SITE,
      name: "MOB³",
      description,
      inLanguage: "en",
    },
    {
      "@type": "SoftwareApplication",
      name: "MOB³",
      applicationCategory: "DeveloperApplication",
      applicationSubCategory: "Web browser",
      operatingSystem: "Linux, macOS",
      description,
      url: SITE,
      image: ogImage,
      downloadUrl: "https://github.com/mob3net/mob3/releases/latest",
      codeRepository: "https://github.com/mob3net/mob3",
      license: "https://www.gnu.org/licenses/agpl-3.0.html",
      isAccessibleForFree: true,
      offers: { "@type": "Offer", price: "0", priceCurrency: "USD" },
      sameAs: ["https://github.com/mob3net/mob3"],
      author: { "@type": "Person", name: "Milos Stojanovic" },
    },
  ];
}
const jsonLd = JSON.stringify({ "@context": "https://schema.org", "@graph": graph }).replace(
  /</g,
  "\\u003c",
);

// Keep Markdown links working on both GitHub (.md) and Pages (.html).
body = body.replace(/href="([^"]+)"/g, (match, href) => {
  if (/^(?:[a-z][a-z0-9+.-]*:|\/\/|#)/i.test(href)) return match;
  const hash = href.indexOf("#");
  const path = hash < 0 ? href : href.slice(0, hash);
  const suffix = hash < 0 ? "" : href.slice(hash);
  if (!path.endsWith(".md")) return match;
  const target =
    path === "README.md" || path.endsWith("/README.md")
      ? path.slice(0, -"README.md".length) + "index.html"
      : path.slice(0, -3) + ".html";
  return `href="${target}${suffix}"`;
});

const toc = [];
const seen = new Map();
body = body.replace(/<h2>([\s\S]*?)<\/h2>/g, (match, inner) => {
  const text = inner.replace(/<[^>]*>/g, "").replace(/\s+/g, " ").trim();
  let id = text.toLowerCase()
    .replace(/&[a-z]+;/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
  if (!id) id = "section";
  const n = (seen.get(id) || 0) + 1;
  seen.set(id, n);
  if (n > 1) id += "-" + n;
  toc.push({ id, text });
  return `<h2 id="${id}">${inner}</h2>`;
});
const tocHtml = toc.length
  ? `<nav class="toc" aria-label="On this page"><p class="toc-title">On this page</p><ul>` +
    toc.map((t) => `<li><a href="#${t.id}">${t.text}</a></li>`).join("") +
    `</ul></nav>`
  : "";

const values = {
  "{{TITLE}}": fullTitle,
  "{{OG_TITLE}}": title,
  "{{DESCRIPTION}}": description,
  "{{CANONICAL}}": canonical,
  "{{OG_TYPE}}": ogType,
  "{{JSONLD}}": jsonLd,
  "{{ROOT}}": root,
  "{{BODY_CLASS}}": bodyClass,
  "{{LAYOUT_START}}": layoutStart,
  "{{SIDEBAR}}": sidebar,
  "{{LAYOUT_END}}": layoutEnd,
  "{{TOC}}": tocHtml,
  "{{EDIT}}": editHtml,
  "{{CONTENT}}": body,
};
let html = template;
for (const [key, value] of Object.entries(values)) {
  html = html.split(key).join(value);
}
if (html.includes("{{")) throw new Error("unreplaced template placeholder");
fs.writeFileSync(outputPath, html);
NODE
  rm -f "$body"
}

read_title() {
  local src="$1" fallback="$2" title
  title="$(grep -m1 '^# ' "$src" | sed 's/^# //' || true)"
  if [ -z "$title" ]; then title="$fallback"; fi
  printf '%s' "$title"
}

html_escape() {
  sed 's/&/\&amp;/g; s/</\&lt;/g; s/>/\&gt;/g; s/"/\&quot;/g'
}

# Per-page descriptions for search snippets and social cards. Pages without an
# entry fall back to their first prose paragraph.
page_description() {
  local src="$1" title="$2" name text
  name="$(basename "$src" .md)"
  case "$name" in
    README) text="MOB³ is a small terminal web browser written in Go. It renders HTML, a practical CSS subset and images in 24-bit color." ;;
    index) text="MOB³ documentation: install it, every command-line flag, keyboard and mouse keys, MCP automation, architecture, security, site support and development." ;;
    use-cases) text="Who MOB³ is for: terminal users, developers checking how a page renders, and AI agents driving a headless browser over MCP." ;;
    architecture) text="How MOB3 is built: per-tab engine processes, the protocol boundary, rendering and JavaScript, memory-only networking, and the design tradeoffs." ;;
    install) text="Install MOB³ from a release archive, the Docker image ghcr.io/mob3net/mob3, or a source build of the static Go binary." ;;
    cli) text="Every MOB³ command-line flag with its default and limits, including -graphics, -mcp, -dump, -png, -no-js and -layout-budget." ;;
    keys) text="MOB³ keyboard and mouse reference: vim-style scrolling, link focus, the URL prompt, find, reader mode, dark mode and text selection." ;;
    themes) text="Customise MOB³ with a JSON theme: the full colour token reference, start-page art, limits, editor workflow and compatibility rules." ;;
    gallery) text="Ready-to-paste MOB³ themes: Catppuccin Latte, Dracula, Gruvbox, Nord, Solarized Dark and Tokyo Night, with previews and copyable JSON." ;;
    automation) text="Drive MOB³ headlessly with its MCP server: navigation, snapshots, clicking, form filling, screenshots and setup for AI clients." ;;
    security) text="How MOB³ handles cookies, TLS, storage and untrusted pages in memory, and why it is not a secure browser or a sandbox." ;;
    sites) text="Which pages render well in MOB³ and which do not: supported HTML, CSS and JavaScript, plus how blocked or heavy sites appear." ;;
    development) text="Build, test, vendor and release MOB³: Go 1.27, static CGO-free binaries, CI workflows and how the mob3.net site is generated." ;;
    *) text="" ;;
  esac
  if [ -z "$text" ]; then text="$(derive_description "$src")"; fi
  if [ -z "$text" ]; then text="MOB³ documentation — $title"; fi
  printf '%s' "$text"
}

derive_description() {
  local src="$1" text
  text="$(awk '
    !h1 { if ($0 ~ /^# /) h1 = 1; next }
    /^[[:space:]]*```/ { fence = !fence; next }
    fence { next }
    !started {
      if ($0 ~ /^[[:space:]]*$/) { skip = 0; next }
      if (skip) next
      if ($0 ~ /^(#|\||>|[-*+] |[0-9]+\. | {4})/) { skip = 1; next }
      started = 1
    }
    started {
      if ($0 ~ /^[[:space:]]*$/) exit
      buf = buf (buf == "" ? "" : " ") $0
    }
    END { gsub(/[[:space:]]+$/, "", buf); print buf }
  ' "$src")"
  text="$(printf '%s' "$text" | sed -E 's/\[([^]]+)\]\([^)]*\)/\1/g; s/\*\*|__|\*|`//g')"
  printf '%s' "$text" | awk '{ if (length($0) <= 155) { print; exit } s = substr($0, 1, 155); sub(/ [^ ]*$/, "", s); print s "…" }'
}

docs_order=(index use-cases architecture install cli keys themes gallery automation security sites development)

sidebar_for() {
  local current="$1" name title active
  printf '<aside class="docs-sidebar" id="sidebar" aria-label="Documentation">'
  printf '<h2>Documentation</h2><ul>'
  for name in "${docs_order[@]}"; do
    title="$(read_title "$root/docs/$name.md" "$name")"
    title="$(printf '%s' "$title" | html_escape)"
    active=""
    if [ "$name" = "$current" ]; then
      active=' class="active" aria-current="page"'
    fi
    printf '<li><a%s href="%s.html">%s</a></li>' "$active" "$name" "$title"
  done
  printf '</ul></aside>'
}

readme_title="$(read_title "$root/README.md" "MOB³ — a small terminal web browser in Go")"
render_page "$root/README.md" "$out/index.html" "$readme_title" \
  "$(page_description "$root/README.md" "$readme_title")" \
  "https://mob3.net/" "." "" "" "" ""

for src in "$root"/docs/*.md; do
  [ -e "$src" ] || continue
  name="$(basename "$src" .md)"
  title="$(read_title "$src" "MOB³ documentation")"
  render_page "$src" "$out/docs/$name.html" "$title" \
    "$(page_description "$src" "$title")" \
    "https://mob3.net/docs/$name.html" ".." \
    '<div class="docs-layout">' "$(sidebar_for "$name")" '</div>' "docs-page"
done

rm -rf "$out/assets"
cp -R "$root/.github/pages/assets" "$out/assets"
rm -rf "$out/docs/screenshots"
cp -R "$root/docs/screenshots" "$out/docs/screenshots"
cp "$root/.github/pages/search.js" "$out/search.js"

node - "$out" <<'NODE'
const fs = require("fs");
const path = require("path");
const out = process.argv[2];

function files(dir) {
  const result = [];
  for (const name of fs.readdirSync(dir)) {
    const full = path.join(dir, name);
    const stat = fs.statSync(full);
    if (stat.isDirectory()) result.push(...files(full));
    else if (name.endsWith(".html")) result.push(full);
  }
  return result;
}

function strip(html) {
  return String(html)
    .replace(/<script[\s\S]*?<\/script>/gi, " ")
    .replace(/<style[\s\S]*?<\/style>/gi, " ")
    .replace(/<[^>]+>/g, " ")
    .replace(/&nbsp;/gi, " ")
    .replace(/&amp;/gi, "&")
    .replace(/&lt;/gi, "<")
    .replace(/&gt;/gi, ">")
    .replace(/&quot;/gi, '"')
    .replace(/&#39;/gi, "'")
    .replace(/\s+/g, " ")
    .trim();
}

const entries = [];
for (const file of files(out)) {
  if (path.basename(file) === "search-index.js") continue;
  const rel = path.relative(out, file).split(path.sep).join("/");
  const html = fs.readFileSync(file, "utf8");
  const title = strip((html.match(/<title>([\s\S]*?)<\/title>/i) || [])[1] || rel);
  const main = (html.match(/<main[^>]*>([\s\S]*?)<\/main>/i) || [])[1] || html;
  const body = main
    .replace(/<nav class="toc"[\s\S]*?<\/nav>/i, " ")
    .replace(/<p class="edit-page"[\s\S]*?<\/p>/i, " ");
  const headings = [...body.matchAll(/<h2 id="([^"]+)"[^>]*>([\s\S]*?)<\/h2>/gi)].map(
    (m) => ({ id: m[1], text: strip(m[2]) }),
  );
  entries.push({
    path: rel,
    title,
    text: strip(body).slice(0, 50000),
    headings,
  });
}
entries.sort((a, b) => {
  if (a.path === "index.html") return -1;
  if (b.path === "index.html") return 1;
  return a.path.localeCompare(b.path);
});
fs.writeFileSync(
  path.join(out, "search-index.js"),
  "window.MOB3_SEARCH = " + JSON.stringify(entries) + ";\n",
);

// Sitemap and robots.txt list the same pages, with the landing page first.
const SITE = "https://mob3.net";
const locs = entries.map((entry) =>
  entry.path === "index.html" ? SITE + "/" : SITE + "/" + entry.path,
);
const urls = locs
  .map((loc) => `  <url><loc>${loc.replace(/&/g, "&amp;")}</loc></url>`)
  .join("\n");
fs.writeFileSync(
  path.join(out, "sitemap.xml"),
  `<?xml version="1.0" encoding="UTF-8"?>\n` +
    `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`,
);
fs.writeFileSync(
  path.join(out, "robots.txt"),
  `User-agent: *\nAllow: /\n\nSitemap: ${SITE}/sitemap.xml\n`,
);
NODE

printf 'mob3.net\n' >"$out/CNAME"
printf '/bin/\n/_site/\n' >"$out/.gitignore"
touch "$out/.nojekyll"
echo "Wrote $out/index.html, $out/docs/*.html, assets, search index, sitemap, robots.txt and CNAME"
