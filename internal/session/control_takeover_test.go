package session

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// agentTerminal is a commandTerminal of an agent that types only when the test
// says so, which puts a key of the user exactly between two steps.
func agentTerminal(phase terminalPhase) (*commandTerminal, *sshtest.FakeShell) {
	shell := sshtest.NewFakeShell()
	terminal := newCommandTerminal("s", shell, nil, CommandLimits{})
	terminal.phase = phase
	terminal.control = newTerminalControl(func(ControlState) {})
	return terminal, shell
}

func (t *commandTerminal) prints(marker, id string) {
	t.receive([]byte("\x1b]133;" + marker + ";aid=" + id + "\x07"))
}

func press(t *testing.T, terminal *commandTerminal, keys string) {
	t.Helper()
	if err := terminal.typeAsUser([]byte(keys)); err != nil {
		t.Fatal(err)
	}
}

func beginCommand(t *testing.T, terminal *commandTerminal) *commandRun {
	t.Helper()
	run, err := terminal.begin(t.Context(), "one", "rm x")
	if err != nil {
		t.Fatal(err)
	}
	return run
}

// Each case is one place where the key can fall between the decision to run a
// command and its last byte.
func TestNothingOfTheAgentIsTypedAfterAKeyOfTheUser(t *testing.T) {
	payload := func(run *commandRun) string { return commandPayload(run.id, "rm x") }
	cases := map[string]struct {
		until func(*commandTerminal) // what happens before the key
		after func(*commandTerminal) // and after it
		want  func(*commandRun) string
	}{
		"decided, nothing typed": {
			until: func(*commandTerminal) {},
			after: func(*commandTerminal) {},
			want:  func(*commandRun) string { return "k" },
		},
		"the shell was asked to read": {
			until: func(terminal *commandTerminal) { terminal.typeOutbox() },
			after: func(terminal *commandTerminal) { terminal.prints("R", terminal.key) },
			want:  func(*commandRun) string { return triggerKeys + abortPayload + "k" },
		},
		"the shell waits, the command is not typed": {
			until: func(terminal *commandTerminal) { terminal.typeOutbox(); terminal.prints("R", terminal.key) },
			after: func(*commandTerminal) {},
			want:  func(*commandRun) string { return triggerKeys + abortPayload + "k" },
		},
		"the command was typed": {
			until: func(terminal *commandTerminal) {
				terminal.typeOutbox()
				terminal.prints("R", terminal.key)
				terminal.typeOutbox()
			},
			after: func(terminal *commandTerminal) { terminal.prints("C", terminal.run.id) },
			want:  func(run *commandRun) string { return triggerKeys + payload(run) + "k" },
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			terminal, shell := agentTerminal(phaseIdle)
			run := beginCommand(t, terminal)
			tc.until(terminal)
			press(t, terminal, "k")
			terminal.typeOutbox()
			tc.after(terminal)
			terminal.typeOutbox()
			terminal.prints("A", terminal.key)
			terminal.typeOutbox()
			if typed := shell.Typed(); typed != tc.want(run) {
				t.Errorf("typed %q, want %q", typed, tc.want(run))
			}
			wantErr := ErrUserInControl
			if strings.Contains(shell.Typed(), run.id) {
				wantErr = nil
			}
			if err := terminal.startOf(run); !errors.Is(err, wantErr) {
				t.Errorf("startOf() error = %v, want %v", err, wantErr)
			}
			if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrUserInControl) {
				t.Errorf("begin() error = %v, want ErrUserInControl", err)
			}
		})
	}
}

// The calls that a gate let through, or that waited for the prompt, meet the user
// here, whatever they saw before.
func TestACommandIsDecidedAboutWhenItIsTyped(t *testing.T) {
	terminal, shell := agentTerminal(phaseIdle)
	if err := terminal.awaitPrompt(t.Context()); err != nil {
		t.Fatalf("awaitPrompt() error = %v, want the terminal to be free", err)
	}
	press(t, terminal, "k")
	if _, err := terminal.runCommand(t.Context(), "one", "rm x"); !errors.Is(err, ErrUserInControl) {
		t.Errorf("runCommand() error = %v, want ErrUserInControl", err)
	}
	if shell.Typed() != "k" {
		t.Errorf("typed %q, want only the key", shell.Typed())
	}
}

func TestAKeyAndACommandAtTheSameTime(t *testing.T) {
	for range 2000 {
		terminal, shell := agentTerminal(phaseIdle)
		both := sync.WaitGroup{}
		both.Go(func() { _, _ = terminal.begin(context.Background(), "one", "rm x") })
		both.Go(func() { _ = terminal.typeAsUser([]byte("k")) })
		both.Go(terminal.typeOutbox)
		both.Wait()
		terminal.typeOutbox()
		terminal.prints("R", terminal.key)
		terminal.typeOutbox()
		terminal.prints("A", terminal.key)
		terminal.typeOutbox()
		typed := shell.Typed()
		before, after, _ := strings.Cut(typed, "k")
		if strings.Contains(after, triggerKeys) || strings.Contains(typed, "rm x") || strings.Count(typed, "k") != 1 ||
			(before != "" && before != triggerKeys+abortPayload) {
			t.Fatalf("typed %q, want nothing of the agent after the key", typed)
		}
	}
}

