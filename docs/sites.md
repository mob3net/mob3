# Site support

MOB3 is a content browser, not a full browser engine. It is happiest with
text-focused, server-rendered pages and gets rough on modern JavaScript apps.

## Works well

- Documentation, blogs, news articles, wikis, forums, changelogs and old or
  server-rendered HTML.
- Headings, paragraphs, lists, links, tables with `colspan`/`rowspan`, `<pre>`
  blocks, images, box-drawing borders for block elements and common
  presentational markup.
- Text/search inputs, textareas, single-select option popups and multi-select
  list boxes, with a visible caret, click-to-place caret, arrow-key editing,
  date/time/month/week, range sliders, color swatches, HTML constraint checks,
  GET and urlencoded POST form submission. The start page has justified text
  and a full-width search/URL box that resolves input the same way as the `o`
  prompt, including the `-search` fallback.
- Common CSS: selectors, cascade and inheritance, box model (including
  `box-sizing` and min/max sizes), margins, borders, background colors and
  `background-image` photos on block containers, text styling, lists, tables,
  CSS custom properties, viewport-width `@media` queries, viewport units,
  `calc()` and `min()`/`max()`/`clamp()`, basic flex rows with alignment and
  ordering, left/right floats with line wrapping and `clear`, and `overflow`
  clipping for bounded panels.
- Responsive pages that add cascade layers (`@layer`), basic grid tracks with
  explicit `grid-row`/`grid-area` placement and horizontal
  `justify-items`/`justify-self`, `position:relative`, `position:absolute` and
  `position:fixed`, aspect-ratio `::before`/`::after` boxes, literal
  pseudo-element text, images sized with `object-fit`, and component `<style>`
  rules injected by scripts after load.
- Older pages that declare a single-byte charset (Windows-1250/1251/1253/1257
  and ISO-8859-2/5/7 and similar) are decoded correctly from the
  `Content-Type` header or `<meta charset>`.
- Fixed-width desktop layouts keep their declared canvas width even when it is
  wider than the terminal, so columns stay in place and the page clips at the
  right edge, like a browser window narrower than the page, instead of
  collapsing into one reflowed column.
- PNG/JPEG/GIF/WebP/BMP/SVG/data-URI images when enabled with `-graphics`
  (`auto`, `kitty`, `iterm`, `sixel`, or `blocks` for half-block art); press
  `i` to cycle graphics modes, or `I` to open the graphics menu and choose a mode. Sixel is selected automatically
  on foot and can be forced elsewhere; it uses a palette, so photographs lose
  some colour precision. Sized missing images keep a light-gray alt placeholder.
  Images are off by default for speed.
- Responsive and lazy images: `srcset` candidates, `<picture>` sources and
  common `data-src`/`data-srcset` placeholders are selected, and images added
  or changed by scripts are loaded after the page runs.
- Light JavaScript: DOM queries and mutation, `classList`/`style`, click
  handlers, timers, alert/confirm/prompt and native `<dialog>` open/close,
  same-origin `fetch`/`XMLHttpRequest` plus CORS cross-origin requests
  (preflighted when needed), `window.open` into a new tab from a click, and
  storage/cookies (saved with a profile when one is in use). Script errors turn
  the footer `JavaScript` label into a red `JavaScript:Err`; `J` or clicking
  that label toggles scripting for the session and reloads the page, while `!`
  opens the console.
- Classic bundles that only need platform APIs to exist: `IntersectionObserver`
  and `ResizeObserver` (one synthetic entry per target), `NodeList`,
  `EventTarget`, `CSS.escape`, `customElements`, `ReadableStream`, `Path2D`,
  Web Animations stubs and inert `Worker`s. ES module scripts run with their
  relative imports, dynamic `import()` returns a real namespace, and
  `import.meta.url` reports the page URL.
- Session-only memory cache for CSS, scripts, image responses and decoded
  images, budgeted at 3% of `-mem-limit` (or 32 MiB when unlimited). In
  `-process=per-tab`, `-mem-limit` applies per process, so each tab child, an
  MCP engine child and the parent each get their own limit.
- Environment proxy support through `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`,
  including HTTP, HTTPS and SOCKS5 proxies; there is no proxy settings UI.
