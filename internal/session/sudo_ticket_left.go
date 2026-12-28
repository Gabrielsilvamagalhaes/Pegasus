package session

import (
	"context"
	"errors"
)

// ErrSudoTicketLeft means that sudo may run something in the session without the
// password, see KeepsSudoTicket, and that the user did not approve the command knowing
// it. Nothing was typed.
var ErrSudoTicketLeft = errors.New("sudo may still be unlocked in the session")

type knownSudoTicketKey struct{}

// WithKnownSudoTicket marks ctx as the one of a call that runs only if the user
// approves it, told that sudo may be unlocked.
//
//	output, err := next(session.WithKnownSudoTicket(ctx), call)
func WithKnownSudoTicket(ctx context.Context) context.Context {
	return context.WithValue(ctx, knownSudoTicketKey{}, true)
}

// KeepsSudoTicket tells whether a script could run as root in a session of owner on a
// password that was typed before: the user handed the terminal over, or approved a
// sudo, and Pegasus could not have sudo forget it since. It waits for that and tries
// once more, for a few seconds at most. It is false for a session that takes no command,
// which RunCommand explains.
//
//	if agentSessions.KeepsSudoTicket(ctx, owner, id) { askTheUser() }
func (a *AgentSessions) KeepsSudoTicket(ctx context.Context, owner OwnerID, id ID) bool {
	_, terminal, err := a.findTerminal(ctx, owner, id)
	return err == nil && terminal.keepsTicket(ctx)
}

func (t *commandTerminal) keepsTicket(ctx context.Context) bool {
	hasTried := t.awaitTicketTry(ctx)
	if !hasTried && t.ticketMoment().state == ticketLeft {
		t.forgetTicket(ctx)
	}
	return t.ticketMoment().state == ticketLeft
}

// isSudoUnlocked tells whether what the running command reads could run as root without the
// password: the ticket lives as long as a command approved with sudo, which can also run as
// root itself, or could not be taken away (issue #21). It runs under the mutex.
func (t *commandTerminal) isSudoUnlocked() bool {
	return t.run.isApprovedSudo || t.ticket == ticketLeft
}

// awaitTicketTry returns whether followTicket had something to do.
func (t *commandTerminal) awaitTicketTry(ctx context.Context) (hasTried bool) {
	for {
		changed, _ := t.watch()
		if !t.owesTicket() {
			return hasTried
		}
		hasTried = true
		select {
		case <-changed:
		case <-t.closed:
			return hasTried
		case <-ctx.Done():
			return hasTried
		}
	}
}

// ticketRefusal is the last look, at the moment to type the command: a sudo may have
// ended since the user was asked. It runs under the mutex.
func (t *commandTerminal) ticketRefusal(ctx context.Context, command string) error {
	isKnown := ctx.Value(knownSudoTicketKey{}) != nil || isApprovedSudo(ctx, command)
	if t.ticket != ticketLeft || isKnown {
		return nil
	}
	return ErrSudoTicketLeft
}
