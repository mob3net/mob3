# Browser and UX

Part of the MOB3 agent guidance. Start at [AGENTS.md](../../AGENTS.md) for the working
agreement, the non-negotiable constraints and the change protocol.

- **Profile (opt-in):** the `Profile` header action at the far right (with the
  `P` underlined; blue when active and unprotected, green when unlocked, red
  when locked, gray when unused; shortening to `P` when narrow), or `P`, opens
  the profile window. When another MOB3 holds the profile, the action shows a
  simple message box instead of a selectable window; a locked profile shows a
  message asking for a restart. Either message stays until Enter, Esc or a
  click dismisses it. With no file it offers Create (plain or with a password),
  snapshotting the running session; with a profile it offers Save now, Clear
  history, Clear cookies, Clear storage, Set/Change/Remove password, and Delete
  profile. Clear history empties the visited list and the saved copy immediately;
  Clear cookies empties the live jar and the saved copy, logging out of every
  site; Clear storage empties localStorage for every origin and the saved copy,
  leaving sessionStorage alone; Delete removes the profile file and stops saving.
  Confirmations default to no:
  `y`/`Y` accepts; Enter, Esc or any dismiss key cancels. The active tab's
  Back/Forward stack stays. Everything the profile knows is saved. The action is
  gray with no profile, blue
  when active and unprotected, green when unlocked, red when locked or
  unavailable, and amber when in use. A protected file is unlocked before the
  terminal enters its normal screen; the prompt names the file, Esc or Ctrl-C
  runs the session without persistence and leaves the file untouched, and an
  unprotected profile loads without a prompt. If another MOB3 holds the lock,
  startup names the lock file and asks whether to continue; Enter or `y` runs
  without persistence and Esc quits. On exit the profile saves history,
  bookmarks, open tabs, settings, cookies and `localStorage`; each restored tab also keeps
  its reader-mode and scripting preference, while explicit `-reader` or
  `-no-js` flags override the saved per-tab value. `sessionStorage` and caches
  stay memory-only.
  `-no-profile` hides the action. `-dump` and `-png` never touch a profile.
  `-mcp` never probes, but an explicit `-profile PATH` loads an unprotected
  automation profile for cookies and `localStorage`, and `save_profile` writes
  those sections back on demand.
- **Chrome:** a browser-like top bar, two rows on terminals at least five rows
  tall (one row on shorter terminals). The toolbar row holds `← Back`,
  `→`, `⟳`, `⌂`, the page title, and an underlined `?` / `Config` / `Profile` pinned to
  the far right; the `C` in Config and the `P` in Profile are underlined.
  Forward, reload and home are icon-only; Profile and Config are text actions.
  Below 80 columns Profile and Config shrink to `P` and `C`, and at very narrow
  widths help drops first, then Profile, then Config. While a page is loading,
  the reload icon becomes `×` and clicking it
  cancels the in-flight load exactly like `Esc` (status `Stopped loading`),
  then the reload icon returns. The URL row is a full-width field that becomes the editable
  `Open: …` prompt with a cursor marker while the prompt is open. A clickable
  ` 100% ` zoom badge always keeps the far-right cells of that row (one space
  on each side), and the URL or prompt text truncates before it; clicking the
  badge opens the centered Zoom window for choosing a preset with the mouse,
  arrow keys, mouse wheel or pointer hover. A plaintext `http` URL prefixes the
  field with a red `!` and the scheme so the warning survives `-no-color`;
  `https` gets no mark. While loading,
  the URL row fills from the left with a blue progress tint that eases toward
  90%, completes on finish and lingers briefly before clearing; it is driven by
  an event-loop timer only while progress is active, so idle pages stay asleep.
  The toolbar
  row uses a subtle horizontal gradient. `-no-unicode` replaces MOB3-owned
  chrome, form glyphs and generated page decoration (table rules, list markers,
  image placeholders) with ASCII equivalents (`< Back`, `R`, `[x]`, `( )`);
  fetched page content is unchanged. The tab strip occupies the title slot
  between the left and right controls, including when only one tab is open; the
  surrounding controls keep their cells. Each tab shows its number,
  title, a close `x` and an add-new `+` button. The `+` follows the last tab
  while the strip has room and stays pinned at the far right when tabs overflow.
  The active tab is solid blue and
  fully bold; inactive tabs use a gray gradient, a dimmed title and bold
  accents. In `-no-color` the active tab is still fully bold. Tabs never squeeze
  below their fixed width: when they cannot all fit, `<` / `>` scroll the strip.
- **Tabs:** every tab is its own protocol session with its own history, scroll,
  focus, find/hint state and overlays. `localStorage` is per origin and shared
  by tabs on that origin; `sessionStorage` is per tab and origin; cookies follow
  normal domain rules across tabs. Memory budgets are divided across live
  tabs. Only the active tab draws. A background tab keeps loading and updates
  its title, history and overlays, but its frames are discarded, timers are
  paused, deferred image work is canceled and progress/usage wakeups are off.
  Switching resizes the new active tab, restores its overlays and moves the
  shared presenter. Closing releases the transport and budget share; a middle
  click on a tab closes it, closing the active tab returns to the most recently
  used remaining tab, and closing the last tab exits immediately without the
  quit prompt. A click-triggered `window.open` opens one new tab and selects
  it; new-tab calls without a user gesture are blocked, while `_self`, `_top`
  and `_parent` navigate the current tab without one. A link with `target="_blank"` or
  a named target also opens and selects a new tab directly after the current
  one, while `_self`, `_top` and `_parent` stay in the current tab. There is no `window.opener`, named-window
  reuse or cross-tab scripting. While an overlay, dialog, hint or the console is open it owns the
  keyboard and pointer, so tab switching (bar clicks, keyboard cycling, number
  keys) and middle-click closing wait until it is dismissed; the URL prompt and
  find bar hand a click on another chrome control to that control in the same
  click. A page may open at most 20 interactive alert/confirm/prompt dialogs per
  document load; later calls return the non-interactive defaults and one
  warning is logged, so a timer or loop cannot reopen a modal forever. A crashed
  tab stays in the bar as `Crashed`, shows the sanitized reason in a scrollable
  content view, and does not stop the others. Pressing `r`/`Ctrl-R` or clicking
  reload attaches a fresh engine session to the same tab at the URL it was on or
  loading; history, tab position and chrome stay in place. New tabs from
  `t`/`Ctrl-T`, the `+` button and help open at the end with an empty
  focused URL prompt when no target is given; config opens the Config window on
  the current tab instead. `Ctrl-Z` reopens the most recently closed tab at its
  old strip position with its front-end history and scroll. The closed-tab
  stack keeps the last 20 tabs; page forms keep `Ctrl-Z` for undo. A link
  opened in a background tab
  is inserted directly after the active tab. Graphics mode, zoom and terminal
  cell size are browser-wide. The `MEM` readout is the active engine process:
  the whole browser process in `-process=single`, or the active tab's child
  engine in `-process=per-tab`. It is not the sum of the parent and all
  children.
- **Config:** the `Config` toolbar action (C underlined) or `C` opens a
  front-end Config window over the current page. It lists only the mutable
  options (no-js, no-pdf, ignore-blocks, home, mem-limit, layout-budget, zoom,
  text-scale, ua, search, certs, Unicode, dark mode, theme, toolbar, keys); startup
  and dump-only options are not shown. Rows marked `*` are saved with the
  profile; unmarked rows apply to the session only. The `Toolbar` row switches
  between `full` and `minimal`; minimal hides back, forward, reload and home,
  the help/config/profile actions, and the zoom/download badges, leaving the
  tab strip and URL row. The shortcuts (`Alt-Left`/`Alt-Right`, `r`, `?`, `C`,
  `P`, `Z`, `D`) still work, and the home page is reachable by typing its URL.
  The `Keys` row opens the shared JSON editor for user key bindings. The document
  is a partial override of the browser actions, applied live to every tab and
  saved in the profile. `Esc` validates, `Ctrl-C` cancels, `Ctrl-R` resets and
  `Ctrl-Y` copies. The effective map is installed browser-wide; shell dispatch
  looks up actions through it. Text inputs, prompts, overlays and dialogs keep
  their own keys, so typing and undo are never remapped. The prompt exposes only
  its suggestion-navigation actions (`prompt.suggestion.next`/`prev`); the rest
  of its editing keys stay fixed. A shared `list` context exposes line, top and
  bottom movement for history, bookmarks, Config rows, menus, downloads and
  uploads; half/page and choose keys stay local. Engine page actions are
  configurable too: scrolling, hints, find next/previous, focus traversal, copy
  and escape. Selection mode exposes `selection.*` movement, copy, toggle and
  link actions; the hint destination prompt exposes `hint.confirm.*`. The front
  end sends these engine contexts to each tab. Hint letter entry stays local
  because the letters are page-generated. A `console` context covers pane
  switching, scrolling, open/input, copy, clear and console find; console text
  entry, find text and confirmations stay local.
  Rows are chosen with `↑`/`↓` (or the mouse), `Enter`/`Space` toggles a
  checkbox or cycles a choice, `Enter` edits a text value, and `Esc` closes the
  window. Toggles and choices apply immediately; a text value applies when the
  edit is committed. A rejected value keeps the current setting and shows the
  reason in the window. `certs` accepts only `system` and `embedded`:
  certificate files are not supported. Home, search, user agent, PDF viewer,
  text scaling, JavaScript and graphics mode changes are saved with a profile,
  as are dark mode, zoom and the theme; the certificate store, blocklist
  override, memory limit and layout budget apply to the session only. The Theme
  row opens a multiline JSON editor. `Esc` validates and applies the document to
  every tab and the front-end palette; `Ctrl-C` cancels without applying,
  `Ctrl-A` selects all for replace-on-paste, `Ctrl-R` resets the built-in
  default, `Ctrl-Y` copies the current JSON through OSC 52, and clicking in the
  text places the caret. An invalid
  document keeps the editor open and shows the parse error in the footer. A theme `start` object replaces the built-in start-page content
  with plain-text art. The alignment accepts the nine positions
  `top-left`/`top`/`top-right`, `left`/`center`/`right` and
  `bottom-left`/`bottom`/`bottom-right`; vertical placement uses viewport
  height so resizing the terminal repositions the art. It is capped at 32
  lines, 200 runes per line and 8 KiB, keeps user Unicode even with
  `-no-unicode`, and is clipped by the page width. `start.fg` and `start.bg`
  set the art colours; `bg` defaults to transparent so `page.bg` shows through.
  A user who wants HTML plus art sets Home to their own page. Built-in
  `about:` pages use the fixed default page palette and do not follow the
  theme; an art start page is the exception. Every choice window
  (view, graphics, Config, Profile, Zoom, select and history) puts `›` in the
  left padding of the active row, so the cursor stays visible with colors off.
  The window
  works over any page, including reader mode.
