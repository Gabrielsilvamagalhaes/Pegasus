package mcp

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

func (d *commandDesk) readScreen(t *testing.T, before int) ReadScreenOutput {
	t.Helper()
	return answered[ReadScreenOutput](t, call(t, d.agent, ReadScreenName, ReadScreenInput{SessionID: d.id, BeforeLine: before}))
}

func TestReadScreenReturnsTheEndAndReadsBack(t *testing.T) {
	desk := newCommandDesk(t, func(_ string, print func(string)) int {
		for line := range 300 {
			print(fmt.Sprintf("\x1b[31mline %d\x1b[0m\r\n", line+1))
		}
		return 7
	}, FakePolicyGate{Decision: AllowedByPolicy}).openReady(t)
	if output := desk.readScreen(t, 0); output.Status != StatusNoCommand || !strings.HasPrefix(output.Screen, "Welcome\n") {
		t.Errorf("read_screen = %+v before any command, want the greeting", output)
	}
	receive(t, desk.start(t.Context(), "seq"))
	desk.awaitShown(t, "line 300\x1b[0m\r\n\x1b[?2004h$ ")
	output := desk.readScreen(t, 0)
	if output.Status != StatusCompleted || *output.ExitCode != 7 || !output.Truncated ||
		!strings.HasSuffix(output.Screen, "\nline 299\nline 300\n$ ") ||
		!strings.Contains(output.Notice, fmt.Sprintf("Use read_screen with before_line=%d", output.FirstLine)) {
		t.Errorf("read_screen = %+v, want the end of the screen and how to read back", output)
	}
	earlier := desk.readScreen(t, output.FirstLine)
	if earlier.Truncated || earlier.FirstLine != 1 || !strings.Contains(earlier.Screen, "$ seq\nline 1\n") {
		t.Errorf("read_screen = %+v, want the start of the screen", earlier)
	}
}

func TestReadScreenSaysWhatTheAgentMayNotRead(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	desk.press(t, "k")
	desk.ssh.Shell(0).Print("private\r\n")
	desk.awaitShown(t, "private")
	if output := desk.readScreen(t, 0); output != (ReadScreenOutput{Status: StatusUserInControl, Notice: screenOfUserNotice}) {
		t.Errorf("read_screen = %+v while the user is in control, want nothing of the screen", output)
	}
	desk.handBack(t)
	if output := desk.readScreen(t, 0); !strings.Contains(output.Screen, "private") {
		t.Errorf("read_screen = %+v after the hand-back, want the screen", output)
	}
	read := ReadScreenInput{SessionID: desk.id}
	expectRefusal(t, call(t, desk.connect(t), ReadScreenName, read), unknownSessionText)
	expectRefusal(t, call(t, desk.agent, ReadScreenName, ReadScreenInput{SessionID: desk.id, BeforeLine: -1}), fmt.Sprintf(invalidBeforeFormat, -1))
	setAgentAllowed(t, desk.hosts, desk.hostID, false)
	expectRefusal(t, call(t, desk.agent, ReadScreenName, read), unknownSessionText)
}

func TestReadScreenOfASessionPegasusDoesNotFollow(t *testing.T) {
	desk := newCommandDesk(t, repeating)
	saved := saveHost(t, desk.hosts, "web-1")
	setAgentAllowed(t, desk.hosts, saved.ID, true)
	if err := desk.hosts.SetShellIntegration(t.Context(), saved.ID, false); err != nil {
		t.Fatal(err)
	}
	opened := answered[OpenSessionOutput](t, call(t, desk.agent, OpenSessionName, OpenSessionInput{HostID: saved.ID}))
	expectRefusal(t, call(t, desk.agent, ReadScreenName, ReadScreenInput{SessionID: opened.SessionID}), noScreenText)
}

func TestACommandThatFallsSilentMayWaitForInput(t *testing.T) {
	finish, clock := make(chan struct{}), &sessiontest.FakeCommandClock{}
	desk := newCommandDesk(t, func(_ string, print func(string)) int {
		print("Continue? [y/N] ")
		<-finish
		return 1
	}, FakePolicyGate{Decision: AllowedByPolicy})
	desk.registry.Sessions().WithCommandClock(clock).WithCommandLimits(session.CommandLimits{})
	results := desk.openReady(t).start(t.Context(), "apt upgrade")
	desk.awaitShown(t, "Continue?")
	clock.Advance(15 * time.Second)
	output := answered[RunCommandOutput](t, receive(t, results))
	if output.Status != "running_or_waiting_for_input" || output.ExitCode != nil || output.Output != "Continue? [y/N] " ||
		output.Notice != maybeWaitingNotice {
		t.Errorf("run_command = %+v, want what the command asks", output)
	}
	if screen := desk.readScreen(t, 0); screen.Status != StatusMaybeWaiting || !strings.HasSuffix(screen.Screen, "$ apt upgrade\nContinue? [y/N] ") {
		t.Errorf("read_screen = %+v, want the command waiting", screen)
	}
	expectRefusal(t, receive(t, desk.start(t.Context(), "ls")), commandRunningText)
	close(finish)
	desk.awaitShown(t, "Continue? [y/N] \x1b[?2004h$ ")
	if output := desk.lastCommand(t); output.Status != StatusCompleted || *output.ExitCode != 1 {
		t.Errorf("run_command_output = %+v, want the exit code", output)
	}
}

func TestEveryStateOfACommandHasAStatus(t *testing.T) {
	for state, want := range map[session.CommandState]CommandStatus{
		session.CommandStillRunning: StatusRunning, session.CommandMaybeWaiting: StatusMaybeWaiting,
		session.CommandCompleted: StatusCompleted, session.CommandTakenOver: StatusUserInControl,
		session.CommandNone: StatusNoCommand, session.CommandLost: StatusOutcomeUnknown,
	} {
		if got := screenOutput(session.ScreenReport{State: state}); got.Status != want || (got.ExitCode != nil) != (want == StatusCompleted) {
			t.Errorf("screenOutput(%s) = %+v, want %s", state, got, want)
		}
	}
}
