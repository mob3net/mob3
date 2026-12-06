# Themes

MOB3 keeps its built-in interface colours in a theme document. You can replace
the palette, add art to the built-in start page, and save the result in your
opt-in profile.

Open the Config window with `C`, choose `Theme*`, and press `Enter` or click the
row. The theme editor is a multiline JSON editor. Press `Esc` to validate and
apply it. Invalid JSON keeps the editor open and shows the error.

Editor keys:

| Key | Action |
| --- | --- |
| `Ctrl-A` | Select the whole document, so the next paste replaces it |
| `Ctrl-R` | Restore the built-in default theme |
| `Ctrl-Y` | Copy the current JSON through OSC 52 |
| `Esc` | Validate, apply and return to the Config rows |
| `Ctrl-C` | Cancel without applying |
| Mouse click | Place the caret in the text |
| `↑`/`↓`/`←`/`→`, `Home`/`End`, `PgUp`/`PgDn` | Move and scroll the editor |

The theme is saved in the profile like the other starred Config rows. `-dump`
and `-png` never load a profile, so they keep the built-in theme. See the
[theme gallery](gallery.md) for ready-to-paste examples.

## Document shape

```json
{
  "version": 1,
  "author": "mob3",
  "name": "Example",
  "colors": {
    "chrome.header.bg": "#101820",
    "chrome.header.fg": "#e6edf3",
    "page.bg": "#0f141a",
    "page.fg": "#e6edf3",
    "page.link.fg": "#4da3ff"
  },
  "start": {
    "align": "center",
    "fg": "#7cc4ff",
    "bg": "#101820",
    "art": ["  /\\  ", " <  > ", "  \\/  "]
  }
}
```

- `version` must be `1`. A missing version means `1`.
- `author` is optional and defaults to `mob3`.
- `name` is optional, shown in the editor title and limited to 80 runes.
- `colors` maps stable token names to `#rgb` or `#rrggbb` colours.
- `start` is optional. It is described below.
- Missing colour tokens use the built-in default.
- Unknown tokens and unknown top-level fields are ignored, so newer themes can
  carry fields this build does not know.
- An invalid known token rejects the whole document. The previous valid theme
  stays active.
- A document is limited to 64 KiB.

A partial theme is valid. For example, this only changes the page canvas:

```json
{"version":1,"colors":{"page.bg":"#101820","page.fg":"#e6edf3"}}
```

## Start-page art

When `start.art` is present, the built-in start-page heading, getting-started
list and search form are removed. The art is the whole page. To show art with
your own HTML, set the Home page to a page you control.

```json
"start": {
  "align": "center",
  "fg": "#ffd166",
  "bg": "#1a1320",
  "art": ["  /\\_/\\  ", " ( o.o ) ", "  > ^ <  "]
}
```

`fg` colors the art and defaults to the built-in blue. `bg` sets the art
background and defaults to transparent, so `page.bg` shows through. The
`page.bg` token still fills the whole page viewport.

`align` accepts nine positions:

- `top-left`, `top`, `top-right`
- `left`, `center`, `right`
- `bottom-left`, `bottom`, `bottom-right`

`top`, `bottom`, `left` and `right` are aliases for the matching centered
position. Vertical placement uses the terminal viewport, so resizing the
terminal repositions the art.

Limits and rules:

- at most 32 lines
- at most 200 runes per line
- at most 8 KiB across the art block
- each `art` entry is one line; embedded newlines are rejected
- terminal controls, bidi characters and zero-width formatting are stripped
- art is plain text, never ANSI
- art keeps its Unicode with `-no-unicode`
- art wider than the terminal is clipped, not wrapped
- `start.fg` sets the art foreground
- `start.bg` sets the art background; omit it to let `page.bg` show through

## Ready-to-paste example

Open the theme editor, press `Ctrl-A` and paste the complete theme below.
Press `Esc` twice to return to the page.

### Dark hello example

