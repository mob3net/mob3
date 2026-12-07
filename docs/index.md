# MOB3 documentation

MOB3 is a small web browser for the terminal, written in Go. It has its own
HTML parser, CSS cascade, layout engine, ANSI renderer and pure-Go JavaScript
runtime. Nothing is saved unless an opt-in profile is used; it holds history,
bookmarks, tabs, settings, cookies and `localStorage`, while `sessionStorage`
and caches stay in memory.

The project aims to cover most of the features people actually use while using
a fraction of the CPU and memory of a mainstream browser. See
[architecture](architecture.md) for the process model, package boundaries and
the tradeoffs behind the design. See [themes](themes.md) to customise the
palette and start-page art with JSON, or browse the [theme gallery](gallery.md)
for ready-to-paste examples. See [key bindings](keymaps.md) to remap browser,
page, selection and console actions with a JSON document.

## Quick start

Download an archive from
[GitHub Releases](https://github.com/mob3net/mob3/releases/latest), or run the
container:

```sh
docker run --rm -it ghcr.io/mob3net/mob3 -graphics blocks
```

The container uses `-graphics blocks` because `docker run` does not forward the
host terminal's identity variables, so native image protocols cannot be
detected from inside it; force `-graphics kitty`, `iterm` or `sixel` if your
terminal supports one and passes the escapes through.

Build from source:

```sh
make
./bin/mob3 https://example.com
```

Press `?` inside the app for the built-in help page, and run `mob3 -h` for the
full flag list.

## What can you do with it?

See [use cases](use-cases.md) for developers and sysadmins, AI agents and MCP,
everyday terminal users, and automation and integration. The short version:
browse over SSH, test and inspect pages headlessly, scrape JavaScript-driven
content, generate PNG screenshots, run browser checks in CI, and give AI agents
a local web browser.

