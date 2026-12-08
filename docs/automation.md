# Automation with MCP

`mob3 -mcp` runs MOB3 headlessly as a
[Model Context Protocol](https://modelcontextprotocol.io/) server over
stdin/stdout. It exposes the browser to scripts and AI agents through a small
set of text-oriented tools.

MOB3 MCP is a compact, text-first browser over stdio for agents: navigate, read
paged page text, inspect links and forms, drive JavaScript pages, manage
cookies, and diagnose failures without a GUI.

```sh
mob3 -mcp
mob3 -mcp -width 100 about:home
mob3 -mcp -width 120 https://en.wikipedia.org/
mob3 -mcp -profile /path/to/automation-profile.bin
```

- Optional starting URL; otherwise `about:home`.
- `-width` controls wrapping and coordinates.
- The interaction viewport is 30 rows by default; `-height N` sets it explicitly
  (about `N-3` page rows after chrome). `snapshot` returns page text
  independently of that viewport, in `offset`/`rows` windows with a `Next`
  offset for long pages; the viewport still controls screenshots, scrolling and
  click coordinates.
- Images are disabled.
- MCP has no local file access; `-pdf-file` is not available with `-mcp`.
- `-no-js`, `-layout-budget`, `-reader`, `-dark`, `-ua` and search settings
  are honored. The user agent is server-wide; there is no per-tool override.
- History, cookies and storage are in memory by default. MCP never probes or
  uses the default profile. An explicit `-profile PATH` loads only cookies and
  `localStorage` from an unprotected automation profile, holds the profile lock
  for the run, and saves nothing until the `save_profile` tool is called.
- The automation engine runs in a child process by default, so an engine crash
  does not take down the MCP server or its stdio transport. The in-flight tool
  call and later calls return an `engine crashed` error; call `restart` to
  spawn a fresh engine and reopen the last page, or pass a `url`. Cookies,
  `localStorage` and the explicit profile stay in the parent and survive the
  restart; page and JavaScript state do not. `-process=single` keeps the engine
  in the server process, where a fatal runtime error also ends the server and
  cannot be restarted. The process model is described in
  [architecture](architecture.md#the-process-tree).
- `-mem-limit` applies per process in per-tab mode (the engine child and the
  MCP server parent) and to the single server process with `-process=single`.

## Profiles

`-mcp -profile PATH` loads an explicit, unprotected automation profile. The
path is required, must not be the standard profile location, and is held under
lock for the whole server run. Only cookies and `localStorage` are restored;
history, tabs, settings, zoom and graphics are ignored.

Nothing is written automatically. Call `save_profile` when the session should
be persisted:

```json
{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"save_profile","arguments":{}}}
```

It writes only the `cookies` and `storage` sections to the same `-profile`
file, creating a valid unprotected profile on the first save if the file did
not exist. Other sections already in the file are preserved. To remove the
current site's saved cookies and storage, call `clear_site_data` and then
`save_profile`. The MCP server
never uses the default profile, rejects password-protected profiles, and
reports an error instead of prompting. The file is unencrypted, so use a
dedicated automation profile and full-disk encryption. Do not expose the MCP
server as a network service.

## Client configuration

MOB3 speaks MCP over stdio, so any MCP client that can start a local command
can use it. The examples below assume `mob3` is installed at
`/usr/local/bin/mob3`; replace that path with the output of `command -v mob3`
on your machine (for example `/opt/homebrew/bin/mob3` on Apple Silicon).

All clients accept the same server arguments. `-width` controls wrapping and
coordinates, and the optional starting URL defaults to `about:home`:

```sh
/usr/local/bin/mob3 -mcp -width 100 about:home
```

### OpenCode

Add MOB3 as a global local server:

```sh
opencode mcp add mob3 --global -- /usr/local/bin/mob3 -mcp -width 100 about:home
opencode mcp list
```

Or add it by hand to `~/.config/opencode/opencode.json` (use
`opencode.json` in a project for project-local access):

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "servers": {
      "mob3": {
        "type": "local",
        "command": ["/usr/local/bin/mob3", "-mcp", "-width", "100", "about:home"]
      }
    }
  }
}
```

OpenCode reloads configuration automatically; `opencode mcp list` shows the
connection state.

### Claude Code

Add MOB3 at user scope so it is available in every project:

```sh
claude mcp add --transport stdio --scope user mob3 -- \
  /usr/local/bin/mob3 -mcp -width 100 about:home
