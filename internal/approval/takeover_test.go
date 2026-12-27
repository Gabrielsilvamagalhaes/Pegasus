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
}

func (f *FakeControlledTerminals) Controls() []session.ControlState { return f.taken }

func (f *FakeControlledTerminals) OnControlChanged(listener func(session.ControlState)) {
	f.listener = listener
}

func (f *FakeControlledTerminals) change(id session.ID, controller session.Controller) {
	state := session.ControlState{SessionID: id, Controller: controller}
	f.taken = []session.ControlState{state}
	f.listener(state)
}

func TestTakingTheTerminalWithdrawsItsRequestWithoutAPause(t *testing.T) {
	d, terminals := newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	mine, other := d.ask(t.Context(), command("a", "make")), d.ask(t.Context(), command("b", "make"))
	receive(t, d.asked)
	receive(t, d.asked)
	terminals.change("a", session.ControllerUser)
	expect(t, receive(t, mine), approval.Withdrawn, nil)
	receive(t, d.settled)
	if pending := d.Pending(); len(pending) != 1 || pending[0].SessionID != "b" || len(other) != 0 {
		t.Errorf("pending %+v, want the one of the other terminal", pending)
	}
	terminals.change("a", session.ControllerAgent)
	d.ask(t.Context(), command("a", "make"))
	receive(t, d.asked)
}

func TestNothingIsAskedInATerminalOfTheUser(t *testing.T) {
	d, terminals := newDesk(t), &FakeControlledTerminals{}
	d.FollowControl(terminals)
	terminals.change("a", session.ControllerUser)
	expect(t, receive(t, d.ask(t.Context(), command("a", "make"))), approval.Withdrawn, nil)
	if len(d.asked) != 0 || len(d.settled) != 0 || len(d.Pending()) != 0 {
		t.Error("the user saw the request")
	}
}
