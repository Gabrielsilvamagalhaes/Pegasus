package approval_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeControlledTerminals has terminals that the test gives to the user.
type FakeControlledTerminals struct {
	taken    []session.ControlState
	listener func(session.ControlState)
	// onList runs while the terminals are listed.
	onList func()
}

func (f *FakeControlledTerminals) Controls() []session.ControlState {
	if f.onList != nil {
		f.onList()
	}
	return f.taken
}

func (f *FakeControlledTerminals) OnControlChanged(listener func(session.ControlState)) {
	f.listener = listener
}

// change gives the terminal "a" to controller.
func (f *FakeControlledTerminals) change(controller session.Controller) {
	state := session.ControlState{SessionID: "a", Controller: controller}
	f.taken = []session.ControlState{state}
	f.listener(state)
}

func TestTakingTheTerminalWithdrawsItsRequestWithoutAPause(t *testing.T) {
	d, terminals := newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	mine, other := d.ask(t.Context(), command("a", "make")), d.ask(t.Context(), command("b", "make"))
	receive(t, d.asked)
	receive(t, d.asked)
	terminals.change(session.ControllerUser)
	expect(t, receive(t, mine), approval.Withdrawn, nil)
	receive(t, d.settled)
	if pending := d.Pending(); len(pending) != 1 || pending[0].SessionID != "b" || len(other) != 0 {
		t.Errorf("pending %+v, want the one of the other terminal", pending)
	}
	terminals.change(session.ControllerAgent)
	d.ask(t.Context(), command("a", "make"))
	receive(t, d.asked)
}

// The terminal can change hands for the better, or in ways that are no takeover.
func TestOnlyATakeoverWithdraws(t *testing.T) {
	d, terminals := newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	waiting := d.ask(t.Context(), command("a", "make"))
	receive(t, d.asked)
	terminals.change(session.ControllerAgent)
	if len(d.Pending()) != 1 || len(waiting) != 0 {
		t.Error("the request was withdrawn although the agent has the terminal")
	}
}

// A list that was read meanwhile holds the request, so its end is told all the
// same.
func TestNothingIsAskedInATerminalOfTheUser(t *testing.T) {
	d, terminals := newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	terminals.change(session.ControllerUser)
	listed := []approval.Pending{}
	terminals.onList = func() { listed = append(listed, d.Pending()...) }
	expect(t, receive(t, d.ask(t.Context(), command("a", "make"))), approval.Withdrawn, nil)
	if len(d.asked) != 0 || len(d.Pending()) != 0 || len(listed) != 1 {
		t.Fatalf("%d asked, %d pending, listed %+v; want it listed once and never asked", len(d.asked), len(d.Pending()), listed)
	}
	if settled := receive(t, d.settled); settled != listed[0].ID {
		t.Errorf("settled %q, want %q", settled, listed[0].ID)
	}
}

// The user has the terminal, and their approval gives it back. Only without an agent in
// the session is there nothing left to answer.
func TestARequestThatReturnsTheTerminalStaysWhileTheUserTypes(t *testing.T) {
	d, terminals := newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	terminals.change(session.ControllerUser)
	request := command("a", "make")
	request.ReturnsTerminal = true
	waiting := d.ask(t.Context(), request)
	receive(t, d.asked)
	terminals.change(session.ControllerUser)
	if len(d.Pending()) != 1 || len(waiting) != 0 {
		t.Error("the request was withdrawn because the user typed")
	}
	terminals.listener(session.ControlState{SessionID: "a", Controller: session.ControllerUser, AgentGone: true})
	expect(t, receive(t, waiting), approval.Withdrawn, nil)
}
