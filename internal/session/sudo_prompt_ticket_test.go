package session

import (
	"context"
	"errors"
	"testing"
	"time"
)

func (d *sudoDesk) awaitForgotten(t *testing.T, times int) {
	t.Helper()
	for limit := time.Now().Add(5 * time.Second); d.server.timesForgotten() != times; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("sudo forgot %d times, want %d", d.server.timesForgotten(), times)
		}
	}
}

func (d *sudoDesk) expectTicket(t *testing.T, want ticketState) {
	t.Helper()
	got := ticketUnknown
	for limit := time.Now().Add(5 * time.Second); time.Now().Before(limit); time.Sleep(time.Millisecond) {
		if got = d.ticketMoment().state; got == want {
			return
		}
	}
	t.Errorf("ticket = %d, want %d", got, want)
}

// However the command ends, and whether or not its call still waits for that.
func TestSudoForgetsAfterEveryApprovedCommand(t *testing.T) {
	for name, end := range map[string]func(*sudoDesk, context.CancelFunc){
		"it completed": func(d *sudoDesk, _ context.CancelFunc) { d.prints("D;0", d.runID()) },
		"it failed":    func(d *sudoDesk, _ context.CancelFunc) { d.prints("D;1", d.runID()) },
		"nothing told": func(d *sudoDesk, _ context.CancelFunc) { d.prints("A;1", d.key) },
		"taken over":   func(d *sudoDesk, _ context.CancelFunc) { _ = d.typeAsUser([]byte("x")); d.prints("D;130", d.runID()) },
		"cancelled":    func(d *sudoDesk, cancel context.CancelFunc) { cancel(); d.prints("D;0", d.runID()) },
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(WithApprovedSudo(t.Context(), sudoLine))
			defer cancel()
			desk := newSudoDesk(t, asIs)
			desk.run(ctx, t)
			time.Sleep(5 * time.Millisecond)
			if times := desk.server.timesForgotten(); times != 0 {
				t.Errorf("sudo forgot %d times while the command runs", times)
			}
			end(desk, cancel)
			desk.awaitForgotten(t, 1)
			desk.expectTicket(t, ticketGone)
		})
	}
}

func TestSudoForgetsNothingAfterOtherCommands(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.run(t.Context(), t)
	_ = desk.ends(t)
	desk.clearTicket(t.Context(), sudoLine)
	time.Sleep(5 * time.Millisecond)
	if times := desk.server.timesForgotten(); times != 0 {
		t.Errorf("sudo forgot %d times, want it left alone", times)
	}
}

// A command that never reached the shell left no ticket, and holds nothing up.
func TestAnApprovedCommandThatNeverRanOwesNothing(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.start(WithApprovedSudo(t.Context(), sudoLine), sudoLine)
	desk.awaitTyped(t, triggerKeys)
	desk.mutex.Lock()
	desk.commandTerminal.run.end(0, false)
	isDue := desk.isTicketDue()
	desk.mutex.Unlock()
	if isDue {
		t.Error("a command that was never sent owes a ticket")
	}
}

// Otherwise the next command could use the ticket before it is gone.
func TestTheNextCommandWaitsUntilSudoForgot(t *testing.T) {
	forgetting, forgot := make(chan struct{}), make(chan struct{})
	desk := newSudoDesk(t, func(d *sudoDesk) {
		d.server.forgetting = func() { close(forgetting); <-forgot }
	})
	desk.runApproved(t)
	desk.prints("D;0", desk.runID())
	desk.prints("A;1", desk.key)
	<-forgetting
	if _, err := desk.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrTerminalBusy) {
		t.Errorf("begin() error = %v, want ErrTerminalBusy", err)
	}
	free := make(chan error, 1)
	go func() { free <- desk.awaitPrompt(t.Context()) }()
	select {
	case err := <-free:
		t.Fatalf("awaitPrompt() = %v before sudo forgot", err)
	case <-time.After(5 * promptSettle):
	}
	close(forgot)
	if err := <-free; err != nil {
		t.Errorf("awaitPrompt() error = %v", err)
	}
}

func TestTheUserIsToldAboutATicketThatStays(t *testing.T) {
	for name, tc := range map[string]struct {
		answer string
		err    error
	}{
		"no channel": {err: errors.New("no channel"), answer: ticketMark}, "sudo failed": {answer: "sudo: cannot"},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSudoDesk(t, func(d *sudoDesk) { d.server.ticketAnswer, d.server.ticketErr = tc.answer, tc.err })
			desk.runApproved(t)
			_ = desk.ends(t)
			if told := desk.expectState(t, SudoTicketLeft); told.Notify {
				t.Error("a notification was sent, want only the tab to tell")
			}
			desk.expectTicket(t, ticketLeft)
			// Any other command of the agent has to wait for one more try.
			desk.server.mutex.Lock()
			desk.server.ticketAnswer, desk.server.ticketErr = ticketMark, nil
			desk.server.mutex.Unlock()
			desk.clearTicket(t.Context(), "ls")
			desk.expectState(t, SudoNotAsking)
		})
	}
}

