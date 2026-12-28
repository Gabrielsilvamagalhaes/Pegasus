package session

import (
	"context"
	"errors"
	"testing"
)

func (d *sudoDesk) sudoForgets(isForgetful bool) {
	d.server.mutex.Lock()
	defer d.server.mutex.Unlock()
	d.server.ticketAnswer, d.server.ticketErr = ticketMark, nil
	if !isForgetful {
		d.server.ticketAnswer = "sudo: cannot"
	}
}

// Issue #22: whoever decides about a command hears of the ticket once Pegasus tried.
func TestWhoAsksAboutTheTicketWaitsForTheTry(t *testing.T) {
	for name, isForgetful := range map[string]bool{"it worked": true, "it failed": false} {
		t.Run(name, func(t *testing.T) {
			forgetting, tried := make(chan struct{}, 9), make(chan struct{})
			desk := newSudoDesk(t, func(d *sudoDesk) {
				d.server.forgetting = func() { forgetting <- struct{}{}; <-tried }
			})
			desk.sudoForgets(isForgetful)
			desk.handBackAfterCtrlC(t)
			<-forgetting
			keeps := make(chan bool, 1)
			go func() { keeps <- desk.keepsTicket(t.Context()) }()
			close(tried)
			if got := <-keeps; got == isForgetful {
				t.Errorf("keepsTicket() = %t, want %t", got, !isForgetful)
			}
		})
	}
}

func TestTheTicketIsTriedAgainWheneverSomebodyAsks(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	if desk.keepsTicket(t.Context()) || desk.server.timesForgotten() != 0 {
		t.Error("keepsTicket() holds for a new session, or had sudo forget")
	}
	desk.sudoForgets(false)
	desk.handBackAfterCtrlC(t)
	desk.expectTicket(t, ticketLeft)
	before := desk.server.timesForgotten()
	if !desk.keepsTicket(t.Context()) || desk.server.timesForgotten() != before+1 {
		t.Errorf("tried %d times more, want one and the ticket still there", desk.server.timesForgotten()-before)
	}
	desk.sudoForgets(true)
	if desk.keepsTicket(t.Context()) {
		t.Error("keepsTicket() holds after sudo forgot")
	}
}

// The call or the session can end while sudo is being asked.
func TestWaitingForTheTicketEndsWithTheCallAndTheSession(t *testing.T) {
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	for name, ctx := range map[string]context.Context{"call": ended, "session": t.Context()} {
		t.Run(name, func(t *testing.T) {
			terminal := newPlayedTerminal(t, CommandLimits{})
			terminal.ticket = ticketOfUser // and nobody follows it
			if name == "session" {
				terminal.close()
			}
			if terminal.keepsTicket(ctx) {
				t.Error("keepsTicket() holds for a ticket that nobody tried")
			}
		})
	}
}

// A sudo can end between the question and the command.
func TestNoCommandIsTypedOnATicketTheUserWasNotToldOf(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.sudoForgets(false)
	desk.handBackAfterCtrlC(t)
	desk.expectTicket(t, ticketLeft)
	for name, ctx := range map[string]context.Context{"no mark": t.Context(), "another sudo": WithApprovedSudo(t.Context(), sudoLine)} {
		if _, err := desk.begin(ctx, "one", "sh script"); !errors.Is(err, ErrSudoTicketLeft) {
			t.Errorf("%s: begin() error = %v, want ErrSudoTicketLeft", name, err)
		}
	}
	if _, err := desk.begin(WithKnownSudoTicket(t.Context()), "one", "sh script"); err != nil {
		t.Errorf("begin() error = %v for what the user approved", err)
	}
}

func TestAnApprovedSudoNeedsNoSecondApprovalForTheTicket(t *testing.T) {
	desk := newSudoDesk(t, func(d *sudoDesk) { d.sudoForgets(false) })
	approved := WithApprovedSudo(t.Context(), sudoLine)
	desk.clearTicket(approved, sudoLine)
	desk.expectTicket(t, ticketLeft)
	if _, err := desk.begin(approved, "one", sudoLine); err != nil {
		t.Errorf("begin() error = %v, want it to run", err)
	}
}

// Issue #21: the user decides knowing whether sudo asks for the password. It can stop
// asking after that.
func TestAnApprovalEndsWhenSudoIsUnlockedMeanwhile(t *testing.T) {
	asking := newAskingTerminal(t)
	seen := asking.look(t)
	if seen.isSudoUnlocked {
		t.Error("sudo counts as unlocked for a command without it")
	}
	asking.mutex.Lock()
	asking.ticket = ticketLeft
	asking.mutex.Unlock()
	if _, err := asking.typeInput(t.Context(), "one", yes, seen); !errors.Is(err, ErrScreenChanged) {
		t.Errorf("typeInput() error = %v, want ErrScreenChanged", err)
	}
	if err := asking.types(t.Context(), yes, seen); !errors.Is(err, ErrScreenChanged) {
		t.Errorf("error = %v, want ErrScreenChanged", err)
	}
	asking.expectTyped(t, "")
	if err := asking.types(t.Context(), yes, asking.look(t)); err != nil {
		t.Errorf("error = %v for an approval that knows it", err)
	}
}