- **MCP automation:** `-mcp` starts a headless `Automation` session and serves
  MCP over stdin/stdout instead of entering the terminal UI. It accepts an
  optional start URL, `-width` and `-height` (default 30); `-no-js`,
  `-layout-budget` and `-zoom` are honored, and images start disabled; the
  `settings` tool can switch to `graphics: blocks`, change the User-Agent or
  blocked-page handling, or raise the layout budget at runtime. Tools cover
  navigate, snapshot, status, click, link listing, form/control listing, fill, select,
  toggle, submit, wait/wait_for, type, press, scroll, resize, history navigation,
  JS evaluation, session history, diagnostics (`requests`, `request`, `logs`, `source`),
  `save_profile` and a PNG `screenshot` of the current viewport. The snapshot is text plus visible
  `[n]` links and form-control coordinates. `links` lists every rendered anchor
  (including off-screen ones) with its `[n]` index, href and selector; `click`
  also accepts visible `text` and prefers exact matches on links and buttons.
  `form` lists every form and control
  (including off-screen ones) with stable CSS selectors; `fill`, `select` and
  `toggle` set values by selector without focus or scrolling, and `submit` runs
  constraint validation and the submit handler, waits for navigation, and
  reports validation/prevented failures as tool errors. MCP file uploads and
  multipart form automation remain unsupported. `requests`, `logs` and `source` expose the
  current page's request log, JavaScript messages/errors and fetched HTML; the
  logs and request list cover the current page, reset on navigation and are
  memory-only. The screenshot is a terminal-cell raster,
  not a browser pixel capture. Stdout is protocol-only. Sessions, cookies and
  history are memory-only by default. An explicit `-mcp -profile PATH` loads
  only cookies and `localStorage` from an unprotected automation profile under
  its lock, and `save_profile` writes those sections on demand; the server
  never probes the default profile and the server is local and unauthenticated. Client
  setup for OpenCode, Claude Code, Cursor and Claude Desktop is documented in
  `docs/automation.md`.
- **Home:** `-home URL` sets the home target (default `about:home`); the
  toolbar `⌂ Home` button and startup with no URL argument open it. `about:home`
  renders the same built-in start page as `about:start`.
- **History:** `H` or `Ctrl-H` opens a front-end history overlay. It lists every page visited across all tabs,
  newest first, marks the current tab's entry, scrolls the selected row, opens
  the chosen URL in the current tab on Enter/Space or a click, and closes on
  Esc/q/× or a click outside. Each tab keeps its own back/forward stack and
  scroll restoration. `about:history` remains available as a rendered page
  with clickable links. Both use the in-memory browser-wide visited list; the
  overlay and rendered page show the latest 50 entries from a bounded
  500-entry log. The URL list is saved with a profile.
- **Bookmarks:** `B` opens a browser-wide bookmark manager. It lists saved
  pages in user order, opens the selected entry on Enter/Space or a click,
  and closes on Esc/q/× or a click outside. `a` opens a form prefilled with the
  current page URL and title, `e` edits the selected entry, `x` deletes it, and
  `J`/`K` move it down or up. The form has URL and title fields, switches with
  Tab, saves with Enter and cancels with Esc; both fields use the shared
  single-line editor and paste path. The list is capped at 500 entries, URL and
  title values are sanitised, and duplicate URLs update the existing entry.
  Without a profile the list is memory-only; a profile saves it in the reserved
  `bookmarks` section.
- **Toolbar responsiveness:** back uses a full label at 80+ columns; forward
  (`→`), reload (`⟳`), and home (`⌂`) are always icon-only.
  Help is always an underlined `?`; Profile and Config are text actions with
  `P` and `C` underlined, shrinking to `P` and `C` below 80 columns. Below
  24 columns hide back/forward/reload so the URL field stays usable; home
  remains visible down to 12 columns; below 6 hide help, Profile and Config.
  Every toolbar item is clickable via per-frame button hit regions including the
  row coordinate.
- **Keys (vim-first):** Vim-style bindings are the preferred convention and
  take priority over browser-style alternatives. `f` follows links; `Tab` and
  `Enter` remain fallbacks. Tabs use `t`/`Ctrl-T` to open, `W`/`Ctrl-W` to
  close, `Ctrl-Z` to reopen the last closed tab, `Ctrl-N`/`Ctrl-P` (or
  `Alt-Right`/`Alt-Left`, `l`/`h`) to move next/previous without wrapping, and
  `1`-`9`/`Alt-1`-`Alt-9` to select.
  The console and focused page controls keep `h`/`l` for their own movement.
  `j/k` line scroll, `Space/b`
  page scroll, `d/u` or `Ctrl-D/U` half page, `g/G` top/bottom, `Tab/Shift-Tab`
  focusable elements (links and controls; `f` hints are the quick path),
  `Enter` follow, `Ctrl-O/[` back, `Ctrl-I/]` forward (`Ctrl-I` arrives only
  with kitty key disambiguation; legacy terminals send it as Tab, so `[`/`]`
  are the portable pair; arrow keys do not navigate), `r` reload, `R` toggle
  reader mode, `J` toggle JavaScript and reload,
  `i` cycle graphics modes, `I` open the graphics menu, `+`/`-` zoom the page in/out (25% to 200%, `0`
  resets to 100%), `Z` opens the zoom window (also via the URL row's clickable
  zoom badge), `X` open the page view options window (a switch
  list navigated with Up/Down, `j`/`k`, the mouse wheel or pointer hover and
  toggled with Space/Enter, closing
  on Esc, `q`, `Ctrl-C` or `X`; the switches are Fixed elements, Sticky
  elements (off keeps sticky boxes in normal flow so they scroll with the page),
  Background images (hiding the bitmaps but keeping neutral placeholders), and
  Degrade images under text (on by default: native images fall back to
  half-block art when page text, fixed chrome or the selection caret would be
  covered; front-end windows and page modals always keep the fallback so their
  own text stays readable). The view switches are browser-wide: a change is
  broadcast to every tab, new and reopened tabs inherit it, and the set is saved
  in the profile),
  `x` label every visible fixed or sticky overlay with a red
  generated letter and close the one whose label is typed, for the rest of the
  page load (`Esc` cancels; a reload restores the element), `o`/`Ctrl-L` URL
  prompt (or `:` for a Vim-style command prompt where `q` or `:q` plus Enter
  quits like `q`), `/` find in page,
  `n`/`N` next/previous find match, `f` link hints, `F` link hints that open
  the chosen link in a background tab, `p` link hints that preview the
  destination (Enter follows, `y` copies), `E` open the full warning or error
  text when the footer had to truncate it (the footer status line is also
  clickable, and the `E` in `Error:` is underlined to advertise the key),
  `D` download the current PDF or open the download manager on other pages
  (`d` inside the manager also starts the current PDF download),
  `y` copy selected page text, the current URL when nothing is selected,
  the fallback curl command, or the whole active console section,
  and clear the page highlight, `Y` copy the whole rendered page as plain
  text (the `-dump` rows without colors or browser chrome, capped by the
  clipboard limit) for pasting into a bug report. `Ctrl-Y` copies only the
  page rows visible at the current scroll with the same metadata line, so a
  report can show what is actually on screen. The `#` metadata line carries
  `url`, `build`, `term` (columns×rows), `page` (layout columns×viewport rows),
  `rows` (document height), `scroll` (top visible document row), `zoom`,
  `dark`, `reader`, `js`, `graphics`, `cell` (pixels), `layout_truncated`,
  `copy_truncated` and `lines` (copied page rows),
  `H` session history, `?` help page in a new tab, `!` JS console, `q`/`Ctrl-C` ask for
  `y`/Enter confirmation before quitting, while `:q` plus Enter exits
  immediately. The quit confirmation takes priority over a hovered link in the
  footer and keeps its warning color; any click dismisses it like `Esc`. Do
  not move `g`/`G` or the `o` prompt to browser-style keys. `Esc` clears
  focus/selection and shows `q Quit / ? Help` in the footer; the same hint
  appears after closing the URL prompt, an input field or the JS console.
  Clicking the URL field keeps the prompt open; a press anywhere else closes
  it the same way Escape does. Inside the prompt, a click places the caret;
  hovering a suggestion row highlights it, and a click opens that URL.
  Shift+drag is left to the terminal for native text selection.