// Another terminal of the user may have a ticket when the session opens.
func TestSudoForgetsBeforeTheFirstApprovedCommand(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	approved := WithApprovedSudo(t.Context(), sudoLine)
	desk.clearTicket(approved, sudoLine)
	desk.expectTicket(t, ticketGone)
	desk.clearTicket(approved, sudoLine)
	if times := desk.server.timesForgotten(); times != 1 {
		t.Errorf("sudo forgot %d times, want once", times)
	}
}

func TestNewsOfATicketFromBeforeACommandAreDropped(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	before := desk.ticketMoment()
	desk.runApproved(t)
	now := desk.ticketMoment()
	for _, old := range []ticketMoment{before, {state: now.state, run: before.run}, {state: before.state, run: now.run}} {
		desk.noteTicket(old, ticketGone)
		desk.expectTicket(t, ticketInUse)
	}
}

func TestSudoHasAShortTimeToForget(t *testing.T) {
	server := &FakeSlowServer{}
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.server = server
	if terminal.forgetTicket(t.Context()); server.limit <= 0 || server.limit > ticketLimit {
		t.Errorf("waits for %s, want at most %s", server.limit, ticketLimit)
	}
}

func TestTheEndOfTheCallOrTheSessionIsNoTicketLeft(t *testing.T) {
	ctx, cancel := context.WithCancel(WithApprovedSudo(t.Context(), sudoLine))
	desk := newSudoDesk(t, func(d *sudoDesk) { d.server.ticketErr, d.server.forgetting = context.Canceled, cancel })
	desk.clearTicket(ctx, sudoLine)
	desk.expectTicket(t, ticketUnknown)
	desk.server.forgetting = desk.close
	desk.clearTicket(WithApprovedSudo(t.Context(), sudoLine), sudoLine)
	desk.expectTicket(t, ticketUnknown)
}

// Issue #22: the user may have typed the password before they gave the terminal over,
// and a script of the agent would run as root on that.
func TestSudoForgetsWheneverTheUserHandsTheTerminalOver(t *testing.T) {
	forgetting, forgot := make(chan struct{}, 9), make(chan struct{})
	desk := newSudoDesk(t, func(d *sudoDesk) {
		d.server.forgetting = func() { forgetting <- struct{}{}; <-forgot }
	})
	for range 2 {
		desk.handBackAfterCtrlC(t)
		<-forgetting
		if _, err := desk.begin(t.Context(), "one", "sh script"); !errors.Is(err, ErrTerminalBusy) {
			t.Errorf("begin() error = %v before sudo forgot, want ErrTerminalBusy", err)
		}
		forgot <- struct{}{}
		if err := desk.awaitPrompt(t.Context()); err != nil {
			t.Errorf("awaitPrompt() error = %v", err)
		}
		desk.expectTicket(t, ticketGone)
	}
	// It was the agent's already, so nothing changed hands.
	if err := desk.commandTerminal.handBack(); err != nil || desk.owesTicket() {
		t.Errorf("handBack() error = %v, owes a ticket: %t; want nothing to do", err, desk.owesTicket())
	}
}

// The answer is about the time before: they may have used sudo since.
func TestSudoForgetsAgainWhenTheUserHadTheTerminalMeanwhile(t *testing.T) {
	forgetting, forgot := make(chan struct{}, 9), make(chan struct{})
	desk := newSudoDesk(t, func(d *sudoDesk) {
		d.server.forgetting = func() { forgetting <- struct{}{}; <-forgot }
	})
	desk.handBackAfterCtrlC(t)
	<-forgetting
	desk.handBackAfterCtrlC(t)
	forgot <- struct{}{}
	<-forgetting
	if !desk.owesTicket() {
		t.Error("the answer to the first hand-over counts for the second")
	}
	forgot <- struct{}{}
	desk.expectTicket(t, ticketGone)
}

func TestATicketOfTheUserThatStaysIsToldAndTriedAgain(t *testing.T) {
	desk := newSudoDesk(t, func(d *sudoDesk) { d.server.ticketAnswer = "sudo: cannot" })
	desk.handBackAfterCtrlC(t)
	desk.expectState(t, SudoTicketLeft)
	desk.server.mutex.Lock()
	desk.server.ticketAnswer = ticketMark
	desk.server.mutex.Unlock()
	desk.clearTicket(t.Context(), "sh script")
	desk.expectState(t, SudoNotAsking)
	desk.expectTicket(t, ticketGone)
}
