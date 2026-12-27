# Pegasus

Desktop SSH client with an MCP bridge that lets Claude Code work on a remote host without ever
seeing credentials. Linux only. Under construction: today it opens one terminal from an address, a
port, a user and a password, and **it accepts any host key** until
[#7](https://github.com/Gabrielsilvamagalhaes/Pegasus/issues/7) is done, so use it only against
servers and networks you trust.

## Toolchain

| Tool | Version | Install |
| --- | --- | --- |
| Go | 1.27 or newer | <https://go.dev/dl> |
| Bun | 1.4 or newer | <https://bun.sh> |
| Wails | v3.2.0 (module in `go.mod` and CLI) | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0` |
| golangci-lint | v2.16.0 | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` |
| goimports | v0.54.0 | `go install golang.org/x/tools/cmd/goimports@v0.54.0` |

System packages on Debian and Ubuntu: `build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.
`wails3 doctor` reports what is missing. `wails3 package` fails on CLI versions without the
`-linuxoutputdir` flag, such as v3.0.0.

## Commands

| Command | What it does |
| --- | --- |
| `wails3 build` | Builds `bin/pegasus`, bindings and frontend included |
| `wails3 task run` | Runs the build |
| `wails3 dev` | Runs with hot reload |
| `wails3 package` | Builds `bin/pegasus.deb` |
| `wails3 task generate:bindings` | Generates `frontend/bindings` from the Go services |
| `wails3 task check` | Runs every format, lint and unit test command |

`frontend/bindings` is generated and not committed. Run `wails3 task generate:bindings` after
cloning and after changing a service in `internal/app`: the type check and the bundle need it. The
unit tests and Biome do not.

The checks one by one:

```sh
go vet ./...
golangci-lint run
go test ./...
cd frontend && bun install && bun run check && bunx vitest run
```

## Judging the terminal

The window is WebKitGTK, where xterm.js has been slower than on Chromium. To judge it by hand,
connect to a server and try:

1. `vim`, `less` and `top`: they draw correctly and take every key.
2. Resize the window inside each of them, then run `stty size`: it follows the window.
3. `time seq 1 2500000`: the output scrolls without freezing and the window still responds.
4. `yes`, then Ctrl+C: the output stops at once.
5. Scroll back with the wheel, and type quickly: neither lags.

`WEBKIT_DISABLE_DMABUF_RENDERER=1 bin/pegasus` is worth a try if the window is blank or flickers,
which some GPU drivers cause.

## Structure

`CLAUDE.md` has the rules and `docs/adr/0001-package-map-and-feature-files.md` says where the files
of a feature go.