claude mcp list
```

For a project-scoped server, put the equivalent entry in `.mcp.json` at the
project root:

```json
{
  "mcpServers": {
    "mob3": {
      "command": "/usr/local/bin/mob3",
      "args": ["-mcp", "-width", "100", "about:home"]
    }
  }
}
```

### Cursor

Create `.cursor/mcp.json` in the project, or `~/.cursor/mcp.json` for a global
server:

```json
{
  "mcpServers": {
    "mob3": {
      "command": "/usr/local/bin/mob3",
      "args": ["-mcp", "-width", "100", "about:home"]
    }
  }
}
```

Reload the MCP servers from Cursor's settings after editing the file.

### Claude Desktop

Add the server to Claude Desktop's configuration file (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "mob3": {
      "command": "/usr/local/bin/mob3",
      "args": ["-mcp", "-width", "100", "about:home"]
    }
  }
}
```

Restart Claude Desktop after changing the file.

### Other clients

Clients that use the common `mcpServers` shape can use the same entry shown for
Cursor. The only required fields are `command` and `args`; the server needs no
environment variables, URL or API key.

MCP communication is stdio-only. Stdout carries protocol messages only;
diagnostics go to stderr. Do not expose the process as a network service; there
is no authentication.

## Protocol

Messages are newline-delimited JSON-RPC 2.0.

```json
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}
{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"navigate","arguments":{"url":"https://example.com/"}}}
```

Supported methods:

- `initialize` — returns `capabilities.tools`, `serverInfo` and short usage
  instructions.
- `ping` — empty result.
- `tools/list` — tool names, descriptions and JSON schemas.
- `tools/call` — runs one tool.
- `notifications/initialized` and other notifications — acknowledged by
  silence.

Tool failures are returned as successful JSON-RPC responses whose `content`
explains the error and whose `isError` field is `true`. Protocol errors use
standard JSON-RPC error codes.

You can test the server without an MCP client:

```sh
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"navigate","arguments":{"url":"https://example.com/"}}}' \
  | ./bin/mob3 -mcp
```

## Debugging in the running browser

The interactive browser's `!` console has a **Tools** tab for read-only
inspection of the page you are looking at. Its commands mirror the inspection
tools below: `help`, `form [selector]`, `links [selector]`, `requests [limit]`,
`logs [limit]`, `source [selector]`, `snapshot`, `history` and `clear`. Results
scroll in the tab and keep the newest 500 lines, `help` lists the arguments and
selector examples, and the scrollback survives page loads. `clear` (or `cls`)
empties the Tools scrollback; the JS logs input accepts the same command to
clear the JavaScript log. A `[selector]` is an optional CSS selector such as
`#content`, `.card`, `form#search`, `input[name=q]` or `main a`; omit it to
inspect all forms/links or the full page source.

Navigation, form editing (`fill`/`select`/`toggle`/`submit`), `wait`/`wait_for`
and `screenshot` are available only through `mob3 -mcp`: the interactive event
loop owns navigation results, so those commands cannot run synchronously from
inside it.

## Tools

| Tool | Arguments | Returns |
| --- | --- | --- |
| `navigate` | `{url}` | Snapshot after loading |
| `snapshot` | `{offset?, rows?}` | Page text window, row range and next offset |
| `status` | `{}` | Page and block state as one JSON object |
| `links` | `{selector?, offset?, limit?}` | Links page with index, text, href, selector and next offset |
| `screenshot` | `{scale}` | PNG image of the current page viewport |
| `click` | `{link}` or `{text}` or `{selector}` or `{x,y}` | Snapshot after the click |
| `form` | `{selector?, offset?, limit?}` | Controls page with CSS selectors, values and next offset |
| `fill` | `{selector,value}` or `{fields}` | `filled N field(s)` |
| `select` | `{selector,value}` or `{values}` or `{text}` or `{index}` | `selected …` |
| `toggle` | `{selector,checked?}` | `… is checked` / `… is unchecked` |
| `submit` | `{selector?}` | Snapshot after navigation |
| `wait` | `{ms}` | `waited <ms>ms` |
| `wait_for` | `{selector?}` and/or `{text?}`, `{timeout_ms?}` | `found … after <ms>` |
| `type` | `{text}` | `typed` |
| `press` | `{key}` | `pressed <key>` |
| `scroll` | `{lines}` or `{pages}` or `{top}` or `{bottom}` | Scroll percentage |
| `resize` | `{width, height}` | Snapshot after reflowing at the new viewport |
| `back` | `{}` | Snapshot |
| `forward` | `{}` | Snapshot |
| `reload` | `{}` | Snapshot |
| `restart` | `{url?}` | Snapshot of the reopened page |
| `evaluate` | `{expression}` | JavaScript result as text |
| `history` | `{}` | Session history, most recent first |
| `requests` | `{limit?}` | Current page's request log and cache usage |
| `request` | `{id?}` | One request's details as JSON |
| `logs` | `{limit?}` | JavaScript console messages and errors |
| `source` | `{selector?}` | Raw decoded HTML, or one element's serialized HTML |
| `clear_site_data` | `{}` | Clear the current site's cookies, storage and resource cache |
| `set_cookie` | `{url, name, value, domain?, path?, secure?, http_only?, same_site?, expires?, max_age?}` | Set one host-side cookie |
| `cookies` | `{url, name?}` | JSON array of cookies applying to the URL |
| `settings` | `{graphics?, user_agent?, ignore_blocks?, layout_budget?}` | Read or change runtime settings |
| `save_profile` | `{}` | Save cookies and localStorage to the explicit `-profile` file |