- **Terminal input:** legacy sequences and Alt prefixes decode as before. In
  kitty, WezTerm, Ghostty and foot (but not inside tmux/screen/zellij), MOB3
  pushes kitty keyboard flags `1|2|16` (`CSI > 19 u`) and pops them on exit.
  `CSI u` keys map to the same symbolic tokens, key releases are ignored, and
  the associated-text field handles shifted symbols and AltGr layouts.
  Functional keys that keep legacy encodings (arrows, Home/End, Delete, …) may
  carry a kitty event suffix (`CSI 1;5:3A`); event 3 is dropped as a release and
  repeat (event 2) behaves like a press, so a release cannot double-move the
  cursor or page.
- **Find:** `/` or `Ctrl-F` opens an incremental, case-insensitive find bar in the footer.
  Every match in the rendered page is highlighted; the current match uses a
  stronger color. `Enter` confirms the query and closes the bar, after which
  `n`/`N` navigate matches. The footer keeps showing the match count, query and
  the `n`/`N` key hint while scrolling with the keyboard, paging keys or the
  wheel; only `Esc`
  clears the search and that footer line. While the bar is open, `Down` moves to the next
  match and `Up` to the previous one, with wrap-around. `Esc` also closes the
  bar but keeps highlights; a later `Esc` clears them. The same find bar
  searches the console's HTML tab (`/` while that tab is active), including
  scrolling to and highlighting matching lines. Queries may contain spaces:
  whitespace runs collapse to one space, and phrases match across word
  fragments and wrapped lines, with every rectangle of a multi-line match
  highlighted. It works on every rendered page, including `about:help`.
  Once the bar is closed, `f` keeps its normal link-hint behavior. The
  query line takes the same Ctrl/Alt word motion and
  Alt/Ctrl+Backspace, Ctrl-W and Alt-D word deletion as the URL prompt.
- **Link hints:** `f` labels every visible link and form control by
  picking letters from the target's own text and drawing them with a yellow
  background and underline; the page text itself is unchanged. Choosing an
  editable field focuses it for typing; checkboxes and radios toggle or select,
  a single select opens its option popup, multi-select options toggle, buttons
  activate, range inputs focus for arrow adjustment, and file inputs open the
  upload browser at the last saved upload folder, or the home directory. The chosen control stays focused, so `Space`/`Enter` and the
  arrow or `h`/`j`/`k`/`l` keys keep working on it. Up to 26 targets
  use the first letter not already used by an earlier link (case-insensitive),
  so `Documentation` starts with `D` and a later `Dog` uses `o` if `d` is
  taken. On link-heavy pages a hint whose first letter is unique still shows
  only that one letter; hints that share a first letter use two adjacent
  letters from the text, never letters with a gap between them.
  Typing a letter narrows the labels, clears the already typed letters from
  the highlights and follows the link when only one matches; the key is
  case-insensitive. Unknown letters are ignored, `Esc`
  cancels, and scrolling (wheel or scrollbar) dismisses the hints. Timer-driven
  page rebuilds recompute the hints and keep the session, typed prefix and any
  pending preview confirmation instead of dismissing them. Only targets intersecting
  the viewport are
  labelled; a target with no text
  letters (such as an image link or an empty field) gets free label letters drawn inside its box.
  Controls and links inside fixed bars are labelled too, at their
  viewport-anchored position.
  While hints are shown, images are drawn as half-block art instead of native
  inline graphics, and the page is rebuilt without kitty scaled text, so
  neither terminal-side protocol can cover the hint letters. `x` reuses the
  same hint overlay for fixed and sticky boxes: labels are red generated letters
  placed in the first free visible cell of each box (the target's own text is
  not used), and choosing one detaches that element and relayouts the page for
  the rest of the load.
- **Dark mode:** the Config window toggles dark
  mode. Pages are styled with `prefers-color-scheme: dark`, so sites can serve
  their own dark CSS; `matchMedia` reflects the same scheme. When the resolved
  page background is already dark, the author palette is kept as-is. Otherwise
  a post-layout remap makes light backgrounds dark, dark text light and
  preserves hues for links, headings and accents; images are left unchanged.
  Front-end windows (config, profile, view, graphics, zoom, select, history,
  bookmarks, dialogs, download and notices) and their dimmed backdrop also use
  a dark surface.
  The preference is browser-wide: toggling it applies to every open tab, and
  new or reopened tabs start in the same state. It persists across navigation
  and reload, and `-dark` starts with it enabled, including in `-dump` mode. It
  also applies on top of reader mode.
- **JavaScript toggle:** `J` or the footer `JavaScript:on`/`JavaScript:off`
  label switches scripting off/on for the rest of the session and reloads the
  current URL, so the page's no-script fallback is applied immediately. The
  reload reuses the last method and body. The back/forward page cache is
  cleared because cached pages carry the previous mode's DOM and runtime.
  The footer reports `JavaScript off — press J to re-enable` or
  `JavaScript on`; `-no-js` and the config window set the starting state. A
  config-window change is saved as a profile setting; `J` changes the current
  tab and that per-tab state is saved with its tab. The JS console remains available
  through `!` and the `>_` icon, showing that scripting is disabled when a
  command is entered.
- **Reader mode:** `R` or the footer `Reader:on`/`Reader:off` label toggles an
  extracted article view. Extraction runs on the live DOM, prefers
  `<article>`/`<main>`/`role=main`, scores other prose containers, drops
  nav/sidebar/footer/forms/scripts and common junk-class subtrees, strips page
  CSS, and renders a filtered clone in a centered `max-width:600px` column.
  Prose paragraphs are justified, but headings stay left-aligned so a wrapped
  headline is not stretched word by word, and headings use the body text color
  without link underlines even when the source wraps them in an `<a>`. Images
  are removed entirely,
  including `alt` text and image placeholder labels; only text, headings, links,
  lists, tables, quotes and code remain. The
  original page tree, URL and history are untouched. Reader mode stays enabled
  across navigation and reload until `R` or the icon is used again: each new
  page is extracted automatically, and a page with no usable article is shown
  normally with `Reader mode unavailable` while the preference remains on.
  PDF pages behave the same way: they keep their full extracted document
  instead of being reduced to an article. The built-in history page is never
  extracted and is shown normally with `Reader mode unavailable`, because its
  links are its content; pressing `R` there reports
  `Reader mode is unavailable on the history page`.
  Toggling off restores the normal page and its previous scroll position.
  `-reader` starts with the preference on, including `-dump` mode, which prints
  the extracted view when one is available. The preference is per tab and is
  saved with that tab in a profile. The config window remains available
  while reader mode is on. Reader
  mode is a snapshot: live JS mutations are not reflected while it is active,
  and interactive controls are not available. Reader link clicks do not run the
  page's JavaScript click handlers, because the extracted clone is detached
  from the live document; document-level handlers therefore cannot cancel
  reader navigation. Same-document links with no
  fragment or a missing target (common on modal triggers) do not navigate or
  jump to the top; the footer shows `Reader mode: link is not available`
  instead.
- **Start page:** `about:home` and `about:start` render the built-in
  `startPageHTML` (no runtime fetch), with its content wrapped in `<article>`
  and the reader-mode stylesheet (`readerRules`) applied exactly. It therefore
  gets the same centered `max-width:600px` reading column and typography as an
  extracted article. Its text is justified, and it includes a native GET form
  with a full-width `q` search/URL box beside a `Go` button; submitting it
  resolves the text exactly like the `o` prompt (URL first, then the `-search`
  fallback) and works with JavaScript disabled.
  `about:history` uses the centered `max-width:900px` column shared with
  `about:help`.
