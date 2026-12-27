package session

import (
	"errors"
	"testing"
	"time"
)

// enterUnderACommand is the user entering a line while the command of the agent
// runs, and returning the terminal at once.
func enterUnderACommand(t *testing.T) *playedTerminal {
	t.Helper()
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.control = newTerminalControl(func(ControlState) {})
	id := terminal.running(t)
	press(t, terminal.commandTerminal, "line\r")
	_, _ = terminal.outcome(t)
	terminal.prints("D;0", id)
	if err := terminal.handBack(); err != nil {
		t.Fatal(err)
	}
	return terminal
}

// age makes everything noted about the line older than aheadPatience.
func (t *commandTerminal) age() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.ahead.entered = t.ahead.entered.Add(-2 * aheadPatience)
	if !t.ahead.reading.IsZero() {
		t.ahead.reading = t.ahead.reading.Add(-2 * aheadPatience)
	}
}

func TestALineTypedAheadKeepsTheTerminalBusy(t *testing.T) {
	cases := map[string]struct {
		output string
		want   error
	}{
		"the shell shows nothing yet":        {"", ErrTerminalBusy},
		"the shell does not say it reads":    {"$ ", ErrTerminalBusy},
		"the shell took the line":            {editorOn + "$ line\r\n" + editorOff, ErrTerminalBusy},
		"the line started another editor":    {editorOn + "$ python3\r\n" + editorOff + editorOn + ">>> ", ErrTerminalBusy},
		"the program before it took it":      {editorOff + editorOn + "$ ", nil},
		"nothing else than a background job": {editorOn + "$ [1] done", nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			terminal := enterUnderACommand(t)
			terminal.prints("A", terminal.key)
			for _, char := range []byte(tc.output) { // however the output is cut
				terminal.receive([]byte{char})
			}
			if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrTerminalBusy) {
				t.Errorf("begin() right after the prompt error = %v, want ErrTerminalBusy", err)
			}
			terminal.age()
			if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, tc.want) {
				t.Errorf("begin() error = %v, want %v", err, tc.want)
			}
		})
	}
}

// The editor of a program of the user is not the prompt of the shell.
func TestALineInAProgramOfTheUserFreesNothing(t *testing.T) {
	terminal, _ := agentTerminal(phaseSettling)
	terminal.prints("A", terminal.key)
	press(t, terminal, "python3\r")
	terminal.receive([]byte(editorOff + editorOn + ">>> "))
	press(t, terminal, "1+1\r")
	terminal.receive([]byte(editorOff + "2\r\n" + editorOn + ">>> "))
	if err := terminal.handBack(); err != nil {
		t.Fatal(err)
	}
	terminal.age()
	if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrTerminalBusy) {
		t.Errorf("begin() error = %v, want ErrTerminalBusy", err)
	}
}

func TestACallWaitsForALineAheadToBeGone(t *testing.T) {
	terminal := enterUnderACommand(t)
	terminal.prints("A", terminal.key)
	terminal.receive([]byte(editorOn + "$ "))
	start := time.Now()
	if err := terminal.awaitPrompt(t.Context()); err != nil || time.Since(start) < aheadPatience/2 {
		t.Errorf("awaitPrompt() error = %v after %s, want the terminal free after a while", err, time.Since(start))
	}
}
