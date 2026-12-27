package app

import (
	"net"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// This file is the composition root. A feature adds one line per list below
// and keeps everything else in its own files (docs/adr/0001).

// dependencies holds what the services share.
type dependencies struct {
	terminalRelay *terminalRelay
	sessions      *session.Service
	hosts         *host.Repository
	registry      *session.Registry
	closeGuard    *WindowCloseGuard
	agentServer   *mcp.Server
	forwards      *ForwardService
	knownHosts    *ssh.KnownHostStore
	hostKeyPrompt *hostKeyPrompt
}

// composeDependencies builds the core objects, in dependency order.
func composeDependencies(wails *application.App) dependencies {
	var deps dependencies
	deps.terminalRelay = newTerminalRelay(wailsTerminalEvents{emit: wails.Event.Emit})
	database := sqlitedb.New(sqlitedb.DefaultPath(),
		host.Migrations(),
		forward.Migrations(),
		ssh.Migrations(),
	)
	deps.hosts = host.NewRepository(database)
	deps.knownHosts = ssh.NewKnownHostStore(database)
	deps.hostKeyPrompt = newHostKeyPrompt(wailsHostKeyEvents{emit: wails.Event.Emit})
	verifier := ssh.NewTrustOnFirstUse(deps.knownHosts, deps.hostKeyPrompt)
	deps.registry = session.NewRegistry(newSSHDialer(verifier), deps.terminalRelay)
	deps.sessions = deps.registry.Sessions()
	announceSessions(deps.registry, wails.Event.Emit)
	deps.closeGuard = guardWindowClose(wails, deps.registry)
	deps.agentServer = newAgentServer(deps)
	deps.forwards = composeForwards(database, deps.registry, wails.Event.Emit)
	return deps
}

// boundServices lists every service the frontend can call.
func boundServices(deps dependencies) []application.Service {
	return []application.Service{
		application.NewService(NewTerminalService(deps.sessions, deps.terminalRelay).withRegistry(deps.registry)),
		application.NewService(deps.closeGuard),
		application.NewService(NewHostService(deps.hosts)),
		application.NewService(NewAgentBridgeService(deps.agentServer, deps.hosts, agentsocket.DefaultPath())),
		application.NewService(deps.forwards),
		application.NewService(NewClaudeCodeService(newClaudeCodeClient(), deps.agentServer)),
		application.NewService(NewHostKeyService(deps.hostKeyPrompt, deps.knownHosts)),
	}
}

// registerEvents declares every event the backend emits, which types them in
// the generated bindings. Wails panics on a repeated name, so it runs once.
func registerEvents() {
	application.RegisterEvent[TerminalOutput]("terminal:output")
	application.RegisterEvent[TerminalEnded]("terminal:ended")
	application.RegisterEvent[session.Entry]("session:opened")
	application.RegisterEvent[CloseRequested]("window:close-requested")
	application.RegisterEvent[forward.Status]("forward:changed")
	application.RegisterEvent[HostKeyQuestion]("hostkey:asked")
	application.RegisterEvent[HostKeyQuestionSettled]("hostkey:settled")
}

func newSSHDialer(verifier ssh.HostKeyVerifier) *ssh.Dialer {
	return ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, verifier)
}
