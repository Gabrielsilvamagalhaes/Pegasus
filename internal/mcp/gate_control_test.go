package mcp

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// openReady opens a session and waits for the prompt that takes commands. A key
// before that leaves the session without shell integration.
func (d *commandDesk) openReady(t *testing.T) *commandDesk {
	t.Helper()
	d.open(t).awaitShown(t, "\r\x1b[J")
	return d
}

func (d *commandDesk) awaitShown(t *testing.T, text string) {
	t.Helper()
	for limit := time.Now().Add(10 * time.Second); !strings.Contains(d.screen.Output(), text); time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("the screen shows %q, want %q", d.screen.Output(), text)
		}
	}
}

// press is the user typing in the tab of the agent.
func (d *commandDesk) press(t *testing.T, keys string) {
	t.Helper()
	if err := d.registry.Sessions().Write(d.id, []byte(keys)); err != nil {
		t.Fatal(err)
	}
}

// handBack is the user who leaves the line they typed at the prompt with Ctrl+C,
// and presses the button as soon as it works.
func (d *commandDesk) handBack(t *testing.T) {
	t.Helper()
	d.press(t, "\x03")
	for limit := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		err := d.sessions.HandBack(d.id)
		if err == nil {
			return
		}
		if !errors.Is(err, session.ErrPromptNotClean) || time.Now().After(limit) {
			t.Fatalf("HandBack() error = %v", err)
		}
	}
}

func (d *commandDesk) lastCommand(t *testing.T) RunCommandOutput {
	t.Helper()
	return answered[RunCommandOutput](t, call(t, d.agent, RunCommandOutputName, ReadCommandInput{SessionID: d.id}))
}

func (d *commandDesk) controller(t *testing.T) session.Controller {
	t.Helper()
	listed := answered[ListSessionsOutput](t, call(t, d.agent, ListSessionsName, ListSessionsInput{}))
	if len(listed.Sessions) != 1 {
		t.Fatalf("list_sessions = %+v, want one session", listed)
	}
	return listed.Sessions[0].Control
}

func expectUserInControl(t *testing.T, output RunCommandOutput, printed, notice string) {
	t.Helper()
	if output.Status != StatusUserInControl || output.ExitCode != nil || output.Output != printed ||
		output.Screen != "" || output.Notice != notice {
		t.Errorf("got %+v, want the user in control and the output %q", output, printed)
	}
}

func TestACommandIsAskedAboutWhileTheUserIsInControl(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	if desk.controller(t) != session.ControllerAgent {
		t.Error("the user is in control of a new session, want the agent")
	}
	desk.press(t, "k")
	results := desk.start(t.Context(), "ls")
	asked := receive(t, desk.asked)
	if !asked.ReturnsTerminal || desk.controller(t) != session.ControllerUser {
		t.Errorf("asked %+v with %s in control; want it to return the terminal of the user", asked, desk.controller(t))
	}
	if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Denied, Message: "not yet"}); err != nil {
		t.Fatal(err)
	}
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusDenied {
		t.Errorf("run_command = %+v, want it denied", output)
	}
	if typed := desk.ssh.Shell(0).Typed(); !strings.HasSuffix(typed, "k") {
		t.Errorf("typed %q, want the key to reach the terminal", typed)
	}
	desk.expectNothingTyped(t)
	desk.handBack(t)
	if output := desk.approved(t, "ls"); output.Status != StatusCompleted || desk.controller(t) != session.ControllerAgent {
		t.Errorf("run_command = %+v after the hand-back, want it completed", output)
	}
}

func TestAnApprovalGivenWhileTheUserIsInControlRunsNothing(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	results := desk.start(t.Context(), "rm x")
	asked := receive(t, desk.asked)
	desk.press(t, "k")
	if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	expectUserInControl(t, answered[RunCommandOutput](t, receive(t, results)), "", userInControlNotice)
	desk.expectNothingTyped(t)
	desk.handBack(t)
	desk.expectNothingTyped(t)
}

// FakeKeyGate presses a key of the user after every gate let the call through.
type FakeKeyGate struct{ Press func() }

// Pass implements Gate.
func (f FakeKeyGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	if _, isCommand := call.Input.(RunCommandInput); isCommand {
		call.Decide(AllowedByPolicy)
		f.Press()
	}
	return next(ctx, call)
}

func TestAKeyAfterTheGateLookedStopsTheCommand(t *testing.T) {
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, repeating).openReady(t)
	gates := []Gate{NewControlGate(desk.sessions), FakeKeyGate{Press: func() { desk.press(t, "k") }}}
	agent := serve(t, Setup{
		Tools: []Tool{NewOpenSessionTool(desk.sessions), NewRunCommandTool(desk.sessions)}, Gates: gates,
		Observers: []ClientObserver{NewSessionReleaser(desk.sessions)},
	}).connect(t)
	desk.id = answered[OpenSessionOutput](t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID})).SessionID
	for limit := time.Now().Add(10 * time.Second); strings.Count(desk.screen.Output(), "\r\x1b[J") < 2; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatal("the second session shows no prompt")
		}
	}
	output := answered[RunCommandOutput](t, call(t, agent, RunCommandName, RunCommandInput{SessionID: desk.id, Command: "ls"}))
	expectUserInControl(t, output, "", userInControlNotice)
	if typed := desk.ssh.Shell(1).Typed(); strings.Contains(typed, "\x18\x1f") {
		t.Errorf("typed %q, want no command", typed)
	}
}