- **Built-in page styling:** the generated help, history,
  blocked (“Site blocked”) and error pages share `appPageCSS`/`appPageHTML`:
  one centered 900px reading column, a 32px `h1`, and the same table, muted,
  warning and `pre` styles. Page-specific rules are appended (the blocked
  page's red heading and blue retry box), and
  page-derived text is escaped by the shell. The start page keeps
  its reader-mode column and the PDF viewer keeps its content-sized page boxes.
- **Help page:** `?` and the toolbar `?` open the built-in
  `about:help` HTML page in a new tab. Help lives as a normal rendered document (tables for
  command-line flags, keys, mouse and forms) and shows the current build
  version from `Version`, not as a one-line footer status,
  so every shortcut including `!` is visible and selectable. The flag table
  must list every option accepted by `Run`. The page includes try-it links for
  alert/confirm/prompt, a `download` example that opens the save prompt, and a
  demo form with text input, checkbox, radio, a three-option select, a
  multi-select, textarea, a file-upload
  control (shown but unsupported) and a submit button; inline handlers work
  even on pages with no `<script>` elements.
- **Focus:** focused links use a yellow background highlight on text and a
  yellow border on images; the focused URL is shown in the footer.
- **Mouse:** enable click reporting with `\x1b[?1000h`, all-motion tracking
  with `\x1b[?1003h` (needed for link hover), and SGR extended coordinates
  with `\x1b[?1006h`; disable all three on exit. SGR (`\x1b[<b;x;yM/m`) and
  legacy X10 (`\x1b[M` + 3 bytes) events, including motion reports, become
  `mouse:` input tokens. Pointer motion only records the last cell; it does not
  hit test the page. `Alt-H` or `Ctrl+click` resolves the element under the
  pointer, or under the caret in caret mode, and then shows a link target in the
  footer and marks
  the element chain as `:hover`. It also fires mouseover/mouseenter and
  mouseout/mouseleave, so CSS and JavaScript hover menus open on request.
  `Alt-P` resolves the same pointer or caret target and opens the link preview,
  providing a keyboard fallback when a terminal consumes Ctrl+click.
  Pointer hit testing uses text fragments and laid-out element boxes, so padded
  menu items stay hovered while the pointer moves between them. A paint-only
  link hover is applied in place: only the hovered link's chain and subtree are
  restyled, so color, decoration and solid background changes do not run a full
  page style pass. Form controls keep their widget paint styles; hover never
  rewrites the control surface. Hover rules that change layout, reach outside
  that subtree, use a pseudo-element or come from JavaScript use the coalesced
  full style pass. Leaving the page area clears the hover chain.
  Left press starts a drag
  selection in document coordinates; dragging updates and auto-scrolls it,
  and release keeps the highlight. Endpoints resolve to text fragments in
  layout order, so a drag inside one column does not sweep in an unrelated
  column on the same rows; a drag that starts or ends on non-text falls back
  to row coordinates. Soft-wrapped lines are joined in the copied text;
  paragraph and `<br>` breaks stay as newlines. A press
  and release on the same cell is a
  click: it follows a link using the same rectangles as keyboard focus, or
  clears focus; a download link opens the save prompt, including a PDF
  download. Middle-clicking a link opens it in
  a background tab without moving the current tab. While the URL
  prompt is open, a click on its field keeps it
  open and positions the caret; clicking another chrome control closes the
  prompt and runs that control in the same click, and clicking elsewhere merely
  closes it. When a page input has focus, a chrome click acts like Esc for the
  input and then performs the clicked action, so tabs and toolbar buttons still
  work in one click. Shift+drag reports are ignored and suppress the next
  redraw so the terminal can keep a native selection over the URL; ctrl+right
  click is the browser link-preview override. Ctrl+left click resolves hover at
  the pointer. A left click
  on the URL bar opens the URL prompt, toolbar
  buttons act on click, right click sends a page `contextmenu` event with its
  modifier flags, ctrl + right click opens the destination preview (`p`: Enter
  follows, `y` copies, Esc cancels), the
  mouse back button goes back, the mouse forward button goes forward, clicking
  the footer
  `Reader:on`/`Reader:off` toggles reader mode,
  clicking the footer
  `JavaScript:on`/`JavaScript:off` label toggles scripting for the session and
  reloads the page, clicking the footer status line opens the full warning or
  error text (also `E`), clicking the footer
  `>_` icon toggles the JS console (and closes it while open), and the wheel
  scrolls three lines. Long pages show a scrollbar
  on the right edge: click or drag it to jump through the document. Any button
  release ends a scrollbar or selection drag, even when the release report also
  carries the motion bit or lands on the toolbar, footer or outside the page,
  so a released drag can never keep following the pointer. Interactive
  layout is one column narrower than the terminal so page text, images and
  overlays never paint underneath the scrollbar column; overflowing fragments
  that still reach it are blanked before the scrollbar is drawn. `Esc`
  clears the selection. `y` copies the selected page text through the terminal
  OSC 52 clipboard sequence and then clears the highlight (subject to
  terminal/multiplexer support).
- **Keyboard selection:** `v` or `V` places a caret at the first text cell in
  the viewport. Caret mode has its own keys: `h`/`j`/`k`/`l` or arrows move by
  cell, `w`/`b` by word, `0`/`Home` and `$`/`End` to the row edges, `g`/`G` to
  the page edges, `d`/`u` half a page, and `Space`/PageDown/PageUp page. Normal
  mode keeps `h`/`l` for tabs and `0` for zoom. The view scrolls to keep the
  caret visible. `v` or `V` starts the range; movement then extends it. `f`
  follows the link under the caret and `F` opens it in a background tab while
  keeping the caret; with no link, the caret stays and the footer says so.
  `Enter` behaves like a left click on the cell: it follows a link, focuses a
  text or range input (leaving caret mode so the field cursor is visible),
  toggles a checkbox or radio, opens a select menu, or presses a button.
  Toggling and menus keep the caret for further movement. `Enter` is not
  listed in the footer hint.
  The element under the caret receives `:hover` and mouseover/mouseenter events,
  so hover menus and styles work without a mouse; range mode clears hover and
  the first `Esc` back to caret restores it. An image under the caret falls
  back to half-block art and scaled text under it is drawn at normal size, so
  the caret stays visible.
  Range mode only selects and yanks: `f`/`F` and `Enter` are ignored and the
  footer does
  not show a link. The caret hint lists `f`/`F`, `y` and appends the link
  target when the caret is on a link. `y` copies the link under the caret, or
  the page URL when there is none; in range mode it copies the selected text
  and clears the range. `Esc` steps back one
  level: a range returns to the caret at its moving end, then the caret exits. The caret is a yellow block distinct from
  the blue range, and the range ends before the caret: moving down from a line
  start selects the whole line above without the next line's first character.
  The copied text uses the same fragment and soft-wrap rules as a mouse drag.
- **Forms:** clicking a text/search/email/URL/tel/number/password input or a
  textarea focuses it and shows a block caret. Left/Right move by one
  character, Home/End by line, and in a textarea Up/Down move between logical
  lines (keeping the column); typing and Backspace edit at the caret, and a
  long focused input scrolls around the caret. Ctrl-B/F move by character;
  Alt-B/F or Ctrl/Alt+Left/Right move by word; Alt/Ctrl+Backspace, Ctrl-W and
  Alt-D delete words; Delete removes forward. Ctrl-A selects the whole value
  and paints it with a selection background: typing, Backspace or Delete
  replaces the value, and any caret move or leaving the field cancels the
  selection. Ctrl-U clears, Ctrl-K deletes to the end, and Esc finishes;
  Ctrl-Z undoes the last typing or deleting run and Ctrl-Shift-Z or Ctrl-Y
  redoes it; undo history is per field, bounded, and dropped when the page
  changes. Enter submits from other fields but inserts a newline at the caret in
  a textarea. Textareas render as at least two rows (an explicit `rows` value
  up to 12 is honoured) and wrap their value; when the value is taller than the
  widget, the caret keeps its row in view and the mouse wheel over the field
  scrolls it instead of the page. The scan is bounded so typing into a huge
  value stays cheap. A text-like control with an explicit CSS width pads its widget
  to that width; in a flex row it fills the width allocated by flex (the home
  search box is `flex:1` beside the `Go` button). `Tab`/`Shift-Tab` move
  through links and form controls in document order, wrapping at the ends;
  disabled and hidden elements are skipped, read-only fields are focusable,
  and a radio group takes one stop with arrows moving within it. `Space` or
  `Enter` activates the focused control: checkboxes and radios toggle/select,
  buttons click, links navigate, and single selects open their popup. Clicking a
  text input or textarea focuses it and places the caret at the clicked
  character. Arrows
  change a focused single select or range slider; in a multi-select they move
  the active option and `Space` toggles it. `h`/`j`/`k`/`l` act as left/down/up/right
  alternatives on focused radios, selects and range sliders, while arrows keep
  working.
  Required controls,
  `pattern`, `maxlength`, `readonly` and
  `disabled` are enforced; disabled controls are not submitted. Date, time,
  datetime-local, month and week inputs are edited as typed text with format
  validation, range inputs are sliders with clickable `-`/`+` ends and arrow
  adjustment, and color inputs accept
  `#rrggbb` and paint the field with a live swatch. Clicking a file input opens
  the upload browser at the last saved upload folder (or home). Checkboxes
  render as `☑`/`☐` and radios as `◉`/`○` (one cell each); clicking one toggles
  it (radios uncheck same-name siblings); clicking a
  select opens a centered popup listing every option, navigated with Up/Down
  or pointer hover, with the mouse wheel scrolling the list and Enter or a
  click choosing; Esc/backdrop/`×` closes it without a change. `<select multiple>` renders as an always-visible list box with every
  option on its own row; clicking an option toggles it. Submit
  buttons run their `click` handler and then submit their form on release
  unless the handler prevents default; `type=button`/`type=reset` buttons and
  buttons outside a form only run their click handlers. Clicking a `<label for>`
  or a wrapping label activates its associated control. Buttons render as
  `[ Label ]`, with empty submit/reset/button controls falling back to
  `[ Submit ]`/`[ Reset ]`/`[ Button ]`. A button too narrow for its full label
  collapses to a three-cell `[·]` marker, or `·` when even that does not fit,
  instead of a clipped word. GET forms build a query
  from named fields
  (including hidden inputs, checked checkboxes/radios and selects); POST forms
  send `application/x-www-form-urlencoded` bodies. Both
  navigate to the resolved action, and reload reuses the last method/body.
  Focusing/blurring fires `change`, editing fires `input`, toggling fires
  `input`/`change`, and submitting fires `submit` before navigation.
  `form.submit()` queues the same submission path without re-running
  validation or the `submit` event. JS exposes
  `value`, `checked` and `form` on elements. Editable fields use a prominent
  light-blue background with bold text; the focused field switches to a solid
  blue background with white text, and its placeholder/hint disappears while
  focused. A fixed-width or flex-stretched control keeps its box while typing,
  so value changes patch only that control's fragments; an auto-width control
  relayouts when its box grows or shrinks.
- **Footer:** shows the explicitly resolved Alt-H link target, status or the PDF page line on
  the left and, on the
  right, the active engine process's memory (`MEM 18MB`; per-tab mode shows the
  active tab's child, not the browser total),
  resolved `Graphics:<mode>` notices, `JavaScript:on`/`JavaScript:off` (which
  becomes red bold `JavaScript:Err` when a script fails), clickable
  `Graphics:<mode>` and `Reader:on`/`Reader:off` labels
  before the memory
  readout, and a clickable `>_` console icon pinned to the far right edge. The
  scroll percentage is not shown in the footer; the `scroll` automation tool
  still reports it.
  Clicking the `JavaScript:on`/`JavaScript:off` label toggles scripting for the
  session and reloads the current page, exactly like `J`; the console is
  opened by the `>_` icon or `!`.
  Clicking the `Graphics:<mode>` label opens the same graphics menu as `I`;
  the `i` in that label is underlined as a click hint.
  Right-side items are dropped as the terminal narrows in priority order:
  memory first, then `Reader:…`, `Dark:…` and `JavaScript`, keeping the
  `Graphics` label longest because it is the mode indicator and a click target.
  Shorter on values are padded with trailing spaces so each label keeps a
  fixed width.
  The right-side budget depends only on
  terminal width (it may use at most half the footer), so at least half is
  always kept for the left status/URL and a long message never collapses the
  right state.
  At least three blank cells
  separate the left status/link text from the right-side state. The first letter
  of the JavaScript and Reader labels is underlined to suggest the `J`/`R`
  shortcuts, even
  when the JavaScript label is in its red error state. The `E` in an `Error:`
  status is underlined to suggest the `E` details shortcut. Each
  label is blue and bold
  while its mode is on (JavaScript counts as on while scripts are enabled); the
  console icon toggles the JS console and stays
  visible and clickable inside the console view. Status text is amber and bold for warnings (module script failures, layout truncation, blocked pages/HTTP
  errors, unsupported protocols/JS links), red and
  bold for errors (`Error:`, invalid URL/form action, copy failure), and green
  for successful copy messages. The JavaScript error state clears when the JS
  console opens or a new page loads. The readout refreshes
  every two seconds.
  Memory is `runtime.MemStats.Sys`, Go's total OS memory; no `/proc` file is
  read. The readout is not repainted
  while the JS console is open, so terminal selection is not disturbed.
- **History:** the session history stores each URL with its last scroll
  position. Fragment-only `#` links push a history entry and scroll in place;
  `h`/Back and Forward return to the stored scroll position, using an in-place
  update when only the fragment changes. Visiting a different URL starts at the
  top unless it is a history entry being restored. Applied documents are kept in
  an in-memory back/forward cache, with their DOM, styles, decoded images and
  JavaScript runtime; Back and Forward restore a cached document without
  fetching, parsing or re-running scripts. Its timers pause while cached and
  resume where they left off. The cache is memory-aware: each suspended page is
  weighed once (raw source, script text, POST body, DOM with attributes and
  text, decoded image bytes, plus a conservative allowance for a live JS
  runtime and its node wrappers), pages evicted least-recently-used first until
  the total fits the derived history budget (12% of `-mem-limit`/`GOMEMLIMIT`,
  or 128 MB when unlimited), and a page heavier than half the budget is never
  cached at all, so
  one heavy document cannot pin the allowance. The newest entry is kept when
  the budget is tight, `maxCachedPages` (10) stays as a second guard, and the
  budget follows live changes to `-mem-limit`. When an evicted page held at
  least a quarter of the budget, one `debug.FreeOSMemory()` is requested and
  run between frames, returning its memory to the OS at once.
  `about:` pages and downloads are never cached.
  `location.replace` and `location.reload` update the active history entry
  instead of pushing a new one. HTTP 3xx redirects are followed inside one
  load, so only the final URL is recorded. Client redirects that happen while
  the page is still being applied are coalesced the way browsers do it: the
  redirecting document is recorded first so an entry exists, then a meta
  refresh or a load-time scripted `location.href`/`assign` replaces it, so
  Back skips the redirect page instead of landing on it and being forwarded
  again. A navigation queued after the page settled (a click or timer handler)
  still pushes a new entry. Automatic scripted and meta-refresh navigations
  stop after 20 hops with `Redirect loop stopped`; settling a load does not
  refresh the budget, so a timer-driven loop stops too. Any user input or
  navigation command clears the count. Each tab keeps at most 500 back/forward
  entries, dropping the oldest. A profile saves only the current URL and
  scroll; the back/forward stacks are not restored.
- **Stopping a page:** `Esc` aborts the in-flight load, PDF parse, script and
  synchronous style/layout pass. A layout stopped by the user keeps the partial
  frame and shows `Page stopped`; reload or navigate to resume. Pages with a
  timer or frame callback due soon and loads in progress stay armed for the
  liveness probe.
- **Stuck pages:** a tab that produces no event for 10 s after a command, while
  loading, or while a timer/frame callback is due is probed with `Ping`. If no
  `Pong` arrives within 2 s, the engine is force-stopped and the tab stays in the
  bar as `Crashed` with the probe-timeout reason in its crash view; the other
  tabs keep running. `r`/`Ctrl-R` or the reload button can restart that tab at
  its current URL without losing its history. A command that cannot be queued
  (`ErrSessionBusy`) is
  treated the same way with the write-queue reason. In the other direction, a
  frame or shell state that the engine child cannot queue because the terminal
  is behind is dropped as stale and the next draw replaces it; only one-shot
  events stay fatal. A normal slow load keeps
  producing progress events. A stuck tab cannot block another tab's input
  because the child transport write queue is bounded.
- **Loading:** navigation runs asynchronously so the UI stays responsive.
  `Esc` cancels the in-flight page, stylesheet, script and image requests and
  shows “Stopped loading”. Late results from canceled navigations are ignored
  by sequence number. Loading another URL cancels the previous load.
  In interactive mode page documents are applied and painted before their
  images: `Loader.deferImages` skips image downloads during the page load, the
  text (with alt labels) is shown immediately, and a background batch fetches
  and decodes the images without touching the DOM. Pending images are ordered
  viewport-first (visible, then within one screen, then by distance with DOM
  order as the tie-breaker) and six workers pull from that queue, taking the
  next image as soon as one finishes. Decoded results stream back in batches of
  up to 16; the event loop applies each batch and redraws, so images appear
  progressively. A batch whose images all start below the viewport does not
  reflow, repaint or blink the visible frame: the decoded images are stored on
  their nodes, and the layout is deferred until a frame's viewport reaches
  their topmost row or reaches the end of the document, where later content may
  be waiting. A batch that touches the viewport rebuilds once: fixed-size
  images and CSS backgrounds only repaint because their boxes and paint data
  are already reserved, while an intrinsic-driven image schedules a rebuild
  after the scroll settles (further scrolls push that deadline back) so a
  burst of decoded batches cannot rebuild the page repeatedly. Half-block
  text modes repaint the affected rows through the normal line diff, while
  native terminal placements or kitty scaled text force the same full repaint
  as scrolling so stale graphics cannot survive; the front end triggers it
  whenever a frame's scaled-run set differs from the previous frame, because
  the cells under a run are skipped by the line diff. Offscreen images are still
  queued after the visible ones and load eventually. While a batch is pending the URL-row progress bar stays
  visible at 90% and advances toward completion as images finish, and an idle
  footer shows `Loading images n/total` until the batch is done (`Esc` completes
  the bar and stops the batch). Navigation cancels the batch and stale results
  are discarded by page sequence. Timer-driven rebuilds queue
  another background batch instead of loading images synchronously, so scripts
  that dirty the DOM cannot block input. `Esc` cancels a running image batch
  (status `Stopped loading images`) and pauses further background loads for the
  current page; the next navigation or graphics change resumes loading. Dump
  and automation loads stay synchronous.
- **Refused schemes:** `javascript:`, `mailto:` and `tel:` links show a status
  message. `data:` is not accepted as a top-level document (`data: pages are not
  supported`); it stays available for inline images, stylesheets, scripts and
  modules.
- **URL input rules:** opening the URL prompt (`o`, `Ctrl-L`, `:` or clicking
  the URL field) prefills the current URL and selects it all, so typing replaces it
  like a normal browser address bar; Backspace clears the selection first. A
  prompt opened with `:` quits immediately when `q` or `:q` is confirmed with
  Enter. As the text changes the prompt builds a bounded dropdown of at most
  eight fuzzy, case-insensitive matches from the shared bookmarks and visited
  pages: bookmark titles are matched and shown with the URL, newer history
  breaks ties, and matching URL prefixes rank first. No row is selected until
  Up/Down or Ctrl-P/Ctrl-N moves the selection (typed history is no longer
  cycled), so `Enter` opens the typed input even when matches exist. `Tab`
  completes the selected row, or the first match when none is selected, and
  `Esc` closes the prompt immediately. The scan runs only on a
  text change over the 500-entry history cap and the bookmark list, so the
  prompt adds no background work. The prompt
  has a real cursor: Left/Right, Home/End move it, Backspace/Delete remove
  around it, Ctrl-A selects all, Ctrl-K deletes to the end, Ctrl-U clears and
  Ctrl-W deletes the previous word. Emacs/readline chords also work: Ctrl-B/F
  move by character; Alt-B/F (or Ctrl/Alt+Left/Right) move by URL word;
  Alt-Backspace, Ctrl-Backspace and Ctrl-W delete the previous word/segment;
  Alt-D, Alt-Delete and Ctrl-Delete delete the next word plus its following
  separators. A mouse click places the caret. Shift+drag
  is not app-managed selection: Shift+mouse reports that do arrive are ignored
  and no redraw is written, so terminals that handle Shift locally can select
  and copy the URL text normally.
  The caret is an overlay block cursor, not
  an inserted cell, so moving it never shifts the URL text. Bare host-like
  input becomes `https://`; `host:port` becomes `http://`; local files are not
  supported, so `file:` URLs are rejected and bare paths are never read from
  disk; relative references against a base only for `/`, `./`, `../`, `#`, `?`.
- **Search fallback:** input that contains whitespace or has no dot (for
  example `golang tutorial` or `golang`) is treated as a search query.
  `-search` takes a URL template whose `%s` is replaced with the URL-escaped
  query; the default is `https://html.duckduckgo.com/html/?q=%s` (the
  server-rendered endpoint; the main DuckDuckGo page is JS-only and renders
  blank without scripts), and an empty value disables the fallback. Valid URLs,
  `example.com`, `host:port`, `about:` and base-relative references still
  resolve as URLs. The fallback applies only to typed
  navigation and the start page's `q` search box, not link hrefs or ordinary
  form actions. Local files are not supported.
- **Non-HTML content:** a “cannot display” page is shown (plain text is shown in
  a `<pre>`); binaries are never rendered as HTML.
- **PDF pages:** a PDF response opens in the built-in text viewer instead of the
  download prompt. Every page is extracted into one continuous document. The
  viewport holds only the page text and a separator after each page: a
  right-aligned, muted `Page n` caption above a thin rule of underscores. The
  page's CSS border is not used, so the separator reads as a drawn line rather
  than a filled cell row, and there is no in-page header or header-style page
  label. The reading column is centered at the width of the widest line, and
  every page is padded to the same number of text rows (`pdfPageBox`), so the
  document scrolls like a printed book instead of jumping between differently
  sized pages. Vertical gaps wider than the page's own leading become blank
  lines, which restores the spacing after headings and between blocks that the
  PDF layout implies. Two-column prose is read column by column: a vertical
  gutter that most lines respect (wide, dense text on both sides, no internal
  table gaps) splits the page into left and right sequences, while full-width
  lines such as titles stay in flow and multi-column tables keep their printed
  row order. Runs at least 1.25× the document's body font size are
  emitted as 32px headline spans, so the existing large-type path applies: two
  rows, and kitty-scaled glyphs when graphics and text scaling are enabled.
  Text keeps its column alignment inside `pre-wrap` blocks so tables and
  multi-column pages stay readable; bold and italic come from the font name and
  flags. The footer's left status becomes
  `Page n/N (D -> Download)`, where `n` is the page under the viewport as the
  user scrolls; the hint is clickable and `D` saves the PDF. The download
  manager opens from the header badge or from a non-PDF page, where `d` also
  starts the current PDF download. On narrow terminals the hint becomes `(D)`, and
  finally only `Page n/N` remains. `-pdf-page auto|all|N` selects the
  page for `-dump`/`-png`: a dump keeps every page, `-png` renders page 1 by
  default, and `-pdf-page=all` restores the whole-document image. Both caps
  report truncation on stderr (2,000 PNG rows, 20,000 dump rows).
  Find, selection, `-dump`, `-png` and the automation snapshot treat the result
  as an ordinary page; reader mode keeps the full extracted document and
  reports `Reader mode unavailable` while the preference stays on. Notes
  replace empty output when the document is encrypted or has no readable
  pages, a truncation note is kept above the pages, and a document with no
  extractable text at all shows a per-page placeholder, while figure-only pages
  in a text document stay blank. `-no-pdf` (also in the
  config window) turns the viewer off for the session and restores the old
  “Cannot display” page and popup. Nothing is written to disk.
- **Downloads:** a link with a `download` attribute opens a save prompt with a
  file name, prefilled with the attribute value or the URL's last segment. The
  prompt shows the source site and the current download folder; `Tab` opens a
  folder selector that
  starts at the home directory, `Enter` opens a subfolder, `Space` uses the
  current folder, `h` goes to the parent and `g` returns home. The chosen
  folder is saved with the profile; without a profile it lasts for the run.
  The response is classified from its headers before the body is read: an
  attachment or a type the engine cannot display opens the prompt without
  buffering the body, and a `Content-Disposition` file name is used when
  present. `Enter` checks the destination and starts the stream, which the app
  writes through `internal/fileaccess` to a temporary file in that folder and
  renames when complete. The re-fetch applies the initiating page's local-network,
  mixed-content, redirect and cookie policy, and the manager row keeps the
  source site. An existing name is rejected at the prompt, before the
  download starts. There is no size cap and no overwrite; finished files use
  user/umask permissions. A PDF
  reached by normal navigation still opens in the viewer; a `download`
  attribute saves it like any other type. Its footer hint and `D` save the
  PDF. `D` opens the download manager on other pages, where `j`/`k` select,
  `x` interrupts, `Esc` closes without
  stopping active downloads, and the newest 20 terminal jobs are kept,
  newest first. The
  header keeps the `↓N` badge once a download has started. It is green while a
  download is running and shows the active count; when idle it is just the
  arrow. Clicking it or pressing `D` opens
  the manager. Active rows show a percentage when the server reports a length.
  With `-no-file-transfer`, the curl
  popup remains available and `y` copies its command.
- **JavaScript scope:** classic inline and external scripts run in document
  order after load and before layout. `<script type="module">` scripts are
  linked and evaluated in document order through sobek's module records:
  static `import`/`export`, relative and absolute specifiers, dynamic `import()`
  with a real namespace, and `import.meta.url`. A document `<script
  type="importmap">` resolves bare package specifiers (exact entries and
  trailing-slash prefixes; `scopes` are ignored); a specifier the map does not
  cover fails with `bare module specifier ... (no import map entry)` in the
  console instead of becoming a same-origin 404 request. Module fetches use the
  same loader, MIME rule, request log and session cache as classic scripts and
  share the module graph cache, so a dependency imported by several entry
  modules is evaluated once. In interactive mode a dynamic `import()` issued
  after the page settled loads its graph in the background and the event loop
  completes it, so a slow chunk does not block input, drawing or the image
  batch; during page load and in dump/automation runs imports stay synchronous.
  `nomodule` scripts are skipped. Custom elements
  are upgraded: `customElements.define` registers the class, and
  `document.createElement` or the first access to a parsed element of that tag
  runs the class constructor with the element node bound, so field initializers
  and `attachShadow` in the constructor see a real element (lifecycle callbacks
  are not fired and shadow content is not rendered). `template.content` is a
  real inert fragment, so markup built there clones into the page instead of
  rendering in place. DOM subset: `getElementById`,
  `querySelector(All)`, `getElementsByTagName`, `createElement`,
  `createTextNode`, attributes, `textContent`/`innerText`/`innerHTML`,
  `classList`, `style` (common properties plus `setProperty`/`cssText`),
  `appendChild`/`removeChild`/`replaceChildren`, `children`/`parentNode`, and
  `document.title`/`URL`. Element wrappers use constructor prototypes, so
  `instanceof HTMLElement`, `instanceof HTMLScriptElement`, `instanceof Node`
  and similar checks work; document, text, SVG, `CharacterData`,
  `DocumentType` and common HTML
  element constructors are exposed globally and on `window`. `<dialog>`
  elements expose `open`, `returnValue`, `show()`, `showModal()` and `close()`;
  only dialogs with the `open` attribute render, and `close()` fires `close`.
- **Events:** `Event`, `CustomEvent`, `UIEvent`, `MouseEvent`, `KeyboardEvent`,
  `FocusEvent`, `InputEvent`, `PointerEvent`, `ErrorEvent`, `MessageEvent` and
  `ProgressEvent` constructors exist; `document.createEvent` returns the
  matching type with `initEvent`/`initCustomEvent`/`initMouseEvent`, and
  `dispatchEvent` (with bubbling and `preventDefault`) works on elements,
  `document` and `window`. `stopPropagation` ends bubbling to ancestors but
  still runs the element's remaining listeners; only
  `stopImmediatePropagation` skips them, as in the DOM. `element.click()`
  dispatches a click, and clicking an `<input type=file>` from script opens the
  upload picker like a pointer click. `NodeFilter`,
  `Node.*` constants and `performance.timing`/`navigation` are present.
  Elements expose `baseURI`, `clientTop`/`clientLeft`, `nodeValue` (null),
  `isSameNode`/`isEqualNode`, `hasAttributes`, attribute-node methods,
  `checkVisibility`, element scroll no-ops, pointer-capture no-ops,
  `requestFullscreen`, and `shadowRoot` (null). `document.baseURI` follows the
  document's `<base>` element (the same URL element baseURI uses, without the
  page fragment), so script-built API URLs such as
  `new URL("api/i18n", document.baseURI)` stay under the mount point even when
  the page was opened at `#/`. `DOMParser` parses HTML into a
  detached document; `XMLSerializer` uses the HTML serializer; `DataTransfer`
  is in-memory; `document.startViewTransition` runs its callback immediately.
  `MessageChannel` delivers `postMessage` through the timer queue;
  `MutationObserver` is a no-op observer. `IntersectionObserver` and
  `ResizeObserver` report one synthetic entry per observed target via the timer
  queue (intersecting/current layout rect); `PerformanceObserver` is inert.
  `NodeList`, `HTMLCollection`, `EventTarget`, `DOMStringMap`, `CSS`,
  `ShadowRoot`, `customElements`, `Path2D`, `ReadableStream` (in-memory reader),
  `Worker` (inert) and Web Animations (`Element.animate` returns a finished
  animation) exist so feature detection succeeds. Iframes expose an isolated,
  inert `contentDocument`/`contentWindow`; writing into it never touches the
  page. Canvas `getContext("2d")` returns a
  no-op context (no pixel buffer); WebGL returns `null`. `reportError()`
  reports a value to the JS console without throwing.