func TestACallThatWaitsForThePromptEndsWithTheFirstKey(t *testing.T) {
	terminal, _ := agentTerminal(phaseSettling)
	failures := make(chan error, 1)
	go func() { failures <- terminal.awaitPrompt(context.Background()) }()
	time.Sleep(20 * time.Millisecond)
	start := time.Now()
	press(t, terminal, "k")
	if err := <-failures; !errors.Is(err, ErrUserInControl) || time.Since(start) > time.Second {
		t.Errorf("awaitPrompt() error = %v after %s, want ErrUserInControl at once", err, time.Since(start))
	}
}

func TestACommandTakenOverBeforeItRanSaysSo(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.control = newTerminalControl(func(ControlState) {})
	terminal.start(t.Context(), "rm x")
	terminal.awaitTyped(t, triggerKeys)
	press(t, terminal.commandTerminal, "k")
	terminal.prints("R", terminal.key)
	terminal.awaitTyped(t, abortPayload)
	terminal.prints("A", terminal.key)
	if _, err := terminal.outcome(t); !errors.Is(err, ErrUserInControl) {
		t.Errorf("runCommand() error = %v, want ErrUserInControl", err)
	}
	terminal.awaitTyped(t, abortPayload+"k")
}

// f41: what the user typed under a command, and all that follows it, is theirs.
func TestTheRecordingForTheAgentStopsAtTheFirstKey(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.control = newTerminalControl(func(ControlState) {})
	id := terminal.running(t)
	terminal.receive([]byte("before\r\n"))
	press(t, terminal.commandTerminal, "\x1b[24;80R")
	press(t, terminal.commandTerminal, "secret")
	terminal.receive([]byte("secret\r\n"))
	report, err := terminal.outcome(t)
	if err != nil || report.State != CommandTakenOver || report.Output.Text != "before" {
		t.Fatalf("runCommand() = %+v, %v; want it taken over with the output so far", report, err)
	}
	terminal.prints("D;9", id)
	terminal.receive([]byte("$ whoami\r\n"))
	report, err = terminal.lastReport(t.Context(), "one", 0)
	if err != nil || report.State != CommandTakenOver || report.ExitCode != 0 ||
		report.Output.Text != "before" || report.Screen != (OutputPage{}) {
		t.Errorf("lastReport() = %+v, %v; want nothing since the key", report, err)
	}
	if err := terminal.handBack(); err != nil {
		t.Fatal(err)
	}
	report, err = terminal.lastReport(t.Context(), "one", 0)
	if err != nil || report.State != CommandCompleted || report.ExitCode != 9 ||
		report.Output.Text != "before" || report.Screen.Text != "secret\n$ whoami" {
		t.Errorf("lastReport() = %+v, %v; want the exit code and the screen since the key", report, err)
	}
}

func TestACommandThatNeverEndsOpensNoWindowOnTheUser(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{Run: 20 * time.Millisecond})
	terminal.control = newTerminalControl(func(ControlState) {})
	terminal.running(t) // exec bash
	if report, err := terminal.outcome(t); err != nil || report.State != CommandStillRunning {
		t.Fatalf("runCommand() = %+v, %v; want it running", report, err)
	}
	turns := []string{"first", "second"}
	for _, turn := range turns {
		press(t, terminal.commandTerminal, turn)
		terminal.receive([]byte(turn + "\r\n"))
		if report, err := terminal.lastReport(t.Context(), "one", 0); err != nil || strings.Contains(report.Output.Text+report.Screen.Text, turn) {
			t.Errorf("lastReport() = %+v, %v; want nothing of what the user does", report, err)
		}
		if err := terminal.handBack(); err != nil {
			t.Fatal(err)
		}
		report, err := terminal.lastReport(t.Context(), "one", 0)
		if err != nil || report.State != CommandStillRunning || report.Screen.Text != turn || report.Output.Text != "" {
			t.Errorf("lastReport() = %+v, %v; want the screen %q", report, err, turn)
		}
	}
	terminal.receive([]byte("after\r\n"))
	if report, _ := terminal.lastReport(t.Context(), "one", 0); report.Output.Text != "after" || report.Screen.Text != "second" {
		t.Errorf("lastReport() = %+v, want the command to record again", report)
	}
}

// A command that ended before the key has nothing of the user in it.
func TestACommandThatEndedBeforeTheKeyKeepsItsReport(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.control = newTerminalControl(func(ControlState) {})
	terminal.prints("D;4", terminal.running(t))
	terminal.prints("A", terminal.key)
	press(t, terminal.commandTerminal, "k")
	if report, err := terminal.outcome(t); err != nil || report.State != CommandCompleted || report.ExitCode != 4 {
		t.Errorf("runCommand() = %+v, %v; want it completed", report, err)
	}
	if report, err := terminal.lastReport(t.Context(), "one", 0); err != nil || report.State != CommandCompleted {
		t.Errorf("lastReport() = %+v, %v; want it completed", report, err)
	}
}

