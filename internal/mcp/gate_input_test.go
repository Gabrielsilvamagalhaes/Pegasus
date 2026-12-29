package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

func TestTheQuestionIsAskedAgainWhenTheScreenChanges(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	typed := desk.typedAfter(func() {
		results := desk.send(t.Context(), yes)
		first := receive(t, desk.asked)
		desk.ssh.Shell(0).Print("\r\nDelete everything? ")
		if settled := receive(t, desk.settled); settled != first.ID {
			t.Errorf("settled %q, want the first question", settled)
		}
		second := receive(t, desk.asked)
		if !strings.HasPrefix(second.Text, "repeated\ny\nenter\n") || !strings.HasSuffix(second.Text, inputQuestion+"\nDelete everything? ") {
			t.Errorf("asked %q, want the same input with the new screen", second.Text)
		}
		if err := desk.approvals.Answer(first.ID, approval.Decision{Verdict: approval.Approved}); !errors.Is(err, approval.ErrNotPending) {
			t.Errorf("the old question took an answer: %v", err)
		}
		_ = desk.approvals.Answer(second.ID, approval.Decision{Verdict: approval.Approved})
		if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusCompleted {
			t.Errorf("send_input = %+v, want it completed", output)
		}
	})
	if typed != "y\r" {
		t.Errorf("typed %q, want the input once", typed)
	}
}

func TestAScreenThatKeepsChangingEndsTheCall(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	typed := desk.typedAfter(func() {
		results := desk.send(t.Context(), yes)
		for range maxInputRequests {
			receive(t, desk.asked)
			desk.ssh.Shell(0).Print("\r\nanother? ")
			receive(t, desk.settled)
		}
		if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusScreenChanged || output.Notice != screenChangedNotice {
			t.Errorf("send_input = %+v, want the screen changed", output)
		}
		expectLimit(t, receive(t, desk.send(t.Context(), yes)), "a moment ago")
	})
	if desk.expectNoQuestion(t); typed != "" {
		t.Errorf("typed %q", typed)
	}
	desk.expectInputEntry(t, yesRecorded, Undecided, audit.OutcomeNotRun)
}

// FakeRacingApprover approves at once, and has the screen change right before the
// answer arrives: nobody takes the question back in time.
type FakeRacingApprover struct {
	Asked  []approval.Request
	Change func(times int)
}

func (f *FakeRacingApprover) Ask(_ context.Context, request approval.Request) (approval.Decision, error) {
	f.Asked = append(f.Asked, request)
	f.Change(len(f.Asked))
	return approval.Decision{Verdict: approval.Approved}, nil
}

func (*FakeRacingApprover) WithdrawInput(session.ID) {}

func TestAnApprovalOfAScreenThatIsGoneCountsForNothing(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	approver := &FakeRacingApprover{Change: func(times int) {
		if times == 1 {
			desk.ssh.Shell(0).Print("\r\nDelete everything? ")
			desk.awaitShown(t, "Delete everything? ")
		}
	}}
	call := ToolCall{Tool: SendInputName, Client: desk.client(t), Input: SendInputInput{SessionID: desk.id, Text: "y"}, record: &callRecord{}}
	passed := 0
	typed := desk.typedAfter(func() {
		_, err := NewInputGate(desk.sessions, desk.registry, approver).Pass(t.Context(), call, func(ctx context.Context, call ToolCall) (ToolOutput, error) {
			passed++
			return desk.typeAs(session.AgentInput{Text: "y"})(ctx, call)
		})
		if err != nil {
			t.Errorf("Pass() error = %v", err)
		}
	})
	if typed != "y" || passed != 2 || len(approver.Asked) != 2 {
		t.Fatalf("typed %q after %d approvals and %d questions, want it once, after the second", typed, passed, len(approver.Asked))
	}
	if first, second := approver.Asked[0].Text, approver.Asked[1].Text; !strings.HasPrefix(first, "first\n") || !strings.HasPrefix(second, "repeated\n") || !strings.HasSuffix(second, "Delete everything? ") {
		t.Errorf("asked %+v", approver.Asked)
	}
}

// An approval that counted for nothing leaves no word about it in the audit.
func TestAWarningThatWasForAScreenThatIsGoneIsNotRecorded(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).underSudo(t)
	id, err := desk.journal.Begin(t.Context(), audit.Attempt{Command: inputText(yes, false), IsInput: true})
	if err != nil {
		t.Fatal(err)
	}
	call := ToolCall{Tool: SendInputName, Client: desk.client(t), Input: SendInputInput{SessionID: desk.id, Text: "y", Keys: "enter"}, record: &callRecord{}}
	entry := &inputEntry{gate: &auditGate{journal: desk.journal}, id: id, call: call, outcome: audit.OutcomeNotRun}
	approver, seen := &FakeRacingApprover{Change: func(int) {}}, []string{}
	_, _ = NewInputGate(desk.sessions, desk.registry, approver).Pass(withInputEntry(t.Context(), entry), call, func(context.Context, ToolCall) (ToolOutput, error) {
		approver.Change = func(int) { seen = append(seen, recorded(t, desk.journal)[1].Command) }
		seen = append(seen, recorded(t, desk.journal)[1].Command)
		return nil, session.ErrScreenChanged
	})
	if len(seen) < 2 || seen[0] != yesWarned || seen[1] != yesRecorded {
		t.Errorf("recorded %q, want the warning only while the approval counts", seen)
	}
}

