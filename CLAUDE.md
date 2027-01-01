# Pegasus

Desktop SSH client (Termius-style) with an MCP bridge that lets Claude Code work on a remote host without ever seeing credentials. Backend in Go + Wails v3, frontend in Vue 3 + TypeScript + xterm.js. Everything in this repo is written in English: code, UI strings, docs, commits.

## Architecture rules

- **Core** packages live in `internal/`: `ssh`, `session` (with the OSC 133 parser in `session/osc133`), `termscreen`, `policy`, `audit`, `vault`, `mcp`, `host`, `sqlitedb`, `approval`, `forward`, `transfer`, `sftpchannel`, `files`, `claudecode`, `update`, `chat`, `commandhistory`, `sshconfig`, `docker`, `database`, `mysql` (with `mysql/sqltext`), `querybook`, `monitoring`, `region`, `ipcountry`, `agentchange`, `linediff`, `systemd`, `systemtray`, `speechmodel`, `dictation`, `attachment`, `releasenotes`, `serveralert`, `serverports`, `agentsmd`, `skillfiles`. Core imports the standard library, other core packages and the one third-party lib it wraps. Wails is imported by `internal/app` alone, which wires core to the frontend.
- `policy` (the command classifier), `linediff`, `mysql/sqltext` and the OSC 133 marker parser are pure logic: values in, values out, no I/O.
- Two binaries: `cmd/pegasus` is the app and hosts the MCP server; `cmd/pegasus-mcp` is a stdio-to-Unix-socket relay with no logic of its own.
- **Secrets** (passwords, passphrases, key material) exist only in the OS keyring and in memory on their way to the SSH connection. SQLite, logs, error messages, MCP tool results and frontend state hold references to a secret, never its value.

## Code style

- Functions: 4-20 lines. Split past that.
- Files: under 500 lines. `.vue` SFCs: aim for under 200. When `<script setup>` grows, move the logic to a composable and the markup to child components.
- One thing per function, one responsibility per module (SRP). In Go, one responsibility per package. In the frontend, the component presents, the composable holds reactive logic, the service does I/O and the store holds global state.
- Specific, unique names: aim for fewer than 5 grep hits. Name the thing for what it is instead of `data`, `handler`, `Manager`, `utils`, `common`, `helpers`. Event handlers name the event: `onAddHostClick`, not `handleClick`. In Go the package is part of the name: `session.Open`, not `session.OpenSession`.
- No duplication. Repeated reactive logic becomes a composable; repeated pure logic becomes a function in its own module or package.
- Early return over nested ifs, at most 2 levels of indentation. In Go, handle the error and return so the happy path stays on the left edge. In templates, use a `computed` in place of a long `v-if`/`v-for` expression.
- Error messages carry the received value and the expected format.

### Go

- Explicit types. `any` appears only where data is truly untyped (decoding foreign JSON) and is converted to a struct at that boundary.
- Named types for identifiers and enums, typed map keys: `type HostID string`, `map[HostID]HostPolicy`, never `map[string]any`.
- Errors: `fmt.Errorf("invalid port %d: expected 1-65535", port)`. Wrap with `%w` plus what was being attempted. Conditions a caller branches on are sentinel errors (`ErrHostKeyMismatch`) checked with `errors.Is`.
- `context.Context` is the first parameter of anything that blocks or does I/O.
- Every goroutine has an owner that can stop it and waits for it to finish.

### TypeScript and Vue

- No `any`. Maps are `Record<K, V>` with typed keys, never `Record<string, any>`.
- Type `defineProps<{...}>()`, `defineEmits<{...}>()`, and the return of composables and public functions.
- Errors: ``throw new Error(`invalid port: ${port}; expected integer 1-65535`)``.

## Comments

- Keep existing comments through refactors: they carry intent and origin.
- Write the WHY, not the WHAT. No `// increment counter` above `count++`.
- Go: a doc comment on every exported identifier stating intent plus a usage example; package entry points get a runnable `ExampleXxx` in `_test.go`.
- Frontend: JSDoc on public functions, composables and stores, stating intent plus one usage example.
- Cite the issue number or commit SHA when a line exists because of a bug or an external constraint.