```json
{
  "version": 1,
  "author": "mob3",
  "name": "Night greeting",
  "colors": {
    "page.bg": "#0f141a",
    "canvas.light": "#0f141a",
    "canvas.dark": "#0f141a",
    "chrome.footer.bg": "#0f141a",
    "chrome.footer.fg": "#9aa4b2"
  },
  "start": {
    "align": "center",
    "fg": "#00ff00",
    "art": [
      "╭────────────╮",
      "│  hello :)  │",
      "╰────────────╯"
    ]
  }
}
```

## Chrome tokens

| Token | Used for |
| --- | --- |
| `chrome.header.bg` | Header background |
| `chrome.header.fg` | Header text, buttons and URL text |
| `chrome.footer.bg` | Footer background |
| `chrome.footer.fg` | Footer text |
| `chrome.button.bg` | Header button background |
| `chrome.tab.from` | Inactive tab gradient start |
| `chrome.tab.to` | Inactive tab gradient end |
| `chrome.tab.dim.fg` | Inactive tab text |
| `chrome.url.bg` | URL field background |
| `chrome.prompt.bg` | Open prompt background |
| `chrome.selected.bg` | Selected prompt text and active tab background |
| `chrome.gradient.bg` | Header top-row gradient end |
| `chrome.link.fg` | Footer links and clickable labels |
| `chrome.title.fg` | Page title in the tab bar |
| `chrome.progress.bg` | URL field loading progress |
| `chrome.white` | Text on selected surfaces: active browser tab and prompt caret |
| `chrome.find.bg` | Find bar background |
| `chrome.find.fg` | Find bar text |
| `chrome.find.caret.fg` | Find bar caret foreground |
| `chrome.find.caret.bg` | Find bar caret background |

## Overlay and dialog tokens

`overlay.*` applies to Config, Profile, Downloads, History, select, notice,
prompt, dialog and other modal windows. `overlay.dark.*` overrides them while
dark mode is on.

| Token | Used for |
| --- | --- |
| `overlay.bg` | Window background |
| `overlay.fg` | Window text |
| `overlay.border` | Window title, border and close button |
| `overlay.title.fg` | Window title text |
| `overlay.dim.bg` | Dimmed backdrop |
| `overlay.dim.fg` | Dimmed window text |
| `overlay.active.bg` | Selected row background |
| `overlay.active.fg` | Selected row text |
| `overlay.input.bg` | Inline input background |
| `overlay.caret.fg` | Inline input caret foreground |
| `overlay.info.fg` | Informational text |
| `overlay.warn.fg` | Warning text |
| `overlay.error.fg` | Error text |
| `overlay.ok.fg` | Success text |
| `overlay.dark.bg` | Dark-mode window background |
| `overlay.dark.fg` | Dark-mode window text |
| `overlay.dark.border` | Dark-mode border and title |
| `overlay.dark.title.fg` | Dark-mode title text |
| `overlay.dark.dim.bg` | Dark-mode backdrop |
| `overlay.dark.dim.fg` | Dark-mode dimmed text |
| `overlay.dark.active.bg` | Dark-mode selected row |
| `overlay.dark.active.fg` | Dark-mode selected row text |
| `overlay.dark.input.bg` | Dark-mode inline input |
| `overlay.dark.caret.fg` | Dark-mode input caret foreground |
| `overlay.dark.info.fg` | Dark-mode informational text |
| `overlay.dark.warn.fg` | Dark-mode warning text |
| `overlay.dark.error.fg` | Dark-mode error text |
| `overlay.dark.ok.fg` | Dark-mode success text |

## Console, hints, status and scrollbar

