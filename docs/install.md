# Install

## Release archives

Download the latest archive from
[GitHub Releases](https://github.com/mob3net/mob3/releases/latest). Each
release contains:

- `mob3_<tag>_linux_386.tar.gz`
- `mob3_<tag>_linux_amd64.tar.gz`
- `mob3_<tag>_linux_armv6.tar.gz`
- `mob3_<tag>_linux_armv7.tar.gz`
- `mob3_<tag>_linux_arm64.tar.gz`
- `mob3_<tag>_darwin_amd64.tar.gz`
- `mob3_<tag>_darwin_arm64.tar.gz`
- `SHA256SUMS`

Every archive contains the static `mob3` binary. Example:

```sh
tar -xzf mob3_vX.Y.Z_linux_amd64.tar.gz
sudo install -m 0755 mob3 /usr/local/bin/mob3
mob3 -version
```

Windows users run the Linux binary under WSL. Interactive mode needs a real
Linux or macOS terminal.

The macOS archives are unsigned, so Gatekeeper may block the first launch.
Allow the binary in System Settings → Privacy & Security, or right-click it in
Finder and choose Open; subsequent launches are not blocked.

## Old or unsupported systems

The binary is static, so it needs no runtime libraries. A system with no CA
certificate package at all is handled automatically: the Mozilla NSS root
bundle maintained by the Go project is compiled in and used when the platform
has no roots. A system whose CA package is old but present should start with
`-certs=embedded` to trust that same current bundle instead; it replaces the
platform store for the session. See
[TLS certificate store](cli.md#tls-certificate-store).

## Docker

```sh
docker run --rm -it ghcr.io/mob3net/mob3 -graphics blocks
```

The image is published for `linux/386`, `linux/amd64`, `linux/arm64`,
`linux/arm/v6` and `linux/arm/v7`. It runs as a non-root user and includes
`LICENSE` and third-party notices. It is a terminal application: use `-it` to
attach it to a TTY.

The command passes `-graphics blocks` explicitly. `docker run` does not forward
the host terminal's identity variables (`TERM_PROGRAM`, `KITTY_WINDOW_ID` and
similar), so native image protocols cannot be detected from inside the
container and half-block art is the only safe default. Forcing `-graphics
kitty`, `-graphics iterm` or `-graphics sixel` can still work when the host
terminal implements the protocol and the escape sequences pass through.

The image installs no CA certificate package. HTTPS uses the Mozilla NSS bundle
compiled into the binary, which Go's fallback trust applies when the container
has no platform roots, so the trust set is the one that shipped with that
release. Certificate files are not supported, so private roots require a build
with the bundle embedded.

## MCP clients

After installing `mob3`, you can use it as a headless MCP server. OpenCode,
Claude Code, Cursor and Claude Desktop all start it as a local stdio server:

```sh
mob3 -mcp -width 100 about:home
```

For OpenCode, one command registers it globally:

```sh
opencode mcp add mob3 --global -- /usr/local/bin/mob3 -mcp -width 100 about:home
```

See [Automation with MCP](automation.md#client-configuration) for the OpenCode,
Claude Code, Cursor and Claude Desktop configuration details.

## Run or install with Go

Go 1.27 or newer can run the browser directly from the module:

```sh
go run github.com/mob3net/mob3/v7/cmd/mob3@latest
```

Install the binary into `GOBIN` (or `$(go env GOPATH)/bin`) with:

```sh
go install github.com/mob3net/mob3/v7/cmd/mob3@latest
```

The `/v7` suffix is required by Go module major-version rules. The installed
command is still named `mob3`.

## Build from source

Requirements:

- Go 1.27 or newer
- `make`
- no C toolchain: the build is `CGO_ENABLED=0` and produces a static binary
- dependencies are vendored, so no network is needed to build

```sh
make
./bin/mob3 https://example.com
```

Useful targets:

```sh
make            # static binary in bin/
make test       # go test -mod=vendor ./...
make vendor     # refresh vendor/ after dependency changes
make docker     # local container image
make clean      # remove bin/
```

Set a release version locally:

```sh
make VERSION=vX.Y.Z
./bin/mob3 -version
```

`internal/app.Version` defaults to `dev`; release builds inject the Git tag
through linker flags. The built binary is ignored by Git and `make clean`
removes it.

## First run

No configuration is written. The first run opens `about:home` unless a URL is
supplied. Use `-home URL` to choose a different start page. Local file pages are
not supported.
