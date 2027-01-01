# Pegasus

Desktop SSH client with an MCP bridge that lets Claude Code work on a remote host without being
given its credentials. Linux only.

## What it does

As an SSH client:

- Connects to a saved host or to an address you type, each session in a tab of its own. Saved hosts
  have tags to filter by, and Ctrl+Shift+P finds hosts, tabs and actions.
- Connects a tab again by itself when its connection drops, as soon as the network and the server are
  back. It is a new session in the same folder, below the earlier output: what was running is not started
  again. Port forwards come back with it. It never repeats a login that the server refused, and a password
  that is not saved is asked for. **Settings**, in **Preferences**, turns this off.
- Shows up to 4 terminals side by side. The button in the bar of the session, or Ctrl+Shift+D, opens one
  at the right, and a tab dragged over a terminal goes to any side of it. Ctrl+Shift with the arrows goes
  from one to the other, and Ctrl+Shift+Enter enlarges the one you are in.
- Reopens the tabs of the last time when it starts, with their order, splits and folders. Those on screen
  connect at once, the others when you go to them. What was running is not started again, and the text of
  the terminals is never written to disk. **Settings**, in **Preferences**, turns this off.
- Puts the tabs in the order you want: drag one in the list, or move it with Ctrl+Shift+Page Up and Page
  Down. Ctrl+Shift+R or a double click gives a terminal a name of its own, which is only for you: requests
  for approval and the audit log keep the name of the server.
- Keeps running in the system tray when you close the window, so sessions, forwarded ports and the agent
  go on. The menu of the icon opens Pegasus, shows what waits for your approval, stops the agent and quits.
  **Settings**, in **Preferences**, turns this off. GNOME shows such icons only with an extension, which
  Ubuntu has and Debian does not: without one, closing the window quits.
- Treats each command and its output as one block in bash and zsh, 5.1 or later: one that failed is red
  and shows its exit code, those of the agent have a gold edge, and a button copies the output. For
  that it adds invisible marks to the prompt,
  which each saved host can turn off.
- Logs in with a password or a private key file, which you choose in the file dialog or type. Passwords and passphrases are saved in the system
  keyring or asked for on each connection, never written to a file. The key file is not copied.
- Logs in with the keys that ssh-agent holds, any of them or the one you choose per host. The keys stay
  in ssh-agent, and you are told when it waits for a security key or a password manager.
- Generates ED25519 and RSA 4096 keys in `~/.ssh`, never over a file that is there, and adds the public
  key to `authorized_keys` on the server when you ask it to.
- Imports hosts from `~/.ssh/config`: name, address, port, user and key file. It follows `Include` and
  the defaults of `Host *`, and leaves out what stands under a `Match` other than `Match all`. It cannot
  connect through a proxy, and marks the hosts that need one.
- Asks you to confirm the host key of a server it does not know, and blocks the connection when a
  stored key changes. A key that you already confirmed with `ssh`, in `~/.ssh/known_hosts`, is trusted
  without a question, and a server that presents another key than that file has is blocked.
- Forwards local ports, on `127.0.0.1`, while a session to the host is connected.
- Opens a service of a server in your browser with one click, from a container or from the list of
  ports under the terminal.
- Shows the files of the server in the sidebar and opens text files of up to 2 MB in an editor over the
  terminal. A right-click on a folder creates files and folders in it. It works over the session you
  have, with the permissions of your login. A file or a folder that your login may not open, and a file
  that it may not write, opens and saves with `sudo` when you choose that: Pegasus asks for the password
  or uses the one saved for the host. Owner and permissions stay. Renaming, deleting and uploading never
  use `sudo`.
- Shows the containers, images, volumes, networks and swarm of the server's Docker in a panel beside
  the terminal, over the same session. There you see the CPU and memory of each container, start, stop,
  restart and remove containers, remove images and volumes that no container uses, and open a shell or
  the logs of a container in a tab. Deleting a volume deletes its files, so Pegasus always asks first. An agent cannot use such a tab until you share it. It uses `sudo`
  only where your login may not use Docker and you choose to run it as another user of the server.
- Shows the services that systemd runs on the server in a panel beside the terminal, over the same
  session, with the failed ones first. There you start, stop, restart and reload them, and follow the
  log of one in a tab, which an agent cannot use until you share it. Changing a service uses `sudo`,
  with the password you type or the one saved for the host.
