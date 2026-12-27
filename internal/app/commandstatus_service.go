package app

import (
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// What the notification about a silent command says. It never names the command
// or what it printed, see approval.Notifier.
const (
	waitingNoticeTitle = "Pegasus"
	waitingNoticeBody  = ": a command of the agent may be waiting for your input."
)

// watchedCommands is the part of session.AgentSessions this service uses.
type watchedCommands interface {
	WaitingCommands() []session.CommandWaiting
}

// CommandStatusService tells the frontend which commands of the agent may wait
// for input.
//
//	service := NewCommandStatusService(deps.agentSessions)
type CommandStatusService struct {
	sessions watchedCommands
}

// NewCommandStatusService returns the service over sessions.
//
//	application.NewService(NewCommandStatusService(deps.agentSessions))
func NewCommandStatusService(sessions watchedCommands) *CommandStatusService {
	return &CommandStatusService{sessions: sessions}
}

// waitingCommandSource is the part of session.AgentSessions that tells of commands
// which may wait for input.
type waitingCommandSource interface {
	OnCommandWaiting(listener func(session.CommandWaiting))
}

// announceWaitingCommands tells the frontend, and the user by a notification, of
// every command that may wait for input. They are two listeners, so that a desktop
// that hangs keeps nothing from the frontend. emit is
// (*application.EventManager).Emit, whose data is untyped.
func announceWaitingCommands(
	sessions waitingCommandSource, notifier approval.Notifier, emit func(name string, data ...any) bool,
) {
	sessions.OnCommandWaiting(func(changed session.CommandWaiting) { emit("session:command-waiting", changed) })
	sessions.OnCommandWaiting(func(changed session.CommandWaiting) {
		if changed.Notify {
			notifier.Notify(waitingNoticeTitle, changed.HostName+waitingNoticeBody)
		}
	})
}

// ListWaitingCommands returns the sessions whose command may wait for input.
// Changes arrive as "session:command-waiting" events.
//
//	waiting := service.ListWaitingCommands()
func (c *CommandStatusService) ListWaitingCommands() []session.CommandWaiting {
	return c.sessions.WaitingCommands()
}