- **JS globals:** `window` exposes `document`, `navigator` (matching User-Agent,
  language, platform), `location`, `performance`, `innerWidth`/`innerHeight`,
  `screen`, `self`/`top`/`parent`, `outerWidth`/`outerHeight`, `scrollX`/
  `scrollY`/`pageXOffset`/`pageYOffset`, `origin`, `isSecureContext`,
  `frames`/`length`, timers, `requestAnimationFrame`, events, `scroll`/
  `scrollTo`/`scrollBy`, `getComputedStyle` and `console`. `navigator`
  includes `sendBeacon` (accepted, not delivered). `Image`/`Audio` construct DOM elements. `document` exposes
  `location`, visibility state, `defaultView`, `domain`,
  `document.implementation`
  (`hasFeature`/`createHTMLDocument`), and image elements expose
  `src`/`alt`/`width`/
  `height`/`complete`/`natural*`. `URL`/`URLSearchParams`,
  `document.currentScript`/`baseURI`, `characterSet`/`charset`,
  `contentType`, `referrer`, `lastModified`, `adoptedStyleSheets`,
  `embeds`/`plugins`, `fullscreenEnabled`, `createComment`,
  `elementFromPoint`/`elementsFromPoint`, `document.write`/`writeln`,
  `document.cookie`, and `localStorage`/`sessionStorage` are available. Storage
  supports `getItem`/`setItem`/`removeItem`/`clear`/`key`/
  `length` plus named property reads, writes and `delete` against the same
  map. `document.cookie` reads and writes the same jar
  as HTTP requests, honors Domain/Path/Expires/Max-Age/Secure and hides
  HttpOnly cookies; it also cannot replace or delete a server-set HttpOnly
  cookie. `navigator.cookieEnabled` is true. Cookies and `localStorage` are
  saved with a profile; `sessionStorage` is not. `XMLHttpRequest` supports
  basic HTTP methods, headers, `responseText`/`response` (text/
  json/arraybuffer), status and callbacks. Same-origin requests always work;
  cross-origin requests follow the CORS rules: simple requests need
  `Access-Control-Allow-Origin` for the page origin or `*`, and a non-simple
  method or header sends an OPTIONS preflight and applies its method and header
  grants. Cross-origin credentials are not supported, and cross-origin cookies
  are not sent. It executes synchronously
  even when `async=true` and
  does not implement streaming, upload progress or timeouts. `fetch` is
  available with `Headers`, `Request` and `Response`; it follows the same
  CORS rules, resolves a promise, and supports `text`, `json`,
  `arrayBuffer` and `blob` bodies. It is likewise synchronous under the hood
  and has no streaming or upload progress; a basic `AbortController` only
  rejects a fetch that has not started. `Intl` provides
  an English-only practical subset: `NumberFormat`, `DateTimeFormat`,
  `Collator`, `PluralRules`, `RelativeTimeFormat`, `ListFormat`, `Segmenter`,
  `getCanonicalLocales` and `supportedValuesOf`, without full CLDR locale
  data. `Segmenter` supports grapheme (code points), word (letter/digit/
  underscore runs) and sentence (punctuation plus whitespace) granularities,
  with `segment()` and `containing()`. `<noscript>` is removed before styles
  and scripts are collected when JS is enabled, so no-JS styles/scripts cannot
  affect the JS page.
  `console.*`, uncaught errors and unhandled promise rejections append to a
  bounded JS log. Module scripts execute, so globals created by an entry module
  appear; an app whose entry module is only reachable through an import map or
  a bare specifier still leaves them undefined.