### `navigate`

Resolves input like the URL prompt: URLs, `about:` pages, or a search query
through `-search`. Local files are not supported; `file:` URLs are rejected.
Waits for the page, meta refreshes and scripted redirects.

### `snapshot`

Returns the page as plain text starting at the first layout row, not just the
interaction viewport. A page that fits one response is returned whole; a longer
page returns one window plus a `Next` offset. Pass `offset` and optional `rows`
to read the rest without scrolling:

```json
{"offset": 1240, "rows": 200}
```

The header reports the page height, the returned layout-row range and the next
offset; `Next` is absent on the last window:

```text
URL: https://example.com/
Title: Example Domain
Page: 100x1400  Rows: 0-230 of 1400  Next: 230  Viewport: 100x27  Scroll: 0%

Example Domain
...
```

`offset` is a zero-based layout row. `rows` caps the window; omit it (or pass
0) to fill one response. Snapshot is text only and does not depend on scroll;
use `links` and `form` for link and control lists, selectors and values.

Snapshot is also monochrome: it has no ANSI escapes, image colors or image
pixels. Image regions appear as block glyphs or alt labels. To inspect images
visually, enable `graphics: blocks`, reload, and use `screenshot` from a client
that renders `image/png` content. Text-only clients can inspect image URLs,
alt text and dimensions with `evaluate`.

### `status`

Returns one JSON object describing the current page and its block state, so a
client can branch without parsing the snapshot text:

```json
{"loaded":true,"url":"https://example.com/","title":"Site blocked","http_status":403,"status":"Site blocked — browser challenge","blocked":true,"block_kind":"challenge","block_reason":"browser challenge","ignore_blocks":false}
```

`block_kind` is the stable category to branch on; `block_reason` is display
text and may name the detected product, so treat it as informational:

| `block_kind` | Meaning |
| --- | --- |
| `challenge` | An automated browser challenge (JavaScript/cookie check) |
| `captcha` | A CAPTCHA or human-verification prompt |
| `bot-protection` | A vendor bot-management interstitial |
| `firewall` | A firewall or WAF block page |
| `access-denied` | A plain access-denied response |

`status` is the browser status line, `http_status` is present only for
`http`/`https` pages, and `ignore_blocks` reports whether challenge pages are
being loaded instead of the blocked page. The newest `request` row still
carries the raw response headers, including `cf-mitigated`, when the server sent
one. A page that is not blocked reports `blocked:false` and no block fields.

### `links`

```json
{}
{"selector":"main a"}
{"offset":200,"limit":100}
```

Lists every rendered anchor in the document, including links outside the
current viewport, with the `[n]` index that `click` accepts:

```text
Links: 2
Showing: 1-2 of 2
[1] Docs -> https://example.com/docs selector="a[href=\"/docs\"]"
[2] Sign in -> https://example.com/login selector="#nav a:nth-child(2)"
```

Empty anchors, hidden anchors and anchors with no rendered content are
omitted. `selector` filters which anchors are listed (it matches the anchor,
not its containers) before paging. A response holds up to 2,000 links or about
50,000 characters; `Showing` reports the range and `Next` is the 0-based
`offset` for the following call. Most pages fit in one response.

### `form`

