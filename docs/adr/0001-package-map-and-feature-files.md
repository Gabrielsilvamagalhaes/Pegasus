# ADR-0001: Package map, one set of files per feature, and the first two ports

- Status: accepted
- Date: 2026-12-27
- Issue: #2

## Context

The MVP is about two dozen issues built in parallel, one pull request each. If two of them edit the
same file they conflict, and if they place files differently the repository stops being predictable.
This record fixes where the files of a feature go, the few shared files it may touch, and the
interfaces that let later issues plug in without editing the terminal.

## Decision

### Package map

`internal/app` is the only package that imports Wails; `depguard` in `.golangci.yml` enforces it.
Core packages import the standard library, other core packages and the one library they wrap.

| Package | Owns | Third-party library |
| --- | --- | --- |
| `internal/app` | Wails services, events, composition root | Wails |
| `internal/ssh` | Connections, shells, host key check | `golang.org/x/crypto/ssh` |
| `internal/session` | Live sessions, where credentials come from | |
| `internal/session/osc133` | Shell marker parser, pure logic | |
| `internal/termscreen` | What a program draws on a terminal, as a grid with its colors, its cursor and what it marks | charm.land/cvt |
| `internal/host` | Saved hosts, tags, agent access switch | |
| `internal/vault` | Secrets in the OS keyring | go-keyring |
| `internal/sqlitedb` | Opens the database and applies migrations | SQLite driver |
| `internal/policy` | Command classifier, pure logic | |
| `internal/approval` | Pending requests, decisions, timeout | |
| `internal/audit` | Record of what the agent did | |
| `internal/forward` | Local port forwards | |
| `internal/serverports` | Shows the ports that listen on a server and opens them on this computer, for the user | |
| `internal/sftpchannel` | SFTP channels on live sessions | SFTP client |
| `internal/transfer` | Upload, download and edit by the agent | |
| `internal/agentchange` | The versions of the files that agents changed, encrypted, and undo and redo of a change | |
| `internal/agentsmd` | The user's `AGENTS.md` for each host, a file on this computer with rules for the agents | |
| `internal/linediff` | How a text became another, line by line, pure logic | |
| `internal/files` | The files panel of the user | |
| `internal/mcp` | MCP server, tools and gates | MCP Go SDK |
| `internal/claudecode` | Runs `claude mcp add`, `claude mcp remove` and `claude auth status` | |
| `internal/chat` | The chat: runs `claude`, reads its stream, keeps earlier chats | |
| `internal/attachment` | Reads the files the user attaches in the chat, refuses keys, and holds them until they are sent | |
| `internal/skillfiles` | Finds the folder of a Claude Code skill and reads the files in it, writes nothing | |
| `internal/commandhistory` | Commands the user ran on each host or added to it, for suggestions, without secrets | |
| `internal/docker` | Reads and controls the Docker engine of a server, for the user | |
| `internal/database` | Connections to databases that the user saved, and whether agents may read them | |
| `internal/mysql` | Tables, rows, changes and queries of a MySQL server, and what an agent may read of it | `github.com/go-sql-driver/mysql` |
| `internal/mysql/sqltext` | Splits and classifies SQL statements, pure logic | |
| `internal/monitoring` | Reads what a Linux server has and uses, for the user | |
| `internal/region` | Finds where a server is hosted, from its provider or its address | |
| `internal/ipcountry` | Country of an IP address, from tables made of DB-IP Lite by `go generate` | |
| `internal/sshconfig` | Reads the hosts of `~/.ssh/config`, writes nothing | |
| `internal/systemd` | Reads and controls the services that systemd runs on a server, for the user | |
| `internal/systemtray` | Whether the desktop shows tray icons, and what closing the window does | godbus |
| `internal/speechmodel` | The speech models: which there are, their download, which one is in use | |
| `internal/dictation` | Records the microphone and runs whisper.cpp on what was said | |
| `internal/update` | Finds, checks and installs a newer release | |
| `internal/releasenotes` | What each version brings the users, and the form it is written in | |

A package that other packages fake ships its fakes in `<package>test`, as `sshtest` and
`sessiontest` do.

### Files of a feature

| What | Where |
| --- | --- |
| Wails service | `internal/app/<feature>_service.go` and `<feature>_service_test.go` |
| Migration | `internal/<package>/migrations/<4-digit issue>_<name>.sql` |
| MCP tool | `internal/mcp/tool_<name>.go` |
| MCP gate | `internal/mcp/gate_<name>.go` |
| Integration test | `test/integration/<feature>_test.go`, build tag `integration` |
| Frontend code | `frontend/src/{components,composables,stores,services,types}/<feature>/` |
| Frontend tests and fakes | `__tests__/` beside the code |
| UI text | `frontend/src/locales/en/<feature>.json`, read as `<feature>.<key>` |

- Migrations are embedded by the package that owns the table and applied by `internal/sqlitedb` in
  order of file name. A merged migration is never edited: a new column on an existing table is a new
  file named after the issue that needs it.
- Locale files are joined by `import.meta.glob` in `frontend/src/locales/createTranslations.ts`, so
  adding one needs no registration.
- `frontend/bindings` is generated by `wails3 task generate:bindings` and never committed. Only
  `frontend/src/services/provideServices.ts` imports it. Every other module receives a service.

### One-line registrations

A feature may edit these shared lists, one line per entry. Anything larger in a shared file belongs
to the issue that owns the file.

| File | List | Line |
| --- | --- | --- |
| `internal/app/wiring.go` | `type dependencies struct` | a field for a shared core object |
| `internal/app/wiring.go` | `composeDependencies(wails *application.App, raiser *mainWindowRaiser, version string) dependencies` | how to build it |
| `internal/app/wiring.go` | `boundServices(deps dependencies) []application.Service` | `application.NewService(NewHostService(deps.hosts)),` |
| `internal/app/wiring.go` | `registerEvents()` | `application.RegisterEvent[HostChanged]("host:changed")` |
| `internal/app/wiring.go` | `composeAgentBridge`, for a kind of request the user can approve for good | `deps.approvals.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(deps.registry, deps.hosts))` |
| `internal/app/agentbridge_service.go` | `agentTools(deps dependencies) []mcp.Tool` | `mcp.NewRunCommandTool(deps.agentSessions),` |
| `internal/app/agentbridge_service.go` | `agentGates(deps dependencies) []mcp.Gate`, outermost first | `mcp.NewApprovalGate(deps.agentSessions, deps.approvals),` |
| `internal/app/agentbridge_service.go` | `agentObservers(deps dependencies) []mcp.ClientObserver` | `mcp.NewSessionReleaser(deps.agentSessions),` |
| `frontend/src/services/provideServices.ts` | `provideServices(app: App): void` | `app.provide(hostServiceKey, createWailsHostService(hostBindings))` |
| `frontend/src/components/approval/approvalKinds.ts` | `approvalKindViews`, one entry per kind of request | `command: commandApproval,` |
| `frontend/src/views/shellRegions.ts` | `shellRegionEntries: readonly ShellRegionEntry[]` | `{ region: 'sidebar', content: HostList },` |
| `frontend/src/components/hosts/__tests__/hostSectionFakes.ts` | `hostSectionFakes(): Record<symbol, object>`, for a section of the host form or settings | `[credentialServiceKey as symbol]: new FakeCredentialService(),` |
| `frontend/src/components/tabs/__tests__/tabExtensionFakes.ts` | `tabExtensionFakes(): Record<symbol, object>`, for a mark or layer of a tab | `[reconnectServiceKey as symbol]: new FakeReconnectService(),` |

The window has five regions:
`type ShellRegion = 'header' | 'sidebar' | 'notices' | 'workspace' | 'side'`. `side` is right of the
terminal and holds the chat. The sidebar has three views, sessions, files and databases: an entry with a
`view` shows in that one alone, and stays in the document while another one is on. A region without entries takes no space, and entries render in list order. Dependency manifests
(`go.mod`, `go.sum`, `package.json`, `bun.lock`) are shared the same way.

### Port: `session.CredentialSource`

Where the authentication of a connection comes from.

```go
type CredentialSource interface {
	Credential(ctx context.Context, request CredentialRequest) (ssh.Credential, error)
}

type CredentialRequest struct {
	Target    ssh.Target
	Attempt   int   // counts from 1
	Rejection error // nil on the first attempt
}
```

`(*session.Service).Open` asks for a credential and dials with it. When the server rejects it, Open
asks again with the rejection and dials again, up to five times. A source gives up with
`session.ErrNoMoreCredentials`, and Open then returns the server's rejection. Any other error aborts
Open.