- **Modals:** alert/confirm/prompt, download and upload-notice modals share a
  centered box over a dimmed page backdrop. The body is fully opaque and never
  blended with the page—white, or a dark surface in dark mode—with page glyphs
  and text attributes cleared beneath it, and the backdrop outside dims both
  the page background and its text (link underlines are dropped) so content
  does not leak into the modal edges. The body also has a blank spacer row below the title bar and
  above the hint, and a `×` in the top-right corner that closes the modal with
  the mouse. Clicking the dimmed backdrop also closes the modal. While a modal
  or select popup is open, native inline images are disabled in favour of
  half-block art so terminal image placements cannot paint over the modal;
  native images return when it closes. Kitty scaled text is likewise disabled
  while a modal is open (the layout is rebuilt without it), because scaled
  glyphs are terminal-side and would be composited over the modal. The
  front-end-owned view, graphics and zoom menus report their open state to the engine, so
  the page behind them is repainted with half-block images and normal-size text
  before the window is drawn.
- **JS dialogs:** `alert`, `confirm` and `prompt` open a centered modal and
  block script execution until answered. Alert closes on Enter/Space/Esc;
  confirm uses Enter/Y for yes and N/Esc for no; prompt supports the same text
  editing keys as the URL bar. In non-interactive/dump runs, alert returns,
  confirm returns false and prompt returns null. Modals use keyboard input;
  clicking the `×` or the dimmed backdrop closes them with the mouse
  (cancelling confirm/prompt); clicking the prompt row places its caret.
