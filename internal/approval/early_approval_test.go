package approval_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// busyDesk has a request for the terminal "a", in which a program of the user runs.
func busyDesk(t *testing.T) (d *desk, terminals *FakeControlledTerminals, waiting <-chan outcome, asked approval.Pending) {
	t.Helper()
	d, terminals = newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	terminals.block(session.BlockOtherPrompt)
	request := command("a", "make")
	request.ReturnsTerminal = true
	waiting = d.ask(t.Context(), request)
	return d, terminals, waiting, receive(t, d.asked)
}

// block leaves the terminal "a" to the user, who cannot hand it back because of why.
func (f *FakeControlledTerminals) block(why session.HandBackBlock) {
	state := session.ControlState{SessionID: "a", Controller: session.ControllerUser, Blocked: why}
	f.taken = []session.ControlState{state}
	f.listener(state)
}

func TestAnEarlyApprovalCountsOnceTheTerminalIsFree(t *testing.T) {
	d, terminals, waiting, asked := busyDesk(t)
	told := []approval.Pending{}
	d.OnApproved(func(pending approval.Pending) { told = append(told, pending) })
	if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	if len(told) != 1 || told[0].ID != asked.ID || !told[0].IsApproved {
		t.Errorf("told of %+v, want the approved request", told)
	}
	if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); !errors.Is(err, approval.ErrNotPending) {
		t.Errorf("second Answer() error = %v, want ErrNotPending", err)
	}
	d.clock.advance(time.Hour) // it was answered, so it does not expire
	terminals.block(session.BlockCommandRunning)
	if len(waiting) != 0 || len(d.Pending()) != 1 {
		t.Fatal("the request ended before its terminal was free")
	}
	terminals.block(session.NotBlocked)
	expect(t, receive(t, waiting), approval.Approved, nil)
}

func TestAnEarlyApprovalCanBeTakenBack(t *testing.T) {
	d, _, waiting, asked := busyDesk(t)
	d.KeepAnswers(approval.CommandKind, &FakeStandingAnswers{})
	kept := make(chan error, 1)
	go func() { kept <- d.AnswerAlways(t.Context(), asked.ID) }()
	for limit := time.Now().Add(10 * time.Second); !d.Pending()[0].IsApproved; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatal("the request was never approved")
		}
	}
	if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Denied}); err != nil {
		t.Fatal(err)
	}
	expect(t, receive(t, waiting), approval.Denied, nil)
	if err := receive(t, kept); !errors.Is(err, approval.ErrNotRun) {
		t.Errorf("AnswerAlways() error = %v, want ErrNotRun", err)
	}
}

func TestAnApprovedRequestIsNotShownWhereTheTerminalIsFree(t *testing.T) {
	d, terminals := newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	terminals.block(session.NotBlocked)
	request := command("a", "make")
	request.ReturnsTerminal, request.IsApproved = true, true
	got := receive(t, d.ask(t.Context(), request))
	expect(t, got, approval.Approved, nil)
	if !got.decision.IsByPolicy || len(d.asked) != 0 {
		t.Errorf("decision %+v with %d asked, want it by the policy and nobody asked", got.decision, len(d.asked))
	}
}
