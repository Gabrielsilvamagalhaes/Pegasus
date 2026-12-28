package session

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// sharedTerminal is a terminal of the user, shared and handed over at a clean
// prompt, that types only when the test says so.
func sharedTerminal(t *testing.T) (*commandTerminal, func() string) {
	t.Helper()
	terminal, shell := agentTerminal(phaseIdle)
	terminal.control = newUnsharedControl(newTerminalControl(func(ControlState) {}))
	if err := terminal.share(); err != nil {
		t.Fatalf("share() error = %v", err)
	}
	if err := terminal.handBack(); err != nil {
		t.Fatalf("handBack() error = %v", err)
	}
	return terminal, shell.Typed
}

// takenFrom are the ways an agent loses a tab. The last is a stop whose second half
// comes after the next Share, and then leaves the new agent alone.
var takenFrom = map[string]func(*testing.T, *commandTerminal){
	"sharing stopped": func(_ *testing.T, terminal *commandTerminal) { terminal.leaveToUser() },
	"shared with another in between": func(t *testing.T, terminal *commandTerminal) {
		if err := terminal.share(); err != nil {
			t.Fatal(err)
		}
	},
}

// Each case is one place where the user can stop sharing between the decision to run
// a command and its last byte. What the shell already waits for ends empty, or it
// would take the next line of the user for the command.
func TestNothingQueuedForTheAgentIsTypedOnceItLostTheTab(t *testing.T) {
	for name, tc := range map[string]struct {
		until func(*commandTerminal)
		after func(*commandTerminal)
		want  string
	}{
		"decided, nothing typed": {func(*commandTerminal) {}, func(*commandTerminal) {}, ""},
		"the shell was asked to read": {
			func(terminal *commandTerminal) { terminal.typeOutbox() },
			func(terminal *commandTerminal) { terminal.prints("R", terminal.key) }, triggerKeys + abortPayload,
		},
		"the shell waits, the command is not typed": {
			func(terminal *commandTerminal) { terminal.typeOutbox(); terminal.prints("R", terminal.key) },
			func(*commandTerminal) {}, triggerKeys + abortPayload,
		},
	} {
		for way, take := range takenFrom {
			t.Run(name+", "+way, func(t *testing.T) {
				terminal, typed := sharedTerminal(t)
				run := beginCommand(t, terminal)
				tc.until(terminal)
				take(t, terminal)
				if !terminal.control.isUser() {
					t.Error("the agent is in control, want the user")
				}
				terminal.typeOutbox()
				tc.after(terminal)
				terminal.typeOutbox()
				terminal.prints("A;1", terminal.key)
				press(t, terminal, "k")
				terminal.typeOutbox()
				if typed() != tc.want+"k" {
					t.Errorf("typed %q, want %q", typed(), tc.want+"k")
				}
				if err := terminal.startOf(run); !errors.Is(err, ErrUserInControl) {
					t.Errorf("startOf() error = %v, want ErrUserInControl", err)
				}
				if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrUserInControl) {
					t.Errorf("begin() error = %v, want ErrUserInControl", err)
				}
			})
		}
	}
}

func TestATerminalNobodyHasIsNotRecorded(t *testing.T) {
	terminal, _ := sharedTerminal(t)
	terminal.leaveToUser()
	terminal.receive([]byte("private\r\n"))
	if err := terminal.share(); err != nil {
		t.Fatal(err)
	}
	if err := terminal.handBack(); err != nil {
		t.Fatal(err)
	}
	if got := terminal.readScreen("one", 0).Lines; got != (OutputPage{}) {
		t.Errorf("readScreen() = %+v, want nothing", got)
	}
}

// What runs, or was typed, when the user shares the tab is from before.
func TestTheAgentSeesNothingBeforeACleanPrompt(t *testing.T) {
	for name, prepare := range map[string]func(*testing.T, *commandTerminal){
		"a program runs": func(t *testing.T, terminal *commandTerminal) {
			press(t, terminal, "vim secrets\r")
			terminal.prints("S", terminal.key)
		},
		"half a line": func(t *testing.T, terminal *commandTerminal) { press(t, terminal, "export TOKEN=x") },
		"a line on its way": func(t *testing.T, terminal *commandTerminal) {
			press(t, terminal, "cat secrets\r")
		},
		"output held back": func(_ *testing.T, terminal *commandTerminal) { terminal.late = []byte("secrets\r\n") },
	} {
		t.Run(name, func(t *testing.T) {
			terminal, _ := agentTerminal(phaseIdle)
			terminal.control = newUnsharedControl(newTerminalControl(func(ControlState) {}))
			prepare(t, terminal)
			if err := terminal.share(); err != nil {
				t.Fatal(err)
			}
			terminal.takeLate()
			terminal.receive([]byte("secrets drawn again\r\n"))
			terminal.prints("A;0", terminal.key)
			terminal.receive([]byte("$ secrets of a line that waited\r\n"))
			terminal.handBackAfterCtrlC(t)
			terminal.receive([]byte("$ later\r\n"))
			for _, read := range []string{terminal.readScreen("one", 0).Lines.Text, terminal.readTurn(t.Context()).Text} {
				if strings.Contains(read, "secrets") || !strings.Contains(read, "$ later") {
					t.Errorf("the agent reads %q, want only what came after the clean prompt", read)
				}
			}
		})
	}
}

func TestAPasswordPromptFromBeforeTheShareHidesItsLine(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.control = newUnsharedControl(newTerminalControl(func(ControlState) {}))
	terminal.receive([]byte(terminal.sudoPrompt))
	if err := terminal.share(); err != nil {
		t.Fatal(err)
	}
	terminal.receive([]byte("*****\r\nroot\r\n"))
	if err := terminal.handBack(); err != nil {
		t.Fatal(err)
	}
	if got := terminal.readScreen("one", 0).Lines.Text; got != "\nroot" {
		t.Errorf("readScreen() = %q, want nothing of the line of the password", got)
	}
}

// A call from before the user stopped to share the tab never runs in it once somebody
// else has it, also when nobody noted for it how often the terminal was handed back.
func TestACallFromAnEarlierShareRunsNothingInALaterOne(t *testing.T) {
	terminal, typed := sharedTerminal(t)
	early := withFirstHandBacks(t.Context(), terminal.control.handBacksSoFar())
	terminal.leaveToUser()
	if err := errors.Join(terminal.share(), terminal.handBack()); err != nil {
		t.Fatal(err)
	}
	later := withFirstHandBacks(early, terminal.control.handBacksSoFar())
	for _, ctx := range []context.Context{early, later} {
		if _, err := terminal.begin(ctx, "one", "rm x"); !errors.Is(err, ErrHandedBack) {
			t.Errorf("begin() error = %v, want ErrHandedBack", err)
		}
	}
	if terminal.typeOutbox(); typed() != "" {
		t.Errorf("typed %q, want nothing", typed())
	}
}

// A key or a command can be stuck on its way to the server. The agent is out and the
// interface knows all the same.
func TestSharingStopsWhileTheServerHangs(t *testing.T) {
	terminal, _ := sharedTerminal(t)
	told := make(chan ControlState, 9)
	terminal.control.listener = func(changed ControlState) { told <- changed }
	live := &liveSession{terminal: terminal, control: terminal.control}
	live.control.announce() // that it is shared
	<-told
	terminal.typing.Lock()
	defer terminal.typing.Unlock()
	live.leaveToUser()
	if changed := <-told; !changed.AgentGone || terminal.control.hasAgent() {
		t.Errorf("told %+v, want the agent gone", changed)
	}
}
