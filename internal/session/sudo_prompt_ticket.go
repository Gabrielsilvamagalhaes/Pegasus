package session

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
)

const (
	// ticketLimit is far more than sudo takes to forget.
	ticketLimit = 5 * time.Second
	ticketMark  = "pegasus-ticket:none"
	// forgetTicketCommand makes sudo forget that the user typed the password, in
	// every terminal of the account. It needs no password. A server without sudo
	// has nothing to forget. "command -p" leaves the PATH of the user out, unless
	// that is where sudo is.
	forgetTicketCommand = `{ command -p sudo -K || command sudo -K || ! command -v sudo; } >/dev/null 2>&1 && echo "` + ticketMark + `"`
)

// ticketState is whether sudo would run something without the password, because
// the user typed it, or Pegasus did, a few minutes before. The approval of one
// command must not be good for what the next one hides, in a script for instance.
type ticketState int

const (
	// ticketUnknown is the state of a new session: another terminal may have one.
	ticketUnknown ticketState = iota
	// ticketInUse lasts from the start of an approved command until Pegasus had
	// sudo forget, or could not.
	ticketInUse
	// ticketOfUser lasts from the moment the user hands the terminal over until
	// Pegasus had sudo forget, or could not: they may have typed the password in it,
	// and that is good for nothing the agent runs (issue #22).
	ticketOfUser
	ticketGone
	// ticketLeft means that Pegasus could not have sudo forget. The user is told, and
	// asked about every command until it can, see KeepsSudoTicket.
	ticketLeft
)

// ticketMoment is what an answer about the ticket is for. It says nothing about a
// later moment.
type ticketMoment struct {
	state     ticketState
	run       *commandRun
	handBacks int
}

// followTicket has sudo forget the password after every command that the user
// approved with sudo, however it ended, and whenever they hand the terminal over,
// until ctx ends. The returned function waits
// for that. It has a goroutine of its own because the call may be over by then, and
// followSudo may wait for the keyring.
func (t *commandTerminal) followTicket(ctx context.Context) (wait func()) {
	var following sync.WaitGroup
	following.Go(func() {
		for {
			changed, _ := t.watch()
			if t.owesTicket() {
				t.forgetTicket(ctx)
			}
			select {
			case <-changed:
			case <-ctx.Done():
				return
			}
		}
	})
	return following.Wait
}

func (t *commandTerminal) owesTicket() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.isTicketDue()
}

// isTicketDue holds from the end of an approved command, or from a hand-over, until
// Pegasus tried to have sudo forget: no other command of the agent starts meanwhile.
// It runs under the mutex.
func (t *commandTerminal) isTicketDue() bool {
	return t.ticket == ticketOfUser || t.ticket == ticketInUse && t.run.sent && isClosed(t.run.ended)
}

// clearTicket is for the time before a command: one with sudo must not run on a
// ticket of another terminal, and one that could not be taken away is tried again.
// It comes before the command and not before the password, because a sudo that
// already asks keeps its next ticket in the file that this removes.
func (t *commandTerminal) clearTicket(ctx context.Context, command string) {
	t.mutex.Lock()
	state := t.ticket
	t.mutex.Unlock()
	if state == ticketLeft || state != ticketGone && isApprovedSudo(ctx, command) {
		t.forgetTicket(ctx)
	}
}

// forgetTicket says nothing when ctx or the session ended: a ticket is for one
// terminal, and nobody can look anymore.
func (t *commandTerminal) forgetTicket(ctx context.Context) {
	before := t.ticketMoment()
	limited, cancel := context.WithTimeout(ctx, ticketLimit)
	defer cancel()
	answer, err := t.server.Exec(limited, forgetTicketCommand)
	state := ticketGone
	if err != nil || !strings.Contains(answer, ticketMark) {
		state = ticketLeft
	}
	if ctx.Err() != nil || isClosed(t.closed) {
		return
	}
	if state == ticketLeft {
		slog.Warn("sudo_ticket_left", "session_id", t.session, "is_answered", err == nil)
	}
	t.noteTicket(before, state)
}

func (t *commandTerminal) ticketMoment() ticketMoment {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.currentTicket()
}

// currentTicket runs under the mutex.
func (t *commandTerminal) currentTicket() ticketMoment {
	return ticketMoment{state: t.ticket, run: t.run, handBacks: t.control.handBacksSoFar()}
}

// noteTicket drops the news when another command began meanwhile, or the user had
// the terminal and handed it over again.
func (t *commandTerminal) noteTicket(before ticketMoment, state ticketState) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.currentTicket() != before {
		return
	}
	t.ticket = state
	t.enter(t.phase) // wakes awaitPrompt and followSudo
}