func TestTakingOverInterruptsTheCallAndNotTheCommand(t *testing.T) {
	finish := make(chan struct{})
	desk := newCommandDesk(t, func(_ string, print func(string)) int {
		print("so far\r\n")
		<-finish
		print("typed by the user\r\n")
		return 5
	}).openReady(t)
	desk.registry.Sessions().WithCommandLimits(session.CommandLimits{})
	results := desk.start(t.Context(), "make")
	desk.answer(t, approval.Approved)
	desk.awaitShown(t, "so far")
	desk.press(t, "y")
	expectUserInControl(t, answered[RunCommandOutput](t, receive(t, results)), "so far", takenOverNotice)
	close(finish)
	for range 5 {
		expectUserInControl(t, desk.lastCommand(t), "so far", takenOverNotice)
	}
	desk.awaitShown(t, "typed by the user\r\n\x1b[?2004h$ ")
	desk.handBack(t)
	output := desk.lastCommand(t)
	for output.Status == StatusRunning {
		output = desk.lastCommand(t)
	}
	if output.Status != StatusCompleted || *output.ExitCode != 5 || output.Output != "so far" ||
		!strings.HasPrefix(output.Screen, "typed by the user\n") || output.Notice != screenNotice {
		t.Errorf("run_command_output = %+v, want the exit code and what happened since the key", output)
	}
}

func TestTheScreenOfTheUserIsReadAfterTheHandBack(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	expectRefusal(t, call(t, desk.agent, RunCommandOutputName, ReadCommandInput{SessionID: desk.id}), noCommandYetText)
	desk.press(t, "k")
	expectUserInControl(t, desk.lastCommand(t), "", takenOverNotice)
	desk.ssh.Shell(0).Print(strings.Repeat("mine\r\n", 300))
	desk.handBack(t)
	output := desk.lastCommand(t)
	if output.Status != StatusNoCommand || output.ExitCode != nil || strings.Count(output.Screen, "mine") != 199 ||
		!strings.Contains(output.Notice, "last 200 of 301 lines") {
		t.Errorf("run_command_output = status %s, %d bytes, %q; want the end of the screen", output.Status, len(output.Screen), output.Notice)
	}
}

func TestTheAgentCannotCloseTheSessionUnderTheUser(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	desk.press(t, "k")
	expectRefusal(t, call(t, desk.agent, CloseSessionName, CloseSessionInput{SessionID: desk.id}), closeRefusedText)
	desk.handBack(t)
	answered[CloseSessionOutput](t, call(t, desk.agent, CloseSessionName, CloseSessionInput{SessionID: desk.id}))
}

// No tool returns the terminal, whatever its arguments.
func TestNoToolHandsTheTerminalBack(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	desk.press(t, "k")
	listed, err := desk.agent.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
		call(t, desk.agent, ToolName(tool.Name), map[string]any{"session_id": desk.id, "command": "ls", "host_id": desk.hostID})
	}
	found, err := desk.sessions.List(t.Context(), session.OwnerID(""))
	if err != nil || len(found) != 0 || !slices.Contains(names, string(RunCommandName)) {
		t.Errorf("tools %q, sessions of nobody %+v, %v", names, found, err)
	}
	if desk.sessions.Controls()[0].Controller != session.ControllerUser {
		t.Error("a tool handed the terminal back")
	}
}

func TestTheOutcomeOfACommandCanBeLostAndTheScreenNot(t *testing.T) {
	report := session.CommandReport{State: session.CommandLost, Screen: session.OutputPage{Text: "x", FirstLine: 1, LastLine: 1, TotalLines: 1}}
	output := withControl(commandOutput(report), report, screenNotice)
	if output.Status != StatusOutcomeUnknown || output.Screen != "x" || !strings.Contains(output.Notice, commandOutcomeUnknownText) {
		t.Errorf("withControl() = %+v, want the screen and an unknown outcome", output)
	}
}

// A command that was cut off by a takeover did run, and the record says so.
func TestTheAuditTellsACommandTakenOverFromOneThatDidNotRun(t *testing.T) {
	finish := make(chan struct{})
	journal, directory := openAuditJournal(t), &FakeLateDirectory{}
	desk := newCommandDesk(t, func(_ string, print func(string)) int {
		print("so far\r\n")
		<-finish
		return 5
	}, NewAuditGate(journal, directory, FakeSharedTabs{}), FakePolicyGate{Decision: AllowedByPolicy})
	directory.registry = desk.registry
	desk.registry.Sessions().WithCommandLimits(session.CommandLimits{})
	desk.openReady(t)
	results := desk.start(t.Context(), "make")
	desk.awaitShown(t, "so far")
	desk.press(t, "y")
	receive(t, results)
	receive(t, desk.start(t.Context(), "ls"))
	entries := recorded(t, journal)
	expectEntry(t, entries[0], AllowedByPolicy, audit.OutcomeRunning, -1)
	expectEntry(t, entries[1], AllowedByPolicy, audit.OutcomeNotRun, -1)
	close(finish)
	desk.awaitShown(t, "so far\r\n\x1b[?2004h$ ")
	desk.handBack(t)
	awaitOutcome(t, journal, audit.OutcomeCompleted)
	expectEntry(t, recorded(t, journal)[0], AllowedByPolicy, audit.OutcomeCompleted, 5)
}