```json
{}
{"selector":"form#search"}
{"offset":200,"limit":100}
```

Lists every form and its controls, including fields that are outside the
current viewport. Each control shows its tag, name, type, current value or
checked state, flags (`required`, `readonly`, `disabled`) and a stable CSS
selector for the other form tools:

```text
Forms: 1
Controls: 3  Showing: 1-3 of 3
[1] form method="GET" action="/find" selector="#search"
  - input name="q" type="text" value="old" selector="#search input[name=\"q\"]"
  - select name="lang" value="fr" options=["en" "fr"] selector="select[name=\"lang\"]"
  - input name="safe" type="checkbox" state=checked value="on" selector="#search input[name=\"safe\"]"
```

Hidden inputs are omitted because they cannot be edited. Controls outside any
form are listed separately. Password input values are never printed: a
non-empty password shows `value="[redacted]"`, an empty one shows `value=""`.
Selectors prefer an `#id`, then a `form-id name` pair, then an `nth-child`
path. Pass a form or control selector to list just that form. A response holds
up to 2,000 controls or about 50,000 characters; `Showing` reports the range
and `Next` is the 0-based `offset` for the following call. A page that starts
inside a form repeats that form's header.

### `fill`

```json
{"selector":"#search input[name=q]","value":"terminal browsers"}
{"fields":{"#search input[name=q]":"terminal browsers","textarea[name=notes]":"a note"}}
```

`fill` sets text-like inputs and textareas, replacing any existing value; an
empty string clears the field. It accepts one selector/value pair or a `fields`
map of selector to value. Values honor `maxlength`, and `range` inputs accept a
number. Checkboxes, radios and selects are rejected: use `toggle` and `select`.
`fill` never submits and never requires focus, so it also works on off-screen
fields. Each change fires `input` and `change`.

### `select`

```json
{"selector":"select[name=lang]","value":"fr"}
{"selector":"select[name=tags]","values":["a","b"]}
{"selector":"select[name=lang]","text":"French"}
{"selector":"select[name=lang]","index":1}
```

Chooses by option value, visible label, or zero-based option index. Pass
`values` for a `<select multiple>` to replace the selected set. A missing value
or an out-of-range index is a tool error that lists the available options.

### `toggle`

```json
{"selector":"input[name=remember]"}
{"selector":"input[name=remember]","checked":true}
{"selector":"option[value=b]","checked":true}
```

Checks or unchecks a checkbox or radio. Omit `checked` to flip the current
state. Selecting a radio unchecks the other radios in its group, including
groups outside a form. Multi-select options can also be toggled this way. Use
`select` to choose a single-select option or replace a whole multiple selection.

### `submit`

```json
{}
{"selector":"form#search"}
```

Submits a form: runs the supported constraint validation, fires the form's
`submit` handler, builds the GET query or urlencoded POST body, navigates, and
returns a snapshot. Without a selector it uses the focused control's form, or
the page's only form. Validation failures, invalid actions and
`preventDefault()` are returned as tool errors (validation also focuses the
first invalid field), so the page does not change on failure.

### `wait` and `wait_for`

```json
{"ms":500}
{"selector":"#results","timeout_ms":5000}
{"text":"No results found","timeout_ms":2000}
{"selector":".item","text":"price","timeout_ms":5000}
```

JavaScript timers do not run on their own between tool calls. `wait` advances
the page for a number of milliseconds (default 100, maximum 10000), running due
timers, applying the DOM rebuilds they cause and waiting for navigations they
start.

`wait_for` polls until a CSS selector matches an element and/or the given text
appears in the rendered page. Text matching is case-insensitive, ignores
markup and scripts, and sees the laid-out document rather than just the
viewport. It returns `found … after <ms>` or fails with a timeout error; the
default timeout is 5000ms and the maximum is 30000ms. When both `selector` and
`text` are supplied, both must match.

Both tools return a short confirmation rather than a snapshot; call `snapshot`
afterwards when you need the page contents.

### `screenshot`

```json
{"scale":1}
```

Returns an MCP `image/png` content block of the current page viewport, plus a
short text line with the URL. `scale` runs from 1 to 4: 1 uses 8×16 pixel
cells, and each step multiplies the image. This is a terminal-cell raster, not a
browser pixel screenshot: Go Mono glyphs are used and CJK/emoji glyphs may be
missing.

Images start disabled. Call `settings` with `graphics: blocks` and reload to
include colored half-block image art. A text-only MCP client cannot use the
image block; use `snapshot` and `evaluate` for text and image metadata instead.

