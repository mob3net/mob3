<p align="center">
  <img width="720" alt="Animated demo: searching DuckDuckGo for Vim, following the Vim (text editor) Wikipedia article with link hints, scrolling, jumping to a find match, then switching to dark mode" src="docs/screenshots/mob3-animation.gif" />
</p>

# MOB³ is a small indie web browser for the terminal

MOB3 is a lightweight terminal web browser with a built-in HTML rendering engine, JavaScript runtime, ANSI renderer and inline image support. It brings Vim-style interaction, mouse controls and browser-like navigation together with headless MCP support for scripts and AI agents.

The design goal is most of the features people actually use, with a fraction of the CPU and memory a mainstream browser needs: a small static binary, fast startup and pages that stay lightweight.

Project page: [mob3.net](https://mob3.net)

GitHub: [github.com/mob3net/mob3](https://github.com/mob3net/mob3)

## Documentation

- [Documentation index](https://mob3.net/docs/index.html)
- [Use cases](https://mob3.net/docs/use-cases.html) — developers, AI agents, terminal users and automation
- [Architecture](https://mob3.net/docs/architecture.html) — process model, package boundaries and design tradeoffs
- [Install](https://mob3.net/docs/install.html) — releases, Docker and source builds
- [Command line](https://mob3.net/docs/cli.html) — every flag, default and limit
- [Keyboard and mouse](https://mob3.net/docs/keys.html) — defaults and JSON overrides
- [Themes](https://mob3.net/docs/themes.html) — ready-to-paste themes and the full theme document reference
- [Automation with MCP](https://mob3.net/docs/automation.html) — headless control for scripts and AI tools
- [Site support](https://mob3.net/docs/sites.html) — what works well, the rough edges and what is not supported
- [Security and privacy](https://mob3.net/docs/security.html) and [development](https://mob3.net/docs/development.html)

## Try it with Docker:

```
docker run --rm -it ghcr.io/mob3net/mob3 -graphics blocks
```

The container starts with `-graphics blocks` because `docker run` does not pass the host terminal's identity variables (`TERM_PROGRAM`, `KITTY_WINDOW_ID` and similar), so MOB3 cannot detect a kitty, iTerm2 or sixel terminal from inside the container and half-block art is the only mode it can offer.

## Download and install

[Download the latest release](https://github.com/mob3net/mob3/releases/latest) from GitHub Releases.

Release archives cover Linux (`386`, `amd64`, `armv6`, `armv7`, `arm64`) and macOS (`amd64`, `arm64`). Choose the archive for your OS and architecture, for example `mob3_vX.Y.Z_linux_amd64.tar.gz`. Each archive contains the static `mob3` binary. macOS archives are unsigned: on first launch, allow the binary in System Settings → Privacy & Security, or right-click it and choose Open.

Example:

```
tar -xzf mob3_vX.Y.Z_linux_amd64.tar.gz
sudo install -m 0755 mob3 /usr/local/bin/mob3
mob3 -version
```

Or run it directly with Go 1.27 or newer:

```
go run github.com/mob3net/mob3/v7/cmd/mob3@latest
```

See [install](https://mob3.net/docs/install.html) for `go install`, Docker and source builds.

## Screenshots
<div align="center">
<a href="docs/screenshots/help.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/help.png" alt="MOB3 help page listing command-line flags" /></a>
<a href="docs/screenshots/console-storage.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/console-storage.png" alt="JavaScript console showing the Storage tab" /></a>
<a href="docs/screenshots/help-dialogs.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/help-dialogs.png" alt="Help page with an alert dialog" /></a>
<br />
<a href="docs/screenshots/hacker-news.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/hacker-news.png" alt="Hacker News rendered in MOB3 /></a>
<a href="docs/screenshots/debian.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/debian.png" alt="Bits from Debian blog rendered in MOB3 /></a>
<a href="docs/screenshots/opensource.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/opensource.png" alt="opensource.com rendered with images in MOB3 /></a>
<br />
<a href="docs/screenshots/universe-today-narrow.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/universe-today-narrow.png" alt="Universe Today article in a narrow terminal" /></a>
<a href="docs/screenshots/universe-today.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/universe-today.png" alt="Universe Today article in a wide terminal" /></a>
<a href="docs/screenshots/reader-mode.png" target="_blank" rel="noopener"><img width="32%" src="docs/screenshots/reader-mode.png" alt="Universe Today article in reader mode" /></a>
</div>

## Show your support
If MOB3 has been useful to you, please consider [giving the project a star on GitHub](https://github.com/mob3net/mob3). It helps others discover it and supports the continued development of the project.

## What to expect

MOB3 is a content browser, not a full browser engine. It is happiest with text-focused pages and gets rough on modern JavaScript-heavy apps. See [site support](https://mob3.net/docs/sites.html) for the full list of what works well, the rough edges and what is not supported.

A few sites behave in ways worth knowing before you try them:

- Google search only works when you are already signed in to Google. Signed out, Google serves an anti-bot block instead of results.
- YouTube does not work. Even if a page rendered, MOB3 has no video or audio playback.
- Reddit and old.reddit.com use the same JavaScript-based login form, which MOB3 cannot render because it doesn't yet support async generators.

## Using command line options

Start reading Wikipedia in dark mode:
```
mob3 -dark -reader 'https://en.wikipedia.org/wiki/Vim_(text_editor)'
```
See all available options with -h flag. Every flag and default is listed in the [command-line reference](https://mob3.net/docs/cli.html).

Profiles are opt-in. `-profile PATH` opens an existing profile; without the flag MOB3 uses the standard location when a profile is already there. The `Profile` header action (P underlined; blue when active and unprotected, green when unlocked, red when locked, gray when unused) or `P` opens the profile window, where you can create a profile, save now, clear history, cookies or storage, delete the profile, and set or change a password. A profile saves history, bookmarks, open tabs, settings, a custom theme, key bindings, cookies and `localStorage` in one file; `sessionStorage` and caches stay in memory. Without one, MOB3 writes nothing; the password prompt names the profile file, and Esc runs the session without a profile. If another MOB3 holds the lock, startup names the lock file and asks whether to continue; Enter runs without saving and Esc quits. A profile with cookies keeps logins across restarts, so treat it as a credential store and enable full-disk encryption. See [security](https://mob3.net/docs/security.html#persistence-opt-in).

Capture a PNG screenshot:

```sh
mob3 -png -width 120 bbc.com/news > bbc.png
```

## Automation (MCP)

`mob3 -mcp` runs a headless browser as a Model Context Protocol server over stdin/stdout. It accepts an optional starting URL and fixed `-width`:

```json
{
  "mcpServers": {
    "mob3": {
      "command": "/path/to/mob3",
      "args": ["-mcp", "-width", "100", "about:home"]
    }
  }
}
```

MOB3 MCP is a compact, text-first browser over stdio for agents: navigate, read paged page text, inspect links and forms, drive JavaScript pages, manage cookies, and diagnose failures without a GUI.

Tools: `navigate`, `snapshot`, `status`, `links`, `form`, `fill`, `select`, `toggle`, `submit`, `click` (link number, CSS selector or `x`/`y`), `type`, `press`, `wait`, `wait_for`, `scroll`, `resize`, `back`, `forward`, `reload`, `restart`, `clear_site_data`, `set_cookie`, `cookies`, `settings`, `evaluate`, `history`, `screenshot`, `requests`, `request`, `logs`, `source` and `save_profile`. `snapshot` returns the page text, paged with `offset`/`rows` for long pages; `links` and `form` page through the full link and control lists with selectors. `screenshot` returns a PNG of the terminal-cell raster, not a browser pixel capture, and needs an image-capable MCP client. `snapshot` is text only: it has no colors, ANSI escapes or image pixels.

The server is local and unauthenticated, and sessions are memory-only by default. `-mcp -profile PATH` can load cookies and `localStorage` from an explicit, unprotected automation profile; `save_profile` writes those sections back on demand, `clear_site_data` clears only the current site's cookies, storage and cached resources, `set_cookie` seeds one cookie, including HttpOnly cookies, before navigation, `cookies` reads the cookies applying to a URL, and `settings` changes the User-Agent, image mode, blocked-page handling or layout budget at runtime. Cookie tools can expose session credentials, so connect only trusted MCP clients. The MCP server never probes or uses the default profile, rejects protected profiles, and does not save on exit. Do not expose it as a network service. See the [full MCP reference](https://mob3.net/docs/automation.html) for the protocol, snapshot format, tool details, and setup instructions for OpenCode, Claude Code, Cursor and Claude Desktop.

## Development

Build from source and start browsing:

```
make
./bin/mob3 https://example.com
```

Requires Go 1.27 or newer. Interactive mode runs on Linux and macOS terminals; Windows users can run it under WSL. When stdin/stdout are not a terminal, MOB3 automatically falls back to dump mode.

Press `?` inside the app for keys, mouse and forms help. Run `mob3 -h` for the full list of command-line flags. `mob3 -version` prints the embedded version.

## Why Go, not Rust (for now)
Both languages fit MOB3; Go is the pragmatic choice for the current scope. Its standard library gives us pure-Go TLS, HTTP and crypto, so the static binary stays C-free and the vendored dependency set stays small and easy to audit. Rust is equally capable, but its TLS stack commonly brings in C/assembly (ring or aws-lc) and a larger crate graph with build scripts and transitive dependencies, which increases the supply-chain and audit surface around untrusted network input. Go also keeps the glue-heavy browser work simple, and since it is already memory-safe, the security wins come from sandboxing the engine and bounding parsers rather than from the language.

We may replace the engine with Rust later. It is the most self-contained, parser- and memory-sensitive part, and Rust is a strong fit there. The protocol seam keeps that option open; a Rust engine would sit behind the same boundary and keep the same sandbox and resource limits.

## Contributing

Contributions are welcome. Every pull request must include the broad license-grant CLA statement described in [CONTRIBUTING.md](https://github.com/mob3net/mob3/blob/main/CONTRIBUTING.md); it keeps MOB3 available under both AGPL-3.0-only and a commercial license. The PR workflow checks the statement. The CI workflow runs formatting, vet and tests, and a separate nightly workflow runs a vulnerability scan.

## License

MOB3 is licensed under the GNU Affero General Public License, version 3 only (AGPL-3.0-only). Copyright (c) 2026 Milos Stojanovic. See [LICENSE](https://github.com/mob3net/mob3/blob/main/LICENSE).

A separate commercial license is available on request for use without the AGPL's source-disclosure requirements.

MOB3 is provided “as is”, without warranty of any kind. It is not a security boundary; see [Security and privacy](https://mob3.net/docs/security.html).

Third-party module licenses are listed in [THIRD_PARTY_NOTICES](https://github.com/mob3net/mob3/blob/main/THIRD_PARTY_NOTICES).
