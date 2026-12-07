# Themes

Browse ready-to-paste themes first; the reference below explains the document,
tokens, start-page art, limits and compatibility rules.

## Gallery

Open the Config window with `C`, select `Theme*`, press `Ctrl-A`, and paste the JSON from any card.

<div class="theme-callout">
  <strong>Built a theme?</strong> Add it to <code>docs/themes.md</code> and
  <a href="https://github.com/mob3net/mob3/pulls">open a pull request</a>.
  See <a href="https://github.com/mob3net/mob3/blob/main/CONTRIBUTING.md">CONTRIBUTING.md</a>
  for the contribution agreement.
</div>

<style>
.theme-callout {
  margin: 1.5rem 0;
  padding: .9rem 1rem;
  border: 1px solid var(--line);
  border-left: 4px solid var(--primary);
  border-radius: 8px;
  background: var(--bg);
}
.theme-gallery {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(19rem, 1fr));
  gap: 1.25rem;
  margin: 2rem 0;
}
.theme-card {
  min-width: 0;
  padding: .9rem;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface);
}
.theme-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: .75rem;
}
.theme-card h2 {
  margin: 0;
  font-size: 1.05rem;
  line-height: 1.25;
}
.theme-meta {
  margin-top: .15rem;
  color: var(--muted);
  font-size: .78rem;
}
.theme-copy {
  flex: none;
  padding: .35rem .7rem;
  font: inherit;
  font-size: .82rem;
  color: var(--fg);
  background: var(--bg);
  border: 1px solid var(--line);
  border-radius: 6px;
  cursor: pointer;
}
.theme-copy:hover { border-color: var(--primary); }
.theme-shot {
  --shot-page: #1e1e2e;
  --shot-fg: #cdd6f4;
  --shot-selected-fg: #ffffff;
  --shot-muted: #a6adc8;
  --shot-line: #313244;
  --shot-head-bg: #181825;
  --shot-head-fg: #cdd6f4;
  --shot-foot-bg: #181825;
  --shot-foot-fg: #a6adc8;
  --shot-url-bg: #11111b;
  --shot-accent: #89b4fa;
  --shot-title: #f9e2af;
  --shot-link: #89b4fa;
  --shot-warn: #f9e2af;
  --shot-error: #f38ba8;
  --shot-ok: #a6e3a1;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--shot-page);
  color: var(--shot-fg);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  line-height: 1.35;
}
.shot-head {
  display: flex;
  align-items: center;
  gap: .45rem;
  padding: .4rem .5rem;
  background: var(--shot-head-bg);
  color: var(--shot-head-fg);
  white-space: nowrap;
  overflow: hidden;
}
.shot-brand { font-weight: 700; color: var(--shot-title); }
.shot-tab {
  padding: .1rem .4rem;
  border-radius: 4px;
  color: var(--shot-muted);
  background: var(--shot-page);
}
.shot-tab-active { color: var(--shot-selected-fg); background: var(--shot-accent); }
.shot-url {
  padding: .3rem .5rem;
  background: var(--shot-url-bg);
  color: var(--shot-muted);
  border-top: 1px solid var(--shot-line);
  border-bottom: 1px solid var(--shot-line);
}
.shot-art {
  margin: .35rem 0 .55rem;
  padding: .35rem .55rem;
  display: inline-block;
  border-radius: 6px;
  background: var(--shot-art-bg, var(--shot-head-bg));
  color: var(--shot-ok);
  font: inherit;
  line-height: 1.05;
  white-space: pre;
}
.shot-page {
  min-height: 8.5rem;
  padding: .75rem .7rem;
  background: var(--shot-page);
}
.shot-title { margin-bottom: .35rem; color: var(--shot-title); font-weight: 700; }
.shot-line { margin: .15rem 0; }
.shot-link { color: var(--shot-link); text-decoration: underline; }
.shot-dim { color: var(--shot-muted); }
.shot-hint { margin-top: .7rem; color: var(--shot-warn); }
.shot-foot {
  display: flex;
  gap: .9rem;
  padding: .3rem .5rem;
  background: var(--shot-foot-bg);
  color: var(--shot-foot-fg);
  white-space: nowrap;
}
.theme-json-wrap { margin-top: .75rem; }
.theme-json-wrap summary {
  color: var(--muted);
  cursor: pointer;
  font-size: .85rem;
}
.theme-json {
  max-height: 18rem;
  margin: .5rem 0 0;
  padding: .75rem;
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--code-bg);
  font-size: .78rem;
  line-height: 1.45;
}
@media (max-width: 420px) {
  .theme-card-head { align-items: flex-start; }
  .theme-copy { padding: .3rem .5rem; }
}
</style>

