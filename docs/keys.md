# Keyboard and mouse

Press `?` inside MOB3 for the built-in `about:help` page, which is the canonical
key, mouse and form reference for the running build.

## Page navigation

| Key | Action |
| --- | --- |
| `j` / `k` | Scroll one line down / up |
| `Space` / `b` | Scroll one screen down / up |
| `d` / `u` (or `Ctrl-D` / `Ctrl-U`) | Scroll half a screen down / up |
| `g` / `G` | Top / bottom of the page |
| `Tab` / `Shift-Tab` | Next / previous link or form control |
| `Enter` | Follow the focused link, submit the focused field, or insert a newline in a textarea |
| `Ctrl-O` / `[` | Back |
| `Ctrl-I` / `]` | Forward (Ctrl-I needs kitty key reporting; legacy terminals send Tab, so `]` is the portable key) |
| `r` / `Ctrl-R` | Reload |
| `R` | Toggle reader mode |
| `J` | Toggle JavaScript and reload the page without or with scripts |
| `i` | Cycle through the available graphics modes (no reload) |
| `I` | Open the graphics menu and choose full graphics, blocks or none (no reload) |
| `+` / `-` | Zoom the page in / out (25% to 200%). Fixed pixel layout, spacing, images and large kitty headings grow; body text keeps its size and line height |
| `0` | Reset zoom to 100% |
| `Z` | Open the zoom window to choose a preset with the mouse, arrow keys, mouse wheel or pointer hover |
| `X` | Open the view options window (Fixed elements, Sticky elements, Background images, Degrade images under text); `Space`/`Enter` toggles the selected switch, and the mouse wheel or pointer hover moves the highlight. View options apply to every tab and are saved in the profile |
| `x` | Label every visible fixed or sticky overlay with a red letter, then type a label to close that overlay for the current page load; `Esc` cancels, and a reload restores the element |
| `o` / `Ctrl-L` / `:` | Open the URL prompt (`:` also accepts `q` to quit immediately) |
| `/`, `Ctrl-F` | Find in the page, or in the console HTML tab |
| `n` / `N` | Next / previous find match |
| `f` | Highlight letters in the visible links and follow one by typing them |
| `F` | Open the chosen link in a background tab after the current one |
| `p` | Preview a destination by typing its link hint (`Enter` follows, `y` copies, `Esc` cancels) |
| `Alt-P` | Preview the link at the mouse pointer, or under the caret in caret mode |
| `v` / `V` | Place a keyboard selection caret and start a range; see [Selection](#selection) |
| `E` | Open the full warning or error message that the footer truncated (the `E` in `Error:` is underlined) |
| `D` | On a PDF, download the document; elsewhere open the download manager (`d` inside the manager also downloads the current PDF) |
| `y` | Copy selected text, the current URL when nothing is selected, the download curl command, or the whole active console section |
| `Y` | Copy the whole rendered page as plain text (no colors or browser chrome) for pasting into a bug report; the first line is a `#` metadata line with URL, sizes, zoom and modes |
| `Ctrl-Y` | Copy only the page rows visible at the current scroll, with the same metadata line |
| `Alt-H` / `Ctrl+click` | Resolve page hover at the mouse pointer, or at the caret in caret mode |
| `H` / `Ctrl-H` | Session history; `x` deletes the selected entry |
| `B` | Open the bookmark manager |
| `P` | Profile window: create a profile, save now, clear history, cookies or storage, delete the profile, and set/change/remove a password |
| `C` | Open the config window |
| `t` / `Ctrl-T` | Open a new tab at the end with an empty URL prompt |
| `W` / `Ctrl-W` | Close the active tab and return to the previously used tab; closing the last tab exits without confirmation |
| `Ctrl-Z` | Reopen the most recently closed tab at its old position |
| `Ctrl-N` / `Ctrl-P` (or `Alt-Right` / `Alt-Left`, `l` / `h`) | Next / previous tab without wrapping |
| `1`-`9` / `Alt-1`-`Alt-9` | Select a tab by its number in the tab strip |
| `?` | Help page (the toolbar help button is an underlined `?`) |
| `!` | JavaScript console |
| `q` / `Ctrl-C` | Ask to confirm quitting (`y`/`Enter` quits; any other key cancels) |
| `:q` | Exit immediately (in the `:` prompt) |
| `Esc` | Stop loading, a running script or a synchronous layout, leave a field, clear a selection, or show the exit hint |

Back and Forward remember the scroll position you last had on each history
entry. In-page `#` links become history entries too, so `h` returns to where you
were before following the anchor, and Forward returns to the anchored section.
If only the fragment changes, the page is not reloaded.

Zoom changes how many CSS pixels one terminal cell represents, from 25% to
200% in preset steps. Use `-zoom N` at launch to start at another level. It is not text scaling: glyphs stay one cell per
character and lines keep their normal height, so text stays readable while
fixed pixel widths, padding, borders, images and kitty scaled large headings
grow or shrink. The CSS viewport shrinks or grows with the ratio, so responsive
pages reflow and percentage columns keep filling the terminal. Zoom lasts for
the session and a profile saves it for the next run; it applies to every page,
including pages restored from the back/forward cache. The URL row always shows the current level as a clickable
badge at its far right; clicking it opens a window where a preset can be chosen
with the mouse, the arrow keys or the mouse wheel, then `Enter`.

## Console

`!` or the `>_` footer icon opens the console. Inside it, `:` or `Enter` focuses
the input row (Logs, or Tools while that tab is active), `Tab`/`Shift-Tab` or
`h`/`l` switch sections, `j`/`k` and `g`/`G` scroll the active section, and `y`
copies the whole active section (the logs, the raw page HTML, the request list,
storage, or the Tools scrollback).
In the Requests section, `Enter` toggles human-readable details for each
request — status, size, elapsed time, final URL, content type, error and
response headers — and `X` clears the in-memory resource cache after a `y/N`
confirmation; cookies, storage and the request list are untouched. In the
Storage section, `X` clears this site's cookies plus the origin's `localStorage`
and the current tab's `sessionStorage` after a `y/N` confirmation, which also
logs the page out.
Clicking a tab switches sections, clicking the Logs or Tools input row focuses
it, and the `×` in the console menu closes it; the wheel scrolls the active
section. A JavaScript alert, confirm or prompt opened from the console is
drawn over it and must be answered before the console takes input again. `Esc`
leaves the input row first and closes the console on the next press; `!` closes
it immediately.

## URL prompt

`o`, `Ctrl-L`, `:` or clicking the URL bar opens the prompt prefilled with the
current URL and selected. Typing replaces the selection; `Backspace` clears it first.
`:` is a Vim-style command prompt: `q` or `:q` plus `Enter` exits immediately,
without the confirmation that `q` asks for. As you type, a dropdown under the
URL row suggests matching bookmarks and visited pages; matching is fuzzy and
case-insensitive, bookmarks carry their titles, and the newest history ranks
first. Nothing is highlighted until you press `Up` or `Down`, so `Enter` opens
exactly what you typed even when fuzzy matches exist. When the dropdown has no
matches, or the prompt is empty or freshly opened, `Up`/`Down` recall previously
submitted prompt inputs instead. The list is shared across open tabs. The
dropdown stays hidden while recalling history; typing or pasting resumes
suggestions.

| Key | Action |
| --- | --- |
| `Up` / `Ctrl-P` | Move the suggestion selection up, or recall the previous prompt input when no suggestions are shown |
| `Down` / `Ctrl-N` | Move the suggestion selection down, or return toward the draft input when no suggestions are shown |
| `Tab` | Complete the selected suggestion, or the first match when none is selected |
| `Enter` | Open the selected suggestion, or the typed text when none is selected |
| `Esc` | Close the prompt |
| `Left` / `Right` | Move one character |
| `Home` / `End` | Start / end |
| `Ctrl-B` / `Ctrl-F` | Move one character |
| `Alt-B` / `Alt-F` | Move one word |
| `Ctrl-Left` / `Ctrl-Right` | Move one word |
| `Alt-Left` / `Alt-Right` | Move one word |
| `Backspace` / `Delete` | Delete around the caret |
| `Alt-Backspace` / `Ctrl-Backspace` | Delete the previous word or URL segment |
| `Ctrl-W` | Delete the previous word or URL segment |
| `Alt-D` / `Alt-Delete` / `Ctrl-Delete` | Delete the next word plus separators |
| `Ctrl-A` | Select all |
| `Ctrl-K` | Delete to the end |
| `Ctrl-U` | Clear |
| `Ctrl-C` / `Esc` | Close without navigating |
| `Enter` | Navigate |

A mouse click places the caret. Shift+drag is left to the terminal for native
selection. Input is resolved as a URL first, then through the `-search`
fallback.

## Find

`/` or `Ctrl-F` opens the incremental find bar. Typing searches case-insensitively and
highlights every match. `Enter` confirms and closes the bar; `n`/`N` then move
between matches, and the footer shows the match position with the `n`/`N` hint.
`Down`/`Up` also move while the bar is open. `Esc` closes the
bar but keeps highlights; a later `Esc` clears them. After the bar closes, `f`
keeps its normal link-hint behavior.

The find bar supports the same word-editing keys as the URL prompt.

## Link hints

Press `f` to follow a link. It marks the links visible in the current viewport
by highlighting letters from the link's own text with a yellow background and
an underline. Form controls are labelled the same way: text fields focus,
checkboxes and radios toggle, a select opens its options, multi-select options
toggle, and buttons activate. The chosen control stays focused for Space/Enter
and arrow or h/j/k/l keys. The page text is never changed. Up to 26 links
the first letter not already used by
another link is highlighted (case-insensitive), so `Documentation` uses `D` and
a later `Dog` uses `o` if `d` is taken. On link-heavy pages a hint whose first
letter is unique still shows only that one letter; hints sharing a first letter
use two adjacent letters, with no gap between them. Type the highlighted letters to follow the link; either case works. Press `F`
instead of `f` to open the chosen link in a background tab, or `p` to see the
resolved destination highlighted in yellow in the footer and confirm with
`Enter` or `y` before navigating; `Esc` or `n` cancels.
If several labels share a first letter, the others disappear, the typed letter
is no longer highlighted, and only the remaining letters stay marked. Unknown letters are ignored. `Esc`
cancels hint mode, and scrolling with the wheel or scrollbar also dismisses the
hints. Links outside the viewport are never labeled. A link with no text, such
as an image link, gets free label letters drawn inside its box without
brackets. While hints are shown, images are rendered as half-block art so the
terminal's inline image protocol does not cover the hint letters.

## Selection

`v` or `V` places a yellow caret at the first text cell in the viewport. In
caret mode `h`/`j`/`k`/`l` or the arrows move by cell, `w`/`b` by word,
`0`/`Home` and `$`/`End` to the row edges, `g`/`G` to the page edges, `d`/`u`
half a page, and `Space`/`PageDown`/`PageUp` a page; the view scrolls to keep the
caret visible. Pressing `v` or `V` again starts a range from the caret, and
further movement extends it. `f`/`F` follow the link under the caret (`F` opens
it in a background tab and keeps the caret), and `Enter` follows a link or acts
on the form control under the caret: it focuses a text or range input, toggles a
checkbox or radio, opens a select menu, or presses a button. `y` copies the
link under the caret, or the page URL when there is no link; in range mode it
copies the selected text and clears the range. `Alt-P` previews the link under
  the caret. `Esc` steps back
from a range to the caret, then exits caret mode. Range mode only selects and
copies, so `f`/`F` and `Enter` are ignored there. The caret drives page hover and
keeps images as half-block art so it stays visible.

## Forms

`Tab`/`Shift-Tab` move through links and form controls in document order.
A focused checkbox, radio, button or link is activated with `Space`/`Enter`;
arrows change radio groups, single selects and ranges, and move the active
option in a multi-select, where `Space` toggles it. On radios, selects and
ranges, `h`/`l` work like Left/Right and `j`/`k` like Down/Up.

Click a text input or textarea to focus it and place the caret at the clicked
character, then type; click the input row of a JavaScript prompt dialog the same
way. The focused field shows a block caret. A textarea taller than its widget
scrolls to keep the caret in view, and the mouse wheel over it scrolls the field
rather than the page.

| Key | Action |
| --- | --- |
| `Left` / `Right` | Move by character |
| `Home` / `End` | Start / end of line |
| `Up` / `Down` | Move between lines in a textarea |
| `Alt-B` / `Alt-F` | Move by word |
| `Alt/Ctrl+Backspace`, `Ctrl-W` | Delete the previous word |
| `Alt-D` / `Alt-Delete` / `Ctrl-Delete` | Delete the next word |
| `Backspace` | Delete backwards |
| `Delete` | Delete forwards |
| `Ctrl-A` | Select all; typing, `Backspace` or `Delete` replaces the whole value |
| `Ctrl-K` | Delete to the end |
| `Ctrl-U` | Clear |
| `Enter` | Submit (or insert a newline in a textarea) |
| `Esc` | Leave the field |

Checkboxes and radios toggle on click. A `<select>` opens a popup; use
`Up`/`Down` and `Enter`, the mouse wheel or pointer hover to move the highlight,
or click an option. `<select multiple>` renders as a
list box; clicking an option toggles it. A file input opens the upload browser;
the app streams the selected file into the multipart form.

## Bookmarks

`B` opens the browser-wide bookmark manager. `j`/`k` or `Up`/`Down` select a
row, `Enter` or `Space` opens it in the current tab, and `Esc`/`q` closes the
window; clicking a row opens it too, and the wheel scrolls the list. `a` opens a form prefilled with the current page URL and title, `e`
edits the selected bookmark, and `x` deletes it. `J`/`K` move the selected
bookmark down or up. In the form, `Tab` switches between the URL and title
fields; `Enter` saves and `Esc` cancels. The fields use the normal URL-prompt
editing keys, including `Ctrl-A`, word motions and paste.

Bookmarks are kept in memory for the session. With a profile they are saved
with history, tabs, settings, cookies and storage.

## Downloads

A download link or non-document response opens a save prompt with a file name,
the source site and the current download folder. The prompt appears once the
response headers show a download, before the body is read, and a
`Content-Disposition` name is used when the server supplies one. `Enter` starts the download; `Tab` opens the
folder selector at the home directory. In the selector, `Enter` opens a
subfolder, `Space` uses the current folder, `h` goes to the parent, `g` returns
home and `Esc` goes back to the file name. With the mouse, hover highlights a
folder; click a subfolder to open it or the “Use this folder” row to choose the
current folder. The chosen folder is saved with the profile.
Once a download has started, the `↓N` badge stays in the header next to the
zoom level. It is green while a download is running and shows the active count;
when idle it is just the arrow. Click it to open the manager; `D` opens it on
non-PDF pages. On a PDF, `D` downloads the document instead. Active rows show
a percentage when the server reports a length.

In the manager, `j`/`k` select a row, `x` interrupts the selected active
download, `r` refreshes, `d` starts a download of the current PDF page, and
`Esc`/`q` closes the window. Closing it does not stop active downloads. The
manager keeps the newest 20 finished downloads, newest first.

With `-no-file-transfer`, local PDF input, uploads and download writes are
disabled; the curl popup remains available and `y` copies its command.

## Uploads

Clicking a file input opens a file browser at the last upload folder saved in
the profile, or your home directory when none is saved. `Enter`
opens a folder or chooses the highlighted file, `h`/`Backspace` goes to the
parent, `g` returns home and `Esc` cancels. The app streams the chosen file into
the multipart form without passing the path to the page. Uploads are disabled
by `-no-file-transfer`.

## Mouse

- Move the pointer without triggering page hit testing. `Alt-H` or
  `Ctrl+click` resolves the element under the pointer, shows a link target in
  the footer, and applies CSS `:hover` plus mouse-over/enter events. In caret
  mode, `Alt-H` resolves the element under the caret instead. This keeps wheel
  scrolling and caret movement cheap on large pages. Leaving the page clears
  the hover state. `Alt-P` previews the link at the pointer, or under the caret,
  without needing a mouse modifier; it is the fallback when a terminal consumes
  Ctrl+click for its own context menu.
- Drag to select page text; `y` copies it through OSC 52. With no
  selection, `y` copies the current URL.
- Click a link to follow it; a download link opens the save prompt, including a `.pdf` download. A PDF reached by normal navigation opens in the viewer. With `-no-file-transfer` the `curl` popup is shown instead.
- Middle-click a link to open it in a background tab after the current one.
- Middle-click a tab to close it; closing the last tab exits without confirmation.
- Click the URL bar to open the prompt; click outside to close it.
- Click in the prompt to move the caret.
- Hover a suggestion in the URL dropdown to highlight it; click to open it.
- Click the zoom badge at the right end of the URL row to open the zoom window
  and choose a preset.
- Click `←`, `→`, `⟳`, `⌂`, History, Help, `Profile` or `Config` in the toolbar.
- The Config window's `Toolbar` row can switch to `minimal`, which hides the
  navigation, help, config, profile, zoom and download controls and leaves the
  tab strip and URL row. Their shortcut keys keep working.
- Right click is delivered to the page as a normal `contextmenu` event, including
  `mousedown`/`mouseup` with button 2, so menus implemented in JavaScript work.
- Ctrl + right click a link previews its URL instead; `Enter` follows, `y`
  copies it through OSC 52, and `Esc` cancels. Shift + right click, when the
  terminal forwards it, stays a page event with `shiftKey` set.
- Any click dismisses the quit confirmation, like `Esc`.
- The mouse back/forward buttons navigate.
- Click `Graphics:<mode>` to open the graphics menu, like `I`.
- Click `Reader:on`/`Reader:off`,
  `JavaScript:on`/`JavaScript:off` or the `>_` icon in the footer.
- The wheel scrolls three lines; drag the right-edge scrollbar to jump.

Shift+mouse reports from the terminal are ignored so the terminal can keep a
native selection over the URL. Terminal-native selection needs the terminal's
Shift override.

## Terminal support

MOB3 enables the kitty keyboard protocol in detected kitty, WezTerm, Ghostty
and foot terminals. That makes `Esc`, modified keys, `Shift-Tab` and key
releases reliable. Multiplexers (tmux, screen, zellij) are excluded because
their forwarding is inconsistent.

## Custom key bindings

MOB3 ships a default key for every browser action. This section lists every
action ID, its default keys, and the JSON document that overrides them.

### Changing bindings

Open Config with `C`, choose `Keys*` and press `Enter`. The Keys editor is the
same multiline JSON editor as the theme: `Esc` validates and applies, `Ctrl-C`
cancels, `Ctrl-A` selects all, `Ctrl-R` resets to the default document, and
`Ctrl-Y` copies the document. A profile saves the result; without a profile it
lasts for the session.

The document is a partial override over the built-in browser bindings:

```json
{
  "version": 1,
  "name": "My keys",
  "bindings": {
    "browser.config": ["C", "x"],
    "tab.new": ["t", "ctrl-t"],
    "tab.close": ["W"]
  },
  "unbind": ["browser.bookmarks"]
}
```

- `bindings` replaces the keys for the listed actions only. Unlisted actions
  keep their defaults.
- A value may be one string or an array of strings.
- `[]` or an `unbind` entry removes all keys for an action.
- Unknown action IDs are ignored, so a newer document still loads.
- Key names are case-sensitive. Valid names include `a`, `G`, `?`, `!`, `[`,
  `space`, `enter`, `tab`, `backtab`, `home`, `end`, `pgup`, `pgdn`, `insert`,
  `delete`, `backspace`, the arrows, and modifier forms such as `ctrl-z`,
  `alt-left`, `shift-up` and `alt-shift-left`.
- A key used by two actions is an error naming both actions. Remap or unbind the
  other action in the same document to resolve it.
- A keymap with an invalid known action or key is rejected as a whole; the
  previous bindings stay active.
- `browser.abort` is fixed at `Ctrl-C`, and `Esc` is reserved for closing
  contexts. An action that already owns `Esc` or `Ctrl-C` by default may keep it
  when remapped; other actions cannot take it. The document must leave at least
  one key for `browser.config`, so the settings window cannot be locked away.

Bindings apply only while the page surface has focus. Text inputs, the URL
prompt, find bar, console and dialogs keep their own keys, so typing and undo
are never remapped.

### Browser actions

| Action | Default keys |
| --- | --- |
| `browser.back` | `Ctrl-O`, `[` |
| `browser.forward` | `Ctrl-I`, `]` |
| `browser.reload` | `r`, `Ctrl-R` |
| `browser.quit` | `q` |
| `browser.abort` | `Ctrl-C` (fixed) |
| `browser.reader` | `R` |
| `browser.javascript` | `J` |
| `browser.prompt` | `o`, `Ctrl-L` |
| `browser.prompt.vim` | `:` |
| `browser.find` | `/`, `Ctrl-F` |
| `browser.history` | `H`, `Ctrl-H` |
| `browser.bookmarks` | `B` |
| `browser.config` | `C` |
| `browser.profile` | `P` |
| `browser.help` | `?` |
| `browser.console` | `!` |
| `browser.zoom.in` | `+` |
| `browser.zoom.out` | `-` |
| `browser.zoom.reset` | `0` |
| `browser.zoom.menu` | `Z` |
| `browser.view.menu` | `X` |
| `browser.graphics.cycle` | `i` |
| `browser.graphics.menu` | `I` |
| `browser.downloads` | `D` |
| `browser.status.details` | `E` |
| `tab.reopen` | `Ctrl-Z` |
| `tab.new` | `t`, `Ctrl-T` |
| `tab.close` | `W`, `Ctrl-W` |
| `tab.next` | `Ctrl-N`, `Alt-Right`, `Ctrl-Tab`, `l` |
| `tab.previous` | `Ctrl-P`, `Alt-Left`, `Ctrl-Backtab`, `h` |
| `tab.select.1` … `tab.select.9` | `1`…`9`, `Alt-1`…`Alt-9` |

### Prompt actions

| Action | Default keys |
| --- | --- |
| `prompt.suggestion.next` | `Down`, `Ctrl-N` |
| `prompt.suggestion.prev` | `Up`, `Ctrl-P` |
| `prompt.history.next` | `Down`, `Ctrl-N` |
| `prompt.history.previous` | `Up`, `Ctrl-P` |

The suggestion actions apply only while the dropdown has matches. The history
actions apply when it does not, including an empty or freshly opened prompt, and
recall the text submitted with `Enter` or by choosing a suggestion. Suggestions remain hidden while cycling
history and return when the text is edited or pasted. Contexts are separate from the browser
map, so the same keys may appear in more than one prompt context. Typing,
Backspace, undo and caret movement in the prompt stay fixed.

### List actions

| Action | Default keys |
| --- | --- |
| `list.up` | `k`, `Up`, `Ctrl-P` |
| `list.down` | `j`, `Down`, `Ctrl-N` |
| `list.top` | `g`, `Home` |
| `list.bottom` | `G`, `End` |

One list context covers every front-end list: history, bookmarks, Config rows,
the view/graphics/zoom menus, the download manager, the download-folder picker
and the upload picker. Half-page and page keys stay local so `Space` can keep
its choose/toggle meaning in those windows.

### Page actions

| Action | Default keys |
| --- | --- |
| `page.scroll.lineUp` | `k`, `Up`, `Ctrl-P` |
| `page.scroll.lineDown` | `j`, `Down`, `Ctrl-N` |
| `page.scroll.halfUp` | `u`, `Ctrl-U` |
| `page.scroll.halfDown` | `d`, `Ctrl-D` |
| `page.scroll.pageUp` | `b`, `PgUp` |
| `page.scroll.pageDown` | `Space`, `PgDn`, `Ctrl-V` |
| `page.scroll.top` | `g`, `Home` |
| `page.scroll.bottom` | `G`, `End` |
| `page.hint.follow` | `f` |
| `page.hint.background` | `F` |
| `page.hint.preview` | `p` |
| `page.link.preview` | `Alt-P` |
| `page.hint.dismiss` | `x` |
| `page.selection.start` | `v`, `V` |
| `page.find.next` | `n` |
| `page.find.previous` | `N` |
| `page.focus.next` | `Tab` |
| `page.focus.previous` | `Shift-Tab` |
| `page.focus.follow` | `Enter` |
| `page.copy.selection` | `y` |
| `page.copy.page` | `Y` |
| `page.copy.viewport` | `Ctrl-Y` |
| `page.escape` | `Esc` |

### Selection actions

| Action | Default keys |
| --- | --- |
| `selection.cancel` | `Esc` |
| `selection.toggle` | `v`, `V` |
| `selection.copy` | `y` |
| `selection.link.preview` | `Alt-P` |
| `selection.hint.follow` | `f` |
| `selection.hint.background` | `F` |
| `selection.open` | `Enter` |
| `selection.move.left` | `h`, `Left`, `Ctrl-B` |
| `selection.move.right` | `l`, `Right`, `Ctrl-F` |
| `selection.move.up` | `k`, `Up`, `Ctrl-P` |
| `selection.move.down` | `j`, `Down`, `Ctrl-N` |
| `selection.word.left` | `b` |
| `selection.word.right` | `w` |
| `selection.line.start` | `0`, `Home` |
| `selection.line.end` | `$`, `End` |
| `selection.doc.start` | `g` |
| `selection.doc.end` | `G` |
| `selection.half.up` | `u`, `Ctrl-U` |
| `selection.half.down` | `d`, `Ctrl-D` |
| `selection.page.up` | `PgUp` |
| `selection.page.down` | `Space`, `PgDn`, `Ctrl-V` |

### Hint confirmation

| Action | Default keys |
| --- | --- |
| `hint.confirm.open` | `Enter`, `y`, `Y` |
| `hint.confirm.cancel` | `Esc`, `n`, `N`, `Ctrl-C` |

### Console actions

| Action | Default keys |
| --- | --- |
| `console.close` | `Esc`, `!` |
| `console.quit` | `q`, `Ctrl-C` |
| `console.next` | `Tab`, `l`, `Right` |
| `console.previous` | `Shift-Tab`, `h`, `Left` |
| `console.open` | `Enter` |
| `console.input` | `:` |
| `console.copy` | `y` |
| `console.clear` | `X` |
| `console.find` | `/`, `Ctrl-F` |
| `console.find.next` | `n` |
| `console.find.previous` | `N` |
| `console.scroll.lineUp` | `k`, `Up`, `Ctrl-P` |
| `console.scroll.lineDown` | `j`, `Down`, `Ctrl-N` |
| `console.scroll.halfUp` | `u`, `Ctrl-U` |
| `console.scroll.halfDown` | `d`, `Ctrl-D` |
| `console.scroll.pageUp` | `b`, `PgUp` |
| `console.scroll.pageDown` | `Space`, `PgDn`, `Ctrl-V` |
| `console.scroll.top` | `g`, `Home` |
| `console.scroll.bottom` | `G`, `End` |

Console text entry, the console find field and clear/quit confirmations keep
their local keys. Only the navigation actions above are configurable.

The front end sends the effective page, selection and hint-confirmation contexts
to each engine, so changes apply immediately and to tabs opened later. Hint
letter entry stays local to hint mode because the letters come from the page.