`session.TypedPassword` is the implementation for a password typed in the form. The keyring (#5) and
SSH keys (#6) add their own. A new kind of credential is a new file in `internal/ssh` with a type
that implements `ssh.Credential`, whose only method is unexported to keep `x/crypto` types inside
the package:

```go
type Credential interface {
	authMethods() ([]gossh.AuthMethod, error)
}
```

### Port: `ssh.HostKeyVerifier`

Decides whether the host key a server presents is accepted.

```go
type HostKeyVerifier interface {
	VerifyHostKey(ctx context.Context, endpoint Endpoint, key HostKey) error
}

type HostKey struct {
	Algorithm   string // "ssh-ed25519"
	Fingerprint string // "SHA256:..."
	Marshaled   []byte // SSH wire format
}
```

A nil error accepts the key. Any other error stops the connection before a credential is sent and
reaches the caller of `Dial` wrapped in `ssh.ErrHostKeyRejected`. The handshake timeout is paused
during the call, so an implementation can wait for the user. `ctx` is the one given to `Dial`: it
ends when the caller cancels or the application quits, not when the server hangs up. A server that
left during the question is only noticed after the call returns, so an implementation that waits for
the user should have its own limit. `ssh.AcceptAnyHostKey` accepts everything and exists for the
spike only: #7 replaces it in `composeDependencies`.

`ssh.TrustOnFirstUse` is the one of the application. `AlsoTrusting` adds the `known_hosts` file of the
user (#31):

- The file is read on every connection to a server without a stored key, never imported as a whole and
  never written. So a key confirmed with `ssh` a moment ago counts, and nothing grows stale.
- A key that the file lists is stored like one the user confirmed. From then on the stored key alone
  decides, and `Forget` makes the file count again.
- A server that the file lists with other keys is refused, and a key that it revokes too. A question
  would make a changed key look like a new server. The user removes the entry with `ssh-keygen -R`.
- The file also chooses the key type to ask for, or a server with several keys could present one that
  the file does not have.
- A file that cannot be read counts as empty. Lines of certificate authorities are left out.

### Hosts from the SSH config

`sshconfig` resolves each name of a `Host` line as `ssh` would (#30). An import is a copy: later changes
to the file are not followed. What Pegasus cannot do is shown before the import and not left out: a
proxy, or a value that no host can be saved with. A host whose address, port and user are saved already
cannot be imported again, so an import changes no saved host. `Repository.Import` saves all or none.

### Port: `mcp.Gate`, the chain every agent call goes through

```go
type Gate interface {
	Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error)
}
```

A gate is one file, `internal/mcp/gate_<name>.go`, and one line in `agentGates`. It sees every call
the agent makes, whatever the tool. A call that reaches no tool, because its name is unknown or its
arguments do not fit, passes too, with a `RefusedInput`. Only a message that is no `tools/call`
request at all stays with the SDK.

Gates that do not know each other work together through the decision that travels with the call.
`call.Decide(decision)` records it for the exact input of the call and `call.Decision()` reads it,
also after `next` returned. A tool with `needsDecision`, such as `run_command`, runs only when the
decision is `AllowedByPolicy` or `ApprovedByUser` and the input is still the one decided about. A
missing gate therefore means that nothing runs. The order, outermost first:

| Gate | Issue | What it does |
| --- | --- | --- |
| Audit | #16 | Records `call.Input`, calls `next`, then records `call.Decision()` and the outcome. How a command ends it hears from the session, see `session.CommandObserver` |
| Database audit | | The same for `query_database`, which has no session: records the query and the connection, and never the rows |
| Panic | #17 | While the agent is blocked, answers with `ErrAgentBlocked` and does not call `next`. On the press: block, cancel the contexts it gave to `next`, `approvals.DenyAll()`, then save. A call in progress returns at once, and the audit reads `BlockedByUser` for one nothing had allowed |
| Rules | | Gives the agent the user's `AGENTS.md` of the host before it works there, and again when it changed. See "The AGENTS.md of a host" |
| Free tab | | On a host in auto mode, has `open_session` pass over a tab of the user that is busy, so the agent opens a session of its own |
| Takeover | #19 | Has the user asked about every `run_command` while they have the terminal, and answers `handed_back` for a call from before they returned it. It decides nothing by itself: see "Who controls a terminal" |
| Policy | #14 | `call.Decide(mcp.AllowedByPolicy)` for a command that needs nobody, and always calls `next`. On an automatic host it leaves a line that can hide a command to the user, with the reason |
| Sudo | #18 | Takes the decision of the policy back for a command that can run as another user, and asks about it with a kind of its own: see "The sudo password" |
| Transfer | #24, #36 | Opens both ends of `upload_file`, `download_file` and `edit_file`, shows the user what a change does to the file, asks every time, and stops the copy when the session is taken away. See "What a file transfer guarantees" |
| Input | #21 | Asks the user about every `send_input` but Ctrl+C alone, with the end of the screen, or all of it for a full-screen program, and asks again when that changes. See "What an agent types into a running command" |
| Database | | Refuses every `query_database` that does more than read, then asks the user about it, or not in auto mode. See "Databases and agents" |
| Approval | #13 | Asks the user about a command that is not allowed yet. Always last |

Audit is outermost so that it also records the calls the block refuses. Panic comes right after it
and before every gate that decides or runs anything, so no tool runs while the agent is blocked. A
new gate goes after Panic. The block is kept in SQLite; a database that cannot be read starts
blocked, and only the user lifts the block, in the interface. The session layer looks at the context
of a command once more right before it types (`commandTerminal.takeOutbox`), so a cancelled call
types nothing. Takeover comes after Panic: a blocked agent does not learn who has a terminal. The
audit records a command that the user took over while it ran as running, not as one that did not
run, and writes its exit code once it ends. In the window, the panic control moves into whatever modal dialog is on top, because everything
outside it is inert: a new dialog needs to do nothing for that.

A gate that panics or fails before `next` refuses the call. One that fails after `next` succeeded
cannot undo what the tool did: the agent then reads `ResultLostText`, which tells it not to repeat
the call. An `*AgentError` returned after `next` is taken as a decision to withhold the result.

### Auto mode

The level `automatic` of a host is auto mode: the user is asked about nothing there, with any login. The
gates do not know it. They judge as at every level, and ask an `mcp.NewAutoModeApprover` instead of the
queue, which answers for the user on such a host. So sudo, inputs and file transfers run too, and every
check that is no question stays: secrets are not typed for the agent, a changed screen counts for nothing,
paths can be off limits, and the saved sudo password is typed under the same conditions. Where another
section says that something is asked about at every level, auto mode answers that question.

- The audit says `allowed_by_policy`, as nobody approved anything (`approval.Decision.IsByPolicy`).
- The user is still asked when the policy cannot be read, and when the host has another login than the
  session.
- A command for a terminal that the user has is approved at once, and runs as soon as that terminal is at a
  clean prompt. Until then it stands in the queue as approved (`Request.IsApproved`), with nothing for the
  user to answer but a denial. If they turn auto mode off meanwhile, they are asked. Before, auto mode asked
  about every such command, and nobody could approve it while a program of the user ran.
- `open_session` gives the agent a tab of the user only when that is at a clean prompt (`NewFreeTabGate`).
  Beside a busy one it opens a session of its own, so it does not wait for a program of the user to end.
- It is for one account on one server. A trigger turns it off when the address, the port or the user of the
  host changes, and the user has to accept the risks again (`AutoModeDialog`).
- Before, the level still asked about sudo, inputs, transfers and hidden commands, and `root` could not have
  it. The migration that changed this set every such host back to its allowlist.

### Port: `approval.Queue`

`Ask(ctx, approval.Request{Kind, SessionID, HostID, Text})` waits for the user and returns a
`Decision` with `Approved`, `Denied`, `Expired` or `Withdrawn`. The interface answers by ID, and an
answer is good for that request only. `DenyAll` denies whatever waits. Limits: one request per
session and eight in all, and a time to answer that the user sets from 1 to 60 minutes, five by
default, or to no limit (`approval.NoTimeout`). After a denial without a message the session can request nothing for a minute. After a request that nobody
answered or the agent dropped, the same one cannot come back for a minute, and a drop also pauses
the session for ten seconds.

A request that gives the terminal back can be approved while that is busy: a program runs, or a line is not
finished. The approval then counts from the moment the prompt is clean, and nothing is typed before. Until
then the request stays, does not expire and can still be denied (`approval/early_approval.go`). Pegasus never
types into a program of the user, whatever was approved.

`Queue.WithdrawInput` takes a request about an input back without a pause, because its screen is gone.

A new kind of request (#18, #21, #24) is one file and one line on each side:

1. `internal/approval/kind_<name>.go`: a constant of type `approval.Kind`. The gate that asks uses it.
   `Text` holds all that the user must see, because it is what the request is compared by.
2. `frontend/src/components/approval/kinds/<name>Approval.ts`: an `ApprovalKindView` with the key of
   the title and the component that shows the request, `ApprovalText` or one of its own. That
   component emits `read` once all of it was in view. The line goes in `approvalKinds.ts`. A kind
   without that line can only be denied.

"Always allow" is refused for every kind that has no `KeepAnswers` line in `composeAgentBridge`, by
the backend and not only in the window. `Queue.AnswerAlways` asks the `approval.StandingAnswers` of
the kind whether the answer can be kept, and approves the request. The answer is kept only once the
request was carried out: whoever asked calls `Decision.Conclude`, and until then no other call profits
from it. When nothing shows that it ran, nothing is kept. So the call of the window returns late, and
what it says can be about a request that has left the screen.

For a command, what is kept is the exact command as one entry of the allowlist of the host. Any command that
can run can be kept, whatever its length (up to `session.MaxCommandBytes`) and syntax, except one that can run
as another user (`policy.InvokesOtherUser`): `mcp.NewSudoGate` asks about that one every time. A command that
is no line as it stands is kept as a quoted Go string: one with line ends or controls, or a bare name of the
default list, which stands for more than itself (`policy/entry.go`). A quote at the start is reserved for
those, so no two commands share an entry, and an entry allows its own bytes only.

The same text can still run something else later. `policy.MayVary` tells when, and the window warns of it beside
the button: the command

- starts with a builtin or word of bash or zsh that can run other text or change what a later line
  means, such as `fc`, `eval`, `alias`, `cd` or `export` (`policy/shell_words.go`);
- names a shell without a script or with its history as one, or feeds a history file to any program;
- can build a command that is not in its text (`policy.MayHideCommand`).

The user decided this: before, such commands could not be kept, and every one of them held up the agent.

It is not offered where the host asks about every command. An entry off the default list allows its
own bytes and no pipeline with it. It is for the login it was allowed for: a trigger takes these
entries off when the address, port or user of the host changes. The trigger repeats the default list,
so a name that joins that list needs a migration.

A denial can carry a message. `Queue.Answer` replaces its controls and cuts it to 500 characters, and
the agent reads it in `user_message`, a field in the output schema of every tool with
`needsDecision`. It is in no log and not in the audit.

`Queue.FollowControl` withdraws the request of a terminal that the user takes, without a pause, and
the agent reads `user_in_control`. A command that the agent asks for while the user has the terminal is
another matter: its request says `ReturnsTerminal`, stays when the user types, and its approval gives the
terminal back, at once or when the prompt is clean.

`session.VisibleCommand` turns the text into parts that hide nothing: line ends, controls, escape
sequences, bidirectional marks and invisible letters are escaped and highlighted. The prompt never
takes the focus and has no shortcut, because the agent chooses when it appears. It cannot be approved
before the end of the text was in view, nor in the first 700 ms after it came on screen, which start
over when it was covered, in another tab or in a window without the focus. A denial works at once.

`approval.Notifier` is how a request reaches a user who looks elsewhere. `app.approvalNotices` calls
it once for each request that waits while the window does not have the focus, also when the user
leaves the window with the question open, with the name of the host and nothing of the request.

### Commands and shell integration

A session opened with `OpenRequest.ShellIntegration` has a `commandTerminal` between the shell and
the observer. `HostSessions` and `AgentSessions` set it from the switch of the host, for sessions of
the user too, since an agent can work in them. An agent never gets one without it. A
server typed in the form gets it as well, for the blocks (see "Command blocks"); it has no switch, and
saving it as a host gives it one.

1. A second channel asks the server for the login shell. For anything but bash and zsh nothing is
   ever typed.
2. Once a line editor says that it reads (`ESC [ ? 2004 h`), Pegasus types a loader. It never guesses
   from the look of the screen, so a session without that sign stays without integration: bash
   before 5.1, bracketed paste turned off, a question or a full-screen program of a startup file.
   The loader reads `shell_integration.sh` from the terminal, so there is no file on the server, and
   what was typed is in no history. The echo is held back from the user, and so are the keys of the
   user, for two seconds at most. A shell that does not take the integration is left as it is.
3. For a command, Pegasus types two control characters. The shell answers that it is ready to read,
   and only then gets the command, encoded, with a random ID. Whatever else is in the foreground
   gets no command.
4. The shell marks the start of the output and the end of the command, with its exit code, with that
   ID (OSC 133 `C` and `D`). Other markers in the output are output.
5. The shell also marks each prompt (`A`), with that ID, the exit code of the line that ended there and
   the directory. All of a directory but letters, digits and `/._-` is sent as `%XX`, by the shell
   alone, without another program. So no name can end the marker or start another one. One of more than
   1024 bytes is left out. The exit code that the hooks of the user see stays what it was.

Aliases do not apply to a command, so that what runs is what the user approved. Zsh gets its option
`aliases` turned off, and bash its aliases put aside, because it ignores a change of `expand_aliases`
made after Ctrl+C. Both are back before the next prompt. A function of the user with the name of a
command still replaces it.

The ID is known to nobody but the shell, and is replaced in what the agent reads. Output, files and
programs that the command starts cannot forge the end of a command. Code that the shell itself
evaluates can, for instance a sourced script, and so can a program allowed to read the memory of the
shell. What a background job prints while a command runs counts as output of that command.

The sign of a line editor does not say whose it is. A bash or zsh that a startup file starts gets
the integration in place of the login shell, which has none once that shell exits. A question that a
startup file asks with `read -e` takes the loader for its answer.

A command that outlasts a minute returns the status `running` and is left alone. The session takes
no other command until it ends, and `run_command_output` and `read_screen` tell when that is.

A command that prints nothing for `CommandLimits.Quiet`, 15 seconds unless `WithCommandLimits` says
otherwise, returns `running_or_waiting_for_input` right then. Nothing tells work from a question, so
Pegasus says that it does not know and types nothing. The goroutine that types for the session looks
at the clock (`command_watch.go`), so nothing outlives the session. `AgentSessions.OnCommandWaiting`
tells the interface, which marks the tab, and the user by a notification with the name of the host
alone: one for each silence, a minute apart at least in one session, and three in five minutes over
all sessions. A sudo that waits for the user is silent too: see "The sudo password".

No terminal waits for the interface or the desktop. What `AgentSessions` tells its listeners goes
through a queue and a goroutine for each listener (`command_watch_news.go`), so a desktop that hangs
holds up its own notifications alone. One older than 30 seconds by then is not shown anymore.
`CloseAll` ends the queues and waits a second at most.

`session.WithCommandObserver` has somebody hear how one command ends, whatever became of the call and
of the agent: with its exit code, as not run, or as lost when the session closes first. The audit
gate closes its entry with that. The observer belongs to one call, so no end can be taken for the one
of another command.

`read_screen` returns what the terminal showed, across commands, in pages of the same size as the
output of a command, and as much of it is kept. It gives nothing out while the user has the terminal.
For a full-screen program it returns the drawn screen: see "Full-screen programs".
All that an agent reads is masked in one place, `commandTerminal.masked`, which hides the secrets of
the markers. What comes after the prompt of sudo, up to where the terminal leaves the line, is not even
recorded (`command_sudo.go`): sudo can show a sign for each letter of a password and wipe them with
blanks. A program can hide at most its own line, of 512 columns, by printing the prompt.

Other programs have a prompt of their own, and SSH does not tell when the echo of a terminal is off. So
`command_sudo_typed.go` follows the keys of the user. From the first one of a line on, what the terminal
draws is held until it shows that key right at the cursor, which means that the echo is on, or until the
cursor leaves the line of the screen. A sign (`*`, `•` or `●`) before that key hides everything from there
until the screen is past the line that the user entered, or shows the next clean prompt of the shell: a
form that is drawn anew for each key would tell how many there were. The price is that the agent misses
the rest of what a program showed that draws a `*` and does not show the keys, such as a pager. A program
that shows other signs, or the letters themselves, is not recognized.

Both come first, on the stream, for the output of a command, the turn of the user and the screen alike.
`masked` then works on the lines that are left, and also hides a sudo password that Pegasus typed.

An entry of the audit that an earlier run of the application left as running, or without a result,
becomes unknown on startup, or `not_run` for a file transfer that did not start. The application that
got the agent socket does that, right before it serves: a second one on the same database leaves the
commands of the first alone.

The integration sets `SUDO_PROMPT` to `[pegasus sudo <random>] password: `, a new one for each
session. Programs started in the shell can read it from their environment, so the text proves
nothing: see "The sudo password".

### Command blocks

The terminal shows each command with its output as a block. `commandTerminal` tells where one starts and
ends, and only of a marker that it accepts itself: with the ID, at a point where the shell can send it.
What a program prints makes no block, and the ID never gets to the interface.

- A `session.Mark` travels beside the output and not in it. It has an offset into the chunk that
  `SessionMarkedOutput` brings, which counts what the user sees: not the markers, and not what is held
  back. A mark can come with an empty chunk. An observer that wants none implements `Observer` alone.
- The relay of `internal/app` holds a chunk and its marks until the interface grants credit, so an
  interface that attaches late has missed none.
- A directory is text of the server. What cannot be seen in it, or turns the direction of the text,
  becomes U+FFFD. `useSessionDirectoryStore` keeps the last one of each session. The files of the server
  open there only when it has no U+FFFD, since it then is the folder itself.
- `writeMarked` writes a chunk in pieces that end at the marks, because only then is the cursor of
  xterm.js where the mark means. `commandBlocks.ts` decides what the blocks are, from values alone, and
  `drawCommandBlocks` keeps their lines and draws them, once for each frame.
- The blocks are two layers of our own, one behind the terminal, which is transparent, and one over it.
  Decorations of xterm.js color one row and go when that leaves the screen.
- A terminal keeps the last 500 blocks. Each line printed costs time for every line that xterm.js
  tracks.
- xterm.js forgets the tracked lines of what a program erases, without a word. `watchErasures` hears of
  `clear`, Ctrl+L and `reset` before it does, and the last block goes on from there.
- Only a line that ran makes a block with an exit code. Ctrl+C at a prompt gives the shell 130, and
  nothing ran.
- A shell that a command starts, as `sudo -i`, `su` or one in a container, sends no marks, and gets no
  integration: its key would then be in the hands of another user. `NestedPrompts` finds its prompts on
  screen instead, where the cursor waits behind text that looks like one. These blocks only serve to copy
  output. They have no exit code, and the backend and the agent never hear of them.

### Who controls a terminal

A session has a `terminalControl`. In one that an agent opened it starts with the agent. The first key
of the user takes it. Only the user returns it, in one of three ways: with the button over the terminal
(`HandBack`), with the approval of a command that the agent asks for meanwhile (`ReturnTo`), or by leaving
a tab of theirs at a clean prompt when an agent opens a session on its host. An agent that disconnects
leaves its terminals to the user for good. How one of the user gets an agent is in "One session for the
user and the agent".

- What decides is `commandTerminal`, not the gate. Control changes, and a command starts, under one
  mutex. The keys of the user also wait for what is being typed at that moment, so everything decided
  for the agent and not typed yet is taken back, by the same `dropCommand` that a cancelled call goes
  through. A shell that already waits for a command gets an
  empty one, and a loader that waits for the script gets `shell_integration_undo.sh`.
- A key is whatever the terminal emulator sends that `terminalReply` does not match: letters, pastes,
  Ctrl+C, clicks and the wheel. Answers to a program, the focus, the pointer passing over and a new
  size are none. The Ctrl+C that the panic control offers is one: it goes to every tab the agent
  opened, also where the user is in control already, because a command of the agent may still run
  there. Of the tabs the user shares it goes only to those the agent controls at that moment. Those
  tabs are the user's until they hand them back.
- The output of a command is recorded for the agent up to that key. What the terminal shows from
  then on is kept apart, and readable as `Screen` only once the user handed the terminal back. It is
  never dropped before the agent got it: the result of the next command brings it otherwise.
  `read_screen` has it too from the hand-back on, and does not count as having brought it.
- While the user has the terminal, they are asked about every command, whatever the policy of the host
  says, except in auto mode. An approval counts once the prompt is clean, see `approval.Queue`. If the user
  types at that very moment, nothing is typed and the agent reads `user_in_control`. An input and a file transfer are
  refused with that status, and nobody is asked.
- A call of `run_command` made before a hand-back does not run after it, whatever was approved. It
  returns `handed_back` with that screen. The gate notes when the call was made, and
  `commandTerminal` compares.
- The user can hand a terminal back at a clean prompt only (`control_prompt.go`): the last marker is a
  prompt in state 1 (`A;1`), it had no input waiting when the shell showed it, and it came after every key of the
  user. The shell finds the first two out by itself, in its prompt hook. Pegasus sends it no signal,
  runs nothing to look, and guesses from no silence. Bash asks `read -t 0`, zsh `zselect`.
- That it came after every key is a proof by counting (`control_lines.go`), because a line and a
  prompt can cross each other on the network, and a slow prompt is drawn long after its marker. The
  shell takes lines in order and shows no prompt without a reason. So a prompt accounts for one line
  that was sent, the oldest, unless a command of the agent or a line that started (`S`) brought it.
  A line with text needs its own start first, because a key can bring a prompt by itself, as Ctrl+G
  does in zsh. A line typed while something ran never starts, since a program took it, and the user is
  asked for Ctrl+C: that ends what was started, drops what nobody read, and its prompt settles the
  line. At most four are held against them. The second prompt of an unfinished line (`PS2`) has no marker, so it is none of this.
- A key without a line counts too, because it can start a program through a key binding, as fzf does.
  So half a line must be left with Ctrl+C before the terminal goes back.
- A key bound to enter a line by itself, such as `clear` on Ctrl+L, starts a line and brings a prompt.
  Both are taken for those of a line typed right behind it, and the terminal can go back while that
  line is on its way. The banner says so.
- What else is left is a prompt without any of those reasons, for instance after a signal that another
  program sent to the shell, or more than three empty lines on their way together ahead of a line.
- A line of the user that starts shows with the marker `S`, which bash prints from `PS0` and zsh from
  `preexec`. The line that takes a command of the agent prints none. So an `S` after a hand-back, at any
  moment before the shell asked for the command, gives the terminal to the user, and the command goes
  to nobody. When something changed those hooks, the prompt says so (`A;2`) and is not clean. The hooks
  are back for the next one, so an empty line is enough, unless the change comes at every prompt.
- `PS0` holds the marker as text and runs nothing: a subshell would set off the `CHLD` trap of the user
  at every line. It goes where bash writes its prompt, and a prompt there that is no terminal is not
  clean. The other markers go to `/dev/tty`, never to where the user sent the output of the shell.
- After `exec bash`, or once the prompt hook is gone, no marked prompt ever comes. A line editor that
  reads without one, or a second line without a prompt in between, shows that (`other_prompt`), and the
  banner says that only another session helps.
- Without shell integration nothing is typed for the agent, and the terminal goes back at any time.
- A key before the first prompt with markers leaves the session without shell integration, also after
  the hand-back.

### Agent clients and who owns a session

- Each connection of a relay is one client. The server draws its `ClientID` when it accepts the connection,
  builds an SDK server for it alone and puts that ID in every call. Nothing an agent sends sets it.
- A connection is a client once the first request came that the SDK lets through: `initialize`, or any
  request of protocol 2026-07-28, which has no `initialize`. `Server.ClientCount`, the observers and the
  window know of it from then on. It has 10 seconds for that, whatever else it sends, and is hung up on
  otherwise, so that connections which say nothing cannot hold the 32 seats (`client_registry_arrival.go`).
  After the handshake there is no limit: a conversation can be idle for hours, and an agent does not start
  its relay again. Whoever may open the socket is the user, so 32 real handshakes still fill it.
- A session belongs to the client that opened it, and a tab of the user to the one that works in it, for
  as long as the user lets it. `AgentSessions.Find` is the only way from a tool to a session, and `mayUse`
  (`session/owner.go`) its only rule. A gate looks for the session with it before it says anything else
  about the call. For a session of another client, one that ended and a tab that is not shared anymore the
  agent reads the same text as for an ID that nobody has: whose sessions it can use, and not whether this
  one exists.
- Only a connected client can own a session, which `AgentSessions` decides in one step with `Connect` and
  `Release`. The panic button cuts an `open_session` short while the session still opens, and the client
  can be gone before that is done. What it opened then goes to the user.
- When a client leaves, its calls are cancelled first, which withdraws its requests and drops what was not
  typed yet. Then `Release` leaves its terminals to the user for good. A command that runs goes on, and the
  audit hears how it ends. No client gets such a session, neither another one nor the same agent after it
  reconnected: it would read and type in a tab that somebody else opened. The user has it until they close
  it.
- One client has at most six of the eight sessions, and two of the three openings in progress. A session has
  one request that waits, so at most six of those eight. This keeps a greedy agent from leaving nothing to
  the others. It does not stop one that connects many times or reconnects: every connection is a client.
  Only the limits of all clients together hold for that, and sessions without an owner count for them. A tab
  of the user in which an agent works counts for its client in both limits, and is refused when one is reached.
- After a login on a host was refused, or a question about it was not answered, agents can open nothing on
  that host for 60 seconds. This holds for all clients, so one of them can pause a host for the others. That
  is on purpose: the pause protects the account of the user on the server from being locked, and their
  screen from the same question over and over. If it were for each client, an agent would only have to
  connect again to get around it.
- The panic button and the switch of a host are for all clients at once.
- The window shows how many agents are connected, and for each the start of the ID in the audit log, the
  time it connected and how many sessions it has. Of the tabs of the user only those with an agent
  count there, and nothing tells which they are. The name that an agent gives itself is not shown, as it
  proves nothing. `agentclients:changed` has no data: the frontend asks for the list again.

### What a file transfer guarantees

- On this computer: a path is opened in one step that follows no symbolic link (`openat2`), and the
  path that the rules check and the user reads is the one the kernel gives for the open file. A
  download is written and renamed relative to its open directory. Nothing swapped meanwhile counts.
- On the server: SFTP takes only paths, and the server can lie. The user reads the path the server
  resolves, and what the agent sent when that differs. It is resolved again before writing and before
  the rename, and nothing is put in place when it changed. A swap in the last instant cannot be ruled
  out, and the request says so.
- A copy ends with the panic button, a cancelled call, the "allow agent" switch, a takeover, the end
  of the session, when the user keeps its tab to themself, and after an hour. The partial file is removed, or
  the agent is told that one may be left, as when the connection is gone. The end of the session and of
  sharing stop it at once, as events. A small copy is over before anybody looks at the rest, so
  `Plan.Confirm` looks at the session once more right before the file is put in place. What the user does
  while the server carries out that last step comes too late.
- "No file was transferred" is said, and `not_run` recorded, only when nothing of the source was read.
  Otherwise the agent and the audit get the number of bytes that left it, and the outcome `unknown`.
- The entry of a transfer is `pending` until the copy starts and `running` until it is over. After a
  crash the next start turns the first into `not_run` and the second into `unknown`. The partial file
  of such a copy stays, as nothing was there to remove it.

### What copying a folder adds

Issue #36. `upload_file` and `download_file` take a folder as well. There is no tool of its own for it, and the
kind of the request is `approval.FolderKind`.

- `transfer.OpenFolder` lists the source before anybody is asked: at most 500 MB, 2,000 files and 100 MB a file.
  Over a limit the agent reads the numbers, and the user is not asked. The walk follows no link. What the path
  rules keep from an agent on this computer, links, files with other hard links and names that cannot be shown
  are left out, and both the user and the agent are told which and why.
- The folder is merged into the one that is there. Nothing at the destination is deleted.
- Before an upload asks, files that exist on both sides are compared. The same ones are not copied. Of the
  others the user can open the changed lines, and can approve once the end of that list was in view. A
  download is not read before it is approved, so its files are listed without a comparison.
- Each file is a copy as described above, with its own partial file and rename, so none is half written when the
  copy ends. A file that is not as the user saw it ends the copy. What is in place stays.
- `transfer.FolderCopies` knows the copies that go on. `foldercopies:changed` has no data, comes at most every
  250 ms, and has the frontend read the list again. An ended copy stays in it until the user closes it, or
  another begins in the session.
- The files of an upload have one `agentchange.BatchID`, by which the **Agent changes** tab shows them as one
  entry. Undoing it turns each file that is as the agent left it. The others are named and left alone, and each
  can be undone by itself after a look at it. Empty folders stay. A download is on the computer of the user and
  is not in the history.
- Of an upload with more than 64 MB of new files these are kept without their content: undo removes them, and
  there is no redo.

### Undo of what an agent changed

Issue #91. The user undoes an upload or an edit of an agent in the **Agent changes** tab. There is no MCP
tool for it. What a command changes in files is not known, so it is neither listed nor undone, and the
tab says so.

- `edit_file` replaces whole lines that are in the file exactly once, or creates a file. Part of a line is
  refused, so its answers do not tell an agent what is in a line that it does not know. The user has to have
  seen the difference to its end before they can approve, and cannot approve one that did not load.
- The transfer gate reads the file before it asks, shows that difference, and refuses when the file changed
  since. It keeps both versions before the new one is put in place. When they cannot be recorded, nothing
  is transferred.
- `internal/agentchange` keeps versions of up to 2 MB for 7 days, 256 MB in all, oldest out first. They may
  hold secrets, so they are in SQLite only as AES-256-GCM, with a key in the OS keyring. Without a keyring
  or for a larger file the change is listed without its versions, and it cannot be undone. Paths, sizes and
  times are not encrypted. No content is in a log, the audit or a result for the agent.
- Undo needs a session with the login of the change: the same host, address, port and user. It opens none.
- Undo and redo look at the file first. When it is not as the agent left it, nothing is done, and the user
  sees what going on would lose. Their answer holds for the version they saw. Undo of a file that the agent
  created removes it. A file that already is as wanted counts as done, so trying again after a lost
  connection is safe.
- The file keeps its owner, group and mode, by the rules of `internal/files`. A service that read the new
  file does not notice the undo.

### The AGENTS.md of a host

The user can write rules for the agents of each host, in Markdown. `internal/agentsmd` keeps them at
`servers/<name of the host>-<start of its ID>/AGENTS.md` in the data folder of Pegasus, so any editor can
open them. Renaming the host renames the folder, and deleting the host deletes the file.

- The file is on this computer and never on the server: whoever gets into a server could otherwise give
  orders to the agent there. An `AGENTS.md` on a server stays data, as everything a server prints. The
  transfer tools do not reach the folder, as it is one of Pegasus.
- `mcp.NewRulesGate` gives the text to every agent, in the field `agents_md`. `open_session` carries it with
  its result. A later call that finds another text than the agent has is not run: it answers
  `rules_changed` with the new text, and the agent decides again with it.
- When the file exists and cannot be read, is no UTF-8 or has more than 16 KB, every command,
  input and file transfer on that host answers `rules_unreadable`. The agent never works without the rules
  of the user.
- The rules approve nothing and block nothing. The policy, the approvals and `sudo` work as before, and a
  model can still fail to follow a rule.
- Claude Code may drop the text when it compacts a chat. It says so (`compact_boundary`), and
  `chat.Team.OnCompacted` has the gate give the rules again to every agent, as it does not say which one. An agent outside
  the chat compacts unnoticed, so it gets them again only with a change or a new connection.
- The chat shows a line of the kind `rules` when the agent got a file. SQLite keeps the name and ID of the
  host with it and not the text. The text goes to the model, so the editor asks to leave passwords out.
- The editor saves over the version it loaded. When another program wrote the file meanwhile, the user
  chooses between the two.

### What an agent types into a running command

`send_input` answers a program that `run_command` started. It could also put a line into a shell or a
database client, past the policy and the sudo gate, so the user decides about every input, at every level
of the policy, with `approval.InputKind`. No answer is kept.

- An input is only typed while a command of that client runs (`phaseRunning`). At a prompt it would be a
  command, and `run_command` is for those. The session layer looks once more under the lock that the keys
  of the user take (`commandTerminal.takeInput`), so the end of the command, a takeover, a hand-back, the
  panic button and the end of the session all come before the keys or after them. The switch of the host
  is read right before that, as for a command.
- Text is one line of at most 1000 bytes without control characters. Keys come by name, out of a closed
  list: `enter`, `tab`, `escape`, `backspace`, `delete`, the arrows, `home`, `end`, `page_up`, `page_down`,
  `f1` to `f10`, `ctrl+c` and `ctrl+d`. Escape has to be the last
  one, so that no text or key makes a sequence with it. The arrows have the form that the program chose.
- The request shows the input, the running command and the last 12 lines as `read_screen` would give
  them, with what is in reverse video named apart. The approval is for that screen. `AwaitOutdated` takes the
  request back as soon as something one can see changed: the text, the cursor, a colour or an effect
  (`output_buffer_styles.go`), as a menu can mark another entry with the same text. What moves the cursor to
  another line, or changes the screen in a way that is not followed, counts as a change too. Once the screen
  stands still, the user is asked again, and the new request says that the earlier one is void. After three requests the agent gets `screen_changed`, and the
  session is paused as after a dropped request. A program that prints without a break is not asked about.
- Ctrl+C alone is typed at once, also at a question for a password of any program but sudo. It goes through
  the panic gate, the control of the terminal and the audit as anything else, and once in two seconds at most.
- Nothing is typed, not even Ctrl+C, while the prompt of sudo is the last thing on the screen, whoever
  answers it, nor until it is known who read a password that Pegasus typed. The status is `answering_sudo`.
  An agent that wants out of such a command closes the session. See "The sudo password" for why.
- A question for a secret is refused without a request: a word such as `password`, `PIN`, `code`, `token` or
  `secret`, in many languages, anywhere in the last line that has a letter in it, or a terminal with the echo
  off. It refuses too much on purpose, such as "Delete the token?". A second channel asks the server about the
  echo, before the request and after the approval. If it cannot tell, as without `ps`, nothing is typed. A
  program that takes every key by itself, such as a menu, has the echo off too. It can get keys, which spell
  no secret, but no text.
- The line editor of a shell in the shell also turns the echo off, and shows every letter by itself. It says
  that it reads by switching the paste of the terminal emulator (`ESC [?2004h`), so it gets text for as long
  as that is on.
- sudo runs its command in a terminal of its own (`use_pty`, on by default since 1.9.14) and turns the echo
  of the outer one off for that time. The inner one belongs to root with the mode 0620, so the account
  cannot ask how it is set. Pegasus sees on the second channel that the sudo in front has a child in another
  terminal. Then, after the approval, it types the first letter alone, and the rest only once the screen shows
  that letter where the cursor was. If it does not within three seconds, or something comes in between, the
  rest is not typed, and Ctrl+U takes the letter back if the agent still has the terminal (`input_proof.go`).
  A program that takes single keys may have acted on both. So the status is `first_key_typed`, with the key and
  whether Ctrl+U followed, and the audit has both and an outcome of the same name. Keys without text, such as
  Enter alone, need no such proof.
- On a host whose login is not `root`, a text is refused if `policy.InvokesOtherUser` holds for it: a shell
  might read it, and only `run_command` asks about sudo. The text is judged behind what the agent typed before
  on that line, and once there is something of that also with the last line of the screen, for what Tab or the
  history made of it. In a line editor Enter has to come alone after such keys.
- Only Enter and Ctrl+C end the line that the agent types (`input_line.go`), and Enter not behind a backslash.
  Ctrl+D hands over a line that is not empty without ending it, so `sud` and `o -n id` are one line. After it,
  as after Tab, Backspace, an arrow or Escape, the line counts as edited.
- No look at the text finds a script. So the request says, as prominently as the one about sudo, that the input
  can run as root, and why, in three cases. The first one holds for every input, whatever its text: the running
  command was approved as sudo, or the ticket could not be taken away (`InputSudoUnlocked`). After
  `sudo true; sh` sudo asks for no password for as long as that shell runs. The others are for a login that is
  not `root`: Enter hands over an edited line (`InputLineEdited`), as in a menu, which nothing tells from a
  shell, or `policy.MayHideCommand` holds for the text (`InputHiddenCommand`), as for `it's` and `$a$b id`. If
  sudo gets unlocked after the approval, the user is asked again. The audit says that the approval came with
  this warning.
- After an input no saved sudo password is typed for that command anymore: a shell in it could have started
  another sudo.
- In a tab of the user, all of this holds for the client that works in it, and only while the agent has
  the terminal. Before the hand-over, after a takeover and once sharing stopped, nothing is asked or typed,
  also not Ctrl+C. The end of sharing withdraws the request that waits.
- While sudo may be unlocked (`approval.SudoTicketLeft`) every input comes with the warning above, and Ctrl+C
  is still exempt, as it runs nothing. The `sudo -K` of a hand-over has a goroutine and a channel of its own, so it never
  waits for the answer to a prompt of sudo nor holds an input up. No command of the agent runs until it is
  over, so there is nothing an input could reach either.
- The audit has one entry for each input, marked by the column `is_input`. `completed` means typed. The text
  is only added once a look at the program found no question for a secret, or under sudo once the program
  showed the input. In any other case, such as while the user has the terminal, after the end of the command
  and for arguments that do not fit the tool, the entry says that it was not recorded. If the shell takes the
  input after the end of the command, the entry says that too (`session.InputObserver`).

#### Full-screen programs

vim, htop, top and less draw all over the screen, so their output line by line means nothing (issue #35).

- `drawn_screen.go` gives the output of a command to an emulator (`internal/termscreen`) from the moment that
  the program switches to the alternate screen or clears the whole one, as top does. It ends with the
  command. What the emulator would answer to the program is thrown away: the terminal of the user answers.
  An emulator that breaks on some output is turned off for that command, which then reads as before.
- `read_screen` returns the whole drawn screen with `full_screen`, its size, the cursor unless it is hidden,
  and in `marked` what stands out by reverse video or a background of its own. `run_command` returns
  `running` as soon as the screen is filled, and no output. Nothing of the screen is given out while the user
  has the terminal, and the secrets of the markers are hidden in it as anywhere.
- The request to type shows that screen in place of the last lines. The interface asks for it again while the
  request is in front of the user (`ApprovalScreen`), and gives back its version with the answer
  (`ApproveScreen`). Any other change than the one below takes the request back.
- htop and top draw new figures all the time, and would outdate every request. A program that drew twice by
  itself within 30 seconds is live (`drawn_redraw.go`): its request stays, and the approval holds for its
  place, which is the cursor and, of each marked line, the first column and the words
  (`termscreen.Picture.Focus`). When the place changes the version does too, "Approve" is off for 700 ms, and
  an answer for the last version is refused. Right before the keys the place is compared once more.
- A prompt for a password is looked for in the row of the cursor, left of it. One character alone counts as a
  key there, as `q` does in htop, so it is typed with the echo off as well.

What is left:

- The first time that a live program draws by itself nothing tells yet that it goes on, so a request that
  waits at that moment is asked once more.
- What a program marks also has headings, such as the one of the columns in htop and top.
- A program that asks for a secret with the echo on and none of the words is not recognized. The request
  tells the user to look for that. So is one that hides the answer under sudo and takes every key by itself:
  it gets the first letter and Ctrl+U, and the audit keeps that letter. So is one that turns the echo off without printing anything, in the
  moment between the last look and the keys.
- Nothing tells whether a program reads its input. What it leaves behind when it ends goes to the shell,
  which runs a line that ended with Enter. The request says so first of all. The
  marker `S` of that line then gives the terminal to the user, as for any line that is not of `run_command`,
  and the audit records it.
- A shell under a program that Pegasus does not see through, such as `ssh` or `tmux`, only gets text while
  its line editor says that it reads.
- Changed startup files of the account can forge the answer about the echo.

### The sudo password

On a host whose login is not exactly `root`, `mcp.NewSudoGate` asks about every command for which
`policy.InvokesOtherUser` holds, at every level of the policy, with `approval.SudoKind`. No answer to it
is kept. The function reads the text the shell evaluates. It takes every program for one that runs its
arguments, unless all stages of a plain pipeline are programs that only read, and looks through quotes,
escapes, substitutions and patterns. `otherUsers` in `policy/other_user.go` is the one list of such
programs. It also has those that run a command with other rights in a namespace or a unit, such as
`unshare`, `nsenter` and `systemd-run`. An alias, a function, a script or an encoded text that leads to
sudo is not in the text: the prompt then appears without an approval, and Pegasus types nothing.

The shell can also put the name together: `a=s;b=udo;$a$b id`. Pegasus does not try to expand that. At
the levels that ask about shell syntax anyway nothing is missing. On an automatic host a line runs without
a question only if `policy.MayHideCommand` does not hold: every simple command in it, also in a
substitution, a group or a loop, starts with a plain literal name. A variable, substitution, pattern,
brace, tilde or quote in that place is asked about, and so are `source`, a shell that reads commands from
its input, and a text for `eval` or `sh -c` that is not literal or does not pass the same test. Syntax
that the reader (`command_line_shell.go`) does not know is asked about too. Arguments may be anything. It
is the usual question about a command, with `approval.HiddenCommand` as its reason. A script file, or a
program with a way of its own to run something (`git -c alias...`, `python -c`), is not looked into.

The saved password is a `host.SudoSecret`. A trigger takes it out of use with any change of the
address, the port or the user of the host, and `hostsWithSecrets` removes the keyring entry after that.
`savedSudoPasswords` reads it for the login of the session only, and is no Wails service.

The output of a host is hostile, so the prompt only raises the question. `sudo_prompt_answer.go` types
the password if all of this holds:

1. The user approved this exact command as sudo in the call that still waits for it. A call that was
   blocked, cancelled or returned is over.
2. The prompt is the very end of the output of that command, and nothing came after it.
3. The agent has the terminal, in a session that it opened or in a tab of the user.
4. A second channel shows, twice with 0.2 seconds in between, the same sudo that still asks: it leads the
   foreground group of the terminal of the session, its effective user is root, it has no child process,
   its command line has none of `-S`, `-A`, `-n` and `-e` or their long forms, and the echo is off. A sudo
   that authenticated, by a ticket or `NOPASSWD`, waits for its child, which could print the prompt and
   read the password. The second look is for the moment before it starts that child. `sudoedit`, and a sudo
   inside `sh -c` or behind another program of a pipe, are left to the user. A server without `ps`, such
   as one with BusyBox, cannot show it. SSH itself tells the client nothing about the echo. The question
   is a constant: nothing of the host or of the agent gets into it.
5. The line is one plain call of sudo and nothing else (`policy.IsSoleSudo`): `sudo` or `/usr/bin/sudo`, out
   of the options only `-E`, `-H`, `-P`, `-i`, `-k`, `-g` and `-u`, a program, and literal arguments. The program is
   a name or a path of ASCII letters, digits and `_ - . /`, so `sudo %1` and `sudo @x` are not plain. There is no
   `;`, `&`, `|`, group, substitution, variable, pattern, redirection or line end. In `sudo id; read x` the
   second command could read the password. The user types it for any other line, and the request says so
   beforehand (`approval.SudoNotAlone`, or `approval.SudoNotAloneTicketLeft` while sudo may be unlocked too).
6. The agent typed nothing into the command, also not Ctrl+C. The last look checks the approval once more,
   under the lock that the keys of the agent take, and any of those takes it back. From the prompt on none is
   typed at all.
7. The password was not typed for this approval yet, and sudo did not refuse it since it was saved. It
   refused it when the same process asks again, or gives up. Another sudo of the line is a question of
   its own, for the user.

Between that last look and the password lies the network, and a process of the account can end sudo in that
time. The shell then takes the password for a line. So what the terminal prints after the password is kept
from the agent, and the result of the command waits, until it is known who read it
(`sudo_prompt_delivery.go`). A sudo that is still there in two looks after the password arrived has read it.
Otherwise the shell tells: it is at its prompt, one more round trip is over, and it takes no line within 0.3
seconds nor shows the password. If it does, now or at any time before the next command:

- the user gets the terminal, a notification and a message that says what may have happened,
- the agent gets the status `sudo_password_misdirected` and nothing else of that command, for good,
- nothing of the screen is recorded for the agent until the user hands the terminal back.

It goes from the keyring to one write to the terminal, is in no event, and the bytes of that write are
cleared. The copies in Go strings, of the keyring library too, are left to the garbage collector. The
terminal keeps what it typed until the session ends (`typedPasswords`), only to replace it by `***` in all
the agent reads: the output of commands and the screen of the user. That is a second barrier and no more.
It does not find a password that was encoded or cut in pieces, and an agent that prints guesses can see
which one is masked.

In any other case the user types it in the terminal. The interface explains why, a notification names
the host, and the terminal gets the focus only if the prompt is confirmed, its tab is on screen in the
window in use and no field, other terminal or secret has the keyboard. At a confirmed prompt their keys
up to Enter do not take the terminal: the command ends as any other and the agent reads its output, but
nothing of the line of the password. Any other key does, and so does every key at an unconfirmed prompt.

A sudo that asks prints nothing more, so the watch over silent commands sees it (`sudo_prompt_silence.go`).
While Pegasus looks for the password that does not count: the keyring may wait for the user to unlock it,
and the end of the call would take the approval back. Once it is the turn of the user, the call returns
`running_or_waiting_for_input` and the tab is marked as for any silent command, with no second notification
beside the one of sudo. The silence starts again with the password. A command that was silent for
`CommandLimits.Quiet` before it got to sudo has lost its call, so the user types the password.

sudo asks for nothing for some minutes after a password. That ticket must not outlive the approval, or a
script of the next command runs as root unseen. So `sudo_prompt_ticket.go` runs `sudo -K` on the second
channel when a command approved as sudo ends, also after a takeover, the panic button, a cancelled call
or a call that returned before the end, and before the first one of a session. It also does whenever the
user hands a terminal over, in a session of the agent or a tab of theirs: they may have used sudo in it
(issue #22). The next command of the agent waits for that, five seconds at most. An answer that comes
after the user had the terminal once more does not count, and sudo is asked again. The first time comes before the command and not before the password: a sudo
that already asks writes its ticket to the file that `sudo -K` removes, and a second sudo of the line
would ask again. `sudo -K` removes the tickets of the account in every terminal of the host, so the other
terminals of the user ask again too. If it fails, that is logged and the tab says that sudo may stay
unlocked for a few minutes. Until a later try works, the user is asked about every command of the
session, at every level of the policy and with `approval.SudoTicketLeft` as the reason, and Pegasus tries
again for each (`sudo_ticket_left.go`). `RunCommand` looks once more at the moment it types, and refuses a
command that was approved without that reason. A server without sudo has nothing to remove.

What is left: the account is the boundary.

- Whatever runs in it can open the terminal and read it at the same time as sudo, in the same line, from
  an earlier command or from another session. A program or function called sudo can call the real one and
  do that. The same happens to a user who types the password. A program can end sudo between the look and
  the write. Pegasus notices, but the password was a line of the shell by then: it can be on the screen and
  in the history, where the user has to remove it, and a handler for unknown commands that the agent defined
  before could have kept it in a file. The same goes for a password that the user types at that moment.
- A process that an earlier command left in the terminal can use the ticket while the approved command
  runs. So can any process of the account where `timestamp_type` is `global`. When the connection ends
  first, nothing is left to run `sudo -K` with.
- Changed startup files of the shell can forge the answers of the second channel, and keep `sudo -K` from
  working.
- Scripts, aliases and functions that call sudo are not seen. Where sudo asks for no password
  (`NOPASSWD`) they run as root without a question.
- A container with the disk or the processes of the host (`docker run --privileged`, `-v /:/x`,
  `--pid=host`) and `ssh root@localhost` are not on the list.

The host form says so where the password is saved.

### Databases and agents

An agent knows a connection to a database only while its `AgentAllowed` is set, which is off at first. One
without it answers as if it were not there. `list_databases`, `list_tables` and `describe_table` read names
and ask nobody. `query_database` runs one statement that reads, whatever the connection lets the user do:

- `mysql.CheckReading` refuses everything else before the user is asked, in auto mode too. It also refuses
  what reads or writes a file of the server. `mysql.ReadAll` checks again with the mode of the server, and
  runs the statement in a read only session, which is what stops a function that writes.
- Through a server, the question follows the policy of that host: at the level `automatic` there is none.
  A direct connection has no host, and a switch of its own, `AgentReadsFreely`.
- There is no limit of rows or of time. The result ends at `mysql.MaxReadBytes` (32 MB), to protect the
  memory of this computer, and then says that it is incomplete.
- Each query has a connection to MySQL of its own. A call that ends early also ends the query in MySQL.
- Changing or deleting a connection in Databases ends every call and every request about it.

Pegasus opens the connection with the password of the keyring if the user does not have it open, and closes
it after five minutes without a call. The agent is never asked for the password, and is told to ask the
user to connect when it is not saved.

A query has no session, so its request has none either and a takeover does not withdraw it. It names the
client, which is also what the limit of waiting requests counts by. `ShownIn` is the tab where the user
talks to the agent, and only says where the request shows. Without such a tab it shows, and is answered,
under Activity, Approvals.

### One session for the user and the agent

The user and the agent work in the same SSH session. When an agent calls `open_session` for a host on
which the user has a tab, it gets that tab (`AgentSessions.openInTabOfUser`), and a session of its own
only when there is none it can get. No tool names a tab, so there is no ID to guess.

- Of the tabs on the host it gets the one chosen in the chat while the chat answers (`NoteChatTab`), then the
  one on screen, which the frontend tells with `NoteShownTab`, and otherwise the one opened last. An agent
  gets one tab of the user for each host, also when it asks twice at once. A second `open_session`
  for the host opens a session of its own, so that an agent can still work in two at once.
- Every tab on a host with the "allow agent" switch on is open to agents. The switch in the bar under the
  tab keeps one to the user (`SetTabPrivate`), at once also from the agent that works in it. A private
  tab is out of reach until the user switches it back. A lost connection does not open it: `ReopenSavedHost`
  opens the next session of the tab with `Origin.Private`, before any agent can find it. No tool reaches the switch, and `open_session`
  does not tell the agent that there is a private tab.
- `AgentSessions.Share` gives the tab to its one client, in `AgentSessions.owners`, as if the client had
  opened it. So `Find` finds it, and every tool and gate treats it alike. It counts for
  `MaxAgentSessions` and for `MaxAgentSessionsPerClient`. The audit marks its commands, inputs and file
  transfers (`shared`), and `list_sessions` marks it too. The user can take it back without a call, so the
  audit gate asks `AgentSessions.IsSharedWith` whose tab it is, and from that moment its ID is recorded as
  `invalid`, as any that is no session of the client.
- An agent can get a tab that is of a saved host, has shell integration and showed its first prompt.
  `ShareRefusal` lists the reasons against it, and `TabAccess` tells the frontend whether there is
  something to choose.
- `open_session` hands the terminal over at once when it is at a clean prompt, under the rule in "Who
  controls a terminal". Otherwise the user stays in control, and the result tells the agent so. No sudo
  that the user unlocked is handed over, see "The sudo password".
- The agent reads what the terminal shows from the share on, never what it showed before. When a program
  ran or a line was not finished, it starts at the next clean prompt instead: a new size of the window
  makes shells and programs draw again what was there before. A command that it runs then can still show
  the history, the variables and the files of the user, under the policy of the host.
- `StopSharing` takes the owner away first, so every tool answers as for a session that never was. Then
  the terminal goes to the user as from an agent that disconnected: the call in progress returns, the
  requests that wait are withdrawn, and what was not typed yet never is. A command that runs goes on in
  the tab, and the audit still hears how it ends. `close_session` does the same and leaves the tab open,
  and so do the end of the client, the switch of the host and its deletion. None of that waits for a
  server: a tab whose server hangs would keep the agent in the others. A command whose bytes left Pegasus
  before may still arrive there.
- A password of sudo can be on its way when sharing stops. What the terminal shows meanwhile is kept back,
  and is then dropped for the next agent. That the shell got the password is still noticed, for the user.
- A tab that the agent left is in the state of one whose agent disconnected. The frontend knows that an
  agent works in a tab of the user from `ControlState`, so there is no second event.

### The chat

The panel beside the terminal is a chat with the `claude` that the user installed, with the account
they signed in to there. `internal/chat` starts it and reads its stream. The agent of the chat reaches
Pegasus as every other one does, through `pegasus-mcp`: the policy, the approvals, the audit and "Stop
agent" are the same, and `internal/mcp` does not know that there is a chat.

- Pegasus offers no login, reads no credential and forces no way to sign in, so there is no `--bare` and
  no API key. Of `claude auth status --json` it reads `loggedIn` and nothing else.
- One chat is open, or one for each agent (below), with one process at most, which starts with the first message and lives until another
  chat is opened or Pegasus quits. One answer at a time.
- A message sent while the agent works waits in the queue of Claude Code, which hands it to the model with
  the next result of a tool. One with a skill begins an answer of its own after this one. `Snapshot.Waiting`
  has it until `command_lifecycle`, a line of the stream, says that it was read; only then it becomes an
  item, at that place, and is saved. Between two answers that follow each other the turn stays `working`,
  so nothing else of Pegasus writes to the process there. An earlier Claude Code tells nothing of its queue:
  then the message counts as read when the answer ends. At most ten wait.
- To take a message back, or before an answer is stopped, Pegasus withdraws it (`cancel_async_message`):
  after an interruption alone Claude Code would answer what is left in its queue. What an ended answer, or an
  ended process, did not read is marked as returned, and the window puts it back in the field. "Send now"
  withdraws the message and sends it again with the priority `now`, which ends the step for that message
  alone. The command it was at is `interrupted`: its call is over, what runs on the server is not, and the
  agent is told to look. A request for approval is withdrawn with its call, and the pause before the next
  request counts as for any other. A message never approves. None of this is documented (seen in 2.1.358).
- `--tools ""`, `--strict-mcp-config` with the relay alone and `--allowedTools mcp__pegasus` leave the
  agent nothing but the tools of Pegasus. Hooks are off, as they are commands on this computer. The
  folder it runs in is an empty one of Pegasus. Because these switches belong to another program, the
  first line of the stream is checked: a tool that is not of Pegasus ends the process before anything it
  says counts (`foreign_tool`).
- A message can begin with a skill of the user (`/name`). `Conversations.Skills` asks a short-lived
  `claude` for the commands, without a model, and leaves out the built-in ones, which are about its own
  terminal. Claude Code reads a command only in a message that begins with a listed skill
  (`client_composed`), so `/var is full` and `/clear` are plain text. A skill is instructions and gives no
  tool: `disableSkillShellExecution` keeps its `!` lines from running on this computer, and
  `CLAUDE_CODE_DISABLE_ATTACHMENTS` keeps `@path`, in a skill or in the name of a directory on a server,
  from sending a file of this computer to the model. A skill with `context: fork` runs apart, and its calls show like any other.
- `read_skill_file` reads the other files of a skill, as Claude Code sends the `SKILL.md` alone. It asks
  for no approval and reads only skills that the user chose in this chat, so what a server prints cannot
  talk the agent into reading others. A skill of the user gives its own folder, and one of a plugin that
  whole plugin, whose skills share files. Links are followed before the path is compared. Keys, password
  files and `.git` are refused as for attachments. Claude Code tells where the plugins are in the first
  line of its stream. Nothing of a skill runs on this computer, and `upload_file` keeps `~/.claude` off
  limits: the agent writes a script it read to the server with `edit_file`, under its usual approval.
- A call can wait for an approval without a limit, so the environment raises the timeouts of Claude Code
  (`MCP_TOOL_TIMEOUT`, `CLAUDE_CODE_MCP_TOOL_IDLE_TIMEOUT`, `CLAUDE_CODE_MCP_AUTO_BACKGROUND_MS`).
- Each message carries the host and the directory of the chosen tab, in a block before the text and as
  JSON: a server names its directories as it likes. `ChatService` checks again that agents may use the
  host. The block holds no session ID: `open_session` gives the agent the tab of the user. For a host
  with more than one, `Conversations` tells which was chosen for as long as the answer lasts, so the user
  can look at another tab before the agent opens its session.
- To stop an answer Pegasus asks Claude Code to interrupt it, sends SIGINT after 5 seconds and SIGKILL to
  the process group 3 seconds later. A process that has to end gets SIGTERM, and SIGKILL after 2 seconds.
  "Stop agent" stops the answer too, and no message is sent while the agent is stopped.
- Every change has a revision that grows by one. The frontend puts events in order with it, and reads the
  chat again when one is missing.
- SQLite keeps the messages, the commands with how they ended, and the names of transferred files, in
  plain text and never what a command printed. It does not keep why an answer failed. Claude Code has a
  copy of its own, which it goes on with (`--resume`) and which Pegasus does not delete; the question
  before a deletion says so. Nothing of the chat is logged.
- What the agent writes is untrusted. Its Markdown becomes text nodes: no HTML, no images and no
  `v-html`. A link shows its address, and only a click opens it, in the browser and for `http` and `https`
  alone.
- The composer can switch the host of the chosen tab between auto mode and asking. It writes the policy
  of the host, so it counts for every agent there and shows in its settings. Auto mode asks first, with
  its risks. Going back takes the level from before, which the window remembers, or else the allowlist.
- The composer also chooses the model and the effort. Claude Code lists them itself: `claudecode.Client.Models`
  asks a short-lived `claude` over the control requests of its stream (`initialize`, `get_settings`), which
  needs no sign-in and sends no message. Pegasus names no model of its own, so a new one shows up with a
  new Claude Code. "Default" passes nothing, so the settings of Claude Code on this computer count.
- A choice counts for every chat from the next message on, and local storage of the window keeps it. Claude
  Code takes both at its start (`--model`, `--effort`), so `Conversations` ends an idle process that has
  other ones and goes on with `--resume`. `CLAUDE_CODE_EFFORT_LEVEL` outranks `--effort`, so a chosen effort
  is set there too. An account that may not use the model gets `model_unavailable`, not another model.
  With several agents, `Team` gives the choice of the last message to all of them, as one can be woken by
  another before the user writes to it. An agent with an engine of its own keeps that one.
- The chat never approves. Its card brings the tab to the front, and the focus stays on the card, so an
  Enter meant for the chat reaches neither the terminal nor a button that approves.
- The draft is in a store and outlives the panel. It is cleared only once the message was accepted.
- The ring beside "Send" shows how much of the context is used. After each answer Pegasus asks Claude
  Code (`get_context_usage`), which knows where it compacts the chat: the window of the model in its
  `result` can be larger. Between those answers the usage of each message moves the ring. An earlier
  chat has none until its next answer, as SQLite does not keep it, and neither has a Claude Code that
  does not know the request.

- A message can carry images, PDFs and text files. The user chooses, pastes or drops them, and the
  interface never names a path: it gets an ID, and `attachment.Shelf` holds the content as it was when
  it was attached. A file whose name or content is that of a key or a password file is refused. The
  limits are 10 files and 60 MB for a message, 20 MB for an image or a PDF and 256 KB for a text.
- The files go to the model as blocks between the place and the text, after a list of their names and
  local paths, so the agent can ask for an `upload_file` of one. This works with
  `CLAUDE_CODE_DISABLE_ATTACHMENTS`, which is about `@path` alone (seen in 2.1.358). SQLite keeps the
  ID, name, kind and size of each file and never its content; the window shows a sent image until it
  closes. Claude Code keeps a copy in its own chat, and one of each image in its temporary folder.
- WebKitGTK gives a paste no files (seen in 2.52). An image is read with `navigator.clipboard.read` while
  the paste is handled, and for files copied in a file manager the backend reads the paths from the
  clipboard itself. A drop comes from the native window, on the element with `data-file-drop-target`.

What is left: an agent that has a tab of a host stays in
it when another tab of that host is chosen later in the same chat. The tests use a stand-in for
`claude` that plays recorded streams, so a new version of Claude Code can change the stream unnoticed.

### Several agents in the chat

An experiment, off until the user turns it on in Settings > Agents. `chat.Team` holds up to four
agents, each a `Conversations` of its own with its process, its chat and its terminals. With one agent
the process hears nothing of others: it gets neither the prompt nor the two tools below.

- Each agent has a private socket (`agent-N.sock` beside the one of Pegasus), which the relay gets as its
  one argument. Whoever comes through that door is that agent: no tool takes a sender, so none can write
  in the name of another. The only agent of a chat has one too, for `read_skill_file`.
  `mcp.Server.ServeDoor` adds the tools of the door, such as `list_agents`, `message_agent` and `open_agent`, and begins the client ID with `agent-N`, so the audit log shows which
  one ran a command. `internal/mcp` knows doors and not what is behind them.
- An agent opens others with `open_agent` and gives them work, without asking, as Orca's orchestration
  does. Four in all is the limit, an agent that was opened by another opens none (its door has no such
  tool), and the user can keep opening to themselves in Settings. The agent in front stays there.
- `open_agent` takes a model and an effort among those Claude Code lists, which `list_agents` shows. The
  new agent then has an engine of its own (`seat.own`), and a choice in its chat counts for it alone.
  Without one it follows the user. The card in the chat (`opened_agent`) keeps the engine.
- A call of an agent never takes `Team.serial`: closing an agent holds that and waits for the calls of its
  door, so it would wait for itself. Opening therefore needs `mu` alone, and starts no process.
- Only the user closes agents. `Team.closed` keeps the chat, number and engine of each until the number is
  given away, which happens last. A message to such an agent is refused, the chat says "Not delivered", and
  `ReopenAgent` brings it back.
- Chats that worked together come back together from Earlier chats. `Repository.Link` notes a pair once one
  read a letter of the other, in `chat_team_members`. A chat can be in several teams, as the user can begin a
  new chat with one agent and leave the others, and comes back with its last one. Migration 0140 found the
  teams of earlier chats by letters with the same text in two chats, so some can be incomplete.
- `Team.Open` swaps the open agents for those of the chat, or only adds who is missing when one of them is
  open. It fails with `ErrAgentsWorking` when that ends work, and `OpenInstead` is what the user confirms.
  Nothing starts until they write, and who came back has no tab until they choose one.
- A message begins a turn of an agent that is free, and otherwise
  waits for the end of its turn. What an agent says last in a turn goes by itself to the one that asked.
- A message comes as JSON in a block that says it is not of the user. It approves nothing: the policy of
  the host and the approvals count for each agent as for one.
- After 20 messages between agents without a word of the user they are paused, as each turn spends the
  plan. An agent the user stopped is not woken by the others, and "Stop agent" ends all and drops
  what is on its way. Two agents that wait for each other are told so instead of waiting.
- `NoteChatTab` has the agent, and each of a host's tabs goes to one agent: the next gets a session of
  its own, so two never type in the same terminal.
- Every change names its agent and counts the revisions of that agent. The frontend follows the one in
  front and reads the chat of another when the user goes there. The messages between agents are kept
  with the chat, as lines of the kinds `to_agent` and `from_agent`.

- The agents that are open come back when Pegasus starts, also after a crash: `Team.noteAgents` has every
  change saved in `chat_open_agents` (`chat.Reopening`), with their chats, numbers, engines, who waits for
  whom and the messages that did not arrive. `SetReopensChat` turns it off.
- Coming back starts nothing. An agent that was in the middle of a turn is `cut_off`, and it rests, as does
  one with messages left, until `Team.LetGoOn` or a message of the user to it. Its next turn begins with a
  notice to look at how far it got before it repeats anything. The others can write to it meanwhile, and
  those messages are held.
- The tab chosen for an agent, and whether the chat is on screen, are kept by the frontend
  (`agentPlacesStorage`), as the tabs are. When that tab
  does not come back the agent has none until the user chooses, rather than the one in front.

What is left: the terminals agents opened, requests that waited for an approval, and what was typed and not
sent do not come back.
Two agents that open a session on the same host at once: the second is refused and has to try again.

### When an agent finishes

The user can close the chat or look elsewhere while an agent works, and hears of the end.

- `chat.Team.OnOutcome` tells when what the user asked is done, with what the agent asked others for it:
  not at the end of a turn that waits for another agent, nor for work that only another agent asked for.
  An answer that ended early and the pause after 20 messages are told too. What the user stopped is not.
- `app.ChatOutcomeService` passes it on from a goroutine of its own. While the window has the focus, or
  when the user turned the notifications off, the window tells. Otherwise the desktop does, with the name
  of the host and nothing of the chat, and a click on that notification (`DesktopNotifier.NotifyOpening`)
  raises the window with the chat of that agent.
- `useChatOutcomeStore` keeps what nobody looked at, which marks the "Panels" menu and the list of
  agents. An open chat with that agent in front counts as seen. The toast is for a closed chat alone.

### Dictation

The user can speak to the agent of the chat instead of typing (issue #92). Nothing they say leaves the
computer, and nothing is sent that they did not see as text.

- There are two engines, programs of their own that are built from pinned commits: `whisper-cli` of
  whisper.cpp (`build/linux/whisper`), and `phrase-writer`, a small program of ours on top of transcribe.cpp
  (`build/linux/transcribe`). Both are in the package. Each phrase is a process, which loads the model
  again: that is in the times below. In return no memory is held between phrases, and a crash of a
  graphics driver stays out of Pegasus.
- `speechmodel.Catalog` lists the models, and each names its engine. Another model of a known engine is
  another entry there. `dictation.Engines` finds the engine, and `dictation.Traits` tells what sets them
  apart. Each model has a URL pinned to a commit, a size and a SHA-256. A file with another digest is
  deleted and never run. Models whose engine did not come with the build are not offered.
- Whisper large-v3-turbo takes the names of the hosts as vocabulary and needs a graphics card. Cohere
  Transcribe 2.0 nano takes no vocabulary and runs on the processor in 0.5 to 1 second for a phrase.
  With ten recorded phrases about servers the first one had seven right. So did the second one with
  `inWriting`, which was written after hearing those phrases, and four without it.
- `inWriting` spells what was said as it is typed: `slash var slash log` is `/var/log`, `Prod 01` is
  `prod-01` when a host has that name, and `tail menos f` is `tail -f`. It only changes names that are
  known, paths below a folder that every Linux has, and options behind a known command.
- A download goes on after the settings close, and from where it ended after an error or a restart. When it
  is done, `speechmodel.Library` times one phrase of a sample that comes with the engine, so the seconds in
  the settings are those of this computer.
- The recording goes from `parec` or `arecord` through memory to the engine, 2 minutes at most, and never
  to a file or a log. The names of the saved hosts go to the engine only.
- While the user speaks, the interface asks for the text so far again and again (`Dictation.SoFar`), and
  each answer is a run of the same engine. For Whisper that is about 1.1 seconds for a beginning and 1.6
  after that, measured with an Intel Iris Xe. Sound older than 14 seconds is settled at a pause and not
  written again, so the time does not grow with the speech. One run at a time uses the computer, and
  Finish ends it. Where a model needs a graphics card and there is none, or a phrase takes more than 5
  seconds, the text only comes at the end.
- The words form in the message itself. When the user finishes, the text so far is in the field at once
  and the field is theirs. The final text takes its place there, unless they changed that part or sent the
  message. For Whisper it is the whole recording written once more. For Cohere a draft is as good as a
  final text (`Traits.IsDraftFinal`), so only what the draft has not heard is written. Whoever sends
  while speaking sends everything they said: the message waits for the final text.
- The language is always the one the user chose, out of those of the model. Whisper guesses wrong on
  short phrases.
- The text joins the draft and is never sent by itself. Words with a digit are listed below it, because a
  wrong port or address does harm. The rules for commands stay as they are: the agent asks as for typed text.

### Terminals side by side

Up to 4 tabs show at once. This is all in the frontend: the backend has one session per tab as before.

- A split is a tree of two parts each (`types/tabs/split.ts`), and `splitLayout.ts` has all its geometry as
  pure functions. `useTabStore` holds the trees, because it has to know them when a tab goes away.
  `useSplitStore` says what is on screen and is the only one that changes them for the user.
- There is still one tab in front, the one with the keyboard. The files, Docker, the chat, the bar of the
  session and the tab an agent shares follow it. A terminal that the user goes into becomes that tab.
- Only the user changes a split. A tab that the agent opens stays out of it, and a tab that the backend ends
  gives its place to the others but its keyboard to none (issue #12).
- A request of the agent can be answered in any terminal on screen. Its buttons wait again whenever the split
  moves them, as they do when they appear (issue #15).

### The order and the names of the tabs

Also in the frontend alone. The agent neither moves nor renames a tab.

- `useTabStore.order` has the keys of all tabs, terminals and views, in the order of the list. `tabs` itself
  is never sorted: the terminals are drawn from it, and moving their elements in the page would lose what was
  scrolled back and the focus.
- `useTabListStore` makes the list out of that order, with a split as one entry, and is the only one that
  moves entries. `tabOrder.ts` has the arithmetic as pure functions.
- There is one drag (`useTabDragStore`) and the place under the pointer decides what it does: `useListLanding`
  answers over the list, `TabDropZone` over a terminal.
- A name belongs to the tab, as `customName`, and survives a new session in it. Requests, the audit log and
  the bar at the bottom use the server's own name, so a renamed tab cannot make one server pass for another.
- Names and the order of the terminals come back with the tabs of the last time. Views do not come back.
- A pane keeps its element and its place in the DOM, so a terminal keeps its scrollback when it moves. One
  that is hidden keeps its size, or its programs would draw again each time it shows.
- While the user chooses what opens in a new pane, it has the identifier `newPaneId` in the tree on screen
  and is in no stored one. A host that connects for it asks for its password over that pane alone. The
  other terminals go on showing their output then, and take no input.
- One terminal shows at a time while an open file needs the height, while the user enlarged it and while the
  workspace is narrower than 520 pixels.

### Reconnecting by itself

The frontend decides when to connect again, and the backend how: `ReconnectService` opens a session in
place of a lost one.

- `useAutoReconnect` looks after every tab of the user whose session ended with `connection_lost`. An
  exit, a Disconnect, the tabs of agents and the programs of a container are left alone.
- It tries at once, after 2, 5, 10 and 20 seconds and then every 30, for 30 minutes. It starts over when
  the network comes back or the computer wakes up. Without a network it still looks every 30 seconds,
  because the system can be wrong about that, and the 30 minutes do not count.
- The tabs of a server wait together and log in one after the other. A refused login, a changed host key
  or a missing password ends the tries for every tab with that login, so that a server never gets the same
  wrong password twice.
- `ReconnectHost` bothers nobody: a credential that only the user has fails with `reconnect.credential_needed`.
  The strip under the terminal then asks for it. What is typed there goes to the service, for the tabs with
  that login, and is never state. `AskAndReconnectHost` may ask, because the user pressed a button.
- The new session is registered with `Origin.Replaces`, so the window makes no tab of its own for it. It
  starts in the directory that the last prompt told, and is private when the lost one was.
- The tab keeps its identifier and its xterm.js terminal: `SessionPanel` stays keyed by the session that the
  terminal was first drawn for, and the rest of the panel starts again. `resumeTerminal` takes back what a
  program had switched on and writes the note between the two sessions.
- Keys typed while there is no session go nowhere.
- `forward.Runner` remembers the forwards that the end of a session interrupted, and starts them again with
  the one that replaces it.

### The tabs of the last time

The tabs that were open come back when Pegasus starts. The frontend keeps them, at every change, so that
they come back after a crash too: there is no moment of closing to rely on.

- What is kept is where each tab connects, its name, its folder, whether the user keeps it from the agent, the splits
  and the tab in front (`services/lasttabs/lastTabsStorage.ts`). It has no secret and no text of a terminal.
- A tab that came back is a `SessionTab` with `waiting`, without a session. It connects in its own place
  through `useReconnect`, like a tab that lost its connection, so it keeps its place in a split.
- Only what is on screen connects by itself, and only once. The agent never connects a waiting tab, and the
  tabs it had opened do not come back.
- `OpenLastTab` starts the shell in the folder and keeps the session private from its first moment: to set
  it later would leave a time in which an agent could claim it.
- A question for a password carries the tab it is for, and is asked inside that tab. It takes the keyboard
  only when the user goes there, so the terminal beside it goes on.

### The files of a server

The sidebar shows the files of the server of the tab in front, and an editor over the terminal opens
them. `internal/files` works on the live SSH connection of the session, over one SFTP channel of its own
(`internal/sftpchannel`). It opens no login, asks for no credential and uses sudo only where the user chose that: see below. Only the user
reaches it: there is no tool for it, and no agent sees which files are open. A text goes to no log, no
audit and no database.

- A version of a file is its size and a SHA-256 of its content. `Browser.Save` reads the file again and
  writes nothing when it is not the version that was opened, and once more right before the new text is put
  in place. A change in the instant after that is not noticed. The same text with a new time is no change,
  and a file that already has the text to save counts as saved, as after a save whose answer was lost.
- A save writes a private file beside the target, gives it the owner and the mode of the target and renames
  it over that with `posix-rename@openssh.com`. A link stays, and the file it leads to is replaced. Where
  that cannot be done, because the folder is closed to the user, the owner cannot be kept or the server has
  no such rename, the text is written into the file itself. If that stops midway, the user reads that the
  file may have a part of the text. The editor keeps the text in every case.
- A replaced file is a new one: another hard link to the old one keeps the old text, and access lists and
  extended attributes are lost. SFTP does not tell that there are any.
- Only a regular file of up to 2 MB, in UTF-8 and without a NUL byte, opens as text. The byte order mark, the
  line ends and a missing last line end stay as they are. In a text that mixes line ends the editor shows
  each `\r` as a character.
- The server chooses the names. What cannot be a name is left out and counted. The rest goes to the frontend
  as it is and back again in every path, and `shownText` replaces what cannot be seen, or turns the direction
  of the text, only where it is shown. A folder lists 20,000 entries at most and says when it has more. The
  tree draws the lines in sight alone.
- Deleting a folder removes its links and never follows them. Without the second yes of the user only an
  empty folder goes.
- "Go to its folder in the terminal" types a `cd` through `Service.EnterAtPrompt`, which refuses unless the
  shell waits at an empty prompt of the user: not while the agent has the terminal, a command runs or a line
  was begun, and not without shell integration. The command is then copied instead.
- Uploads and downloads are copies of `internal/transfer`, three at once, that end after a minute without a
  byte. The paths of this computer stay in the backend, which copies only what its own dialog returned. An
  upload never replaces a file unless the user said so for the names that were taken when they were asked,
  and never a link. The new file gets the owner and the group of the one it replaces, and where the login
  cannot give them nothing is replaced: a service that owns the file would be locked out. This holds for the
  uploads of an agent too. The dialog of the system asks before a download replaces a file.
- The open files belong to the tab and not to the session, so a text that is not saved survives a lost
  connection. Closing the file, the tab or the window, and the restart of an update, ask or refuse while there
  is one, and a tab that the agent closes stays. They are kept in memory alone: a crash loses them.
- `files.Root` opens, saves and creates as root, and `sftpchannel.Sessions.OpenAsRoot` gets it there: it starts
  the `sftp-server` of the host with sudo in an SSH channel of its own. There is no terminal in it that
  could be read, and nothing goes through the shell of the user's tab. A changed `PATH` of the account can
  still put another program called sudo in its place, as it can for a user who types the password.
  Each call has its own sudo with `-k`, which neither uses a ticket nor leaves one for the agent.
- The first call has nothing typed: it uses the saved password of the host, or `sudo -n` without one. Only
  when sudo wants another does the editor ask. A password is sent once per click, so a typing mistake does not lock the account.
  The text goes only after the started program wrote a random mark, so no password can land in a file.
- A file of root is written into, not replaced, so owner, mode, access list and SELinux label stay. The
  exception is sudoers: its text goes through `visudo -c` first and then replaces the file in one step,
  because a broken one or half of one leaves the server without sudo.
- A file that sudo read is not read again by itself. A new file in a folder that is closed to the user is
  only a text in the editor until its first save. Renaming, deleting and uploading have no way through sudo,
  so that a wrong click deletes nothing of the system.
- CodeMirror 6 is behind `EditorKit` and loads with the first file, and the colours of a language with the
  first text in it.

Left for later: downloading a folder, dragging files into the tree, moving an entry to another folder,
showing and changing modes and owners, a search in all files, and noticing a change on the server before the
user saves or opens the file again.

### Ports of a server in the browser

The port of a container is a link, and "Ports" in the bar under the terminal lists what listens on the
server. A click opens the port on this computer and the browser on it. Nothing is saved: a tunnel that
should come back with each session is a forward in the settings of the host.

- `serverports` uses the runner of `forward`, one of its own, and listens on `127.0.0.1` alone. Nothing of
  it is reachable through MCP.
- The port has the same number here when that is free on `127.0.0.1` and on `::1`, where a browser asks
  for `localhost` too, or else the next free one. Below 1024 it is 8000 more, as Linux keeps those.
- It is asked what it speaks before it opens: HTTP, then HTTPS. The browser opens for these two. Any other
  port keeps its tunnel, and the window shows the address. One that does not answer is not opened.
- It goes over the oldest live session to the server, moves to another when that one ends, and closes with
  the last one. So it belongs to address, port and user, as the Docker panel does, and not to a tab.
- `ss` lists the ports, or `netstat` where BusyBox is all there is. Both name only the programs of the user
  that is logged in. Names of containers come from `docker ps`, and the list does without them when Docker
  does not answer.

### What an update of Pegasus guarantees

`internal/update` replaces an installed release by the latest final one. Nothing of an agent reaches
it, and it never takes the focus: a notice in the corner and the row in the sidebar tell of it. The
notice can be put off until Pegasus opens again.

- Only a build with a version (`-X main.version`, from `PEGASUS_VERSION`) that runs from
  `/usr/bin/pegasus` looks for updates: ten seconds after the start and once a day, unless the user
  turned that off. A choice that cannot be read counts as off. An automatic check that fails is logged
  and repeated an hour later. The request holds no data of the user.
- A release is used only when its tag is exactly `vX.Y.Z` and it has the file
  `pegasus_X.Y.Z_amd64.deb`, at the one address that such a file has, with a size and a SHA-256
  digest. Redirects stay on `https` and on the hosts of GitHub.
- The package goes to `~/.cache/pegasus/updates`, which only the user can read, and is read and checked
  again right before `pkexec` runs `apt-get`. The digest and the package come from the same GitHub
  account, so this finds a damaged or replaced file and not a compromised account. A program that
  already runs as the user could swap the file while the password question is open.
- The system asks for the administrator password, never Pegasus. `apt-get` prints to a file and has a
  session of its own, so it finishes even if Pegasus quits: `Updater.Close` waits two seconds at most.
- The running process stays the old version until the restart, which ends no more sessions than the user
  was told. `app.Run` gives up the claim to be the only Pegasus, and only then replaces the process.

### Closing the window and the system tray

Closing the window hides it (issue #41). The webview lives on, and with it the terminals and their output,
so nothing has to be put back when the window returns.

- `WindowCloseGuard` decides. The window hides only when the user did not turn that off and the desktop
  shows tray icons at that moment: `systemtray.Desktop` asks the StatusNotifier watcher at each closing,
  with a limit of one second. Without an icon a hidden window could be lost, so closing it then quits, and
  asks first when that ends sessions or loses unsaved files.
- **Quit Pegasus** in the menu asks the same question, in the window. A second launch shows a hidden window.
- The menu stops the agent at once, as the button does. Allowing it again asks in the window: the desktop
  draws the menu, so nothing in it can ask twice.
- The icon and the menu tell counts and states only. No name of a host, no command and no path reaches
  the desktop through them.
- `trayPanel` holds what the icon shows and does, without Wails. `wailsTrayIcon` draws it, on the main
  thread. It exists only with a session bus, because Wails ends the application when it changes an icon
  that has none.
- The images are the `.png` in `internal/app/trayicons`, each drawn from the `.svg` beside it.

### Settings and keyboard shortcuts

The settings lie over the terminal like the host editor, and nothing in them has to be saved: a change
counts at once.

- What only the window needs is kept in the local storage of the webview, as the font size already was:
  the shortcuts and the cursor. What the backend acts on is kept in SQLite: the notices of approvals
  (`approval.NoticeSetting`) and the check for updates. A notice setting that cannot be read counts as on.
- `useShortcutStore` is the one place that knows which keys do what. The window, the terminal and the
  editor each ask it at a key press and carry out only their own actions, so keys do one thing: giving
  them to an action takes them from the one that had them.
- Only what differs from the defaults is kept, so a new default reaches whoever did not change that action.
- Ctrl+C and Ctrl+V cannot be chosen, because they belong to the programs in the terminal, nor can a key
  that is needed to type. Other keys that a shell uses can be chosen after a warning.

### Errors and events that cross to the frontend

- A service returns `*app.CodedError{Code, Detail, Params}` for a failure the user must understand.
  `Code` is `<feature>.<code>`, and the feature that owns it translates it as
  `<feature>.errors.<code>` in its own locale file, with `Params` as placeholders. The frontend reads
  the failure with `readCallFailure` and explains it with `useFailureText`, wherever it is shown.
- A code travels through services that do not know it. Services build their error with
  `codeError(err, fallback)`, which first looks along the chain of `err` for a code. A core error
  carries one by implementing two methods, without importing `internal/app`:

  ```go
  FailureCode() string              // "hostkeys.changed"
  FailureParams() map[string]string // {"known": "SHA256:...", "presented": "SHA256:..."}, or nil
  ```

  So #7 returns such an error from its `HostKeyVerifier`, adds `locales/en/hostkeys.json`, and
  changes neither the terminal service nor the terminal's messages. The same holds for a
  `CredentialSource`. Codes and params never contain a secret.
- Wails runs calls concurrently and delivers events in order. Calls that must keep their order go
  through `createCoalescedSender`.
- Terminal output is paced: a session emits only as many bytes as the frontend granted with
  `GrantOutputCredit`, starting from zero. This keeps Ctrl+C responsive and means no output is lost
  before a terminal is on screen, including one the backend opened by itself.
- The Wails logger stays at info level. At debug it prints the arguments of every call, and one of
  them is a password.

## Consequences

- Most issues add files and at most one line per shared list. Two that add a line at the same place
  still conflict in git, and keeping both lines resolves it.
- Retrying a credential opens a new connection instead of continuing the handshake. It costs a round
  trip and lets a source change the kind of credential or ask the user without a handshake timeout.
- A credential is requested before the host key is checked, so a prompt for a password can appear
  before the prompt about the key. The password is still only sent after the key is accepted.
- A session waits when nobody grants credit. A consumer that needs output without a terminal on
  screen has to grant credit itself.
