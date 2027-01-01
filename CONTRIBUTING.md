# Contributing to Pegasus

Pegasus runs on Linux today. Help with the Windows version is welcome: see
[Working on the Windows version](#working-on-the-windows-version).

Code, interface text, docs, commits, issues and pull requests are in English.

## Before you write code

- Look for an [issue](https://github.com/Gabrielsilvamagalhaes/Pegasus/issues) about it, or open one.
  Comment there that you are working on it, so that two people do not do the same work.
- For a new screen or a large visual change, post a sketch or a mockup in the issue and wait for the
  maintainer to approve it. A small fix can go straight to a pull request.
- Read [CLAUDE.md](CLAUDE.md). It has the architecture, code and test rules, for people as well as for
  Claude Code.
- Read [ADR-0001](docs/adr/0001-package-map-and-feature-files.md) before you add a feature. It says which
  package owns what and where the files of a feature go.

Never put a real password, private key, host name or IP address in an issue, a test, a log or a screenshot.

## Set up

You need Linux with GTK 4 and WebKitGTK 6.0. CI uses Ubuntu 24.04. On Windows, use WSL 2 as described
[below](#a-linux-environment-on-windows).

1. Install the tools and system packages listed under [Toolchain](README.md#toolchain) in the README.
2. Fork the repository on GitHub, then clone your fork:

   ```sh
   git clone https://github.com/<your-user>/Pegasus.git
   cd Pegasus
   git remote add upstream https://github.com/Gabrielsilvamagalhaes/Pegasus.git
   ```

3. Generate the bindings between Go and TypeScript, which are not committed, and start the app with hot
   reload:

   ```sh
   wails3 task generate:bindings
   wails3 dev
   ```

Run `wails3 task generate:bindings` again after you change a service in `internal/app`. The other
commands are under [Commands](README.md#commands) in the README.

Only one Pegasus runs at a time, so quit an installed one first, from its icon in the system tray. A
development build uses the same database, `~/.local/share/pegasus`, and the same keyring. To keep your own
hosts out of it, start it with another data folder:

```sh
XDG_DATA_HOME=/tmp/pegasus-dev wails3 dev
```

## Make the change

Start a branch from the latest `main`:

```sh
git fetch upstream
git switch -c fix-copy-button upstream/main
```

The rules that reviews come back to most:

- Only `internal/app` imports Wails. The linter enforces it.
- Passwords, passphrases and key material live in the system keyring and in memory. They never reach
  SQLite, logs, error messages, MCP results or the frontend.
- Every new function, composable or store has a test, and every bug fix has a regression test. Tests
  replace SSH, the keyring and other I/O with named fakes.
- Go functions have at most 20 lines, which the linter checks, and files stay under 500.
- Interface text goes in `frontend/src/locales/en/<feature>.json`, not in the component.
- A migration that is already in `main` is never edited. Add a new one.

## Check it

```sh
wails3 task check
cd frontend && bunx vue-tsc
```

The first command runs format, lint and unit tests. The second checks types and needs the generated
bindings. Run them as a normal user: as root, a test about file permissions fails.

If you changed SSH, sessions, file transfer, MCP or MySQL, also run the integration tests, which need
Docker:

```sh
go test -count=1 -timeout 30m -tags=integration ./test/integration/...
```

For a visible change, try it in the real app, also in a small window.

## Open the pull request

- Keep it to one subject. Two small pull requests are easier to review than a large one.
- In the description, say what changes for the user, link the issue (`Closes #123`), and list what you
  tested and what you could not test. Add a screenshot for a visible change.
- CI has to be green. It runs the checks above and the integration tests.
- Pull requests are merged by rebase, so each of your commits lands in `main` as it is. Give each one a
  clear message, such as `fix(docker): scroll the images to the end`, and squash the "fix typo" ones.
- To catch up with `main`, rebase. Merge commits are not accepted:

  ```sh
  git fetch upstream
  git rebase upstream/main
  git push --force-with-lease
  ```

The maintainer merges and publishes the releases. Contributions are under the [MIT license](LICENSE).

## Working on the Windows version

[Issue 38](https://github.com/Gabrielsilvamagalhaes/Pegasus/issues/38) tracks it. Pegasus does not compile
for Windows yet, and CI has no Windows job.

### A Linux environment on Windows

Use WSL 2 to run the app as it is today and the full set of checks. Nobody has tried Pegasus in WSL yet,
so please report what does not work.

- Install Ubuntu 24.04 or newer, and follow [Set up](#set-up) inside it.
- Clone into the Linux file system (`~/Pegasus`), not under `/mnt/c`.
- For the integration tests, `docker` has to work inside WSL.
- Saved passwords need a keyring that implements the Secret Service, such as `gnome-keyring`.

For the Windows build itself, use a second clone on the Windows side. Turn off the conversion of line
endings there, because the format checks expect LF:

```sh
git clone -c core.autocrlf=false https://github.com/<your-user>/Pegasus.git
```

### What depends on Linux

To see what does not compile, run this in PowerShell:

```powershell
$env:CGO_ENABLED = "0"
go build ./...
```

or this on Linux:

```sh
GOOS=windows CGO_ENABLED=0 go build ./...
```

Go stops at the first packages that fail, so more errors show up as you fix them.

| Where | What it uses now |
| --- | --- |
| `internal/mcp/agentsocket` | A Unix socket with a file lock and an owner check. Issue 38 suggests a named pipe |
| `internal/transfer` | `openat2`, `renameat2` and `/proc/self/fd`, which keep a link from leading the agent out of the chosen folder |
| `internal/chat`, `internal/claudecode` | Process groups and Unix signals to stop `claude` |
| `internal/dictation`, `internal/speechmodel` | `parec` or `arecord` to record, signals to stop the engine, `statfs` for free space |
| `internal/attachment`, `internal/files` | Flags for opening files that Windows does not have |
| `internal/update`, `internal/app` | `pkexec` and `apt` to install an update, and `exec` to restart |
| `internal/ssh` | `SSH_AUTH_SOCK` to find ssh-agent |
| `internal/sqlitedb` | `XDG_DATA_HOME` or `~/.local/share` for the database |
| `internal/systemtray` | D-Bus, to know whether the desktop shows tray icons. It compiles, but has nothing to ask on Windows |
| `internal/vault` | go-keyring, which supports the Windows Credential Manager. Not tried |
| `internal/ssh/sshtest` and several `_test.go` files | Unix sockets, FIFOs and file modes, so the tests need work too |
| `Taskfile.yml`, `build/` | Shell commands, and tasks and packaging for Linux alone |

Commands that Pegasus runs on the server, such as those in `internal/monitoring`, stay as they are: the
server is still Linux.

### How to split the work

- Agree on the order in issue 38 first. Getting `go build ./...` to pass is a good first goal, one package
  per pull request.
- Put what differs in files ending in `_linux.go` and `_windows.go`, behind one function or interface, and
  keep the rest shared.
- Linux has to keep working: its CI stays green in every pull request.
- Some of this code is a security boundary, above all the socket and the file transfer. If Windows has no
  equivalent for a check, say so in the pull request instead of leaving it out. Turning a feature off on
  Windows for now is fine.