| Token | Used for |
| --- | --- |
| `console.bg` | Console body background |
| `console.fg` | Console text |
| `console.header.bg` | Console tab strip background |
| `console.footer.bg` | Console input and footer background |
| `console.active.bg` | Active console tab background |
| `console.active.fg` | Active console tab text |
| `console.dim.fg` | Console hints and secondary text |
| `console.match.bg` | Console find match |
| `console.current-match.bg` | Current console find match |
| `console.match.fg` | Console match text |
| `console.caret.fg` | Console caret foreground |
| `console.caret.bg` | Console caret background |
| `hint.bg` | Link-hint label background |
| `hint.fg` | Link-hint label text |
| `hint.match.bg` | Highlighted hint target |
| `hint.match.fg` | Highlighted hint text |
| `scrollbar.track` | Page scrollbar track |
| `scrollbar.thumb` | Page scrollbar thumb |
| `status.warn` | Warning status |
| `status.error` | Error status |
| `status.success` | Success status |
| `status.header.green` | Green header action |
| `status.header.blue` | Blue header action |
| `status.header.red` | Red header action |
| `status.header.amber` | Amber header action |
| `status.header.gray` | Gray header action |
| `status.crash.bg` | Crashed-tab background |
| `canvas.light` | Blank content canvas before a frame |
| `canvas.dark` | Blank canvas in dark mode |

## Page and form tokens

These set defaults for web pages that do not provide their own colours. Author
CSS always wins. Built-in `about:` pages keep the fixed default palette and do
not follow the theme; start-page art is the exception.

| Token | Used for |
| --- | --- |
| `page.bg` | Page background |
| `page.fg` | Page text |
| `page.link.fg` | Default link text |
| `page.muted.fg` | Secondary text, captions and preformatted text |
| `page.border` | Default borders, table rules and horizontal rules |
| `page.code.bg` | Inline code and preformatted background |
| `page.table.header.bg` | Table header background |
| `page.form.border` | Form control border |
| `page.form.bg` | Form control background |
| `page.form.fg` | Form control text |
| `page.warn.bg` | Warning block background |
| `page.warn.border` | Warning block border |
| `page.warn.fg` | Warning block text |
| `blocked.title.fg` | Blocked-page title |
| `blocked.try.bg` | Blocked-page retry box background |
| `blocked.try.border` | Blocked-page retry box border |
| `pdf.note.fg` | PDF viewer note |
| `pdf.page-number.fg` | PDF page number |
| `pdf.rule.fg` | PDF page separator |
| `selection.bg` | Text selection background |
| `selection.fg` | Text selection text |
| `page-selection.bg` | Selected form/input text background |
| `page-selection.fg` | Selected form/input text |
| `caret.bg` | Selection caret background |
| `caret.fg` | Selection caret text |
| `focus.bg` | Focused link background |
| `focus.fg` | Focused link text |
| `page.hint.bg` | Page hint label background |
| `page.hint.fg` | Page hint label text |
| `page.hint.match.bg` | Dismiss hint target |
| `page.hint.match.fg` | Dismiss hint text |
| `page.find.match.bg` | Page find match |
| `page.find.current.bg` | Current page find match |
| `page.find.match.fg` | Page find match text |
| `image-placeholder.bg` | Missing-image label background |
| `background-placeholder.bg` | Background-image placeholder |
| `control.bg` | Form control surface |
| `control.fg` | Form control text |
| `control.disabled.bg` | Disabled control background |
| `control.disabled.fg` | Disabled control text |
| `control.readonly.bg` | Read-only control background |
| `control.readonly.fg` | Read-only control text |
| `control.checked.bg` | Checked or focused control background |
| `control.checked.fg` | Checked or focused control text |
| `control.selected.bg` | Selected option background |
| `control.selected.fg` | Selected option text |
| `iframe.fg` | Reserved iframe label text |
| `iframe.bg` | Reserved iframe box and border |
| `page.white` | Contrast fallback text on dark surfaces |

## Compatibility

The token table is designed to grow without breaking old themes:

- adding a token never changes an existing one
- removing a UI element leaves its old token harmless and ignored
- renaming a token keeps the old name as an alias for at least one schema
  version
- missing tokens always fall back to the built-in default
- an unknown `version` is rejected rather than guessed

The editor's `Ctrl-Y` always copies a complete document, including tokens you
did not change. That is the easiest way to start a new theme.
