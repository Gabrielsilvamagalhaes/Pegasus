package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// changeThings is the user acting in the tab between two commands of the agent.
func (d *commandDesk) changeThings(t *testing.T, seen string) {
	t.Helper()
	d.press(t, "x")
	d.ssh.Shell(0).Print(seen + "\r\n")
	d.awaitShown(t, seen)
	d.handBack(t)
}

func TestACallMadeBeforeTheHandBackDoesNotRunAfterIt(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	results := desk.start(t.Context(), "rm -rf build")
	asked := receive(t, desk.asked)
	desk.changeThings(t, "cd /prod")
	if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	output := answered[RunCommandOutput](t, receive(t, results))
	if output.Status != "handed_back" || output.ExitCode != nil || output.Screen != "cd /prod\n$ " ||
		!strings.HasPrefix(output.Notice, "The command did not run") {
		t.Errorf("run_command = %+v, want it not run and the screen of the user", output)
	}
	desk.expectNothingTyped(t)
	// The approval was for that call: the same command is asked about again.
	results = desk.start(t.Context(), "rm -rf build")
	desk.answer(t, approval.Approved)
	output = answered[RunCommandOutput](t, receive(t, results))
	if output.Status != StatusCompleted || output.Screen != "" {
		t.Errorf("run_command = %+v, want it completed and the screen not told twice", output)
	}
}

func TestACommandAfterTheHandBackBringsTheScreenNobodyRead(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	desk.changeThings(t, "cd /prod")
	desk.changeThings(t, "export STAGE=live")
	output := desk.approved(t, "ls")
	if output.Status != StatusCompleted || output.Output != "ran ls" ||
		!strings.Contains(output.Screen, "cd /prod\n") || !strings.Contains(output.Screen, "export STAGE=live") ||
		!strings.Contains(output.Notice, "The user had control of this terminal before the command ran") {
		t.Errorf("run_command = %+v, want its output, both turns of the user and a notice", output)
	}
	if output = desk.lastCommand(t); output.Screen != "" || output.Output != "ran ls" {
		t.Errorf("run_command_output = %+v, want the command alone", output)
	}
}

func TestAScreenThatWasReadIsNotToldAgain(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	desk.changeThings(t, "cd /prod")
	for range 2 {
		if output := desk.lastCommand(t); !strings.Contains(output.Screen, "cd /prod") {
			t.Errorf("run_command_output = %+v, want the screen until the next command", output)
		}
	}
	if output := desk.approved(t, "ls"); output.Screen != "" || output.Notice != "" {
		t.Errorf("run_command = %+v, want the command alone", output)
	}
}

// FakeCloseKeyGate presses a key of the user right before the tool runs.
type FakeCloseKeyGate struct{ Press func() }

// Pass implements Gate.
func (f FakeCloseKeyGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	if call.Tool == CloseSessionName {
		f.Press()
	}
	return next(ctx, call)
}

func TestAKeyAfterTheGateLookedKeepsTheSessionOpen(t *testing.T) {
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, repeating).openReady(t)
	agent := serve(t, Setup{
		Tools:     []Tool{NewOpenSessionTool(desk.sessions), NewCloseSessionTool(desk.sessions)},
		Gates:     []Gate{NewControlGate(desk.sessions), FakeCloseKeyGate{Press: func() { desk.press(t, "k") }}},
		Observers: []ClientObserver{NewSessionReleaser(desk.sessions)},
	}).connect(t)
	desk.id = answered[OpenSessionOutput](t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID})).SessionID
	expectRefusal(t, call(t, agent, CloseSessionName, CloseSessionInput{SessionID: desk.id}), closeRefusedText)
	if entries := desk.registry.List(); len(entries) != 2 {
		t.Errorf("%d sessions, want the one of the user still open", len(entries))
	}
	if controls := desk.sessions.Controls(); controls[1].Controller != session.ControllerUser {
		t.Errorf("controls = %+v, want the user in control", controls)
	}
}

func TestTheTerminalStaysWithAUserWhoseLineIsNotDone(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	desk.press(t, "\x04") // the fake shell makes nothing of it
	if err := desk.sessions.HandBack(desk.id); !errors.Is(err, session.ErrPromptNotClean) {
		t.Errorf("HandBack() error = %v, want ErrPromptNotClean", err)
	}
	expectUserInControl(t, answered[RunCommandOutput](t, receive(t, desk.start(t.Context(), "ls"))), "", userInControlNotice)
	if len(desk.asked) != 0 {
		t.Error("the user was asked about a command that cannot run")
	}
	desk.expectNothingTyped(t)
}
