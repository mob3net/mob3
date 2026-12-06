# Theme gallery

Open the Config window with `C`, select `Theme*`, press `Ctrl-A`, and paste the JSON from any card.

<div class="theme-callout">
  <strong>Built a theme?</strong> Add it to <code>docs/gallery.md</code> and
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
.shot-tab-active { color: var(--shot-fg); background: var(--shot-accent); }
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
  background: var(--shot-head-bg);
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
    <h2>Default</h2>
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
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Default&quot;,
  &quot;colors&quot;: {
    &quot;background-placeholder.bg&quot;: &quot;#767676&quot;,
    &quot;blocked.title.fg&quot;: &quot;#b42318&quot;,
    &quot;blocked.try.bg&quot;: &quot;#eef4ff&quot;,
    &quot;blocked.try.border&quot;: &quot;#2f6feb&quot;,
    &quot;canvas.dark&quot;: &quot;#1b2027&quot;,
    &quot;canvas.light&quot;: &quot;#ffffff&quot;,
    &quot;caret.bg&quot;: &quot;#f2c94c&quot;,
    &quot;caret.fg&quot;: &quot;#1f2328&quot;,
    &quot;chrome.button.bg&quot;: &quot;#2b3a4c&quot;,
    &quot;chrome.find.bg&quot;: &quot;#274463&quot;,
    &quot;chrome.find.caret.bg&quot;: &quot;#f8fafc&quot;,
    &quot;chrome.find.caret.fg&quot;: &quot;#0f141a&quot;,
    &quot;chrome.find.fg&quot;: &quot;#ffffff&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#eaeef2&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#24292f&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#31435c&quot;,
    &quot;chrome.header.bg&quot;: &quot;#1f2937&quot;,
    &quot;chrome.header.fg&quot;: &quot;#f6f8fa&quot;,
    &quot;chrome.link.fg&quot;: &quot;#1f4f9f&quot;,
    &quot;chrome.progress.bg&quot;: &quot;#1f4f8a&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#274463&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#2f6fbf&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#8b98a8&quot;,
    &quot;chrome.tab.from&quot;: &quot;#3a4552&quot;,
    &quot;chrome.tab.to&quot;: &quot;#242c36&quot;,
    &quot;chrome.title.fg&quot;: &quot;#ffd766&quot;,
    &quot;chrome.url.bg&quot;: &quot;#131d29&quot;,
    &quot;chrome.white&quot;: &quot;#ffffff&quot;,
    &quot;console.active.bg&quot;: &quot;#2f6fbf&quot;,
    &quot;console.bg&quot;: &quot;#0f141a&quot;,
    &quot;console.caret.bg&quot;: &quot;#f8fafc&quot;,
    &quot;console.caret.fg&quot;: &quot;#0f141a&quot;,
    &quot;console.current-match.bg&quot;: &quot;#ff9d2a&quot;,
    &quot;console.dim.fg&quot;: &quot;#8a9aaa&quot;,
    &quot;console.fg&quot;: &quot;#dde6ee&quot;,
    &quot;console.footer.bg&quot;: &quot;#1b2430&quot;,
    &quot;console.header.bg&quot;: &quot;#1f2937&quot;,
    &quot;console.match.bg&quot;: &quot;#ffe066&quot;,
    &quot;console.match.fg&quot;: &quot;#1f2328&quot;,
    &quot;control.bg&quot;: &quot;#eaeef2&quot;,
    &quot;control.checked.bg&quot;: &quot;#2f6fbf&quot;,
    &quot;control.checked.fg&quot;: &quot;#ffffff&quot;,
    &quot;control.disabled.bg&quot;: &quot;#dce0e4&quot;,
    &quot;control.disabled.fg&quot;: &quot;#8a939d&quot;,
    &quot;control.fg&quot;: &quot;#1f2328&quot;,
    &quot;control.readonly.bg&quot;: &quot;#f1f3f5&quot;,
    &quot;control.readonly.fg&quot;: &quot;#57606a&quot;,
    &quot;control.selected.bg&quot;: &quot;#d8e7f8&quot;,
    &quot;control.selected.fg&quot;: &quot;#1f2328&quot;,
    &quot;focus.bg&quot;: &quot;#ffe066&quot;,
    &quot;focus.fg&quot;: &quot;#1f2328&quot;,
    &quot;hint.bg&quot;: &quot;#ffd700&quot;,
    &quot;hint.fg&quot;: &quot;#1f2328&quot;,
    &quot;hint.match.bg&quot;: &quot;#c62828&quot;,
    &quot;hint.match.fg&quot;: &quot;#ffffff&quot;,
    &quot;iframe.bg&quot;: &quot;#000000&quot;,
    &quot;iframe.fg&quot;: &quot;#9aa0a6&quot;,
    &quot;image-placeholder.bg&quot;: &quot;#e9edf1&quot;,
    &quot;overlay.active.bg&quot;: &quot;#1f4f9f&quot;,
    &quot;overlay.active.fg&quot;: &quot;#ffffff&quot;,
    &quot;overlay.bg&quot;: &quot;#ffffff&quot;,
    &quot;overlay.border&quot;: &quot;#2f6fbf&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#ffffff&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#1f4f9f&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#ffffff&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#1b2027&quot;,
    &quot;overlay.dark.border&quot;: &quot;#2f6fbf&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#ffffff&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#0d1117&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#3b444f&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#ff7a7a&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#e6edf3&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#9aa4b2&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#11161c&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#74d68f&quot;,
    &quot;overlay.dark.title.fg&quot;: &quot;#ffffff&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#f2c04d&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#dfe4ea&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#b2bcc8&quot;,
    &quot;overlay.error.fg&quot;: &quot;#b31d1d&quot;,
    &quot;overlay.fg&quot;: &quot;#1f2328&quot;,
    &quot;overlay.info.fg&quot;: &quot;#5b6673&quot;,
    &quot;overlay.input.bg&quot;: &quot;#e8f0fe&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#176b35&quot;,
    &quot;overlay.title.fg&quot;: &quot;#ffffff&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#9a5b00&quot;,
    &quot;page-selection.bg&quot;: &quot;#1f4f9f&quot;,
    &quot;page-selection.fg&quot;: &quot;#f8fafc&quot;,
    &quot;page.bg&quot;: &quot;#ffffff&quot;,
    &quot;page.border&quot;: &quot;#d0d7de&quot;,
    &quot;page.code.bg&quot;: &quot;#f6f8fa&quot;,
    &quot;page.fg&quot;: &quot;#1f2328&quot;,
    &quot;page.find.current.bg&quot;: &quot;#ff9d2a&quot;,
    &quot;page.find.match.bg&quot;: &quot;#ffe066&quot;,
    &quot;page.find.match.fg&quot;: &quot;#1f2328&quot;,
    &quot;page.form.bg&quot;: &quot;#f6f8fa&quot;,
    &quot;page.form.border&quot;: &quot;#8c959f&quot;,
    &quot;page.form.fg&quot;: &quot;#1f2328&quot;,
    &quot;page.hint.bg&quot;: &quot;#ffd700&quot;,
    &quot;page.hint.fg&quot;: &quot;#1f2328&quot;,
    &quot;page.hint.match.bg&quot;: &quot;#c62828&quot;,
    &quot;page.hint.match.fg&quot;: &quot;#ffffff&quot;,
    &quot;page.link.fg&quot;: &quot;#0645ad&quot;,
    &quot;page.muted.fg&quot;: &quot;#57606a&quot;,
    &quot;page.table.header.bg&quot;: &quot;#f3f4f6&quot;,
    &quot;page.warn.bg&quot;: &quot;#fff3cd&quot;,
    &quot;page.warn.border&quot;: &quot;#d4a72c&quot;,
    &quot;page.warn.fg&quot;: &quot;#442c00&quot;,
    &quot;page.white&quot;: &quot;#ffffff&quot;,
    &quot;pdf.note.fg&quot;: &quot;#8a4b00&quot;,
    &quot;pdf.page-number.fg&quot;: &quot;#9a9a9a&quot;,
    &quot;pdf.rule.fg&quot;: &quot;#b3b3b3&quot;,
    &quot;scrollbar.thumb&quot;: &quot;#7a8a9a&quot;,
    &quot;scrollbar.track&quot;: &quot;#dde3ea&quot;,
    &quot;selection.bg&quot;: &quot;#2f6fbf&quot;,
    &quot;selection.fg&quot;: &quot;#f8fafc&quot;,
    &quot;status.crash.bg&quot;: &quot;#fbf2f2&quot;,
    &quot;status.error&quot;: &quot;#b31d1d&quot;,
    &quot;status.header.amber&quot;: &quot;#f2c04d&quot;,
    &quot;status.header.blue&quot;: &quot;#6cb6ff&quot;,
    &quot;status.header.gray&quot;: &quot;#9aa0a6&quot;,
    &quot;status.header.green&quot;: &quot;#74d68f&quot;,
    &quot;status.header.red&quot;: &quot;#ff7a7a&quot;,
    &quot;status.success&quot;: &quot;#176b35&quot;,
    &quot;status.warn&quot;: &quot;#9a5b00&quot;
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <h2>Dracula</h2>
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
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Dracula&quot;,
  &quot;colors&quot;: {
    &quot;page.bg&quot;: &quot;#282a36&quot;,
    &quot;page.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;page.link.fg&quot;: &quot;#8be9fd&quot;,
    &quot;page.muted.fg&quot;: &quot;#6272a4&quot;,
    &quot;page.border&quot;: &quot;#44475a&quot;,
    &quot;page.code.bg&quot;: &quot;#21222c&quot;,
    &quot;chrome.header.bg&quot;: &quot;#21222c&quot;,
    &quot;chrome.header.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#21222c&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#6272a4&quot;,
    &quot;chrome.button.bg&quot;: &quot;#44475a&quot;,
    &quot;chrome.tab.from&quot;: &quot;#44475a&quot;,
    &quot;chrome.tab.to&quot;: &quot;#282a36&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#6272a4&quot;,
    &quot;chrome.url.bg&quot;: &quot;#282a36&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#44475a&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#bd93f9&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#44475a&quot;,
    &quot;chrome.link.fg&quot;: &quot;#8be9fd&quot;,
    &quot;chrome.title.fg&quot;: &quot;#f1fa8c&quot;,
    &quot;overlay.bg&quot;: &quot;#282a36&quot;,
    &quot;overlay.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;overlay.border&quot;: &quot;#bd93f9&quot;,
    &quot;overlay.title.fg&quot;: &quot;#282a36&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#21222c&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#6272a4&quot;,
    &quot;overlay.active.bg&quot;: &quot;#44475a&quot;,
    &quot;overlay.active.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;overlay.input.bg&quot;: &quot;#21222c&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#bd93f9&quot;,
    &quot;overlay.info.fg&quot;: &quot;#6272a4&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#f1fa8c&quot;,
    &quot;overlay.error.fg&quot;: &quot;#ff5555&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#50fa7b&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#282a36&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;overlay.dark.border&quot;: &quot;#bd93f9&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#44475a&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#21222c&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#6272a4&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#21222c&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#bd93f9&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#6272a4&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#f1fa8c&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#ff5555&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#50fa7b&quot;,
    &quot;selection.bg&quot;: &quot;#bd93f9&quot;,
    &quot;selection.fg&quot;: &quot;#282a36&quot;,
    &quot;focus.bg&quot;: &quot;#f1fa8c&quot;,
    &quot;focus.fg&quot;: &quot;#282a36&quot;,
    &quot;hint.bg&quot;: &quot;#f1fa8c&quot;,
    &quot;hint.fg&quot;: &quot;#282a36&quot;,
    &quot;status.warn&quot;: &quot;#f1fa8c&quot;,
    &quot;status.error&quot;: &quot;#ff5555&quot;,
    &quot;status.success&quot;: &quot;#50fa7b&quot;,
    &quot;canvas.light&quot;: &quot;#282a36&quot;,
    &quot;canvas.dark&quot;: &quot;#282a36&quot;,
    &quot;control.bg&quot;: &quot;#44475a&quot;,
    &quot;control.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;control.checked.bg&quot;: &quot;#bd93f9&quot;,
    &quot;control.checked.fg&quot;: &quot;#282a36&quot;,
    &quot;control.selected.bg&quot;: &quot;#21222c&quot;,
    &quot;control.selected.fg&quot;: &quot;#f8f8f2&quot;,
    &quot;chrome.progress.bg&quot;: &quot;#bd93f9&quot;,
    &quot;status.header.blue&quot;: &quot;#8be9fd&quot;,
    &quot;status.header.green&quot;: &quot;#50fa7b&quot;,
    &quot;status.header.red&quot;: &quot;#ff5555&quot;,
    &quot;status.header.amber&quot;: &quot;#f1fa8c&quot;,
    &quot;status.header.gray&quot;: &quot;#6272a4&quot;
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <h2>Green Phosphor</h2>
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
      <pre class="shot-art">╭────────────╮
│  hello :)  │
╰────────────╯</pre>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-green-phosphor">{
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Green Phosphor&quot;,
  &quot;colors&quot;: {
    &quot;page.bg&quot;: &quot;#001100&quot;,
    &quot;page.fg&quot;: &quot;#33ff33&quot;,
    &quot;page.link.fg&quot;: &quot;#66ff66&quot;,
    &quot;page.muted.fg&quot;: &quot;#1f8f1f&quot;,
    &quot;page.border&quot;: &quot;#0d4d0d&quot;,
    &quot;page.code.bg&quot;: &quot;#002200&quot;,
    &quot;chrome.header.bg&quot;: &quot;#002200&quot;,
    &quot;chrome.header.fg&quot;: &quot;#33ff33&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#002200&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#1f8f1f&quot;,
    &quot;chrome.button.bg&quot;: &quot;#003300&quot;,
    &quot;chrome.tab.from&quot;: &quot;#003300&quot;,
    &quot;chrome.tab.to&quot;: &quot;#001100&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#1f7a1f&quot;,
    &quot;chrome.url.bg&quot;: &quot;#001100&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#003300&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#00ff00&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#003300&quot;,
    &quot;chrome.link.fg&quot;: &quot;#66ff66&quot;,
    &quot;chrome.title.fg&quot;: &quot;#b6ff6a&quot;,
    &quot;overlay.bg&quot;: &quot;#001100&quot;,
    &quot;overlay.fg&quot;: &quot;#33ff33&quot;,
    &quot;overlay.border&quot;: &quot;#00ff00&quot;,
    &quot;overlay.title.fg&quot;: &quot;#001100&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#003300&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#1f7a1f&quot;,
    &quot;overlay.active.bg&quot;: &quot;#003300&quot;,
    &quot;overlay.active.fg&quot;: &quot;#33ff33&quot;,
    &quot;overlay.input.bg&quot;: &quot;#002200&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#00ff00&quot;,
    &quot;overlay.info.fg&quot;: &quot;#1f8f1f&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#b6ff6a&quot;,
    &quot;overlay.error.fg&quot;: &quot;#ff5555&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#66ff66&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#001100&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#33ff33&quot;,
    &quot;overlay.dark.border&quot;: &quot;#00ff00&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#003300&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#33ff33&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#003300&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#1f7a1f&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#002200&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#00ff00&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#1f8f1f&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#b6ff6a&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#ff5555&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#66ff66&quot;,
    &quot;selection.bg&quot;: &quot;#00ff00&quot;,
    &quot;selection.fg&quot;: &quot;#001100&quot;,
    &quot;focus.bg&quot;: &quot;#b6ff6a&quot;,
    &quot;focus.fg&quot;: &quot;#001100&quot;,
    &quot;hint.bg&quot;: &quot;#b6ff6a&quot;,
    &quot;hint.fg&quot;: &quot;#001100&quot;,
    &quot;status.warn&quot;: &quot;#b6ff6a&quot;,
    &quot;status.error&quot;: &quot;#ff5555&quot;,
    &quot;status.success&quot;: &quot;#66ff66&quot;,
    &quot;canvas.light&quot;: &quot;#001100&quot;,
    &quot;canvas.dark&quot;: &quot;#001100&quot;,
    &quot;control.bg&quot;: &quot;#003300&quot;,
    &quot;control.fg&quot;: &quot;#33ff33&quot;,
    &quot;control.checked.bg&quot;: &quot;#00ff00&quot;,
    &quot;control.checked.fg&quot;: &quot;#001100&quot;,
    &quot;control.selected.bg&quot;: &quot;#002200&quot;,
    &quot;control.selected.fg&quot;: &quot;#33ff33&quot;,
    &quot;chrome.progress.bg&quot;: &quot;#00ff00&quot;,
    &quot;status.header.blue&quot;: &quot;#66ff66&quot;,
    &quot;status.header.green&quot;: &quot;#b6ff6a&quot;,
    &quot;status.header.red&quot;: &quot;#ff5555&quot;,
    &quot;status.header.amber&quot;: &quot;#b6ff6a&quot;,
    &quot;status.header.gray&quot;: &quot;#1f7a1f&quot;
  },
  &quot;start&quot;: {
    &quot;align&quot;: &quot;center&quot;,
    &quot;fg&quot;: &quot;#66ff66&quot;,
    &quot;bg&quot;: &quot;#002200&quot;,
    &quot;art&quot;: [
      &quot;╭────────────╮&quot;,
      &quot;│  hello :)  │&quot;,
      &quot;╰────────────╯&quot;
    ]
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <h2>Gruvbox Dark</h2>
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
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Gruvbox Dark&quot;,
  &quot;colors&quot;: {
    &quot;page.bg&quot;: &quot;#282828&quot;,
    &quot;page.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;page.link.fg&quot;: &quot;#83a598&quot;,
    &quot;page.muted.fg&quot;: &quot;#928374&quot;,
    &quot;page.border&quot;: &quot;#3c3836&quot;,
    &quot;page.code.bg&quot;: &quot;#1d2021&quot;,
    &quot;chrome.header.bg&quot;: &quot;#1d2021&quot;,
    &quot;chrome.header.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#1d2021&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#928374&quot;,
    &quot;chrome.button.bg&quot;: &quot;#3c3836&quot;,
    &quot;chrome.tab.from&quot;: &quot;#3c3836&quot;,
    &quot;chrome.tab.to&quot;: &quot;#282828&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#928374&quot;,
    &quot;chrome.url.bg&quot;: &quot;#282828&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#3c3836&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#fabd2f&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#3c3836&quot;,
    &quot;chrome.link.fg&quot;: &quot;#83a598&quot;,
    &quot;chrome.title.fg&quot;: &quot;#fabd2f&quot;,
    &quot;overlay.bg&quot;: &quot;#282828&quot;,
    &quot;overlay.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;overlay.border&quot;: &quot;#fabd2f&quot;,
    &quot;overlay.title.fg&quot;: &quot;#282828&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#1d2021&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#928374&quot;,
    &quot;overlay.active.bg&quot;: &quot;#3c3836&quot;,
    &quot;overlay.active.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;overlay.input.bg&quot;: &quot;#1d2021&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#fabd2f&quot;,
    &quot;overlay.info.fg&quot;: &quot;#928374&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#fabd2f&quot;,
    &quot;overlay.error.fg&quot;: &quot;#fb4934&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#b8bb26&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#282828&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;overlay.dark.border&quot;: &quot;#fabd2f&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#3c3836&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#1d2021&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#928374&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#1d2021&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#fabd2f&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#928374&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#fabd2f&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#fb4934&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#b8bb26&quot;,
    &quot;selection.bg&quot;: &quot;#fabd2f&quot;,
    &quot;selection.fg&quot;: &quot;#282828&quot;,
    &quot;focus.bg&quot;: &quot;#fabd2f&quot;,
    &quot;focus.fg&quot;: &quot;#282828&quot;,
    &quot;hint.bg&quot;: &quot;#fabd2f&quot;,
    &quot;hint.fg&quot;: &quot;#282828&quot;,
    &quot;status.warn&quot;: &quot;#fabd2f&quot;,
    &quot;status.error&quot;: &quot;#fb4934&quot;,
    &quot;status.success&quot;: &quot;#b8bb26&quot;,
    &quot;canvas.light&quot;: &quot;#282828&quot;,
    &quot;canvas.dark&quot;: &quot;#282828&quot;,
    &quot;control.bg&quot;: &quot;#3c3836&quot;,
    &quot;control.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;control.checked.bg&quot;: &quot;#fabd2f&quot;,
    &quot;control.checked.fg&quot;: &quot;#282828&quot;,
    &quot;control.selected.bg&quot;: &quot;#1d2021&quot;,
    &quot;control.selected.fg&quot;: &quot;#ebdbb2&quot;,
    &quot;chrome.progress.bg&quot;: &quot;#fabd2f&quot;,
    &quot;status.header.blue&quot;: &quot;#83a598&quot;,
    &quot;status.header.green&quot;: &quot;#b8bb26&quot;,
    &quot;status.header.red&quot;: &quot;#fb4934&quot;,
    &quot;status.header.amber&quot;: &quot;#fabd2f&quot;,
    &quot;status.header.gray&quot;: &quot;#928374&quot;
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <h2>Nord</h2>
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
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Nord&quot;,
  &quot;colors&quot;: {
    &quot;page.bg&quot;: &quot;#2e3440&quot;,
    &quot;page.fg&quot;: &quot;#d8dee9&quot;,
    &quot;page.link.fg&quot;: &quot;#81a1c1&quot;,
    &quot;page.muted.fg&quot;: &quot;#7b88a1&quot;,
    &quot;page.border&quot;: &quot;#434c5e&quot;,
    &quot;page.code.bg&quot;: &quot;#292e39&quot;,
    &quot;chrome.header.bg&quot;: &quot;#292e39&quot;,
    &quot;chrome.header.fg&quot;: &quot;#d8dee9&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#292e39&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#7b88a1&quot;,
    &quot;chrome.button.bg&quot;: &quot;#3b4252&quot;,
    &quot;chrome.tab.from&quot;: &quot;#3b4252&quot;,
    &quot;chrome.tab.to&quot;: &quot;#2e3440&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#616e88&quot;,
    &quot;chrome.url.bg&quot;: &quot;#2e3440&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#3b4252&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#88c0d0&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#3b4252&quot;,
    &quot;chrome.link.fg&quot;: &quot;#81a1c1&quot;,
    &quot;chrome.title.fg&quot;: &quot;#ebcb8b&quot;,
    &quot;overlay.bg&quot;: &quot;#2e3440&quot;,
    &quot;overlay.fg&quot;: &quot;#d8dee9&quot;,
    &quot;overlay.border&quot;: &quot;#88c0d0&quot;,
    &quot;overlay.title.fg&quot;: &quot;#2e3440&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#292e39&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#616e88&quot;,
    &quot;overlay.active.bg&quot;: &quot;#3b4252&quot;,
    &quot;overlay.active.fg&quot;: &quot;#d8dee9&quot;,
    &quot;overlay.input.bg&quot;: &quot;#292e39&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#88c0d0&quot;,
    &quot;overlay.info.fg&quot;: &quot;#7b88a1&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#ebcb8b&quot;,
    &quot;overlay.error.fg&quot;: &quot;#bf616a&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#a3be8c&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#2e3440&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#d8dee9&quot;,
    &quot;overlay.dark.border&quot;: &quot;#88c0d0&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#3b4252&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#d8dee9&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#292e39&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#616e88&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#292e39&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#88c0d0&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#7b88a1&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#ebcb8b&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#bf616a&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#a3be8c&quot;,
    &quot;selection.bg&quot;: &quot;#88c0d0&quot;,
    &quot;selection.fg&quot;: &quot;#2e3440&quot;,
    &quot;focus.bg&quot;: &quot;#ebcb8b&quot;,
    &quot;focus.fg&quot;: &quot;#2e3440&quot;,
    &quot;hint.bg&quot;: &quot;#ebcb8b&quot;,
    &quot;hint.fg&quot;: &quot;#2e3440&quot;,
    &quot;status.warn&quot;: &quot;#ebcb8b&quot;,
    &quot;status.error&quot;: &quot;#bf616a&quot;,
    &quot;status.success&quot;: &quot;#a3be8c&quot;,
    &quot;canvas.light&quot;: &quot;#2e3440&quot;,
    &quot;canvas.dark&quot;: &quot;#2e3440&quot;,
    &quot;control.bg&quot;: &quot;#3b4252&quot;,
    &quot;control.fg&quot;: &quot;#d8dee9&quot;,
    &quot;control.checked.bg&quot;: &quot;#88c0d0&quot;,
    &quot;control.checked.fg&quot;: &quot;#2e3440&quot;,
    &quot;control.selected.bg&quot;: &quot;#292e39&quot;,
    &quot;control.selected.fg&quot;: &quot;#d8dee9&quot;,
    &quot;chrome.progress.bg&quot;: &quot;#88c0d0&quot;,
    &quot;status.header.blue&quot;: &quot;#88c0d0&quot;,
    &quot;status.header.green&quot;: &quot;#a3be8c&quot;,
    &quot;status.header.red&quot;: &quot;#bf616a&quot;,
    &quot;status.header.amber&quot;: &quot;#ebcb8b&quot;,
    &quot;status.header.gray&quot;: &quot;#616e88&quot;
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <h2>Tokyo Night</h2>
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
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Tokyo Night&quot;,
  &quot;colors&quot;: {
    &quot;page.bg&quot;: &quot;#1a1b26&quot;,
    &quot;page.fg&quot;: &quot;#c0caf5&quot;,
    &quot;page.link.fg&quot;: &quot;#7dcfff&quot;,
    &quot;page.muted.fg&quot;: &quot;#a9b1d6&quot;,
    &quot;page.border&quot;: &quot;#292e42&quot;,
    &quot;page.code.bg&quot;: &quot;#16161e&quot;,
    &quot;chrome.header.bg&quot;: &quot;#16161e&quot;,
    &quot;chrome.header.fg&quot;: &quot;#c0caf5&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#16161e&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#a9b1d6&quot;,
    &quot;chrome.button.bg&quot;: &quot;#292e42&quot;,
    &quot;chrome.tab.from&quot;: &quot;#292e42&quot;,
    &quot;chrome.tab.to&quot;: &quot;#1a1b26&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#565f89&quot;,
    &quot;chrome.url.bg&quot;: &quot;#1a1b26&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#292e42&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#7aa2f7&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#292e42&quot;,
    &quot;chrome.link.fg&quot;: &quot;#7dcfff&quot;,
    &quot;chrome.title.fg&quot;: &quot;#e0af68&quot;,
    &quot;overlay.bg&quot;: &quot;#1a1b26&quot;,
    &quot;overlay.fg&quot;: &quot;#c0caf5&quot;,
    &quot;overlay.border&quot;: &quot;#7aa2f7&quot;,
    &quot;overlay.title.fg&quot;: &quot;#1a1b26&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#16161e&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#565f89&quot;,
    &quot;overlay.active.bg&quot;: &quot;#292e42&quot;,
    &quot;overlay.active.fg&quot;: &quot;#c0caf5&quot;,
    &quot;overlay.input.bg&quot;: &quot;#16161e&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#7aa2f7&quot;,
    &quot;overlay.info.fg&quot;: &quot;#a9b1d6&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#e0af68&quot;,
    &quot;overlay.error.fg&quot;: &quot;#f7768e&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#9ece6a&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#1a1b26&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#c0caf5&quot;,
    &quot;overlay.dark.border&quot;: &quot;#7aa2f7&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#292e42&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#c0caf5&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#16161e&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#565f89&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#16161e&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#7aa2f7&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#a9b1d6&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#e0af68&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#f7768e&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#9ece6a&quot;,
    &quot;selection.bg&quot;: &quot;#7aa2f7&quot;,
    &quot;selection.fg&quot;: &quot;#1a1b26&quot;,
    &quot;focus.bg&quot;: &quot;#e0af68&quot;,
    &quot;focus.fg&quot;: &quot;#1a1b26&quot;,
    &quot;hint.bg&quot;: &quot;#e0af68&quot;,
    &quot;hint.fg&quot;: &quot;#1a1b26&quot;,
    &quot;status.warn&quot;: &quot;#e0af68&quot;,
    &quot;status.error&quot;: &quot;#f7768e&quot;,
    &quot;status.success&quot;: &quot;#9ece6a&quot;,
    &quot;canvas.light&quot;: &quot;#1a1b26&quot;,
    &quot;canvas.dark&quot;: &quot;#1a1b26&quot;,
    &quot;control.bg&quot;: &quot;#292e42&quot;,
    &quot;control.fg&quot;: &quot;#c0caf5&quot;,
    &quot;control.checked.bg&quot;: &quot;#7aa2f7&quot;,
    &quot;control.checked.fg&quot;: &quot;#1a1b26&quot;,
    &quot;control.selected.bg&quot;: &quot;#16161e&quot;,
    &quot;control.selected.fg&quot;: &quot;#c0caf5&quot;,
    &quot;chrome.progress.bg&quot;: &quot;#7aa2f7&quot;,
    &quot;status.header.blue&quot;: &quot;#7dcfff&quot;,
    &quot;status.header.green&quot;: &quot;#9ece6a&quot;,
    &quot;status.header.red&quot;: &quot;#f7768e&quot;,
    &quot;status.header.amber&quot;: &quot;#e0af68&quot;,
    &quot;status.header.gray&quot;: &quot;#565f89&quot;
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
    }
    var button = card.querySelector(".theme-copy");
    if (button) button.addEventListener("click", function () { copyText(source.textContent, button); });
  });
})();
</script>
