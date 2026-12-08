# Command line

```text
mob3 [flags] [url]
```

With no URL, MOB3 opens the `-home` target (`about:home` by default). Input that
looks like a search query instead of a URL uses the `-search` fallback. Local
page files are not supported: `file:` URLs are rejected and a bare path is
treated as a URL or search query, never read from disk. The one explicit local
document input is `-pdf-file PATH`; see [Local PDFs](#local-pdfs).

Interactive mode starts only when stdin and stdout are TTYs. Otherwise MOB3
falls back to dump mode and prints the rendered page.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `-dump` | off | Render the page to stdout and exit |
| `-png` | off | Write a PNG screenshot of the dump to stdout; implies `-dump`. PDFs render one page (page 1 unless `-pdf-page` chooses another) |
| `-width int` | terminal width or 100 | Layout width in columns |
| `-height int` | 0 | Layout viewport height and output limit; 0 uses the full page for dump/PNG and 30 rows for MCP; MCP snapshots are independent of the viewport and page with `offset`/`rows` |
| `-pdf-page string` | `auto` | PDF page for dump/PNG: `auto`, `all`, or a page number. `-png` defaults to page 1; a dump defaults to all pages |
| `-pdf-file string` | | Open one local PDF file by explicit path. Cannot be combined with a URL or `-mcp` |
| `-no-file-transfer` | off | Disable local PDF input, uploads and download writes |
| `-graphics string` | `none` | Image mode: `none`, `auto`, `kitty`, `iterm`, `sixel`, `blocks` |
| `-g string` | `none` | Alias for `-graphics` |
| `-no-js` | off | Disable page script fetching and execution |
| `-no-pdf` | off | Disable the built-in PDF text viewer and show the download prompt instead |
| `-no-unicode` | off | Use ASCII glyphs in MOB3 chrome, form controls and generated page decoration |
| `-reader` | off | Start in reader mode |
| `-dark` | off | Start in dark mode |
| `-ignore-blocks` | off | Load anti-bot/CAPTCHA pages instead of the blocked page |
| `-home string` | `about:home` | Startup and Home-button target |
| `-mem-limit int` | 0 | Soft memory limit per process in MB; in `single` mode one process is shared by all tabs and the MCP engine, while `-process=per-tab` gives each tab child, each MCP engine child and the parent its own limit; derives the JS (25%), image (12%), SVG (3%), resource-cache (3%) and history-cache (12%) budgets; `0` leaves it unlimited and honors `GOMEMLIMIT` |
| `-layout-budget string` | `standard` | Layout limits: `low`, `standard`, `high`, `none` |
| `-zoom string` | `100` | Layout zoom percent from 25 to 200; `%` is optional |
| `-toolbar string` | `full` | Toolbar layout: `full` or `minimal`. Minimal hides the navigation, help, config, profile, zoom and download controls, leaving the tab strip and URL row |
| `-text-scale string` | `auto` | Kitty scaled text: `auto` or `off` |
| `-color` | off | Force ANSI colors when dumping |
| `-no-color` | off | Disable ANSI colors in dump mode |
| `-ua string` | `MOB3/1.0 (+terminal; +https://mob3.net)` | Custom User-Agent |
| `-cookie NAME=VALUE` | | Add a session cookie for the URL argument's host; repeat the flag or separate pairs with `;`. Requires an `http`/`https` URL; visible in the process list |
| `-search string` | DuckDuckGo HTML endpoint | Search URL template with `%s`; empty disables the fallback |
| `-certs string` | `system` | TLS trust store: `system` or `embedded` |
| `-process string` | `per-tab` | Engine placement: `per-tab` (one child engine process per interactive tab or MCP session) or `single` (one process; lowest memory, debugging and constrained hosts) |
| `-profile string` | standard location | Load an existing profile file. The default is `$XDG_STATE_HOME/mob3/profile.bin` (`~/.local/state/mob3/profile.bin`) on Linux or `~/Library/Application Support/mob3/profile.bin` on macOS. With `-mcp`, the path is required, must not be the default profile, must be unprotected, and is held under lock for the run |
| `-no-profile` | off | Do not load or save a profile for this run |
| `-mcp` | off | Run the MCP automation server on stdin/stdout |
| `-version` | | Print the version and exit |
| `-h`, `-help` | | Print flags and exit |

Run `mob3 -h` for the exact defaults in your build.

## Exit status

| Status | Meaning |
| --- | --- |
| `0` | Success |
| `1` | Failure: network, TLS, render or export error |
| `2` | Usage error: unknown or invalid flag or value |
| `3` | `-dump` or `-png` rendered a detected anti-bot or firewall block page |

## Local PDFs

`-pdf-file PATH` opens one local PDF through the built-in text viewer:

```sh
mob3 -pdf-file report.pdf
mob3 -dump -no-color -pdf-file report.pdf
mob3 -png -pdf-page 2 -pdf-file report.pdf > page2.png
```

The path is explicit; bare paths and `file:` URLs remain unsupported. Local
PDFs run without a profile: the default profile is not probed, loaded or
saved, and `-profile` cannot be combined with `-pdf-file`. PDFs must fit the
parser's 12 MiB input limit. The viewer extracts text only: scanned pages,
figures, annotations and links are not rendered, and encrypted documents are
refused. `-pdf-file` cannot be combined with a URL or `-mcp`;
`-no-file-transfer` disables local PDF input, uploads and download writes.

## Downloads

Saving a download asks for a file name and shows the source site. The current
download folder defaults to the latest folder saved in the profile, or the home
directory when there is none. `Tab` in the save prompt opens a folder selector starting at the home
directory; `Enter` opens a subfolder, `Space` uses the current folder, `h` goes
to the parent and `g` returns home. The mouse hover highlights a folder; click a
subfolder to open it or “Use this folder” to choose the current folder. The
chosen folder is saved with the profile.

The file is streamed to a temporary file in that folder and renamed into place
when complete; no MOB3 size limit applies. The save prompt appears once the
response headers show a download, before the body is read. A PDF reached by
normal navigation opens in the text viewer; a link with `download` saves it
like any other type. Finished files use normal user/umask permissions. There
is no overwrite: an existing name is rejected before the download starts and
leaves the old file untouched.

`D` downloads the open PDF, and opens the download manager on other pages.
The manager shows active and recent downloads,
progress, and the chosen destination. `j`/`k` select, `x` interrupts the
selected active download, `d` starts a download of the current PDF, and `Esc`
closes the window without stopping active downloads. Once a download has
started, the `↓N` badge stays in the header next to the zoom level. It is green
while a download is running and shows the active count; when idle it is just the
arrow. Click it or press `D` to open the manager. Active rows show a percentage
when the server reports a length. Up to
20 completed or failed entries are kept, newest first.

With `-no-file-transfer`, no files are written; the curl popup remains
available and `y` copies its command.

Clicking a file input opens a file browser at the last upload folder saved in
the profile, or your home directory when none is saved. `Enter` opens a folder
or chooses the highlighted file, `h` goes to the parent, `g` returns home and
`Esc` cancels. The app streams the chosen file into a multipart POST;
`-no-file-transfer` disables uploads.

## Profiles

MOB3 is memory-only unless a profile exists. With no profile it writes nothing
and closing it saves nothing.

A profile is one file plus its `profile.lock`. `-profile PATH` opens an existing
file; without the flag MOB3 probes the standard location and uses it when
present. The `Profile` header action (P underlined; blue when active and
unprotected, green when unlocked, red when locked, gray when unused) or `P`
opens the profile window, which creates a profile, saves immediately, clears
history, cookies or storage, deletes the profile, sets or changes the password,
and removes it. Every section the profile knows is saved; there are no
per-section switches. The profile currently stores
history, bookmarks, open tabs, settings including view preferences and the
download and upload folders, a custom theme, key bindings, cookies and
`localStorage`; restored tabs keep
their reader-mode and scripting preference, and explicit `-reader` or `-no-js`
flags override the saved per-tab value. `sessionStorage` and caches remain
memory-only.
`-no-profile` skips probing for a run and hides the header action. `-dump` and
`-png` never touch a profile. `-mcp` never probes or uses the default profile;
`-mcp -profile PATH` loads only cookies and `localStorage` from an explicit,
unprotected automation profile, holds its lock for the run, and saves nothing
until the MCP `save_profile` tool is called. That tool writes cookies and
`localStorage` only, and leaves history, tabs and settings untouched. The MCP
profile is unencrypted; use a dedicated automation profile.

A profile may be unprotected (plaintext JSON, mode 0600) or protected with a
password. A protected file is unlocked before the browser starts; the prompt
names the file, and Esc skips it and runs without persistence for that session.
The file is replaced atomically behind an exclusive lock, and a symlinked or
world-writable profile directory is refused. If another MOB3 already holds the
lock, startup names the lock file and asks whether to continue: Enter or `y`
runs without persistence, and Esc quits. See
[Security and privacy](security.md#persistence-opt-in) for what this does and
does not protect.

## Cookies

`-cookie` seeds the live cookie jar before the first request, which is enough to
reuse a short-lived session minted by another tool:

```sh
mob3 -ua '<user agent>' -cookie 'sid=abc; theme=dark' https://example.com/
mob3 -dump -cookie 'sid=abc' -cookie 'theme=dark' https://example.com/
```

Each value is one `NAME=VALUE` pair or several separated by `;`; repeat the flag
to add more. Seeded cookies are host-only (no `Domain`), `Path=/`, `Secure` only
for `https`, and session-only, so `www.example.com` and `example.com` are
different hosts. The flag requires an explicit `http`/`https` URL argument;
`-home` and the default start page do not scope it. Cookies are applied after a
profile is restored, so the command line wins for the run, and they are saved
only if a profile is loaded and saved normally. Command-line arguments are
visible to other processes and to shell history, so use the MCP `set_cookie`
tool for secrets.

## Process placement

`-process=per-tab` (the default) runs each interactive tab and an MCP
automation session in its own engine child; `-process=single` keeps everything
in one process. See [the process model](architecture.md#the-process-tree) for
the spawn handshake, what stays in the parent, crash containment and the memory
tradeoff.

## Proxy

MOB3 has no `-proxy` flag or proxy settings UI, but the host transport follows
Go's standard environment proxy variables:

```sh
HTTPS_PROXY=http://proxy.example:3128 \
HTTP_PROXY=http://proxy.example:3128 \
NO_PROXY=localhost,127.0.0.1 \
bin/mob3
```

The variables are read by `http.ProxyFromEnvironment` when the process starts.
`HTTP_PROXY` and `HTTPS_PROXY` cover the corresponding request schemes;
`NO_PROXY` excludes hosts. `ALL_PROXY` is not used by Go's environment proxy
lookup.

SOCKS5 is supported by Go's HTTP transport, so an SSH tunnel works too:

```sh
ssh -N -D 1080 user@proxy.example
HTTPS_PROXY=socks5://127.0.0.1:1080 \
HTTP_PROXY=socks5://127.0.0.1:1080 \
NO_PROXY=localhost,127.0.0.1 \
bin/mob3
```

The proxy is used by the parent host process, which owns all network requests.
It applies to interactive, dump, PNG and MCP modes. In `-process=per-tab`, the
engine children still send host RPC to the parent, so the proxy applies there
too.

Proxy URLs may contain credentials (`http://user:pass@host:port`). Environment
variables are visible to child processes and to `ps e`-style inspection on some
systems, so prefer an SSH tunnel or a local authenticated proxy when the
credentials matter.

This is best-effort networking, not a security boundary: the proxy sees HTTP
traffic and destination hostnames, HTTPS remains end-to-end encrypted unless the
proxy performs MITM, and the local-network guard cannot inspect the target the
proxy resolves.

## Images and graphics

`-graphics=none` is the default: no external image downloads and no inline SVG
rasterization. When enabled, native terminal graphics are preferred:

1. kitty graphics protocol
2. iTerm2 inline images
3. sixel graphics
4. colored half-block art (`▀`/`▄`)

Sixel is auto-selected only on foot, which supports no other image protocol,
and can be forced elsewhere with `-graphics=sixel`. It is palette-based, so
photographs lose some colour precision. With a profile, a saved graphics mode
is used only when the current terminal is known to support it; otherwise
auto-detection picks a usable mode. Auto-detection uses environment
variables. Under tmux, screen or zellij it falls back to half-block art because
the multiplexer usually consumes graphics escapes unless passthrough is
configured. `-g` is an alias for `-graphics`. In `-mcp` mode images start
disabled; the `settings` tool can switch between `none` and `blocks` at runtime.

Dump mode always uses half-block art for images that were loaded. An image
with page text painted over it, such as a caption or a tab strip on a hero
photo, is also drawn as half-block art: native placements composite above the
text grid and would hide that text.

Images stream in after the page text and appear progressively. A batch that
only affects images below the current viewport does not redraw the visible
frame, so the page stays steady while the rest loads; content below is laid out
when you scroll to it.

## Color and dump mode

`-dump` prints the whole document height (capped at 20,000 rows) without browser
chrome. Color is automatic on a TTY, forced by `-color`, and disabled by
`-no-color`. Output uses 24-bit color, except on macOS Terminal.app where it
falls back to the 256-color palette because that terminal does not support
24-bit SGR sequences. With `-no-color`, interactive output keeps bold and
underline attributes (links stay underlined and link hints use reverse video);
dumps stay plain text.

```sh
mob3 -dump -width 120 page.html
mob3 -dump -width 120 -no-color https://go.dev
mob3 -dump -color https://example.com
```

When the response is detected as an anti-bot or firewall block, dump and PNG
still render the generated “Site blocked” page and write a line like
`mob3: blocked: challenge (HTTP 403) — browser challenge; retry with -ignore-blocks to load the challenge page`
to stderr. They then exit with status `3`; the page is still on stdout, so a
pipe keeps its output. `-ignore-blocks` loads the challenge page itself and is
not reported as a block.

### Page height

`-height N` sets the layout viewport to `N` rows and limits dump/PNG output to
`N` document rows. This affects `position:fixed` boxes and other
height-dependent layout. `-height 0` keeps the full document height in dump and
PNG output, while `-mcp` uses 30 rows when no height is given. The interactive UI
always uses the real terminal height.

```sh
mob3 -dump -height 40 -width 120 page.html
mob3 -png -height 40 -width 120 page.html > page.png
mob3 -mcp -width 100 -height 60
```

### PNG screenshots

`-png` renders the dump as a PNG stream on stdout. It implies `-dump`, is
capped at 2,000 rows, and uses an 8×16 pixel cell with Go Mono glyphs:

```sh
mob3 -png -width 120 bbc.com/news > bbc.png
mob3 -png -g blocks -width 120 bbc.com/news > bbc-images.png
```

Image cells render as colored half-block art. The renderer is text-oriented:
CJK and emoji glyphs are missing from the bundled Go Mono font, and there is no
browser chrome or true pixel screenshot.

## Layout budget

`-layout-budget` bundles the style/layout deadline and fragment/document-row
caps:

| Preset | Deadline | Fragments | Rows |
| --- | --- | --- | --- |
| `low` | 1 s | 100,000 | 80,000 |
| `standard` | 2 s | 250,000 | 200,000 |
| `high` | 5 s | 1,000,000 | 1,000,000 |
| `none` | disabled | disabled | disabled |

`none` can freeze the UI on hostile or generated pages. The preset is editable
in the config window; a zero individual limit disables that check. When a limit is
hit, the page renders partially and the status says
`Page truncated (layout limit)`.

## Page zoom

`-zoom 150` starts at 150% (values 25 to 200, `%` optional). In the interactive
browser `+` and `-` step through 25, 50, 67, 80, 100, 125, 150, 175 and 200%,
and `0` returns to 100%. Zoom changes how many CSS pixels one terminal cell
represents, not the text size: body text keeps one cell per character and its
normal line height, while fixed pixel widths, spacing, borders, images and
kitty scaled large headings grow or shrink. The CSS viewport follows the ratio,
so responsive pages reflow. It applies to dump, PNG and MCP runs, is editable in
the config window, and is saved with a profile. In the interactive browser the URL row
always shows the current level as a clickable badge at its far right; clicking
it opens a window for choosing a preset with the mouse or arrow keys and
`Enter`.

## TLS certificate store

`-certs` chooses where HTTPS trust comes from:

| Value | Trust store |
| --- | --- |
| `system` (default) | The operating system's root certificates, read by Go when a TLS connection needs them; if the system has no roots at all, the embedded bundle is used automatically |
| `embedded` | The Mozilla NSS root set, compiled into the binary from `golang.org/x/crypto/x509roots/fallback` |

The embedded bundle is the official one maintained by the Go project: it is
parsed from Mozilla's NSS trust store and keeps Mozilla's distrust-after dates,
so a constrained root stops validating certificates issued after that date. It
is refreshed by bumping the module and re-vendoring, not by editing a data file:

```sh
go get golang.org/x/crypto/x509roots/fallback@latest
go mod vendor
```

The chosen store replaces the operating system store instead of adding to it,
so the same roots are trusted on every machine. This matters on an operating
system the vendor no longer updates: its CA package may be missing or years out
of date, and `-certs=embedded` restores modern HTTPS without touching the rest
of the system. The automatic fallback covers only a system with *no* roots; an
old but present CA package is not overridden, which is exactly when the flag is
needed.

The value can be switched between `system` and `embedded` for the session in
the config window. It applies to every later request, and pooled connections made
with the previous store are closed. Certificate files are not supported: the
binary reads no local bundle. An unknown value at startup is an error and the
run stops; a rejected value in the config window keeps the current store and
shows the reason in the window.

Trust-store choice is not a security boundary: revocation is not checked, and
there is no certificate UI, pinning or warning flow beyond the connection error
the request returns.

## JavaScript and cache limits

Each page has an absolute heap ceiling above the heap at runtime creation. One
sampler per active runtime checks it every 75 ms and interrupts the running call;
a page that retains allocations cannot reset the budget on each callback. The
ceiling is 25% of `-mem-limit`/`GOMEMLIMIT` (for example 256 MB at a 1 GB limit),
or 256 MB when the process is unlimited; raise `-mem-limit` to raise it. Every
script also runs under a 2-second CPU watchdog. There is no separate per-page
flag and no way to disable the memory check while keeping JavaScript on. Each
page's load-time scripts share an 8-second wall-clock budget and run at most
2,000 scripts; on either limit the running script is interrupted and the
remaining ones are skipped with a console notice. Esc or Ctrl-C interrupts the
script currently blocking the terminal and cancels its in-flight requests;
closing the tab does the same. Decoded image bytes in flight and
inline-SVG rasters are bounded by percentages of the same memory limit and by
absolute fallbacks. `-no-js` disables both script fetching and execution;
`<noscript>` content is then shown. Press `J` (or click the footer JavaScript
label) to toggle this for the session and reload the current page.

The resource cache and the back/forward history cache follow the same limit:
3% and 12% of `-mem-limit`/`GOMEMLIMIT`, with 32 MB and 128 MB fallbacks when
the process is unlimited. The resource cache is a session-only LRU for CSS/JS
and image response bodies plus decoded images; nothing is written to disk, and
cache hits appear in the `!` console. The history cache weighs suspended pages
and evicts the least recently used ones.

## Home and search

`-home` sets the page opened at startup and by the `⌂` toolbar button. The
`-search` template receives the URL-escaped query in `%s`. The default uses the
server-rendered DuckDuckGo HTML endpoint:

```sh
mob3 -search 'https://html.duckduckgo.com/html/?q=%s'
```

To use Bing's server-rendered results instead:

```sh
mob3 -search 'https://www.bing.com/search?q=%s'
```

An empty value disables search fallback, so only URL-like input navigates.

## Automation

`-mcp` starts the headless MCP server instead of the terminal UI:

```sh
mob3 -mcp -width 100 about:home
```

See [Automation with MCP](automation.md) for the client configuration, protocol
and tools.

## Config window

The `Config` toolbar action (C underlined) or `C` opens the Config window
over the current page. It lists only the options that can change at runtime:
JavaScript, the PDF viewer, blocklist overrides, the home page, the memory
limit, the layout budget, zoom, text scaling, the user agent, the search URL,
the certificate store, Unicode, dark mode, the theme, the toolbar and the keys.
Startup and dump-only options are not shown. Rows marked `*` are saved with the
profile: home, search URL, user agent, PDF viewer, text scaling, JavaScript,
zoom, Unicode, dark mode, the theme, the toolbar and the keys. The certificate store, blocklist
override, memory limit and layout budget apply to the session only. Graphics
mode is saved separately.

The `Toolbar` row switches between `full` and `minimal`. Minimal hides the back,
forward, reload and home buttons, the help, config and profile actions, and the
zoom and download badges, leaving the tab strip and URL row. The keyboard
shortcuts still work: `Alt-Left`/`Alt-Right`, `r`, `?`, `C`, `P`, `Z` and `D`.
The home page remains reachable by typing its URL.

The `Keys` row opens the same JSON editor for user key bindings. It accepts
partial overrides of the built-in browser bindings, stored in the profile; see
[key bindings](keys.md#custom-key-bindings).

Use `↑`/`↓` to choose a row, `Enter` or `Space` to toggle a checkbox or cycle a
choice, `Enter` to edit a text value, and `Esc` to close. Toggles and choices
apply immediately; a text value applies when the edit is committed. A rejected
value keeps the current setting and shows the reason in the window. The window
works over any page, including reader mode.

Choose `Theme` and press `Enter` to open the theme editor. It is a multiline
JSON editor: press `Esc` to validate and apply it, or `Ctrl-C` to cancel without
applying. Click inside the editor to place the caret. `Ctrl-A` selects the whole
document for replace-on-paste, `Ctrl-R`
restores the built-in default, and `Ctrl-Y` copies the current document through
OSC 52. Invalid JSON keeps the editor open and shows the error.
A theme is a versioned `colors` object with stable token names; unknown tokens
are ignored and missing tokens use the built-in values. An optional `start`
object replaces the built-in start-page content with plain-text art:

```json
"start": {
  "align": "center",
  "fg": "#7cc4ff",
  "bg": "#101820",
  "art": ["  /\\  ", " <  > ", "  \\/  "]
}
```

`align` accepts the nine positions `top-left`, `top`, `top-right`, `left`,
`center`, `right`, `bottom-left`, `bottom` and `bottom-right`. The shorter
`top`, `bottom`, `left` and `right` forms are aliases for the matching centered
position and are recalculated when the terminal is resized. Art is limited to
32 lines, 200 runes per line and 8 KiB, with terminal controls and bidi
characters stripped. `start.fg` sets the art color and `start.bg` sets its
background; omit `bg` to let `page.bg` show through. When art is present, the
built-in heading, getting-started list and search form are omitted. To show art with your own HTML, set the Home page to a page you
control. Built-in `about:` pages keep their default colours and do not follow
the theme, except an art start page. A theme is saved in the profile like the
other starred rows. See
[themes and gallery](themes.md) for the complete token reference, art rules and
compatibility notes.