## Tests

- One command each. Go unit: `go test ./...`. Frontend unit: `bunx vitest run` inside `frontend/`. Integration against the Dockerized sshd: `go test -tags=integration ./...`.
- Every new function, composable or store gets a test. Every bug fix gets a regression test.
- `policy` and the OSC 133 parser use table-driven tests written before the implementation.
- External I/O (SSH, keyring, SQLite, filesystem, clock, Wails bindings, `fetch`) is replaced by a named fake that implements the project interface: `FakeSSHDialer`, `FakeSecretStore`, `FakeHostRepository`. Named fakes take the place of inline stubs and scattered `vi.fn()`.
- Components: test visible behaviour with `mount` plus interactions, not internals. Stores: `setActivePinia(createPinia())` in `beforeEach`.
- F.I.R.S.T.: fast, independent, repeatable, self-validating, written alongside the code. Unit tests reach no network, keyring or real host.

## Dependencies

- Go: inject through constructors, `NewSessionService(dialer SSHDialer, secrets SecretStore)`. The package that consumes an interface declares it. State lives in structs passed explicitly, never in package-level variables or `init()` side effects.
- Frontend: composables and functions receive the service as an argument; components receive it through `provide`/`inject` with a typed `InjectionKey`. Global instances are never imported directly.
- Third-party libs sit behind a thin project interface so they can be swapped and faked: `vault.SecretStore` over go-keyring, `ssh.Dialer` over `x/crypto/ssh`, `frontend/src/services/*` over the generated Wails bindings. Components and stores call services, never bindings.

## Structure

```
cmd/pegasus/         app entry point
cmd/pegasus-mcp/     stdio relay
internal/app/        Wails services, the only package that imports Wails
internal/<core>/     ssh, session, session/osc133, termscreen, policy, audit,
                     vault, mcp, host, sqlitedb, approval, forward, transfer, sftpchannel,
                     files, claudecode, update, chat, commandhistory,
                     sshconfig, docker, database, mysql, mysql/sqltext,
                     querybook, monitoring, region, ipcountry,
                     agentchange, linediff, systemd, systemtray, speechmodel,
                     dictation, attachment, releasenotes, serveralert, serverports,
                     agentsmd, skillfiles
test/integration/    Docker sshd tests, build tag `integration`
frontend/src/        views/, components/, composables/, stores/, services/, types/, locales/
```

- Go tests sit beside the code as `_test.go`. Frontend tests sit in `__tests__/` beside the code.
- Prefer small, focused modules to god files.
- UI text goes through vue-i18n keys in `locales/en/<feature>.json`. Components hold keys, never literal user-facing strings.

## Formatting

- Go: `gofmt` and `goimports`; lint with `golangci-lint run`.
- Frontend: Biome (`bun run check`), configured in `biome.json`: 2 spaces, single quotes, no semicolons, 100 columns. `.vue` support is experimental.
- Style is whatever the formatters produce. No debate beyond that.

## Logging

- Debug and observability logs are structured JSON. Go: `log/slog` with the JSON handler and the event name as the message, `slog.Info("session_opened", "host_id", id)`. Frontend: `console.info(JSON.stringify({ event, ...ctx }))`.
- `pegasus-mcp` logs to stderr: stdout carries the MCP JSON-RPC stream.
- Messages for the user appear in the UI as plain text through i18n, never in the console.

## Before opening a PR

All of these pass: `gofmt`/`goimports` clean, `golangci-lint run`, `go vet ./...`, `go test ./...`, `bun run check`, `bunx vitest run`, and the app builds. Merging is manual.

## Agent skills

### Issue tracker

Issues and specs live in GitHub Issues for `Gabrielsilvamagalhaes/Pegasus` (via the `gh` CLI). See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-role vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `CONTEXT.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