// typeAs is the handler behind the gate.
func (d *inputDesk) typeAs(input session.AgentInput) ToolHandler {
	return func(ctx context.Context, call ToolCall) (ToolOutput, error) {
		_, err := d.sessions.TypeInput(ctx, session.OwnerID(call.Client), d.id, input, inputViewOf(ctx))
		return RunCommandOutput{}, err
	}
}

// Issue #21: the last approval was for a screen that was gone, so nobody let the input
// through.
func TestAnApprovalThatCountsForNothingIsNoDecision(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	approver := &FakeRacingApprover{Change: func(times int) {
		text := fmt.Sprintf("another %d? ", times)
		desk.ssh.Shell(0).Print("\r\n" + text)
		desk.awaitShown(t, text)
	}}
	call := ToolCall{Tool: SendInputName, Client: desk.client(t), Input: SendInputInput{SessionID: desk.id, Text: "y"}, record: &callRecord{}}
	typed := desk.typedAfter(func() {
		output, err := NewInputGate(desk.sessions, desk.registry, approver).Pass(t.Context(), call, desk.typeAs(session.AgentInput{Text: "y"}))
		if answer, _ := output.(RunCommandOutput); err != nil || answer.Status != StatusScreenChanged {
			t.Errorf("Pass() = %+v, %v; want the screen changed", output, err)
		}
	})
	if typed != "" || len(approver.Asked) != maxInputRequests || call.Decision() != Undecided {
		t.Errorf("typed %q after %d questions with the decision %q, want nothing and none", typed, len(approver.Asked), call.Decision())
	}
}

// What was approved before the user had the terminal is not for the time after it.
func TestAnInputRemembersWhoHadTheTerminalWhenItWasMade(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	approver := &FakeRacingApprover{Change: func(int) {}}
	call := ToolCall{Tool: SendInputName, Client: desk.client(t), Input: SendInputInput{SessionID: desk.id, Text: "y"}, record: &callRecord{}}
	output, err := NewInputGate(desk.sessions, desk.registry, approver).Pass(t.Context(), call, func(ctx context.Context, _ ToolCall) (ToolOutput, error) {
		desk.press(t, "n\r")
		desk.awaitShown(t, "done\r\n")
		desk.handBack(t)
		desk.waiting(t)
		_, err := desk.sessions.LookAtInput(ctx, session.OwnerID(call.Client), desk.id, session.AgentInput{Text: "y"})
		return nil, err
	})
	if answer, _ := output.(RunCommandOutput); err != nil || answer.Status != StatusHandedBack {
		t.Errorf("Pass() = %+v, %v; want it refused as from before the hand-back", output, err)
	}
}

// client returns who the desk's agent is to the server.
func (d *inputDesk) client(t *testing.T) ClientID {
	t.Helper()
	return ClientID(recorded(t, d.journal)[0].ClientID)
}

func TestWhatEndsTheWaitForTheUserTypesNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*testing.T, *inputDesk, context.CancelFunc)
		want   string
	}{
		"the panic button": {func(t *testing.T, d *inputDesk, _ context.CancelFunc) {
			if err := d.panic.Block(t.Context()); err != nil {
				t.Error(err)
			}
		}, AgentBlockedText},
		"the session is closed": {func(t *testing.T, d *inputDesk, _ context.CancelFunc) {
			if err := d.registry.Sessions().Close(d.id); err != nil {
				t.Error(err)
			}
		}, unknownSessionText},
		"the host is switched off, then it is approved": {func(t *testing.T, d *inputDesk, _ context.CancelFunc) {
			setAgentAllowed(t, d.hosts, d.hostID, false)
			_ = d.approvals.Answer(d.approvals.Pending()[0].ID, approval.Decision{Verdict: approval.Approved})
		}, unknownSessionText},
		"the agent cancels": {func(_ *testing.T, _ *inputDesk, cancel context.CancelFunc) { cancel() }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			typed := desk.typedAfter(func() {
				results := desk.send(ctx, yes)
				asked := receive(t, desk.asked)
				tc.change(t, desk, cancel)
				if settled := receive(t, desk.settled); settled != asked.ID {
					t.Errorf("settled %q, want %q", settled, asked.ID)
				}
				if result := receive(t, results); tc.want != "" {
					expectRefusal(t, result, tc.want)
				}
			})
			if typed != "" {
				t.Errorf("typed %q", typed)
			}
		})
	}
}

func TestTheEndOfTheCommandTakesTheQuestionAway(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	results := desk.send(t.Context(), yes)
	asked := receive(t, desk.asked)
	if output := answered[RunCommandOutput](t, receive(t, desk.send(t.Context(), SendInputInput{Keys: "ctrl+c"}))); output.Status != StatusCompleted {
		t.Errorf("send_input = %+v, want Ctrl+C to end the command", output)
	}
	if settled := receive(t, desk.settled); settled != asked.ID {
		t.Errorf("settled %q, want %q", settled, asked.ID)
	}
	expectRefusal(t, receive(t, results), nothingRunningText)
	desk.expectNoQuestion(t)
}

var (
	_ InputSessions = (*session.AgentSessions)(nil)
	_ InputApprover = (*approval.Queue)(nil)
)
