# Key bindings

MOB3 ships a default key for every browser action. This page lists every action
ID, its default keys, and the JSON document that overrides them. The default key
reference, mouse help and form help are in [keyboard and mouse](keys.md).

## Changing bindings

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

## Browser actions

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

## Prompt actions

| Action | Default keys |
| --- | --- |
| `prompt.suggestion.next` | `Down`, `Ctrl-N` |
| `prompt.suggestion.prev` | `Up`, `Ctrl-P` |

Contexts are separate from the browser map, so `prompt.suggestion.next` may use
a key that also has a browser action. Only the focused surface sees its own
context. Typing, Backspace, undo and caret movement in the prompt stay fixed;
only these suggestion-navigation actions are configurable.

## List actions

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

## Page actions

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

## Selection actions

| Action | Default keys |
| --- | --- |
| `selection.cancel` | `Esc` |
| `selection.toggle` | `v`, `V` |
| `selection.copy` | `y` |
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

## Hint confirmation

| Action | Default keys |
| --- | --- |
| `hint.confirm.open` | `Enter`, `y`, `Y` |
| `hint.confirm.cancel` | `Esc`, `n`, `N`, `Ctrl-C` |

## Console actions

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
