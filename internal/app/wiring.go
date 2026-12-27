package app

import (
	"net"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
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
}

// composeDependencies builds the core objects, in dependency order.
func composeDependencies(wails *application.App) dependencies {
	var deps dependencies
	deps.terminalRelay = newTerminalRelay(wailsTerminalEvents{emit: wails.Event.Emit})
	database := sqlitedb.New(sqlitedb.DefaultPath(),
		host.Migrations(),
	)
	deps.hosts = host.NewRepository(database)
	deps.sessions = session.NewService(newSSHDialer(ssh.AcceptAnyHostKey{}), deps.terminalRelay)
	return deps
}

// boundServices lists every service the frontend can call.
func boundServices(deps dependencies) []application.Service {
	return []application.Service{
		application.NewService(NewTerminalService(deps.sessions, deps.terminalRelay)),
		application.NewService(NewHostService(deps.hosts)),
	}
}

// registerEvents declares every event the backend emits, which types them in
// the generated bindings. Wails panics on a repeated name, so it runs once.
func registerEvents() {
	application.RegisterEvent[TerminalOutput]("terminal:output")
	application.RegisterEvent[TerminalEnded]("terminal:ended")
}

func newSSHDialer(verifier ssh.HostKeyVerifier) *ssh.Dialer {
	return ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, verifier)
}