- Connects to MySQL, through the SSH connection of a saved host or directly with TLS, from the
  **Databases** view of the sidebar. There you browse, filter and sort tables, see their structure, run
  queries and save the rows as CSV or JSON. What you change in the grid waits until you have reviewed it as SQL,
  and then runs in one transaction. A new connection opens read only, and a query that would change or
  delete every row asks first. You can save queries under a name, for one connection or for all, and
  find what you ran before in the history of a connection. Both stay on this computer, and the
  history leaves out statements that set a password. An agent sees a connection only where you turn
  on **Allow agent** in its settings, and can only read.
- Shows the CPU, memory and storage of a connected Linux server in a tab, updated every 5 seconds over
  the session you have. It also shows the region where the server is hosted, when its provider tells it,
  or the country estimated from its IP address. That comes from a table inside Pegasus, made of
  [IP Geolocation by DB-IP](https://db-ip.com) (CC BY 4.0), so the address goes to no service.
- Opens what waits for your approval and the audit log in tabs of their own, from the **Activity** menu.
- Shows an icon for each saved host: the logo of its system, or a symbol or an image you choose.
- **Settings**, at the end of the sidebar, has the connection to Claude Code, the font size and cursor
  of the terminal, copying on selection, desktop notifications, updates, and the keyboard shortcuts,
  which you can change by pressing the new keys. Ctrl+C and Ctrl+V stay with the terminal.

For Claude Code, on the hosts where you turn on **Allow agent** (off by default):

- Eleven MCP tools for servers: `list_hosts`, `open_session`, `list_sessions`, `close_session`, `run_command`,
  `run_command_output`, `read_screen`, `send_input`, `upload_file`, `download_file` and `edit_file`.
  `run_command` needs bash or zsh, version 5.1 or later, as the login shell.
- Four MCP tools for the MySQL connections you allow: `list_databases`, `list_tables`, `describe_table` and
  `query_database`. They only read. You approve each query, except through a host in auto mode or on a direct
  connection that you let agents read freely. The rows an agent reads go to Claude; the audit log keeps the
  query and never the rows.
- The agent sees full-screen programs such as vim, htop and top as they are drawn, and presses their
  keys. The request to type shows you the same screen, and goes on with it while the program redraws.
- Each host has a policy for commands: you approve every one, those on an allowlist run without a
  question (the default), or the host is in auto mode. Pegasus tells you the risks before you turn auto
  mode on, in the settings of the host or in the chat, where you can switch between it and approvals.
- Each host can have an `AGENTS.md` with your rules, such as what runs there and what never to touch. Every
  agent gets it before it works on the host, and again when you change it. You write it in the settings
  of the host or from the chat. It stays on this computer, not on the server, and replaces no approval.
- Outside auto mode you are asked about every file transfer, every input typed into a running command,
  except Ctrl+C alone, and, where the login is not `root`, every command that names `sudo` or a program
  like it. In auto mode you are asked about none of that. A command for a terminal
  that you use waits there until its prompt is free, and an agent cannot answer a question for a password.
- You can approve any command once, or approve it and add it to the allowlist, except one with `sudo`. A
  request you do not answer is denied after 5 minutes. You can change that time, or turn it off.
- Before you approve an upload or an edit you see the changed lines, green and red as in git. The **Agent
  changes** tab, in the Activity menu, lists the files that agents uploaded or edited in the last 7 days,
  and you can undo each one, or redo it. Only you can. What a command changed is not covered. Earlier
  versions of up to 2 MB stay on this computer, encrypted with a key from the system keyring.
- `upload_file` and `download_file` also copy a whole folder, of up to 500 MB and 2,000 files. You are asked
  once, with a list of the files that are overwritten, new, the same already or left out. Hidden files and keys
  of your computer and every link are left out, and nothing on the other side is deleted. You see how far the
  copy is, can stop it, and can undo an uploaded folder as one.
- When `sudo` asks for a password, Pegasus types the saved one for a plain `sudo` command you
  approved or that runs in auto mode, or you type it in the terminal. The agent does not get it.
- You and the agent work in the same SSH session: on a host where you have a tab open, it works in that
  tab. Press a key to take over, and let it continue when you are done. The switch under a tab keeps it
  to yourself.
- A chat beside the terminal talks to the `claude` you installed, with the account you signed in to
  there. Pegasus sees no login. The agent of the chat has the tools above, and one that reads the files
  of a skill you chose with `/`. Its commands run in your terminal. You choose its model and effort below the message. Chats are kept in
  plain text on this computer.
- Files in the chat: attach images, PDFs and text files with the paperclip, `Ctrl+V` or a drop, and the
  agent sees them. Keys and password files are refused, and Pegasus keeps only the names.
- Dictation in the chat (off until you download a model): speak instead of typing. In **Settings**,
  under Preferences, you download a model and choose your language and the animation.
  **Ctrl+Shift+M** starts and finishes it. Your words form in the message while you speak, commands and
  paths are spelled as you type them (`/var/log`, `prod-01`), and nothing is sent until you send it. The
  models run on this computer, so your voice goes nowhere:
  - Whisper large-v3-turbo (574 MB, with [whisper.cpp](https://github.com/ggml-org/whisper.cpp)) knows the
    names of your hosts, so it is the better one for many names. A phrase takes about 2 seconds on a
    graphics card with Vulkan, and 10 or more without one, where the words only come at the end.
  - Cohere Transcribe 2.0 nano (527 MB, with
    [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp)) needs no graphics card. A phrase
    takes about 1 second.
- Several agents in the chat (experimental, off by default): up to four that share work and write to each
  other, each with its own terminal. You see every message, and each command still follows the policy.
- **Stop agent** refuses every request of every agent until you allow them again. Commands that
  already started keep running, and Pegasus offers to send them Ctrl+C.
- The audit log has an entry for each command, input and file transfer of an agent, with the
  decision and the outcome, but not the output.

Pegasus judges a command by its text. It does not see `sudo` inside a script, an alias or a
function, and other programs of the same account on the server can capture a `sudo` password.
`docs/adr/0001-package-map-and-feature-files.md` lists these limits.

## Install

Pegasus ships as an `amd64` `.deb` for Ubuntu 26.04 LTS and Debian 13 (stable). Download
`pegasus_<version>_amd64.deb` from the
[latest release](https://github.com/Gabrielsilvamagalhaes/Pegasus/releases/latest) and, in the folder
that has it, run:

```sh
sudo apt install ./pegasus_<version>_amd64.deb
```

`apt` also installs GTK 4 and WebKitGTK 6.0 and, unless recommended packages are turned off, a
keyring for saved passwords, `pkexec` for updates, and `alsa-utils` and the Vulkan drivers for dictation.
The package installs:

| Path | What it is |
| --- | --- |
| `/usr/bin/pegasus` | The application, also in the application menu as Pegasus |
| `/usr/bin/pegasus-mcp` | The relay that Claude Code runs to reach the application |
| `/usr/lib/pegasus/whisper/`, `/usr/lib/pegasus/transcribe/` | whisper.cpp and transcribe.cpp, which write down what you dictate |
| `/usr/share/applications/dev.pegasus.app.desktop` | The menu entry |
| `/usr/share/icons/hicolor/<size>/apps/pegasus.png` | The icon |

`sudo apt remove pegasus` removes them.

### Update

Pegasus updates itself. Shortly after it starts, and then once a day, it asks GitHub for the latest
release. When there is a newer one, a notice in the corner of the window says so and names what it
brings; **What's new** there has all the changes since the version you run. Press **Update**, or
**Later** to hide the notice until Pegasus opens again; the row at the end of the sidebar brings it
back. Pegasus downloads the `.deb`, compares it with the
SHA-256 digest that GitHub gives, and your system asks for the administrator password, which Pegasus
does not see. Sessions stay open until you press **Restart Pegasus**. **Settings**, in
**Preferences**, has **Check now**, **What's new** for the version you run, and the switch that turns
the automatic check off.

By hand, which releases `0.1.0-rc.1` and `0.1.0-rc.2` need once because they cannot update themselves:

```sh
latest=$(curl -fsSLo /dev/null -w '%{url_effective}' https://github.com/Gabrielsilvamagalhaes/Pegasus/releases/latest)
version=${latest##*/v}
curl -fLO "https://github.com/Gabrielsilvamagalhaes/Pegasus/releases/download/v$version/pegasus_${version}_amd64.deb"
sudo apt install "./pegasus_${version}_amd64.deb"
```

Then choose **Quit Pegasus** in the menu of its icon in the system tray, which ends its sessions, and
open it again. On a desktop without a system tray, close the window.

Hosts, settings and the audit log are in `~/.local/share/pegasus` and saved passwords in the system
keyring: an update leaves both alone. `sudo apt upgrade` does not update Pegasus, because it comes
from no apt repository. Release candidates are never offered.

### Register in Claude Code

With the `claude` command installed, open **Settings** in Pegasus and press **Connect to Claude Code** in
**Agents**. It registers the relay for every project of your user. To do the same by hand:

```sh
claude mcp add --scope user pegasus -- /usr/bin/pegasus-mcp
```

Claude Code reaches Pegasus only while the application runs, with its window open or in the system
tray. Restart a Claude Code session that
was already running so that it sees the new server.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) goes from the setup to the pull request, and has what there is to know for the
Windows version. The sections below are the reference for the tools, commands and tests.

## Toolchain

| Tool | Version | Install |
| --- | --- | --- |
| Go | 1.27 or newer | <https://go.dev/dl> |
| Bun | 1.4 or newer | <https://bun.sh> |
| Wails | v3.2.0 (module in `go.mod` and CLI) | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0` |
| golangci-lint | v2.16.0 | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` |
| goimports | v0.54.0 | `go install golang.org/x/tools/cmd/goimports@v0.54.0` |

System packages on Debian and Ubuntu: `build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.
The speech engine, for `wails3 package` and for dictation in a build of your own, also needs
`git cmake ninja-build glslc libvulkan-dev spirv-headers`.
`wails3 doctor` reports what is missing. `wails3 package` fails on CLI versions without the
`-linuxoutputdir` flag, such as v3.0.0.

## Commands

| Command | What it does |
| --- | --- |
| `wails3 build` | Builds `bin/pegasus`, bindings and frontend included, and `bin/pegasus-mcp` |
| `wails3 task run` | Runs the build |
| `wails3 dev` | Runs with hot reload |
| `wails3 task linux:speech-engines` | Builds whisper.cpp into `bin/whisper` and transcribe.cpp into `bin/transcribe`, once for each version. Settings only offers the models of the engines that are there |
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
| Integration | `go test -count=1 -timeout 30m -tags=integration ./test/integration/...` | The `docker` command and a running daemon |

Go unit tests sit beside the code and replace SSH, the keyring and the other I/O with fakes.
Frontend tests sit in `__tests__/` beside the code.

Integration tests run the core against a real `sshd` in a Docker container. They build the image in
`test/integration/sshd/` (the first build downloads Debian packages), start one container per test
on a random port of `127.0.0.1` and end it afterwards. Docker then removes the container, which can take
a while longer on a busy machine. A container whose test process was killed ends ten minutes after it
started and is removed the same way. `-count=1` stops Go from reusing a cached
result, and `-timeout 30m` replaces its default limit of 10 minutes, which the suite can exceed.
`test/integration/run-parallel.sh` runs the same tests eight at a time in about a quarter of the time,
and is what CI uses. The container has these accounts, with secrets that are only valid inside it:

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
the frontend type check and all three layers on every pull request and on every push to `main`, with
the frontend tests and the integration tests in jobs of their own.

## Releasing

First add what the version brings its users, in a pull request, as
`internal/releasenotes/notes/1.2.3.md`. The first line is the day, and every change is one line under
**New**, **Improved** or **Fixed**; a heading without changes is left out:

```md
<!-- 2027-01-02 -->

## New

- **Copy whole folders**: The agent can upload or download a folder. You approve it once.

## Fixed

- **Docker lists scroll to the end**: Images and volumes were cut off.
```

Write for somebody who uses Pegasus, not for who builds it. The text is inside the package and on the
page of the release, above the pull requests that GitHub lists, where older versions of Pegasus read
it. Without it the release workflow stops.

Push a tag such as `v1.2.3` that points at a commit of `main`. The release workflow
(`.github/workflows/release.yml`) refuses any other commit, runs the CI checks, builds the `.deb` with
the version of the tag and creates the GitHub release with it attached. From then on every installed
Pegasus offers it, so the tag is the moment it reaches the users.

A tag such as `v1.2.3-rc.1` creates a pre-release, to try the package before the real one. Pegasus
does not offer it to anybody: it is installed by hand. Whoever runs it is offered `1.2.3` later.

`PEGASUS_VERSION` sets the version of the package and of the application inside it. A build without
it is a development build, and one that does not run from `/usr/bin/pegasus` is treated as one:
neither looks for updates.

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
