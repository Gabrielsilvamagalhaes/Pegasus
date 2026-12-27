# Pegasus

Desktop SSH client with an MCP bridge that lets Claude Code work on a remote host without ever
seeing credentials. Linux only. Under construction: today it opens one terminal from an address, a
port, a user and a password.

## Install

Pegasus ships as an `amd64` `.deb` for Ubuntu 26.04 LTS and Debian 13 (stable). Download
`pegasus_<version>_amd64.deb` from the
[releases page](https://github.com/Gabrielsilvamagalhaes/Pegasus/releases) and, in the folder
that has it, run:

```sh
sudo apt install ./pegasus_<version>_amd64.deb
```

`apt` also installs GTK 4 and WebKitGTK 6.0 and, unless recommended packages are turned off, a
keyring for saved passwords. The package installs:

| Path | What it is |
| --- | --- |
| `/usr/bin/pegasus` | The application, also in the application menu as Pegasus |
| `/usr/bin/pegasus-mcp` | The relay that Claude Code runs to reach the application |
| `/usr/share/applications/pegasus.desktop` | The menu entry |
| `/usr/share/icons/hicolor/<size>/apps/pegasus.png` | The icon |

`sudo apt remove pegasus` removes them.

### Register in Claude Code

With the `claude` command installed, open Pegasus and press **Connect to Claude Code**.
It registers the relay for every project of your user. To do the same by hand:

```sh
claude mcp add --scope user pegasus -- /usr/bin/pegasus-mcp
```

Claude Code reaches Pegasus only while the application is open. Restart a Claude Code session that
was already running so that it sees the new server.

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
| `wails3 build` | Builds `bin/pegasus`, bindings and frontend included, and `bin/pegasus-mcp` |
| `wails3 task run` | Runs the build |
| `wails3 dev` | Runs with hot reload |
| `wails3 package` | Builds `bin/pegasus.deb`, with the version in `PEGASUS_VERSION` |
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

## Test layers

| Layer | Command | Needs |
| --- | --- | --- |
| Go unit | `go test ./...` | The system packages above. No Docker, no network beyond loopback |
| Frontend unit | `cd frontend && bun install && bunx vitest run` | Bun. No bindings, no browser |
| Integration | `go test -count=1 -tags=integration ./test/integration/...` | The `docker` command and a running daemon |

Go unit tests sit beside the code and replace SSH, the keyring and the other I/O with fakes.
Frontend tests sit in `__tests__/` beside the code.

Integration tests run the core against a real `sshd` in a Docker container. They build the image in
`test/integration/sshd/` (the first build downloads Debian packages), start one container per test
on a random port of `127.0.0.1` and remove it afterwards. A container whose test process was killed
removes itself ten minutes after it started. `-count=1` stops Go from reusing a cached
result. The container has these accounts, with secrets that are only valid inside it:

| User | Logs in with | Note |
| --- | --- | --- |
| `pwuser` | password | |
| `keyuser` | the key pair generated for each test | has no password |
| `sudouser` | password | `sudo` asks for the password |
| `zshuser` | password | login shell is `zsh` |

`test/integration/harness.go` is the API for new tests: `integration.Start` returns the address,
host key and client key of a server, and can drop its connections, pause it, replace its host key,
run a command in it or start a TCP service inside it. A feature adds its own
`test/integration/<feature>_test.go` with the `integration` build tag.

The integration files have a build tag, so lint and vet only see them when asked:
`golangci-lint run --build-tags integration` and `go vet -tags=integration ./...`.

CI (`.github/workflows/ci.yml`) runs the format checks, lint, vet, the generation of the Wails bindings,
the frontend type check and all three layers on every pull request and on every push to `main`.

## Releasing

Push a tag such as `v1.2.3`, or `v1.2.3-rc.1` for a pre-release. The release workflow
(`.github/workflows/release.yml`) runs the CI checks, builds the `.deb` with the version of the tag
and creates the GitHub release with it attached.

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
