package session

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestACallFromBeforeTheHandBackIsRefusedWhereItWouldType(t *testing.T) {
	terminal, shell := agentTerminal(phaseIdle)
	made := WithHandBacks(t.Context(), terminal.control.handBacksSoFar())
	if err := terminal.awaitPrompt(made); err != nil {
		t.Fatal(err)
	}
	press(t, terminal, "k")
	for range 2 { // the second does nothing
		if err := terminal.handBack(hasArrived); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := terminal.begin(made, "one", "rm x"); !errors.Is(err, ErrHandedBack) || shell.Typed() != "k" {
		t.Errorf("begin() error = %v and %q typed, want ErrHandedBack and only the key", err, shell.Typed())
	}
	if err := terminal.awaitPrompt(made); !errors.Is(err, ErrHandedBack) {
		t.Errorf("awaitPrompt() error = %v, want ErrHandedBack", err)
	}
	later := WithHandBacks(t.Context(), terminal.control.handBacksSoFar())
	if _, err := terminal.begin(later, "one", "ls"); err != nil {
		t.Errorf("begin() of a later call error = %v", err)
	}
}

// What the user did is kept until a call that was not cancelled brought it.
func TestAScreenIsOnlyDroppedOnceItWasRead(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	takeTurn := func(shown string) {
		t.Helper()
		press(t, terminal, "k")
		terminal.receive([]byte(shown + "\r\n"))
		if page := terminal.readTurn(t.Context()); page.TotalLines != 0 {
			t.Errorf("readTurn() = %+v while the user is in control, want nothing", page)
		}
		if err := terminal.handBack(hasArrived); err != nil {
			t.Fatal(err)
		}
	}
	takeTurn("one")
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	terminal.readTurn(cancelled)
	takeTurn("two")
	run := beginCommand(t, terminal)
	terminal.typeOutbox()
	terminal.prints("R", terminal.key)
	terminal.prints("C", run.id)
	terminal.receive([]byte("of the agent\r\n"))
	if page := terminal.readTurn(t.Context()); page.Text != "one\ntwo" {
		t.Errorf("readTurn() = %q, want both turns and nothing of the agent", page.Text)
	}
	if page := terminal.readTurn(t.Context()); page.TotalLines != 0 {
		t.Errorf("readTurn() = %q again, want it gone with the command", page.Text)
	}
}

func TestTheIDOfTheCommandIsMaskedOnTheScreenToo(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.control = newTerminalControl(func(ControlState) {})
	id := terminal.running(t)
	press(t, terminal.commandTerminal, "k")
	terminal.receive([]byte("id " + id + " key " + terminal.key + "\r\n"))
	terminal.prints("D;0", id)
	terminal.prints("A;1", terminal.key)
	if err := terminal.handBack(hasArrived); err != nil {
		t.Fatal(err)
	}
	if page := terminal.readTurn(t.Context()); strings.Contains(page.Text, id) || page.Text != "id *** key ***" {
		t.Errorf("readTurn() = %q, want the secrets of the markers masked", page.Text)
	}
}

func TestTheTerminalOfTheUserCannotBeEndedForTheAgent(t *testing.T) {
	control := newTerminalControl(func(ControlState) {})
	ended := 0
	end := func() { ended++ }
	control.take()
	if control.endForAgent(end) || ended != 0 {
		t.Error("the session ended under the user")
	}
	if err := control.giveBack(); err != nil || !control.endForAgent(end) || ended != 1 {
		t.Errorf("giveBack() error = %v and %d ends, want the agent to end it", err, ended)
	}
}