<div class="theme-gallery">
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Default</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-default">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Default theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <div class="shot-line">A small terminal browser with its own engine.</div>
      <div class="shot-line"><span class="shot-link">read the docs</span> <span class="shot-dim">·</span> <span class="shot-link">copy JSON</span></div>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-default">{
  "version": 1,
  "author": "mob3",
  "name": "Default",
  "colors": {
    "background-placeholder.bg": "#767676",
    "blocked.title.fg": "#b42318",
    "blocked.try.bg": "#eef4ff",
    "blocked.try.border": "#2f6feb",
    "canvas.dark": "#1b2027",
    "canvas.light": "#ffffff",
    "caret.bg": "#f2c94c",
    "caret.fg": "#1f2328",
    "chrome.button.bg": "#2b3a4c",
    "chrome.find.bg": "#274463",
    "chrome.find.caret.bg": "#f8fafc",
    "chrome.find.caret.fg": "#0f141a",
    "chrome.find.fg": "#ffffff",
    "chrome.footer.bg": "#eaeef2",
    "chrome.footer.fg": "#24292f",
    "chrome.gradient.bg": "#31435c",
    "chrome.header.bg": "#1f2937",
    "chrome.header.fg": "#f6f8fa",
    "chrome.link.fg": "#1f4f9f",
    "chrome.progress.bg": "#1f4f8a",
    "chrome.prompt.bg": "#274463",
    "chrome.selected.bg": "#2f6fbf",
    "chrome.tab.dim.fg": "#8b98a8",
    "chrome.tab.from": "#3a4552",
    "chrome.tab.to": "#242c36",
    "chrome.title.fg": "#ffd766",
    "chrome.url.bg": "#131d29",
    "chrome.white": "#ffffff",
    "console.active.bg": "#2f6fbf",
    "console.active.fg": "#dde6ee",
    "console.bg": "#0f141a",
    "console.caret.bg": "#f8fafc",
    "console.caret.fg": "#0f141a",
    "console.current-match.bg": "#ff9d2a",
    "console.dim.fg": "#8a9aaa",
    "console.fg": "#dde6ee",
    "console.footer.bg": "#1b2430",
    "console.header.bg": "#1f2937",
    "console.match.bg": "#ffe066",
    "console.match.fg": "#1f2328",
    "control.bg": "#eaeef2",
    "control.checked.bg": "#2f6fbf",
    "control.checked.fg": "#ffffff",
    "control.disabled.bg": "#dce0e4",
    "control.disabled.fg": "#8a939d",
    "control.fg": "#1f2328",
    "control.readonly.bg": "#f1f3f5",
    "control.readonly.fg": "#57606a",
    "control.selected.bg": "#d8e7f8",
    "control.selected.fg": "#1f2328",
    "focus.bg": "#ffe066",
    "focus.fg": "#1f2328",
    "hint.bg": "#ffd700",
    "hint.fg": "#1f2328",
    "hint.match.bg": "#c62828",
    "hint.match.fg": "#ffffff",
    "iframe.bg": "#000000",
    "iframe.fg": "#9aa0a6",
    "image-placeholder.bg": "#e9edf1",
    "overlay.active.bg": "#1f4f9f",
    "overlay.active.fg": "#ffffff",
    "overlay.bg": "#ffffff",
    "overlay.border": "#2f6fbf",
    "overlay.caret.fg": "#ffffff",
    "overlay.dark.active.bg": "#1f4f9f",
    "overlay.dark.active.fg": "#ffffff",
    "overlay.dark.bg": "#1b2027",
    "overlay.dark.border": "#2f6fbf",
    "overlay.dark.caret.fg": "#ffffff",
    "overlay.dark.dim.bg": "#0d1117",
    "overlay.dark.dim.fg": "#3b444f",
    "overlay.dark.error.fg": "#ff7a7a",
    "overlay.dark.fg": "#e6edf3",
    "overlay.dark.info.fg": "#9aa4b2",
    "overlay.dark.input.bg": "#11161c",
    "overlay.dark.ok.fg": "#74d68f",
    "overlay.dark.title.fg": "#ffffff",
    "overlay.dark.warn.fg": "#f2c04d",
    "overlay.dim.bg": "#dfe4ea",
    "overlay.dim.fg": "#b2bcc8",
    "overlay.error.fg": "#b31d1d",
    "overlay.fg": "#1f2328",
    "overlay.info.fg": "#5b6673",
    "overlay.input.bg": "#e8f0fe",
    "overlay.ok.fg": "#176b35",
    "overlay.title.fg": "#ffffff",
    "overlay.warn.fg": "#9a5b00",
    "page-selection.bg": "#1f4f9f",
    "page-selection.fg": "#f8fafc",
    "page.bg": "#ffffff",
    "page.border": "#d0d7de",
    "page.code.bg": "#f6f8fa",
    "page.fg": "#1f2328",
    "page.find.current.bg": "#ff9d2a",
    "page.find.match.bg": "#ffe066",
    "page.find.match.fg": "#1f2328",
    "page.form.bg": "#f6f8fa",
    "page.form.border": "#8c959f",
    "page.form.fg": "#1f2328",
    "page.hint.bg": "#ffd700",
    "page.hint.fg": "#1f2328",
    "page.hint.match.bg": "#c62828",
    "page.hint.match.fg": "#ffffff",
    "page.link.fg": "#0645ad",
    "page.muted.fg": "#57606a",
    "page.table.header.bg": "#f3f4f6",
    "page.warn.bg": "#fff3cd",
    "page.warn.border": "#d4a72c",
    "page.warn.fg": "#442c00",
    "page.white": "#ffffff",
    "pdf.note.fg": "#8a4b00",
    "pdf.page-number.fg": "#9a9a9a",
    "pdf.rule.fg": "#b3b3b3",
    "scrollbar.thumb": "#7a8a9a",
    "scrollbar.track": "#dde3ea",
    "selection.bg": "#2f6fbf",
    "selection.fg": "#f8fafc",
    "status.crash.bg": "#fbf2f2",
    "status.error": "#b31d1d",
    "status.header.amber": "#f2c04d",
    "status.header.blue": "#6cb6ff",
    "status.header.gray": "#9aa0a6",
    "status.header.green": "#74d68f",
    "status.header.red": "#ff7a7a",
    "status.success": "#176b35",
    "status.warn": "#9a5b00"
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Dracula</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-dracula">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Dracula theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <div class="shot-line">A small terminal browser with its own engine.</div>
      <div class="shot-line"><span class="shot-link">read the docs</span> <span class="shot-dim">·</span> <span class="shot-link">copy JSON</span></div>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-dracula">{
  "version": 1,
  "author": "mob3",
  "name": "Dracula",
  "colors": {
    "page.bg": "#282a36",
    "page.fg": "#f8f8f2",
    "page.link.fg": "#8be9fd",
    "page.muted.fg": "#6272a4",
    "page.border": "#44475a",
    "page.code.bg": "#21222c",
    "chrome.header.bg": "#21222c",
    "chrome.header.fg": "#f8f8f2",
    "chrome.footer.bg": "#21222c",
    "chrome.footer.fg": "#6272a4",
    "chrome.button.bg": "#44475a",
    "chrome.tab.from": "#44475a",
    "chrome.tab.to": "#282a36",
    "chrome.tab.dim.fg": "#6272a4",
    "chrome.url.bg": "#282a36",
    "chrome.prompt.bg": "#44475a",
    "chrome.selected.bg": "#bd93f9",
    "chrome.white": "#282a36",
    "chrome.gradient.bg": "#44475a",
    "chrome.link.fg": "#8be9fd",
    "chrome.title.fg": "#f1fa8c",
    "overlay.bg": "#282a36",
    "overlay.fg": "#f8f8f2",
    "overlay.border": "#bd93f9",
    "overlay.title.fg": "#282a36",
    "overlay.dim.bg": "#21222c",
    "overlay.dim.fg": "#6272a4",
    "overlay.active.bg": "#44475a",
    "overlay.active.fg": "#f8f8f2",
    "overlay.input.bg": "#21222c",
    "overlay.caret.fg": "#bd93f9",
    "overlay.info.fg": "#6272a4",
    "overlay.warn.fg": "#f1fa8c",
    "overlay.error.fg": "#ff5555",
    "overlay.ok.fg": "#50fa7b",
    "overlay.dark.bg": "#282a36",
    "overlay.dark.fg": "#f8f8f2",
    "overlay.dark.border": "#bd93f9",
    "overlay.dark.active.bg": "#44475a",
    "overlay.dark.active.fg": "#f8f8f2",
    "overlay.dark.dim.bg": "#21222c",
    "overlay.dark.dim.fg": "#6272a4",
    "overlay.dark.input.bg": "#21222c",
    "overlay.dark.caret.fg": "#bd93f9",
    "overlay.dark.info.fg": "#6272a4",
    "overlay.dark.warn.fg": "#f1fa8c",
    "overlay.dark.error.fg": "#ff5555",
    "overlay.dark.ok.fg": "#50fa7b",
    "selection.bg": "#bd93f9",
    "selection.fg": "#282a36",
    "focus.bg": "#f1fa8c",
    "focus.fg": "#282a36",
    "hint.bg": "#f1fa8c",
    "hint.fg": "#282a36",
    "status.warn": "#f1fa8c",
    "status.error": "#ff5555",
    "status.success": "#50fa7b",
    "canvas.light": "#282a36",
    "canvas.dark": "#282a36",
    "control.bg": "#44475a",
    "control.fg": "#f8f8f2",
    "control.checked.bg": "#bd93f9",
    "control.checked.fg": "#282a36",
    "control.selected.bg": "#21222c",
    "control.selected.fg": "#f8f8f2",
    "chrome.progress.bg": "#bd93f9",
    "status.header.blue": "#8be9fd",
    "status.header.green": "#50fa7b",
    "status.header.red": "#ff5555",
    "status.header.amber": "#f1fa8c",
    "status.header.gray": "#6272a4"
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Green Phosphor</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-green-phosphor">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Green Phosphor theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <pre class="shot-art">    ╭────────────────╮
    │  ╭──────────╮  │
    │  │  >_      │  │
    │  │          │  │
    │  ╰──────────╯  │
    ╰────────────────╯
  ╭────────────────────╮
  │ ░░░░  ░░░░ ◉ TURBO │
  ╰────────────────────╯
  ╱────────────────────╲    ╭───╮
 ╱ ░ ░ ░ ░ ░ ░ ░ ░  ░ ░ ╲   │ ░ │
╱________________________╲  ╰───╯</pre>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-green-phosphor">{
  "version": 1,
  "author": "mob3",
  "name": "Green Phosphor",
  "colors": {
    "page.bg": "#001100",
    "page.fg": "#33ff33",
    "page.link.fg": "#66ff66",
    "page.muted.fg": "#1f8f1f",
    "page.border": "#0d4d0d",
    "page.code.bg": "#002200",
    "chrome.header.bg": "#002200",
    "chrome.header.fg": "#33ff33",
    "chrome.footer.bg": "#002200",
    "chrome.footer.fg": "#1f8f1f",
    "chrome.button.bg": "#003300",
    "chrome.tab.from": "#003300",
    "chrome.tab.to": "#001100",
    "chrome.tab.dim.fg": "#1f7a1f",
    "chrome.url.bg": "#001100",
    "chrome.prompt.bg": "#003300",
    "chrome.selected.bg": "#00ff00",
    "chrome.white": "#002200",
    "chrome.gradient.bg": "#003300",
    "chrome.link.fg": "#66ff66",
    "chrome.title.fg": "#b6ff6a",
    "overlay.bg": "#001100",
    "overlay.fg": "#33ff33",
    "overlay.border": "#00ff00",
    "overlay.title.fg": "#001100",
    "overlay.dim.bg": "#003300",
    "overlay.dim.fg": "#1f7a1f",
    "overlay.active.bg": "#003300",
    "overlay.active.fg": "#33ff33",
    "overlay.input.bg": "#002200",
    "overlay.caret.fg": "#00ff00",
    "overlay.info.fg": "#1f8f1f",
    "overlay.warn.fg": "#b6ff6a",
    "overlay.error.fg": "#ff5555",
    "overlay.ok.fg": "#66ff66",
    "overlay.dark.bg": "#001100",
    "overlay.dark.fg": "#33ff33",
    "overlay.dark.border": "#00ff00",
    "overlay.dark.active.bg": "#003300",
    "overlay.dark.active.fg": "#33ff33",
    "overlay.dark.dim.bg": "#003300",
    "overlay.dark.dim.fg": "#1f7a1f",
    "overlay.dark.input.bg": "#002200",
    "overlay.dark.caret.fg": "#00ff00",
    "overlay.dark.info.fg": "#1f8f1f",
    "overlay.dark.warn.fg": "#b6ff6a",
    "overlay.dark.error.fg": "#ff5555",
    "overlay.dark.ok.fg": "#66ff66",
    "selection.bg": "#00ff00",
    "selection.fg": "#001100",
    "focus.bg": "#b6ff6a",
    "focus.fg": "#001100",
    "hint.bg": "#b6ff6a",
    "hint.fg": "#001100",
    "status.warn": "#b6ff6a",
    "status.error": "#ff5555",
    "status.success": "#66ff66",
    "canvas.light": "#001100",
    "canvas.dark": "#001100",
    "control.bg": "#003300",
    "control.fg": "#33ff33",
    "control.checked.bg": "#00ff00",
    "control.checked.fg": "#001100",
    "control.selected.bg": "#002200",
    "control.selected.fg": "#33ff33",
    "chrome.progress.bg": "#00ff00",
    "status.header.blue": "#66ff66",
    "status.header.green": "#b6ff6a",
    "status.header.red": "#ff5555",
    "status.header.amber": "#b6ff6a",
    "status.header.gray": "#1f7a1f"
  },
  "start": {
    "align": "center",
    "fg": "#66ff66",
    "bg": "#001100",
    "art": [
      "    ╭────────────────╮",
      "    │  ╭──────────╮  │",
      "    │  │  >_      │  │",
      "    │  │          │  │",
      "    │  ╰──────────╯  │",
      "    ╰────────────────╯",
      "  ╭────────────────────╮",
      "  │ ░░░░  ░░░░ ◉ TURBO │",
      "  ╰────────────────────╯",
      "  ╱────────────────────╲    ╭───╮",
      " ╱ ░ ░ ░ ░ ░ ░ ░ ░  ░ ░ ╲   │ ░ │",
      "╱________________________╲  ╰───╯"
    ]
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Gruvbox Dark</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-gruvbox-dark">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Gruvbox Dark theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <div class="shot-line">A small terminal browser with its own engine.</div>
      <div class="shot-line"><span class="shot-link">read the docs</span> <span class="shot-dim">·</span> <span class="shot-link">copy JSON</span></div>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-gruvbox-dark">{
  "version": 1,
  "author": "mob3",
  "name": "Gruvbox Dark",
  "colors": {
    "page.bg": "#282828",
    "page.fg": "#ebdbb2",
    "page.link.fg": "#83a598",
    "page.muted.fg": "#928374",
    "page.border": "#3c3836",
    "page.code.bg": "#1d2021",
    "chrome.header.bg": "#1d2021",
    "chrome.header.fg": "#ebdbb2",
    "chrome.footer.bg": "#1d2021",
    "chrome.footer.fg": "#928374",
    "chrome.button.bg": "#3c3836",
    "chrome.tab.from": "#3c3836",
    "chrome.tab.to": "#282828",
    "chrome.tab.dim.fg": "#928374",
    "chrome.url.bg": "#282828",
    "chrome.prompt.bg": "#3c3836",
    "chrome.selected.bg": "#fabd2f",
    "chrome.white": "#282828",
    "chrome.gradient.bg": "#3c3836",
    "chrome.link.fg": "#83a598",
    "chrome.title.fg": "#fabd2f",
    "overlay.bg": "#282828",
    "overlay.fg": "#ebdbb2",
    "overlay.border": "#fabd2f",
    "overlay.title.fg": "#282828",
    "overlay.dim.bg": "#1d2021",
    "overlay.dim.fg": "#928374",
    "overlay.active.bg": "#3c3836",
    "overlay.active.fg": "#ebdbb2",
    "overlay.input.bg": "#1d2021",
    "overlay.caret.fg": "#fabd2f",
    "overlay.info.fg": "#928374",
    "overlay.warn.fg": "#fabd2f",
    "overlay.error.fg": "#fb4934",
    "overlay.ok.fg": "#b8bb26",
    "overlay.dark.bg": "#282828",
    "overlay.dark.fg": "#ebdbb2",
    "overlay.dark.border": "#fabd2f",
    "overlay.dark.active.bg": "#3c3836",
    "overlay.dark.active.fg": "#ebdbb2",
    "overlay.dark.dim.bg": "#1d2021",
    "overlay.dark.dim.fg": "#928374",
    "overlay.dark.input.bg": "#1d2021",
    "overlay.dark.caret.fg": "#fabd2f",
    "overlay.dark.info.fg": "#928374",
    "overlay.dark.warn.fg": "#fabd2f",
    "overlay.dark.error.fg": "#fb4934",
    "overlay.dark.ok.fg": "#b8bb26",
    "selection.bg": "#fabd2f",
    "selection.fg": "#282828",
    "focus.bg": "#fabd2f",
    "focus.fg": "#282828",
    "hint.bg": "#fabd2f",
    "hint.fg": "#282828",
    "status.warn": "#fabd2f",
    "status.error": "#fb4934",
    "status.success": "#b8bb26",
    "canvas.light": "#282828",
    "canvas.dark": "#282828",
    "control.bg": "#3c3836",
    "control.fg": "#ebdbb2",
    "control.checked.bg": "#fabd2f",
    "control.checked.fg": "#282828",
    "control.selected.bg": "#1d2021",
    "control.selected.fg": "#ebdbb2",
    "chrome.progress.bg": "#fabd2f",
    "status.header.blue": "#83a598",
    "status.header.green": "#b8bb26",
    "status.header.red": "#fb4934",
    "status.header.amber": "#fabd2f",
    "status.header.gray": "#928374"
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Nord</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-nord">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Nord theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <div class="shot-line">A small terminal browser with its own engine.</div>
      <div class="shot-line"><span class="shot-link">read the docs</span> <span class="shot-dim">·</span> <span class="shot-link">copy JSON</span></div>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-nord">{
  "version": 1,
  "author": "mob3",
  "name": "Nord",
  "colors": {
    "page.bg": "#2e3440",
    "page.fg": "#d8dee9",
    "page.link.fg": "#81a1c1",
    "page.muted.fg": "#7b88a1",
    "page.border": "#434c5e",
    "page.code.bg": "#292e39",
    "chrome.header.bg": "#292e39",
    "chrome.header.fg": "#d8dee9",
    "chrome.footer.bg": "#292e39",
    "chrome.footer.fg": "#7b88a1",
    "chrome.button.bg": "#3b4252",
    "chrome.tab.from": "#3b4252",
    "chrome.tab.to": "#2e3440",
    "chrome.tab.dim.fg": "#616e88",
    "chrome.url.bg": "#2e3440",
    "chrome.prompt.bg": "#3b4252",
    "chrome.selected.bg": "#88c0d0",
    "chrome.white": "#2e3440",
    "chrome.gradient.bg": "#3b4252",
    "chrome.link.fg": "#81a1c1",
    "chrome.title.fg": "#ebcb8b",
    "overlay.bg": "#2e3440",
    "overlay.fg": "#d8dee9",
    "overlay.border": "#88c0d0",
    "overlay.title.fg": "#2e3440",
    "overlay.dim.bg": "#292e39",
    "overlay.dim.fg": "#616e88",
    "overlay.active.bg": "#3b4252",
    "overlay.active.fg": "#d8dee9",
    "overlay.input.bg": "#292e39",
    "overlay.caret.fg": "#88c0d0",
    "overlay.info.fg": "#7b88a1",
    "overlay.warn.fg": "#ebcb8b",
    "overlay.error.fg": "#bf616a",
    "overlay.ok.fg": "#a3be8c",
    "overlay.dark.bg": "#2e3440",
    "overlay.dark.fg": "#d8dee9",
    "overlay.dark.border": "#88c0d0",
    "overlay.dark.active.bg": "#3b4252",
    "overlay.dark.active.fg": "#d8dee9",
    "overlay.dark.dim.bg": "#292e39",
    "overlay.dark.dim.fg": "#616e88",
    "overlay.dark.input.bg": "#292e39",
    "overlay.dark.caret.fg": "#88c0d0",
    "overlay.dark.info.fg": "#7b88a1",
    "overlay.dark.warn.fg": "#ebcb8b",
    "overlay.dark.error.fg": "#bf616a",
    "overlay.dark.ok.fg": "#a3be8c",
    "selection.bg": "#88c0d0",
    "selection.fg": "#2e3440",
    "focus.bg": "#ebcb8b",
    "focus.fg": "#2e3440",
    "hint.bg": "#ebcb8b",
    "hint.fg": "#2e3440",
    "status.warn": "#ebcb8b",
    "status.error": "#bf616a",
    "status.success": "#a3be8c",
    "canvas.light": "#2e3440",
    "canvas.dark": "#2e3440",
    "control.bg": "#3b4252",
    "control.fg": "#d8dee9",
    "control.checked.bg": "#88c0d0",
    "control.checked.fg": "#2e3440",
    "control.selected.bg": "#292e39",
    "control.selected.fg": "#d8dee9",
    "chrome.progress.bg": "#88c0d0",
    "status.header.blue": "#88c0d0",
    "status.header.green": "#a3be8c",
    "status.header.red": "#bf616a",
    "status.header.amber": "#ebcb8b",
    "status.header.gray": "#616e88"
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Tokyo Night</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-tokyo-night">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Tokyo Night theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <div class="shot-line">A small terminal browser with its own engine.</div>
      <div class="shot-line"><span class="shot-link">read the docs</span> <span class="shot-dim">·</span> <span class="shot-link">copy JSON</span></div>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-tokyo-night">{
  "version": 1,
  "author": "mob3",
  "name": "Tokyo Night",
  "colors": {
    "page.bg": "#1a1b26",
    "page.fg": "#c0caf5",
    "page.link.fg": "#7dcfff",
    "page.muted.fg": "#a9b1d6",
    "page.border": "#292e42",
    "page.code.bg": "#16161e",
    "chrome.header.bg": "#16161e",
    "chrome.header.fg": "#c0caf5",
    "chrome.footer.bg": "#16161e",
    "chrome.footer.fg": "#a9b1d6",
    "chrome.button.bg": "#292e42",
    "chrome.tab.from": "#292e42",
    "chrome.tab.to": "#1a1b26",
    "chrome.tab.dim.fg": "#565f89",
    "chrome.url.bg": "#1a1b26",
    "chrome.prompt.bg": "#292e42",
    "chrome.selected.bg": "#7aa2f7",
    "chrome.white": "#1a1b26",
    "chrome.gradient.bg": "#292e42",
    "chrome.link.fg": "#7dcfff",
    "chrome.title.fg": "#e0af68",
    "overlay.bg": "#1a1b26",
    "overlay.fg": "#c0caf5",
    "overlay.border": "#7aa2f7",
    "overlay.title.fg": "#1a1b26",
    "overlay.dim.bg": "#16161e",
    "overlay.dim.fg": "#565f89",
    "overlay.active.bg": "#292e42",
    "overlay.active.fg": "#c0caf5",
    "overlay.input.bg": "#16161e",
    "overlay.caret.fg": "#7aa2f7",
    "overlay.info.fg": "#a9b1d6",
    "overlay.warn.fg": "#e0af68",
    "overlay.error.fg": "#f7768e",
    "overlay.ok.fg": "#9ece6a",
    "overlay.dark.bg": "#1a1b26",
    "overlay.dark.fg": "#c0caf5",
    "overlay.dark.border": "#7aa2f7",
    "overlay.dark.active.bg": "#292e42",
    "overlay.dark.active.fg": "#c0caf5",
    "overlay.dark.dim.bg": "#16161e",
    "overlay.dark.dim.fg": "#565f89",
    "overlay.dark.input.bg": "#16161e",
    "overlay.dark.caret.fg": "#7aa2f7",
    "overlay.dark.info.fg": "#a9b1d6",
    "overlay.dark.warn.fg": "#e0af68",
    "overlay.dark.error.fg": "#f7768e",
    "overlay.dark.ok.fg": "#9ece6a",
    "selection.bg": "#7aa2f7",
    "selection.fg": "#1a1b26",
    "focus.bg": "#e0af68",
    "focus.fg": "#1a1b26",
    "hint.bg": "#e0af68",
    "hint.fg": "#1a1b26",
    "status.warn": "#e0af68",
    "status.error": "#f7768e",
    "status.success": "#9ece6a",
    "canvas.light": "#1a1b26",
    "canvas.dark": "#1a1b26",
    "control.bg": "#292e42",
    "control.fg": "#c0caf5",
    "control.checked.bg": "#7aa2f7",
    "control.checked.fg": "#1a1b26",
    "control.selected.bg": "#16161e",
    "control.selected.fg": "#c0caf5",
    "chrome.progress.bg": "#7aa2f7",
    "status.header.blue": "#7dcfff",
    "status.header.green": "#9ece6a",
    "status.header.red": "#f7768e",
    "status.header.amber": "#e0af68",
    "status.header.gray": "#565f89"
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Catppuccin Mocha</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-catppuccin-mocha">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Catppuccin Mocha theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <pre class="shot-art">..
. .((
. . .)
. ( (
████╗
████║
████╝</pre>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-catppuccin-mocha">{
  "version": 1,
  "author": "mob3",
  "name": "Catppuccin Mocha",
  "colors": {
    "page.bg": "#1e1e2e",
    "page.fg": "#cdd6f4",
    "page.link.fg": "#89b4fa",
    "page.muted.fg": "#a6adc8",
    "page.border": "#313244",
    "page.code.bg": "#181825",
    "chrome.header.bg": "#181825",
    "chrome.header.fg": "#cdd6f4",
    "chrome.footer.bg": "#181825",
    "chrome.footer.fg": "#a6adc8",
    "chrome.button.bg": "#313244",
    "chrome.tab.from": "#313244",
    "chrome.tab.to": "#1e1e2e",
    "chrome.tab.dim.fg": "#6c7086",
    "chrome.url.bg": "#11111b",
    "chrome.prompt.bg": "#313244",
    "chrome.selected.bg": "#cba6f7",
    "chrome.white": "#1e1e2e",
    "chrome.gradient.bg": "#313244",
    "chrome.link.fg": "#89b4fa",
    "chrome.title.fg": "#f9e2af",
    "chrome.progress.bg": "#89b4fa",
    "overlay.bg": "#1e1e2e",
    "overlay.fg": "#cdd6f4",
    "overlay.border": "#cba6f7",
    "overlay.title.fg": "#1e1e2e",
    "overlay.dim.bg": "#11111b",
    "overlay.dim.fg": "#6c7086",
    "overlay.active.bg": "#313244",
    "overlay.active.fg": "#cdd6f4",
    "overlay.input.bg": "#181825",
    "overlay.caret.fg": "#cba6f7",
    "overlay.info.fg": "#a6adc8",
    "overlay.warn.fg": "#f9e2af",
    "overlay.error.fg": "#f38ba8",
    "overlay.ok.fg": "#a6e3a1",
    "overlay.dark.bg": "#1e1e2e",
    "overlay.dark.fg": "#cdd6f4",
    "overlay.dark.border": "#cba6f7",
    "overlay.dark.title.fg": "#1e1e2e",
    "overlay.dark.dim.bg": "#11111b",
    "overlay.dark.dim.fg": "#6c7086",
    "overlay.dark.active.bg": "#313244",
    "overlay.dark.active.fg": "#cdd6f4",
    "overlay.dark.input.bg": "#181825",
    "overlay.dark.caret.fg": "#cba6f7",
    "overlay.dark.info.fg": "#a6adc8",
    "overlay.dark.warn.fg": "#f9e2af",
    "overlay.dark.error.fg": "#f38ba8",
    "overlay.dark.ok.fg": "#a6e3a1",
    "console.bg": "#11111b",
    "console.fg": "#cdd6f4",
    "console.header.bg": "#181825",
    "console.footer.bg": "#11111b",
    "console.active.bg": "#cba6f7",
    "console.active.fg": "#1e1e2e",
    "console.dim.fg": "#6c7086",
    "console.match.bg": "#f9e2af",
    "console.current-match.bg": "#fab387",
    "console.match.fg": "#1e1e2e",
    "console.caret.fg": "#1e1e2e",
    "console.caret.bg": "#cdd6f4",
    "selection.bg": "#cba6f7",
    "selection.fg": "#1e1e2e",
    "focus.bg": "#f9e2af",
    "focus.fg": "#1e1e2e",
    "hint.bg": "#f9e2af",
    "hint.fg": "#1e1e2e",
    "status.warn": "#f9e2af",
    "status.error": "#f38ba8",
    "status.success": "#a6e3a1",
    "canvas.light": "#1e1e2e",
    "canvas.dark": "#1e1e2e",
    "control.bg": "#313244",
    "control.fg": "#cdd6f4",
    "control.checked.bg": "#cba6f7",
    "control.checked.fg": "#1e1e2e",
    "control.selected.bg": "#181825",
    "control.selected.fg": "#cdd6f4",
    "scrollbar.track": "#181825",
    "scrollbar.thumb": "#cba6f7",
    "status.header.blue": "#89b4fa",
    "status.header.green": "#a6e3a1",
    "status.header.red": "#f38ba8",
    "status.header.amber": "#f9e2af",
    "status.header.gray": "#6c7086"
  },
  "start": {
    "align": "center",
    "fg": "#fab387",
    "bg": "#1e1e2e",
    "art": [
      "..",
      ". .((",
      ". . .)",
      ". ( (",
      "████╗",
      "████║",
      "████╝"
    ]
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <div>
      <h2>Bubblegum Circus</h2>
      <div class="theme-meta">mob3 · v1</div>
    </div>
    <button class="theme-copy" type="button" data-copy="theme-bubblegum-circus">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Bubblegum Circus theme">
    <div class="shot-head">
      <span class="shot-brand">MOB³</span>
      <span class="shot-tab shot-tab-active">1:example</span>
      <span class="shot-tab">2:docs</span>
    </div>
    <div class="shot-url">example.test/hello</div>
    <div class="shot-page">
      <div class="shot-title">Hello from MOB³</div>
      <pre class="shot-art">       ○        ◯        ○
          ╭───────────╮
      ◯   │  ◉     ◉  │   ○
          │     ◡     │
       ○  ╰───────────╯  ◯
        ○      ◯      ○</pre>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-bubblegum-circus">{
  "version": 1,
  "author": "mob3",
  "name": "Bubblegum Circus",
  "colors": {
    "page.bg": "#1a0b2e",
    "page.fg": "#fff0f7",
    "page.link.fg": "#00f5d4",
    "page.muted.fg": "#d0a8e8",
    "page.border": "#ff5cc8",
    "page.code.bg": "#2a0d44",
    "chrome.header.bg": "#ff3fa4",
    "chrome.header.fg": "#ffffff",
    "chrome.footer.bg": "#00c2ff",
    "chrome.footer.fg": "#1a0b2e",
    "chrome.button.bg": "#ffd166",
    "chrome.tab.from": "#00c2ff",
    "chrome.tab.to": "#00a3cc",
    "chrome.tab.dim.fg": "#1a0b2e",
    "chrome.url.bg": "#3b0a5e",
    "chrome.prompt.bg": "#6a1b9a",
    "chrome.selected.bg": "#ffd166",
    "chrome.white": "#1a0b2e",
    "chrome.gradient.bg": "#ff3fa4",
    "chrome.link.fg": "#00f5d4",
    "chrome.title.fg": "#ffd166",
    "chrome.progress.bg": "#00f5d4",
    "overlay.bg": "#2a0d44",
    "overlay.fg": "#fff0f7",
    "overlay.border": "#00f5d4",
    "overlay.title.fg": "#1a0b2e",
    "overlay.dim.bg": "#12051f",
    "overlay.dim.fg": "#b388d9",
    "overlay.active.bg": "#ff5cc8",
    "overlay.active.fg": "#1a0b2e",
    "overlay.input.bg": "#3b0a5e",
    "overlay.caret.fg": "#ffd166",
    "overlay.info.fg": "#d0a8e8",
    "overlay.warn.fg": "#ffd166",
    "overlay.error.fg": "#ff5c5c",
    "overlay.ok.fg": "#7cffb2",
    "overlay.dark.bg": "#2a0d44",
    "overlay.dark.fg": "#fff0f7",
    "overlay.dark.border": "#00f5d4",
    "overlay.dark.title.fg": "#1a0b2e",
    "overlay.dark.dim.bg": "#12051f",
    "overlay.dark.dim.fg": "#b388d9",
    "overlay.dark.active.bg": "#ff5cc8",
    "overlay.dark.active.fg": "#1a0b2e",
    "overlay.dark.input.bg": "#3b0a5e",
    "overlay.dark.caret.fg": "#ffd166",
    "overlay.dark.info.fg": "#d0a8e8",
    "overlay.dark.warn.fg": "#ffd166",
    "overlay.dark.error.fg": "#ff5c5c",
    "overlay.dark.ok.fg": "#7cffb2",
    "console.bg": "#12051f",
    "console.fg": "#fff0f7",
    "console.header.bg": "#5a0b7a",
    "console.footer.bg": "#2a0d44",
    "console.active.bg": "#00f5d4",
    "console.active.fg": "#1a0b2e",
    "console.dim.fg": "#b388d9",
    "console.match.bg": "#ff5cc8",
    "console.current-match.bg": "#ffd166",
    "console.match.fg": "#1a0b2e",
    "console.caret.fg": "#1a0b2e",
    "console.caret.bg": "#ffd166",
    "selection.bg": "#ffd166",
    "selection.fg": "#1a0b2e",
    "focus.bg": "#00f5d4",
    "focus.fg": "#1a0b2e",
    "hint.bg": "#ffd166",
    "hint.fg": "#1a0b2e",
    "status.warn": "#ffd166",
    "status.error": "#ff5c5c",
    "status.success": "#7cffb2",
    "canvas.light": "#1a0b2e",
    "canvas.dark": "#1a0b2e",
    "control.bg": "#3b0a5e",
    "control.fg": "#fff0f7",
    "control.checked.bg": "#00f5d4",
    "control.checked.fg": "#1a0b2e",
    "control.selected.bg": "#2a0d44",
    "control.selected.fg": "#fff0f7",
    "scrollbar.track": "#2a0d44",
    "scrollbar.thumb": "#ff5cc8",
    "status.header.blue": "#00c2ff",
    "status.header.green": "#7cffb2",
    "status.header.red": "#ff5c5c",
    "status.header.amber": "#ffd166",
    "status.header.gray": "#b388d9"
  },
  "start": {
    "align": "center",
    "fg": "#ffd166",
    "bg": "#1a0b2e",
    "art": [
      "       ○        ◯        ○",
      "          ╭───────────╮",
      "      ◯   │  ◉     ◉  │   ○",
      "          │     ◡     │",
      "       ○  ╰───────────╯  ◯",
      "        ○      ◯      ○"
    ]
  }
}</pre>
  </details>
</article>
</div>

<script>
(function () {
  var tokenMap = {
    "--shot-page": "page.bg",
    "--shot-fg": "page.fg",
    "--shot-selected-fg": "chrome.white",
    "--shot-muted": "page.muted.fg",
    "--shot-line": "page.border",
    "--shot-head-bg": "chrome.header.bg",
    "--shot-head-fg": "chrome.header.fg",
    "--shot-foot-bg": "chrome.footer.bg",
    "--shot-foot-fg": "chrome.footer.fg",
    "--shot-url-bg": "chrome.url.bg",
    "--shot-accent": "chrome.selected.bg",
    "--shot-title": "chrome.title.fg",
    "--shot-link": "chrome.link.fg",
    "--shot-warn": "status.warn",
    "--shot-error": "status.error",
    "--shot-ok": "status.success"
  };

  function fallbackCopy(text, done) {
    var area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "");
    area.style.position = "fixed";
    area.style.left = "-9999px";
    document.body.appendChild(area);
    area.select();
    try { document.execCommand("copy"); } catch (e) {}
    area.remove();
    done();
  }

  function copyText(text, button) {
    var done = function () {
      var old = button.textContent;
      button.textContent = "Copied";
      setTimeout(function () { button.textContent = old; }, 1200);
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done, function () { fallbackCopy(text, done); });
    } else {
      fallbackCopy(text, done);
    }
  }

  document.querySelectorAll(".theme-card").forEach(function (card) {
    var source = card.querySelector(".theme-json");
    if (!source) return;
    var data;
    try { data = JSON.parse(source.textContent); } catch (e) { return; }
    var shot = card.querySelector(".theme-shot");
    if (shot && data.colors) {
      Object.keys(tokenMap).forEach(function (name) {
        var value = data.colors[tokenMap[name]];
        if (value) shot.style.setProperty(name, value);
      });
      if (data.start && data.start.bg) shot.style.setProperty("--shot-art-bg", data.start.bg);
    }
    var button = card.querySelector(".theme-copy");
    if (button) button.addEventListener("click", function () { copyText(source.textContent, button); });
  });
})();
</script>

## Theme reference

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
and `-png` never load a profile, so they keep the built-in theme. See the gallery above for ready-to-paste examples.

### Document shape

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

### Start-page art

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

### Ready-to-paste example

Open the theme editor, press `Ctrl-A` and paste the complete theme below.
Press `Esc` twice to return to the page.

#### Dark hello example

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

### Chrome tokens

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

### Overlay and dialog tokens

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

### Console, hints, status and scrollbar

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

### Page and form tokens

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

### Compatibility

The token table is designed to grow without breaking old themes:

- adding a token never changes an existing one
- removing a UI element leaves its old token harmless and ignored
- renaming a token keeps the old name as an alias for at least one schema
  version
- missing tokens always fall back to the built-in default
- an unknown `version` is rejected rather than guessed

The editor's `Ctrl-Y` always copies a complete document, including tokens you
did not change. That is the easiest way to start a new theme.