func TestTheScreenIsReadWithoutACommandAndGoesWithTheNext(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	press(t, terminal, "k")
	terminal.receive([]byte("set\r\n__pegasus_key=" + terminal.key + "\r\n"))
	if report, err := terminal.lastReport(t.Context(), "one", 0); err != nil || report.State != CommandTakenOver || report.Screen.TotalLines != 0 {
		t.Errorf("lastReport() = %+v, %v; want the user in control and no screen", report, err)
	}
	if err := terminal.handBack(); err != nil {
		t.Fatal(err)
	}
	terminal.receive([]byte("later\r\n"))
	report, err := terminal.lastReport(t.Context(), "one", 0)
	if err != nil || report.State != CommandNone || report.Screen.Text != "set\n__pegasus_key=***\nlater" {
		t.Errorf("lastReport() = %+v, %v; want the screen without the key", report, err)
	}
	terminal.phase = phaseIdle
	beginCommand(t, terminal)
	if _, err := terminal.lastReport(t.Context(), "one", 0); !errors.Is(err, ErrNoCommandYet) {
		t.Errorf("lastReport() error = %v, want ErrNoCommandYet", err)
	}
}

// Until the first prompt with markers, the keys meet the loader.
func TestTheIntegrationIsNotLoadedUnderTheUser(t *testing.T) {
	cases := map[string]struct {
		until func(*commandTerminal)
		after func(*commandTerminal)
		want  func(*commandTerminal) string
	}{
		"nothing typed": {
			until: func(*commandTerminal) {},
			after: func(*commandTerminal) {},
			want:  func(*commandTerminal) string { return "k" },
		},
		"the loader was typed": {
			until: func(terminal *commandTerminal) { terminal.typeOutbox() },
			after: func(terminal *commandTerminal) { terminal.prints("R", terminal.loadID) },
			want:  func(terminal *commandTerminal) string { return loader(bashShell, terminal.loadID) + undoScript() + "k" },
		},
		"the shell waits for the script": {
			until: func(terminal *commandTerminal) { terminal.typeOutbox(); terminal.prints("R", terminal.loadID) },
			after: func(*commandTerminal) {},
			want:  func(terminal *commandTerminal) string { return loader(bashShell, terminal.loadID) + undoScript() + "k" },
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			terminal, shell := agentTerminal(phaseOpening)
			terminal.beginLoad(bashShell)
			tc.until(terminal)
			press(t, terminal, "k")
			terminal.typeOutbox()
			tc.after(terminal)
			terminal.typeOutbox()
			if typed := shell.Typed(); typed != tc.want(terminal) {
				t.Errorf("typed %q, want %q", typed, tc.want(terminal))
			}
			if terminal.phase != phaseUnavailable {
				t.Errorf("phase = %d, want no integration", terminal.phase)
			}
		})
	}
}

func TestTheAgentThatLeavesLeavesTheTerminalToTheUser(t *testing.T) {
	opening, _ := agentTerminal(phaseOpening)
	opening.leaveToUser()
	if opening.phase != phaseUnavailable {
		t.Errorf("phase = %d, want no integration for nobody", opening.phase)
	}
	terminal, shell := agentTerminal(phaseIdle)
	beginCommand(t, terminal)
	terminal.leaveToUser()
	terminal.typeOutbox()
	if shell.Typed() != "" || !terminal.control.isUser() {
		t.Errorf("typed %q, want nothing and the user in control", shell.Typed())
	}
	if err := terminal.handBack(); !errors.Is(err, ErrNoAgentInSession) || !terminal.control.isUser() {
		t.Errorf("handBack() error = %v, want ErrNoAgentInSession and the user still in control", err)
	}
}

// The user still sees what the shell printed while a command was on its way.
func TestOutputHiddenForACommandThatWasTakenBackIsShown(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	beginCommand(t, terminal)
	if shown := terminal.receive([]byte("a message\r\n")); len(shown) != 0 {
		t.Fatalf("shown %q, want it held back", shown)
	}
	press(t, terminal, "k")
	if shown := terminal.takeLate(); string(shown) != "a message\r\n" {
		t.Errorf("shown %q, want the message", shown)
	}
}

func TestTheEchoOfTheScriptEndsInBothWaysATerminalWritesIt(t *testing.T) {
	for _, end := range []string{"\r\n,__pegasus_script_ends\r\n", "^J,__pegasus_script_ends^J"} {
		terminal, _ := agentTerminal(phaseUnavailable)
		terminal.load.isAnswered, terminal.load.gaveUp = true, time.Now()
		terminal.hide()
		if shown := terminal.receive([]byte("__pegasus_key=x" + end + "$ ")); !strings.HasSuffix(string(shown), "$ ") {
			t.Errorf("shown %q after %q, want the prompt", shown, end)
		}
	}
}
