# Theme gallery

Six ready-to-paste themes for MOB3. The previews are plain HTML mockups of the
browser chrome, not terminal screenshots. Open the Config window with `C`,
select `Theme*`, press `Ctrl-A`, and paste the JSON from any card.

<div class="theme-callout">
  <strong>Built a theme?</strong> Add it to <code>docs/gallery.md</code> and
  <a href="https://github.com/mob3net/mob3/compare">open a pull request</a>.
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
    <h2>Catppuccin Mocha</h2>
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
      <div class="shot-line">A small terminal browser with its own engine.</div>
      <div class="shot-line"><span class="shot-link">read the docs</span> <span class="shot-dim">·</span> <span class="shot-link">copy JSON</span></div>
      <div class="shot-hint">↑/↓ move · Enter open · Esc close</div>
    </div>
    <div class="shot-foot"><span>Ready</span><span class="shot-dim">Graphics:none</span><span class="shot-dim">JavaScript:on</span></div>
  </div>
  <details class="theme-json-wrap">
    <summary>JSON</summary>
    <pre class="theme-json" id="theme-catppuccin-mocha">{
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Catppuccin Mocha&quot;,
  &quot;colors&quot;: {
    &quot;page.bg&quot;: &quot;#1e1e2e&quot;,
    &quot;page.fg&quot;: &quot;#cdd6f4&quot;,
    &quot;page.link.fg&quot;: &quot;#89b4fa&quot;,
    &quot;page.muted.fg&quot;: &quot;#a6adc8&quot;,
    &quot;page.border&quot;: &quot;#313244&quot;,
    &quot;page.code.bg&quot;: &quot;#181825&quot;,
    &quot;chrome.header.bg&quot;: &quot;#181825&quot;,
    &quot;chrome.header.fg&quot;: &quot;#cdd6f4&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#181825&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#a6adc8&quot;,
    &quot;chrome.button.bg&quot;: &quot;#313244&quot;,
    &quot;chrome.tab.from&quot;: &quot;#313244&quot;,
    &quot;chrome.tab.to&quot;: &quot;#1e1e2e&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#6c7086&quot;,
    &quot;chrome.url.bg&quot;: &quot;#1e1e2e&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#313244&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#89b4fa&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#313244&quot;,
    &quot;chrome.link.fg&quot;: &quot;#89b4fa&quot;,
    &quot;chrome.title.fg&quot;: &quot;#f9e2af&quot;,
    &quot;overlay.bg&quot;: &quot;#1e1e2e&quot;,
    &quot;overlay.fg&quot;: &quot;#cdd6f4&quot;,
    &quot;overlay.border&quot;: &quot;#89b4fa&quot;,
    &quot;overlay.title.fg&quot;: &quot;#1e1e2e&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#181825&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#6c7086&quot;,
    &quot;overlay.active.bg&quot;: &quot;#313244&quot;,
    &quot;overlay.active.fg&quot;: &quot;#cdd6f4&quot;,
    &quot;overlay.input.bg&quot;: &quot;#181825&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#89b4fa&quot;,
    &quot;overlay.info.fg&quot;: &quot;#a6adc8&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#f9e2af&quot;,
    &quot;overlay.error.fg&quot;: &quot;#f38ba8&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#a6e3a1&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#1e1e2e&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#cdd6f4&quot;,
    &quot;overlay.dark.border&quot;: &quot;#89b4fa&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#313244&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#cdd6f4&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#181825&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#6c7086&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#181825&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#89b4fa&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#a6adc8&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#f9e2af&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#f38ba8&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#a6e3a1&quot;,
    &quot;selection.bg&quot;: &quot;#89b4fa&quot;,
    &quot;selection.fg&quot;: &quot;#1e1e2e&quot;,
    &quot;focus.bg&quot;: &quot;#f9e2af&quot;,
    &quot;focus.fg&quot;: &quot;#1e1e2e&quot;,
    &quot;hint.bg&quot;: &quot;#f9e2af&quot;,
    &quot;hint.fg&quot;: &quot;#1e1e2e&quot;,
    &quot;status.warn&quot;: &quot;#f9e2af&quot;,
    &quot;status.error&quot;: &quot;#f38ba8&quot;,
    &quot;status.success&quot;: &quot;#a6e3a1&quot;,
    &quot;canvas.light&quot;: &quot;#1e1e2e&quot;,
    &quot;canvas.dark&quot;: &quot;#1e1e2e&quot;,
    &quot;control.bg&quot;: &quot;#313244&quot;,
    &quot;control.fg&quot;: &quot;#cdd6f4&quot;,
    &quot;control.checked.bg&quot;: &quot;#89b4fa&quot;,
    &quot;control.checked.fg&quot;: &quot;#1e1e2e&quot;,
    &quot;control.selected.bg&quot;: &quot;#181825&quot;,
    &quot;control.selected.fg&quot;: &quot;#cdd6f4&quot;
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
    &quot;control.selected.fg&quot;: &quot;#f8f8f2&quot;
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
    &quot;control.selected.fg&quot;: &quot;#ebdbb2&quot;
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
    &quot;control.selected.fg&quot;: &quot;#d8dee9&quot;
  }
}</pre>
  </details>