- **JS console view:** `!` opens a plain-text console in the viewport. A
  one-row menu at the top has five tabs: JavaScript logs, Requests, Storage,
  HTML and Tools. The active tab is highlighted blue; only its section body is
  shown below the menu. The logs tab is active the first time, and a reopened
  console returns to the section it was last on. The window paints
  immediately when opened: it reuses the last view when the page, section and
  terminal size still match, and otherwise shows the section tabs with an
  opening placeholder until the engine's fresh window arrives. Closing
  likewise repaints the page frame cached from before the console, so neither
  direction waits for a busy engine. The JavaScript input row is part of the
  logs body, pinned to its bottom. Clicking a tab switches sections, and
  `Tab`/`Shift-Tab` or `h`/`l` cycle through the same five tabs.
  Mouse reporting stays enabled so tabs and the Logs/Tools input row can be
  clicked, and the wheel scrolls the active section (plain terminal
  drag-selection needs the Shift override). When the input row is not focused,
  movement uses the same vocabulary as the page: `j`/`k` (also Down/Up or
  Ctrl-N/P) scroll one line, `d`/`u` or Ctrl-D/U half a screen, `Space`/`b`
  (also PgDn/PgUp or Ctrl-V) a full screen, and `g`/`G` or Home/End jump to the
  ends. Steps use the visible section body, so the status row does not count.
  `:` or `Enter` (or a click on the Logs/Tools input row) focuses the input;
  typing edits a one-line expression and `Enter` evaluates it in the page
  runtime under the usual JS timeout/memory guards. The input row supports the same Ctrl/Alt
  word-motion and word-deletion keys as the URL prompt. It keeps its gray
  background while
  focused. Up/Down or Ctrl-P/Ctrl-N recall earlier inputs from the in-memory
  console history (consecutive duplicates are dropped, capped at 200 entries);
  Down past the newest entry restores the draft, and refocusing or clicking the
  input row does not reset the history position. The JS logs and Tools tabs
  keep separate histories. History is not reset by navigation.
  Input and results are appended to the log as
  `[input]` and `[result]`, the result appears above the input row, dirty DOM
  mutations rebuild the page, and `-no-js` logs that JavaScript is disabled.
  The Tools tab has its own input row at the bottom of its body and runs the
  read-only inspection subset against the live page: `help`, `form [selector]`,
  `links [selector]`, `requests [limit]`, `logs [limit]`, `source [selector]`,
  `snapshot` and `history`. `help` is shown the first time the tab opens;
  commands and results append to a scrollback that keeps the newest 500 lines
  and survives page loads; new output replaces the oldest lines, a single
  oversized result keeps its beginning with a truncation note, and
  `clear`/`cls` empties it. Long tool output wraps to the console width with a
  hanging indent; copying keeps it unwrapped. The JS logs input accepts
  `clear`/`cls` too and empties the JS log (and its error state) instead of
  evaluating JavaScript. These commands must never start or wait for a
  navigation, because the interactive event loop owns load results;
  navigational and mutating tools stay in `-mcp`.
  The console footer is identical in every section, so switching tabs only
  changes the content. Logs keeps the `JavaScript input` placeholder and Tools
  lists its commands. Requests puts `Cache: used/limit · X to clear cache` on one
  status row, Storage shows `X to clear site data`, and HTML shows `/ to search`;
  all three start one column in. HTML also keeps a blank first row above the
  source. The footer keeps the shared movement hints (`j/k d/u`, `y`, `q`,
  `Esc`) and no longer advertises the paging or top/bottom keys, which are
  still active.
  `Esc` leaves the input row when it is focused and closes the console on the
  next press; `!` closes immediately, and `q` asks to confirm quitting when
  the input row is not focused (`q` is literal text while typing). With the
  input row inactive, `y` copies the whole active section to the clipboard:
  the JavaScript log, the raw page HTML (not the wrapped display lines), the
  request list, storage, or the Tools scrollback, so long output can be taken
  without dragging a terminal selection, and the console footer hint
  advertises `y: copy all` instead of the old Shift-drag note. While the input
  row is focused `y` is ordinary text. In the Requests section, `X` asks
  `Clear the resource cache? y/N` and drops the in-memory cached CSS, JavaScript
  and images; the request list stays. In the Storage section, `X` asks
  `Clear this site's cookies and storage? y/N` and then clears the cookies the
  section lists, the origin's `localStorage` and the current tab's
  `sessionStorage`, so the page is logged out. The `×` in
  the console menu closes the console the same way `Esc` does (including the
  usual exit hint); the console footer carries no close icon of its own.
  The JS log and input draft reset when a new page is successfully applied,
  before that page's scripts run; failed loads keep the previous page's log.
  Requests list status, method, size, kind and URL (plain text, not clickable)
  for the page, CSS, scripts, images, `fetch` and XHR. Cache hits replace the
  size column with `cached`, and the status row shows cache bytes used and the
  total budget next to the clear hint; the list is in memory
  only, resets on navigation and is capped at the latest 512 entries. A
  local-network or mixed-content request blocked by the guard shows as `ERR`
  with its reason; upgraded image requests show the HTTPS URL. Long request and
  storage lines wrap to the console width with a hanging indent. Storage
  lists the current page's cookies, including HttpOnly cookies, one per line:
  `name=value`, `[HttpOnly]`/`[Secure]`/`[SameSite=…]` flags, the domain (a
  leading dot marks a domain cookie), path, and `session` or
  `expires YYYY-MM-DD`. The live `localStorage`/`sessionStorage`
  key/value pairs follow; long values wrap with a hanging indent to the console
  width, while `y` copies them unwrapped.
  HTML shows the raw decoded page source (pre-JavaScript DOM, wrapped to the
  console width and opening after a blank first row) retained as
  `Page.RawHTML`, cached per page and width; `/` starts find there.
  Timers and timer-driven redraws pause while the console is open, so a
  terminal selection is not cleared by redraws. A JavaScript alert, confirm or
  prompt opened from the console is drawn over it and owns keyboard and pointer
  input first; the console stays open underneath and resumes when the dialog is
  answered, so the engine cannot be left blocked with the console hidden. The
  full error text is kept there; the footer JavaScript label turns into red
  `JavaScript:Err` instead.