- In-memory back/forward cache: Back and Forward restore the page, its DOM and
  its JavaScript state without a network reload and pause its timers while
  cached. The cache is memory-aware — a history budget of 12% of `-mem-limit`
  (or 128 MB when unlimited) evicts the least recently used pages by estimated
  size, and pages heavier than half the budget are not cached at all — so heavy
  sites cannot pin memory. Nothing is written to disk.

## Browsing and automation

- Browser-style toolbar with back/forward/reload/home, history/help buttons, a
  Config action and a tab strip that stays visible even with one tab.
- Tabs: `t`/`Ctrl-T` opens a tab, `W`/`Ctrl-W` closes it, and a middle click on
  a tab closes it too. Closing a tab returns to the tab you used before it,
  while closing the last tab quits without the quit confirmation.
  `Ctrl-N`/`Ctrl-P` (or `Alt-Right`/`Alt-Left`, `l`/`h`) move next/previous
  without wrapping, and `1`-`9`/`Alt-1`-`Alt-9` select one. New tabs from
  `t`/`Ctrl-T`, the `+` button and help are added at the end with an empty URL
  prompt when no target is given; the Config action opens the Config window
  over the current page instead of a new tab, a link opened in a background tab
  (`F` or middle click) is inserted directly after the current tab, and a link
  with `target="_blank"` opens and selects a new tab directly after the current
  one. Each tab keeps its own history, scroll, focus and overlays. Cookies
  follow normal domain rules across tabs, `localStorage` is shared by tabs on
  the same origin, and `sessionStorage` is per tab and origin. Graphics mode and
  zoom are browser-wide; the `MEM` readout is the active engine process, which
  in per-tab mode is the active tab's child rather than the browser total.
  Background tabs keep loading and update their title and history but do not
  draw; their timers and image work are paused so an idle tab stays at zero CPU.
  Closing a tab cancels its in-flight script requests first, so a page stuck in
  JavaScript cannot block the close. A crashed tab stays marked `Crashed`, shows
  the reason in a scrollable content view, and can be closed without stopping
  the others; press `r` or click reload to restart it at its current URL. A tab
  whose engine stops responding is force-stopped and kept the same way. By
  default each tab's engine runs in its own child process, which also contains
  fatal runtime errors such as a stack overflow to that tab; `-process=single`
  keeps all tabs in one process (see
  [architecture](architecture.md#the-process-tree)).
- Keyboard and mouse navigation, including the kitty keyboard protocol in kitty,
  WezTerm, Ghostty and foot, a standard Tab order through links and form
  controls (Space/Enter activate, arrows or h/j/k/l change selects, radios and
  ranges), `/` or `Ctrl-F` incremental find (including multi-word phrases) with
  highlighted matches (also in the console HTML tab), a draggable page
  scrollbar, a browser-wide history overlay (H or Ctrl-H; selecting an entry
  opens it in the current tab, `x` deletes it from the browser-wide list, while
  back/forward stay per tab and keep each page's last scroll position), a
  bookmark manager (`B`: add the current page, edit, delete, reorder and open
  saved pages), scrolling, focus, explicit Alt-H link hover
  targets and CSS/JS hover menus, text selection (`y` copies selected text, or
  the current URL when nothing is selected), fixed-overlay hiding (`x`, with `X`
  opening the view options), and a `!` JavaScript console.
- Vimium-style link hints (`f`): highlights letters from each visible link or
  form control, then follows the link or activates the control when you type
  them. `F` opens the chosen link in a background tab. `p` previews the
  destination, with Enter to follow and `y` to copy. Middle-clicking a link
  opens it in the background; ctrl + right-clicking a link opens the same
  preview.
  `Esc` or scrolling dismisses the hints.
- Reader mode (`R`, the footer `Reader:on`/`Reader:off` label, or `-reader` at
  launch): extracts the main article into a narrow, chrome-free text column,
  stays enabled across navigation and in saved profiles, and restores the
  normal page and scroll position when toggled off.
- Dark mode (the Config window or `-dark` at launch):
  asks sites for their dark styles with `prefers-color-scheme: dark`. Pages that
  already render a dark background keep their own palette; otherwise
  backgrounds, text, links and borders are remapped to a dark palette. Images
  keep their original colors. Toggling dark mode applies to every open tab and
  to tabs opened later. The browser's own windows (config, profile, view/zoom,
  select, history, bookmarks, dialogs, download and notices) use a matching
  dark surface and backdrop.
- Page zoom (`+` / `-`, `0` resets, or `-zoom N` at launch): changes how many
  CSS pixels a cell represents, so fixed-pixel layout, spacing, images and kitty
  scaled large headings grow or shrink while body text keeps its size and line
  height. The CSS viewport follows the ratio, so responsive pages reflow. Zoom
  applies for the session and is saved with a profile; the URL row shows the
  current level, and clicking that badge opens a window for choosing a preset
  with the mouse.
- JavaScript console (`!`): tabbed view of logs, requests, cookies and storage,
  the raw page HTML, and a Tools tab for read-only page inspection (`help`,
  `form`, `links`, `requests`, `logs`, `source`, `snapshot`, `history`,
  `clear`); evaluate one-line expressions in the page's runtime, with Up/Down or
  Ctrl-P/Ctrl-N history and results appended to the log. In the Requests tab,
  `Enter` toggles request details and `X` clears the in-memory resource cache
  after confirmation. In the Storage
  tab, `X` clears the current site's cookies, localStorage and sessionStorage
  after confirmation, which logs the page out. `clear`/`cls` empties either the
  JS log or the Tools scrollback, and the `×` in the console menu closes it.
- Headless MCP automation (`-mcp`): navigate, snapshot page text, read page and
  block status, list links and forms, click links or elements by text, fill
  forms, select options, submit,
  wait for async content, type, press keys, scroll, evaluate JavaScript, inspect
  history, resize the viewport, read request logs and per-request details, JS
  errors or page source, clear one site's
  cookies, storage and cached resources with `clear_site_data`, seed one cookie
  including HttpOnly cookies with `set_cookie`, read the cookies applying to a
  URL with `cookies`, change the User-Agent, image mode, blocked-page handling
  or layout budget with `settings`, save cookies/localStorage with
  `save_profile`, and restart a crashed engine. Connect only trusted MCP
  clients. `snapshot` returns
  page text independently of the interaction viewport — whole pages up to one
  response and `offset`/`rows` windows with a `Next` offset for longer ones — so
  reading does not require scrolling. `links` and `form` page through large
  listings the same way. Screen captures are terminal-cell rasters; sessions are
  memory-only unless explicitly given an unprotected `-mcp -profile PATH`.
  The automation engine runs in a child process by default, so an
  engine crash does not take down the MCP server; call `restart` to spawn a
  fresh engine and reopen the last page, while `-process=single` keeps the
  engine in the server process. See the [MCP reference](automation.md).

## PDF documents

A PDF response opens in a built-in, text-only viewer: every page is extracted
and shown as one continuous document where each page ends with its `Page n`
caption above an underscore rule. The reading column is centered and every page
is padded to the same height, so the document scrolls like a printed book. Text
keeps its column alignment, so tables and multi-column pages stay readable, and
two-column pages are read column by column. PDF headings keep their spacing, and
runs clearly larger than the body text use the same 32px headline path (two
rows, scaled glyphs in kitty) as HTML headings. The result supports find,
selection, `-dump` and `-png` like any other page.

The footer shows `Page n/N` and a clickable `(D -> Download)` hint; `D` saves
the PDF with the download prompt. The download manager opens from the header
badge or from a non-PDF page, where `d` also starts the current PDF download.
`-png` exports one page
(`-pdf-page=N` or `all` for the whole document).

The viewer never rasterizes a page. Figures, images, charts, annotations and
links are not shown, scanned PDFs have no text to show, and encrypted
(password-protected) documents are refused. `-no-pdf` turns the viewer off and
restores the download prompt; an unreadable document always offers the same
curl command.

## Often rough

- Single-page applications, dashboards, search portals, CSS-in-JS and other
  modern JavaScript-heavy pages may show a partial page, a blank page or their
  no-JavaScript fallback. ES module scripts run, including relative imports,
  dynamic `import()`, `import.meta.url` and bare specifiers resolved by the
  page's import map, and custom elements are constructed, but the rest of the
  JavaScript API surface is still a small subset.
- Reader mode is heuristic: it can pick too little or too much content on
  unusual layouts, shows a snapshot rather than live updates, and removes
  images, forms and other interactive controls. Dark mode keeps images in their
  original colors and approximates some author color schemes.
- Anti-bot and firewall checks, CAPTCHAs, unusual TLS or a required certificate,
  and access-denied pages are generally not usable. A "Site blocked" page is
  shown instead.
- Complex grid/flex layouts, sticky positioning beyond a `top` offset, nested
  z-index stacking contexts, full float behavior, animations, transitions,
  repeating background tiles and non-text generated content (`attr()`,
  counters, images, icon-font private-use glyphs) are unsupported or
  approximated.
- SVG support is partial: paths, shapes, gradients, transforms and `<use>` of
  paths/groups work, but `clipPath`, `fill-rule`, compact arc flags, text inside
  SVG, `<use>` resolving to `<symbol>` sprites, filters, masks, CSS-in-SVG and
  animation are not rendered. Animated WebP is not supported.
- Oversized images are capped at 40% of the viewport width and 16 rows,
  preserving their aspect ratio. Images with a definite CSS box (both width and
  height) use `object-fit`/`object-position` and fill or crop into that box
  instead of hitting those caps.
- Multipart/file-upload forms are supported: clicking a file input opens a
  browser at the last saved upload folder, or the home directory, and the app
  streams the chosen file into the multipart request. `-no-file-transfer`
  disables the picker and uploads.
- No automatic downloads; a download link opens a save prompt and writes only
  to the destination the user enters. A PDF reached by normal navigation opens
  in the text viewer (`-no-pdf` restores the download prompt for PDFs). The
  manager shows progress and can interrupt jobs. Selected page text copies with
  `y` through OSC 52 (terminal support required), and the URL can be selected
  with the terminal. The console request list is shared across tabs, so a new
  document load in one tab clears it for the others; JavaScript logs, history
  and scroll stay per tab.
- Very large pages, stylesheets and images are capped to keep memory and CPU
  bounded. Style and layout also run under a time budget, so a pathological page
  is shown partially with a truncation notice instead of freezing the browser.
  Pages whose timers update the DOM are redrawn a few times per second rather
  than continuously, and an idle page with no pending timers does not repaint at
  all.

## Not supported

- Canvas and WebAudio output, video/audio playback, WebGL, WebAssembly, workers
  and service workers, WebSockets, iframes, Shadow DOM, custom element
  lifecycle callbacks, real observers and the full History API.
- Import map scopes, IndexedDB, WebRTC, geolocation, clipboard APIs,
  notifications and browser payment APIs.
- Async generator syntax (`async function*`): the script containing it does not
  compile and is skipped. `for await` itself works.
- CSP enforcement and certificate UI. Environment proxy variables are
  supported; there is no proxy configuration UI.
- Browser pixel screenshots for automation; the MCP `screenshot` tool exports
  the terminal-cell raster instead.

## Site-specific notes

- Google search needs an existing Google sign-in. When signed out, the search
  page answers with an anti-bot check instead of results, so open it from a
  profile that is already logged in or search with another engine.
- YouTube is not usable. Its player needs video, WebAudio and a far larger
  JavaScript API than MOB3 provides, and MOB3 never plays audio or video, so
  even a partial render would be silent.
- Reddit login is blocked by the async generator limitation above, not by a
  Reddit-specific form difference.

## Tips

- `-no-js` shows the no-script fallback, which is sometimes more useful.
  `J` toggles scripting and reloads the page for the rest of the session; the per-tab state is saved with a profile.
- `R` extracts the main article and removes navigation, sidebars and images.
- Dark mode in the Config window asks sites for `prefers-color-scheme: dark`
  and keeps an author dark palette when the page already renders a dark background.
- `-layout-budget low` can keep a very large or generated page responsive.
- `-dump -width 120 -no-color` is handy for comparing layout without a terminal.