### `click`

```json
{"link":1}
{"text":"Sign in"}
{"selector":"input[name=q]"}
{"x":4,"y":12}
```

- `link` uses a `links` link number, including off-screen links.
- `text` clicks the most specific rendered element whose visible text matches,
  case-insensitively. Exact matches are preferred, then links and buttons over
  containers. It also matches submit-button `value` text and `aria-label`/`alt`
  fallbacks.
- `selector` uses a CSS selector. Links, inputs, checkboxes and buttons are
  clicked through their rendered cell, so normal browser click behaviour runs.
  A selector click scrolls an off-screen element into view first.
- `x`/`y` are zero-based page-viewport cells.
- Pass exactly one of the four targets.
- A link with `target="_blank"` or a named target is not followed, because the
  headless session has no tabs. The snapshot's `Status:` line says so; use
  `links` for the address and `navigate` to open it.

### `type` and `press`

`type` requires a focused input, textarea or the URL prompt. Click a field
first. A newline presses Enter; a tab presses Tab.

`press` accepts `Enter`, `Tab`, `Escape`, `Backspace`, `Delete`, arrows,
`Home`, `End`, `PageUp`, `PageDown` and `Space`, plus single characters.

### `evaluate`

Runs JavaScript in the page realm through sobek:

```json
{"expression":"document.title"}
{"expression":"JSON.stringify([...document.querySelectorAll('h2')].map(h => h.textContent))"}
```

Objects stringify as `[object Object]`; use `JSON.stringify` for structured
results. `-no-js` disables evaluation.

### `resize`

```json
{"width":120,"height":40}
```

Changes the headless viewport, reflows the current page and returns a snapshot.
Width is in columns and height in terminal rows; the minimum is `20x5`. Use it
to check responsive layouts without restarting the server. The viewport also
controls screenshot size and coordinate clicks.

### `requests`, `logs` and `source`

```json
{"limit":50}
{"limit":20}
{"selector":"main article"}
```

These expose the same diagnostics as the in-browser `!` console:

- `requests` lists the current page's in-memory request log — id, status,
  method, size, kind (`doc`, `css`, `js`, `img`, `fetch`, `xhr`) and URL —
  followed by cache bytes used. `limit` keeps the newest entries (default 100;
  0 shows all, up to the 512-entry cap).
- `request` returns one entry as JSON with id, method, URL, final URL, kind,
  status, size, elapsed milliseconds, cache state, error, content type and
  bounded response headers, including `Set-Cookie`. Omit `id` for the newest
  request. Response headers can contain session credentials, so request details
  are for trusted clients like the interactive console.
- `logs` returns JavaScript console messages and uncaught errors in order, with
  `· error` in the header when the page has a script error. `limit` keeps the
  newest entries (default 200; 0 shows all retained entries). Logs and the
  error flag reset when a new page is applied and are lost on failed loads.
- `source` returns the raw decoded HTML that was fetched, before scripts ran.
  With `selector`, it returns the serialized HTML of that element instead.
  Terminal control characters are removed. Large sources may be clipped by the
  MCP transport.

### `history`

Lists session history, most recent first; `*` marks the current entry.

### `restart`

Replaces the automation engine with a fresh one and returns a snapshot. Without
`url`, it reopens the last page; with `url`, it opens that page instead. Use it
after an `engine crashed` error, and after other failures when a clean page and
JavaScript state are wanted. Cookies, `localStorage` and an explicit `-profile`
survive because the host and profile stay in the server process. Session
history, scroll position and page state do not. In `-process=single` mode a
fatal runtime error terminates the server, so `restart` cannot recover it.

### `clear_site_data`

Clears the current page's site state: its cookies, that origin's `localStorage`
and `sessionStorage`, and cached subresources and decoded images loaded by the
page's schemeful site. Other origins and sites are untouched. The loaded page
stays as it is, so call `reload` to fetch its resources again without the cache.
It requires an `http` or `https` page. When an explicit `-profile` is in use,
the saved profile keeps its previous contents until `save_profile` is called.

### `set_cookie`

Sets one cookie in the host cookie jar for the given `url`, without loading a
page or running JavaScript. This is the way to seed HttpOnly, Secure, Domain or
Path cookies before navigating to an authenticated page:

```json
{"url":"https://example.com/","name":"sid","value":"secret","path":"/","http_only":true,"secure":true,"same_site":"lax"}
```