- **JavaScript events and timers:** `addEventListener`/`removeEventListener`
  on nodes, `document` and `window`; bubbling `click`; inline `onclick`
  attributes and the `onclick` property; `DOMContentLoaded` and `load`, with a
  `<body onload>` attribute run as a window load handler.
  Following a link by keyboard or mouse dispatches its `click` handlers first;
  a handler that returns false or calls `preventDefault()` suppresses
  navigation, so `href="#" onclick="…; return false"` actions work from `f`,
  Tab/Enter and clicks. If a handler throws during the click and the link has a
  real href, navigation continues anyway, so a broken page script cannot leave
  normal links dead. `setTimeout`/`setInterval`
  are pumped by a 50 ms interactive tick with a 10 ms interval floor; console
  messages go to the `!` console, `console.error` turns the footer JavaScript
  label red, and
  `alert` appears in the footer. Timer callbacks that dirty the DOM do not
  rebuild on every tick: timer-driven rebuilds are coalesced to at most once
  per `max(250 ms, 4× the previous rebuild time)`, so a page whose timers keep
  the DOM dirty spends about a quarter of one core at most on full
  style/layout passes. While that window is open, the event loop wakes at the
  remaining wait instead of immediately, so a dirty DOM cannot spin. User-input
  redraws remain immediate. Idle pages do not repaint: the event
  loop draws only after input, a load result, a resize, a JS timer that actually
  rebuilt the page, or a changed memory readout. Pending timers arm a one-shot
  deadline for the next due timer instead of waking on a fixed tick, so a page
  with no timers sleeps; this also stops graphics-protocol image placements
  from being re-sent every frame. In headless automation timers run only while
  a load is applied and during the `wait`/`wait_for` tools, which pump due
  timers, force the deferred rebuild when one is pending, and apply timer-driven
  navigations; unrelated tool calls do not advance timers.
- **JavaScript safety:** every script and callback runs under a 2-second goja
  interrupt watchdog and a per-page absolute heap ceiling checked by one sampler
  (25% of `-mem-limit`/`GOMEMLIMIT`, else 256 MB; raise `-mem-limit` to raise
  it). A page's load-time scripts share an 8-second budget
  and run at most 2,000 scripts; the rest are skipped with a console notice. Esc
  or Ctrl-C interrupts the script currently blocking the loop and cancels its
  in-flight requests; closing the tab does the same. Timer count and per-tick
  callbacks are capped. Script
  errors turn the footer JavaScript label into red `JavaScript:Err` and are
  logged for the `!` console; they do not replace the left status text. Navigation via
  `location.href`,
  `location.assign`/`replace`/`reload` is queued until the script or callback
  finishes, then starts a normal load. `<meta http-equiv="refresh">` redirects
  are followed immediately. Without a profile, storage and the cookie jar are
  in-memory only. A profile saves cookies and `localStorage`; `sessionStorage`
  stays memory-only. `XMLHttpRequest` and `fetch` use the shared cookie jar
  and User-Agent but are synchronous under the hood. There is no CSP; ES modules
  are loaded by the page loader, and `history.back`/`forward` are stubs.
- **Dump mode with JS:** `-dump` runs scripts and `DOMContentLoaded`/`load`
  synchronously so output reflects DOM changes; timers do not run in dump mode.