</article>
<article class="theme-card">
  <div class="theme-card-head">
    <h2>Solarized Dark</h2>
    <button class="theme-copy" type="button" data-copy="theme-solarized-dark">Copy JSON</button>
  </div>
  <div class="theme-shot" aria-label="HTML preview of the Solarized Dark theme">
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
    <pre class="theme-json" id="theme-solarized-dark">{
  &quot;version&quot;: 1,
  &quot;name&quot;: &quot;Solarized Dark&quot;,
  &quot;colors&quot;: {
    &quot;page.bg&quot;: &quot;#002b36&quot;,
    &quot;page.fg&quot;: &quot;#839496&quot;,
    &quot;page.link.fg&quot;: &quot;#268bd2&quot;,
    &quot;page.muted.fg&quot;: &quot;#586e75&quot;,
    &quot;page.border&quot;: &quot;#073642&quot;,
    &quot;page.code.bg&quot;: &quot;#00212b&quot;,
    &quot;chrome.header.bg&quot;: &quot;#00212b&quot;,
    &quot;chrome.header.fg&quot;: &quot;#839496&quot;,
    &quot;chrome.footer.bg&quot;: &quot;#00212b&quot;,
    &quot;chrome.footer.fg&quot;: &quot;#586e75&quot;,
    &quot;chrome.button.bg&quot;: &quot;#073642&quot;,
    &quot;chrome.tab.from&quot;: &quot;#073642&quot;,
    &quot;chrome.tab.to&quot;: &quot;#002b36&quot;,
    &quot;chrome.tab.dim.fg&quot;: &quot;#586e75&quot;,
    &quot;chrome.url.bg&quot;: &quot;#002b36&quot;,
    &quot;chrome.prompt.bg&quot;: &quot;#073642&quot;,
    &quot;chrome.selected.bg&quot;: &quot;#268bd2&quot;,
    &quot;chrome.gradient.bg&quot;: &quot;#073642&quot;,
    &quot;chrome.link.fg&quot;: &quot;#268bd2&quot;,
    &quot;chrome.title.fg&quot;: &quot;#b58900&quot;,
    &quot;overlay.bg&quot;: &quot;#002b36&quot;,
    &quot;overlay.fg&quot;: &quot;#839496&quot;,
    &quot;overlay.border&quot;: &quot;#268bd2&quot;,
    &quot;overlay.title.fg&quot;: &quot;#fdf6e3&quot;,
    &quot;overlay.dim.bg&quot;: &quot;#00212b&quot;,
    &quot;overlay.dim.fg&quot;: &quot;#586e75&quot;,
    &quot;overlay.active.bg&quot;: &quot;#073642&quot;,
    &quot;overlay.active.fg&quot;: &quot;#839496&quot;,
    &quot;overlay.input.bg&quot;: &quot;#00212b&quot;,
    &quot;overlay.caret.fg&quot;: &quot;#268bd2&quot;,
    &quot;overlay.info.fg&quot;: &quot;#586e75&quot;,
    &quot;overlay.warn.fg&quot;: &quot;#b58900&quot;,
    &quot;overlay.error.fg&quot;: &quot;#dc322f&quot;,
    &quot;overlay.ok.fg&quot;: &quot;#859900&quot;,
    &quot;overlay.dark.bg&quot;: &quot;#002b36&quot;,
    &quot;overlay.dark.fg&quot;: &quot;#839496&quot;,
    &quot;overlay.dark.border&quot;: &quot;#268bd2&quot;,
    &quot;overlay.dark.active.bg&quot;: &quot;#073642&quot;,
    &quot;overlay.dark.active.fg&quot;: &quot;#839496&quot;,
    &quot;overlay.dark.dim.bg&quot;: &quot;#00212b&quot;,
    &quot;overlay.dark.dim.fg&quot;: &quot;#586e75&quot;,
    &quot;overlay.dark.input.bg&quot;: &quot;#00212b&quot;,
    &quot;overlay.dark.caret.fg&quot;: &quot;#268bd2&quot;,
    &quot;overlay.dark.info.fg&quot;: &quot;#586e75&quot;,
    &quot;overlay.dark.warn.fg&quot;: &quot;#b58900&quot;,
    &quot;overlay.dark.error.fg&quot;: &quot;#dc322f&quot;,
    &quot;overlay.dark.ok.fg&quot;: &quot;#859900&quot;,
    &quot;selection.bg&quot;: &quot;#268bd2&quot;,
    &quot;selection.fg&quot;: &quot;#fdf6e3&quot;,
    &quot;focus.bg&quot;: &quot;#b58900&quot;,
    &quot;focus.fg&quot;: &quot;#002b36&quot;,
    &quot;hint.bg&quot;: &quot;#b58900&quot;,
    &quot;hint.fg&quot;: &quot;#002b36&quot;,
    &quot;status.warn&quot;: &quot;#b58900&quot;,
    &quot;status.error&quot;: &quot;#dc322f&quot;,
    &quot;status.success&quot;: &quot;#859900&quot;,
    &quot;canvas.light&quot;: &quot;#002b36&quot;,
    &quot;canvas.dark&quot;: &quot;#002b36&quot;,
    &quot;control.bg&quot;: &quot;#073642&quot;,
    &quot;control.fg&quot;: &quot;#839496&quot;,
    &quot;control.checked.bg&quot;: &quot;#268bd2&quot;,
    &quot;control.checked.fg&quot;: &quot;#fdf6e3&quot;,
    &quot;control.selected.bg&quot;: &quot;#00212b&quot;,
    &quot;control.selected.fg&quot;: &quot;#839496&quot;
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
    &quot;control.selected.fg&quot;: &quot;#c0caf5&quot;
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