Optional fields are `domain`, `path`, `secure`, `http_only`, `same_site`
(`lax`, `strict` or `none`), `expires` as an RFC 3339 timestamp, and `max_age`
in seconds, where a negative value deletes the cookie. `same_site: none`
requires `secure: true`. The URL must be absolute `http` or `https`; the normal
cookie scope, name-prefix and size rules still apply, so a foreign `domain`, a
bad `__Host-`/`__Secure-` prefix or an oversized value is rejected.

The cookie is in memory only. Call `save_profile` afterward to persist it to an
explicit `-profile`, and `clear_site_data` to remove it again.

### `cookies`

Lists every cookie that applies to an absolute `http` or `https` URL, including
HttpOnly cookies, as a JSON array:

```json
[{"name":"sid","value":"secret","domain":"example.com","path":"/","secure":true,"http_only":true,"same_site":"lax","expires":"2030-01-02T03:04:05Z"}]
```

Pass `name` to return only that cookie. The list is sorted by name, domain and
path; `same_site` and `expires` are omitted when unset. Cookie values can be
session credentials, so connect only MCP clients you trust. The tool reads the
host cookie jar without changing it, and works without `-profile`.

### `settings`

Reads or changes the runtime settings that affect later requests and layout:

```json
{"graphics":"blocks","user_agent":"ExampleAgent/1.0","ignore_blocks":true,"layout_budget":"high"}
```

All fields are optional. An empty object returns the current settings.

- `graphics`: `none` or `blocks`. `blocks` loads images and renders half-block
  art in screenshots. It rebuilds the current page and may fetch images that
  were skipped earlier. It does not add colors, ANSI escapes or pixels to
  `snapshot`.
- `user_agent`: sets the User-Agent for later requests. An empty string restores
  the default. Call `reload` to refetch the current page with the new value.
- `ignore_blocks`: loads anti-bot/CAPTCHA pages instead of the blocked notice.
  Call `reload` to apply it to the current page.
- `layout_budget`: `low`, `standard`, `high` or `none`. It rebuilds the current
  page immediately, which can recover a page truncated by the layout limit.
  It does not fix network, TLS, blocked-page or script failures.

The result is JSON with the current values, `truncated`, and `reload_required`
when a change only affects later requests. Only these settings are exposed;
JavaScript, PDF, memory, certificates and profile policy remain startup
options.

## Typical agent loop

1. `navigate` a page.
2. `snapshot` to read the page text; use `links` for link numbers and
   selectors, including links below the fold.
3. `form` to get every control's selector and current value.
4. `fill`, `select` and `toggle` to set fields without focusing or scrolling.
5. `submit` to send the form, then read the returned snapshot.
6. Use `wait_for` after clicks and submissions that load content with timers,
   then `snapshot` when ready.
7. Use `click`/`type`/`press` for special widgets, `evaluate` for DOM
   extraction, `scroll` for screenshots or coordinate clicks, and `back`/
   `history` to move.
8. When a page loads wrong, check `requests` for blocked or missing resources,
   `logs` for script errors, and `source` for the markup that was fetched.

## Limitations

- **Terminal-cell rasters.** `screenshot` returns a PNG of the terminal-cell
  raster, not a browser pixel capture: MOB3 has no font rasterizer, so glyphs
  are monospaced and some CJK/emoji glyphs may be missing.
- **One page per server.** The headless session has a single page and no tab
  UI; tabs are an interactive-mode feature. Iframes are inert stubs, so there is
  no child browsing context.
- **Sized viewport.** The virtual viewport is 30 rows by default; `-width` and
  `-height` set it.
- **JavaScript is a subset.** ES modules run, but workers, service workers and
  many modern APIs are unavailable.
- **Forms.** `fill`, `select`, `toggle` and `submit` handle text fields,
  textareas, checkboxes, radios and selects. MCP file uploads and multipart form
  submission are not supported, and framework widgets that rerender from their
  own state may overwrite a value set directly.
- **Timers advance only during loads and waits.** JavaScript timers run while a
  page loads and during `wait`/`wait_for`; a timer that fires later needs one of
  those tools before its content appears. Unrelated tool calls do not pump
  timers.
- **Memory only.** Closing the server discards history, cookies and storage.
- **Local, unauthenticated server.** Use it only over a trusted local stdio
  channel.

See [Security and privacy](security.md) for the broader security model.
