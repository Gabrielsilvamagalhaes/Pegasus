package session

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// askedTerminal is a terminal of an agent that the test plays, whose shell can
// be asked. The questions stay in its channel until the test takes them.
func askedTerminal(phase terminalPhase) *commandTerminal {
	terminal, _ := agentTerminal(phase)
	terminal.prints("P;4242", terminal.key)
	return terminal
}

// expectAsked takes the only question, or finds none.
func (t *commandTerminal) expectAsked(test *testing.T, want bool) {
	test.Helper()
	select {
	case <-t.questions:
		t.ahead.isSending = false
		if !want {
			test.Error("the shell was asked")
		}
	default:
		if want {
			test.Error("the shell was not asked")
		}
	}
}

func (t *commandTerminal) expectPhase(test *testing.T, want terminalPhase) {
	test.Helper()
	if _, phase := t.watch(); phase != want {
		test.Errorf("phase = %d, want %d", phase, want)
	}
}

func TestOnlyTheShellSaysThatALineTypedAheadIsGone(t *testing.T) {
	for name, tc := range map[string]struct {
		phase terminalPhase
		keys  string
	}{
		"under a command of the agent":   {phaseRunning, "cat > f\r"},
		"between a command and a prompt": {phaseSettling, "\x04"},
		"with the line before it":        {phaseIdle, "sleep 1\rcat > f\r"},
		"under a program of the user":    {phaseBusy, "yes\r"},
	} {
		t.Run(name, func(t *testing.T) {
			terminal := askedTerminal(tc.phase)
			press(t, terminal, tc.keys)
			stop := terminal.wantFree()
			defer stop()
			for range 5 { // as many prompts as there may be, and what an editor prints
				terminal.prints("A", terminal.key)
				terminal.receive([]byte(editorOn + "$ "))
				terminal.expectPhase(t, phaseBusy)
			}
			terminal.prints("I;0", terminal.key)
			terminal.expectPhase(t, phaseBusy)
			terminal.prints("A", terminal.key)
			terminal.prints("I;1", "guess")
			terminal.expectPhase(t, phaseBusy)
			terminal.prints("I;1", terminal.key)
			terminal.expectPhase(t, phaseIdle)
		})
	}
}

func TestOneLineAtThePromptNeedsNoQuestion(t *testing.T) {
	terminal := askedTerminal(phaseIdle)
	press(t, terminal, "ls\r")
	terminal.expectPhase(t, phaseBusy)
	terminal.prints("A", terminal.key)
	terminal.expectPhase(t, phaseIdle)
	terminal.expectAsked(t, false)
}

func TestTheShellIsAskedOnceAtATimeAndOnlyForACall(t *testing.T) {
	terminal := askedTerminal(phaseBusy)
	press(t, terminal, "a\r")
	terminal.prints("A", terminal.key)
	terminal.expectAsked(t, false)
	stop := terminal.wantFree()
	terminal.expectAsked(t, true)
	other := terminal.wantFree()
	terminal.expectAsked(t, false)
	terminal.prints("I;0", terminal.key) // it will show another prompt
	terminal.expectAsked(t, false)
	terminal.prints("A", terminal.key)
	terminal.expectAsked(t, true)
	terminal.prints("A", terminal.key) // the program outlived the question
	terminal.expectAsked(t, true)
	terminal.prints("I;2", terminal.key) // the window has another size
	terminal.expectAsked(t, true)
	stop()
	other()
	terminal.prints("I;2", terminal.key)
	terminal.expectAsked(t, false)
	terminal.expectPhase(t, phaseBusy)
}

// The answer left the server before it had the line.
func TestAnAnswerFromBeforeTheLastLineIsWorthNothing(t *testing.T) {
	terminal := askedTerminal(phaseBusy)
	defer terminal.wantFree()()
	terminal.expectAsked(t, true)
	press(t, terminal, "cat > f\r")
	terminal.prints("I;1", terminal.key)
	terminal.expectPhase(t, phaseBusy)
	terminal.expectAsked(t, true)
	terminal.prints("I;1", terminal.key)
	terminal.expectPhase(t, phaseIdle)
	terminal.prints("I;1", terminal.key) // nobody asked
	press(t, terminal, "ls\r")
	terminal.prints("I;1", terminal.key)
	terminal.expectPhase(t, phaseBusy)
}

// FakeQuestionedServer notes what had been typed when it was asked.
type FakeQuestionedServer struct {
	Shell     *sshtest.FakeShell
	Err       error
	Questions []string
}

// Exec implements shellAsker.
func (f *FakeQuestionedServer) Exec(_ context.Context, command string) (string, error) {
	f.Questions = append(f.Questions, command+" after "+f.Shell.Typed())
	return "", f.Err
}

func TestTheQuestionFollowsTheKeysBeforeIt(t *testing.T) {
	terminal, shell := agentTerminal(phaseSending)
	server := &FakeQuestionedServer{Shell: shell}
	terminal.server, terminal.shellProcess = server, 4242
	press(t, terminal, "cat > f\r") // held back until the shell has its prompt
	terminal.prints("A", terminal.key)
	defer terminal.wantFree()()
	terminal.ask(t.Context(), <-terminal.questions)
	want := "kill -URG 4242; kill -WINCH 4242 after cat > f\r"
	if len(server.Questions) != 1 || server.Questions[0] != want {
		t.Errorf("asked %q, want %q", server.Questions, want)
	}
}

func TestAServerThatDoesNotAskLeavesTheTerminalBusy(t *testing.T) {
	terminal, shell := agentTerminal(phaseBusy)
	terminal.server, terminal.shellProcess = &FakeQuestionedServer{Shell: shell, Err: errors.New("no more channels")}, 4242
	stop := terminal.wantFree()
	terminal.ask(t.Context(), <-terminal.questions)
	stop()
	terminal.expectPhase(t, phaseBusy)
	defer terminal.wantFree()()
	terminal.expectAsked(t, true) // a later call tries again
	silent, _ := agentTerminal(phaseBusy)
	defer silent.wantFree()()
	silent.expectAsked(t, false)
}

func TestACallGetsTheTerminalWithTheAnswer(t *testing.T) {
	terminal := askedTerminal(phaseBusy)
	go func() {
		<-terminal.questions
		terminal.prints("I;1", terminal.key)
	}()
	if err := terminal.awaitPrompt(t.Context()); err != nil {
		t.Errorf("awaitPrompt() error = %v, want the terminal free", err)
	}
	if strings.Contains(string(terminal.takeLate()), "133") {
		t.Error("the user sees the answer")
	}
}

// Bash can miss a signal that comes right before it waits for a key.
func TestAQuestionWithoutAnAnswerIsRepeated(t *testing.T) {
	terminal := askedTerminal(phaseBusy)
	defer terminal.wantFree()()
	terminal.repeatQuestion() // the first is still on its way
	terminal.expectAsked(t, true)
	terminal.expectAsked(t, false)
	press(t, terminal, "cat > f\r")
	terminal.repeatQuestion()
	terminal.expectAsked(t, true)
	terminal.prints("I;1", terminal.key) // whose answer it is nobody knows
	terminal.expectPhase(t, phaseBusy)
	terminal.expectAsked(t, true)
	terminal.prints("I;1", terminal.key)
	terminal.expectPhase(t, phaseIdle)
	terminal.repeatQuestion()
	terminal.expectAsked(t, false)
}
