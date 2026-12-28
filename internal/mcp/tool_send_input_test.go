package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

const inputQuestion = "Continue? [y/N] "

var yes = SendInputInput{Text: "y", Keys: "enter"}

// inputDesk is a host that lets the agent run anything without a question, with every
// gate of the application but the one of the transfers. Its commands ask once, print
// the answer and exit with 5, or with 130 after Ctrl+C.
type inputDesk struct {
	*commandDesk
	journal *audit.Repository
	panic   *PanicGate
	// asksSudo has the commands show the prompt of sudo instead of the question.
	asksSudo atomic.Bool
	// readsKey has them take the first q and end, without showing it.
	readsKey atomic.Bool
	// readsLines has them take one line after the other.
	readsLines atomic.Bool
}

func newInputDesk(t *testing.T, aboutTerminal string) *inputDesk {
	t.Helper()
	journal := openAuditJournal(t)
	desk := newInputDeskWith(t, aboutTerminal, journal)
	desk.journal = journal
	return desk
}

func newInputDeskWith(t *testing.T, aboutTerminal string, journal AuditJournal) *inputDesk {
	t.Helper()
	desk := &inputDesk{}
	desk.commandDesk = newCommandDesk(t, func(_ string, print func(string)) int { return desk.ask(print) })
	desk.ssh.AboutTerminal = aboutTerminal
	desk.panic = NewPanicGate(t.Context(), &FakeBlockStore{}, desk.approvals)
	t.Cleanup(desk.panic.Close)
	desk.approvals.FollowControl(desk.sessions)
	desk.agent = serve(t, Setup{
		Tools: []Tool{
			NewOpenSessionTool(desk.sessions), NewRunCommandTool(desk.sessions), NewRunCommandOutputTool(desk.sessions),
			NewSendInputTool(desk.sessions),
		},
		Gates: []Gate{
			NewAuditGate(journal, desk.registry, desk.sessions), desk.panic, NewControlGate(desk.sessions),
			NewPolicyGate(desk.sessions, desk.registry, desk.hosts), NewSudoGate(desk.sessions, desk.registry, desk.approvals),
			NewInputGate(desk.sessions, desk.registry, desk.approvals), NewApprovalGate(desk.sessions, desk.approvals),
		},
		Observers: []ClientObserver{NewSessionReleaser(desk.sessions)},
	}).connect(t)
	desk.openReady(t)
	if err := desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.Automatic}); err != nil {
		t.Fatal(err)
	}
	return desk
}

func (d *inputDesk) ask(print func(string)) (exitCode int) {
	if d.asksSudo.Load() {
		print(d.ssh.Shell(0).SudoPrompt())
	} else {
		print(inputQuestion)
	}
	if d.readsKey.Load() {
		_, _ = d.ssh.Shell(0).Await("q")
		return 0
	}
	answer, isTyped := d.ssh.Shell(0).Await("\r", "\x03")
	for d.readsLines.Load() && isTyped && !strings.HasSuffix(answer, "\x03") {
		answer, isTyped = d.ssh.Shell(0).Await("\r", "\x03")
	}
	if strings.HasSuffix(answer, "\x03") {
		print("^C\r\n")
		return 130
	}
	print(strings.TrimSuffix(answer, "\r") + "\r\ndone\r\n")
	return 5
}

// waiting starts a command, which then waits for its answer.
func (d *inputDesk) waiting(t *testing.T) *inputDesk {
	t.Helper()
	if output := answered[RunCommandOutput](t, receive(t, d.start(t.Context(), "apt upgrade"))); output.Status != StatusRunning {
		t.Fatalf("run_command = %+v, want it running", output)
	}
	return d
}

// send leaves a call of send_input in progress.
func (d *inputDesk) send(ctx context.Context, input SendInputInput) <-chan *mcpsdk.CallToolResult {
	input.SessionID = d.id
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(ctx, &mcpsdk.CallToolParams{Name: string(SendInputName), Arguments: input})
		results <- result
	}()
	return results
}

// typedAfter returns what reached the program since do started.
func (d *inputDesk) typedAfter(do func()) string {
	before := d.ssh.Shell(0).Typed()
	do()
	return strings.TrimPrefix(d.ssh.Shell(0).Typed(), before)
}

func (d *inputDesk) expectInputEntry(t *testing.T, text string, decision CallDecision, outcome audit.Outcome) {
	t.Helper()
	entries := recorded(t, d.journal)
	last := entries[len(entries)-1]
	expectEntry(t, last, decision, outcome, -1)
	if last.Command != text || !last.IsInput {
		t.Errorf("entry = %q, input %t; want the input %q", last.Command, last.IsInput, text)
	}
}

func (d *inputDesk) expectNoQuestion(t *testing.T) {
	t.Helper()
	if len(d.asked) != 0 {
		t.Errorf("the user was asked %+v", receive(t, d.asked).Request)
	}
}

const yesRecorded = "text: \"y\"\nkeys: \"enter\""

func TestSendInputTypesWhatTheUserApproved(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	desk.expectNoQuestion(t)
	var output RunCommandOutput
	typed := desk.typedAfter(func() {
		results := desk.send(t.Context(), yes)
		asked := receive(t, desk.asked)
		if asked.Kind != approval.InputKind || asked.SessionID != desk.id || asked.HostID != desk.hostID ||
			!strings.HasPrefix(asked.Text, "first\ny\nenter\n1\napt upgrade\n0\n") || !strings.HasSuffix(asked.Text, "$ apt upgrade\n"+inputQuestion) {
			t.Errorf("asked %+v, want the input, the command and the screen", asked.Request)
		}
		if err := desk.approvals.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, approval.ErrAskedEveryTime) {
			t.Errorf("AnswerAlways() error = %v, want ErrAskedEveryTime", err)
		}
		if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
			t.Fatal(err)
		}
		output = answered[RunCommandOutput](t, receive(t, results))
	})
	if typed != "y\r" || output.Status != StatusCompleted || *output.ExitCode != 5 || output.Output != inputQuestion+"y\ndone" {
		t.Errorf("typed %q, send_input = %+v; want the answer and the end of the command", typed, output)
	}
	desk.expectInputEntry(t, yesRecorded, ApprovedByUser, audit.OutcomeCompleted)
	if first := recorded(t, desk.journal)[0]; first.IsInput || first.Command != "apt upgrade" {
		t.Errorf("entry of the command = %+v", first)
	}
}

func TestAnInputTheUserDoesNotApproveIsNeverTyped(t *testing.T) {
	for name, tc := range map[string]struct {
		answer   func(*testing.T, *inputDesk, approval.ID)
		status   CommandStatus
		message  string
		decision CallDecision
	}{
		"denied": {func(_ *testing.T, d *inputDesk, id approval.ID) {
			_ = d.approvals.Answer(id, approval.Decision{Verdict: approval.Denied})
		}, StatusDenied, "", DeniedByUser},
		"denied with a message": {func(_ *testing.T, d *inputDesk, id approval.ID) {
			_ = d.approvals.Answer(id, approval.Decision{Verdict: approval.Denied, Message: "say n"})
		}, StatusDenied, "say n", DeniedByUser},
		"not answered":        {func(_ *testing.T, d *inputDesk, _ approval.ID) { d.alarm <- time.Time{} }, StatusApprovalTimedOut, "", ApprovalExpired},
		"the user takes over": {func(t *testing.T, d *inputDesk, _ approval.ID) { d.press(t, "\x1b[A") }, StatusUserInControl, "", Undecided},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
			typed := desk.typedAfter(func() {
				results := desk.send(t.Context(), yes)
				tc.answer(t, desk, receive(t, desk.asked).ID)
				fields := receive(t, results).StructuredContent.(map[string]any)
				message, _ := fields[userMessageField].(string)
				if fields["status"] != string(tc.status) || message != tc.message {
					t.Errorf("send_input = %v, want %s and the message %q", fields, tc.status, tc.message)
				}
			})
			if strings.Contains(typed, "y") {
				t.Errorf("typed %q", typed)
			}
			desk.expectInputEntry(t, yesRecorded, tc.decision, audit.OutcomeNotRun)
		})
	}
}

func TestADenialWithoutAMessagePausesInputsToo(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	results := desk.send(t.Context(), yes)
	asked := receive(t, desk.asked)
	expectRefusal(t, receive(t, desk.send(t.Context(), SendInputInput{Text: "n"})), inputPendingText)
	if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Denied}); err != nil {
		t.Fatal(err)
	}
	receive(t, results)
	expectLimit(t, receive(t, desk.send(t.Context(), SendInputInput{Text: "n"})), "a moment ago")
	desk.expectNoQuestion(t)
}

func TestCtrlCNeedsNoApproval(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalHidesLines).waiting(t)
	interrupt := SendInputInput{Keys: "Ctrl+C"}
	typed := desk.typedAfter(func() {
		output := answered[RunCommandOutput](t, receive(t, desk.send(t.Context(), interrupt)))
		if output.Status != StatusCompleted || *output.ExitCode != 130 {
			t.Errorf("send_input = %+v, want the command ended", output)
		}
	})
	if typed != "\x03" {
		t.Errorf("typed %q, want Ctrl+C", typed)
	}
	desk.expectNoQuestion(t)
	desk.expectInputEntry(t, `keys: "ctrl+c"`, AllowedByPolicy, audit.OutcomeCompleted)
	desk.waiting(t)
	typed = desk.typedAfter(func() {
		expectRefusal(t, receive(t, desk.send(t.Context(), interrupt)), interruptedJustNowText)
	})
	if typed != "" {
		t.Errorf("typed %q right after the first", typed)
	}
	desk.expectInputEntry(t, `keys: "ctrl+c"`, AllowedByPolicy, audit.OutcomeNotRun)
}

func TestCtrlCWithAnythingElseIsAskedAbout(t *testing.T) {
	for _, input := range []SendInputInput{{Keys: "ctrl+c ctrl+c"}, {Keys: "ctrl+d"}, {Text: "x", Keys: "ctrl+c"}, {Keys: "enter"}} {
		desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
		results := desk.send(t.Context(), input)
		if asked := desk.answer(t, approval.Denied); asked.Kind != approval.InputKind {
			t.Errorf("%+v: asked %+v, want the question about an input", input, asked)
		}
		receive(t, results)
	}
}

func TestCtrlCIsForARunningCommandUnderTheAgent(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes)
	interrupt := SendInputInput{Keys: "ctrl+c"}
	typed := desk.typedAfter(func() {
		expectRefusal(t, receive(t, desk.send(t.Context(), interrupt)), nothingRunningText)
		expectRefusal(t, receive(t, desk.send(t.Context(), SendInputInput{Text: "rm -rf ~", Keys: "enter"})), nothingRunningText)
	})
	if typed != "" {
		t.Errorf("typed %q at the prompt", typed)
	}
	desk.expectInputEntry(t, "text: "+withheldText+"\nkeys: \"enter\"", Undecided, audit.OutcomeNotRun)
	desk.waiting(t).press(t, "k")
	typed = desk.typedAfter(func() {
		if output := answered[RunCommandOutput](t, receive(t, desk.send(t.Context(), interrupt))); output.Status != StatusUserInControl || output.Notice != inputControlNotice {
			t.Errorf("send_input = %+v, want the user in control", output)
		}
	})
	if typed != "" {
		t.Errorf("typed %q under the user", typed)
	}
	if err := desk.panic.Block(t.Context()); err != nil {
		t.Fatal(err)
	}
	expectRefusal(t, receive(t, desk.send(t.Context(), interrupt)), AgentBlockedText)
	desk.expectInputEntry(t, `keys: "ctrl+c"`, BlockedByUser, audit.OutcomeNotRun)
	desk.expectNoQuestion(t)
}

// Issue #21: whatever form the answer has, nothing keeps it.
func TestAnAnswerToAQuestionForASecretIsRefusedAndKeptNowhere(t *testing.T) {
	log := captureLog(t)
	desk := newInputDesk(t, sessiontest.TerminalHidesLines).waiting(t)
	typed := desk.typedAfter(func() {
		for _, input := range []SendInputInput{
			{Text: "hunter2", Keys: "enter"}, {Text: "hunter2\n"}, {Keys: "hunter2"}, {Text: "hunter2" + strings.Repeat("x", 2000)}, {Keys: "enter"},
		} {
			expectRefusal(t, receive(t, desk.send(t.Context(), input)), secretAskedText)
		}
		result, err := desk.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
			Name: string(SendInputName), Arguments: json.RawMessage(`{"session_id":"` + string(desk.id) + `","answer":"hunter2"}`),
		})
		if err != nil || !result.IsError {
			t.Errorf("CallTool() = %+v, %v; want a refusal", result, err)
		}
	})
	if typed != "" {
		t.Errorf("typed %q", typed)
	}
	desk.expectNoQuestion(t)
	entries := recorded(t, desk.journal)
	everything, _ := json.Marshal(entries)
	if strings.Contains(string(everything)+log.String(), "hunter2") {
		t.Errorf("the secret is in the audit or the log: %s", everything)
	}
	if len(entries) != 7 || entries[1].Command != "text: "+withheldText+"\nkeys: \"enter\"" || entries[3].Command != "keys: "+withheldText {
		t.Errorf("entries = %+v, want one for each refusal", entries)
	}
	for _, entry := range entries[1:] {
		expectEntry(t, entry, Undecided, audit.OutcomeNotRun, -1)
		if !entry.IsInput {
			t.Errorf("entry = %+v, want it marked as an input", entry)
		}
	}
}

func TestAnInputIsRefusedWhenTheServerCannotTellAboutTheEcho(t *testing.T) {
	desk := newInputDesk(t, "").waiting(t)
	expectRefusal(t, receive(t, desk.send(t.Context(), yes)), echoUnknownText)
	desk.expectNoQuestion(t)
	desk.expectInputEntry(t, "text: "+withheldText+"\nkeys: \"enter\"", Undecided, audit.OutcomeNotRun)
}

func TestAnInputThatCannotBeTypedIsRecordedQuoted(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	result := receive(t, desk.send(t.Context(), SendInputInput{Text: "y\nkeys: \"up\"", Keys: "ctrl+z"}))
	expectLimit(t, result, "For Enter write enter in keys")
	desk.expectNoQuestion(t)
	desk.expectInputEntry(t, `text: "y\nkeys: \"up\""`+"\n"+`keys: "ctrl+z"`, Undecided, audit.OutcomeNotRun)
}

func TestAnInputThatCannotBeRecordedIsNotTyped(t *testing.T) {
	for name, journal := range map[string]FakeFailingJournal{
		"no entry": {BeginErr: errors.New("disk full")}, "no text": {DescribeErr: errors.New("disk full")},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newInputDeskWith(t, sessiontest.TerminalEchoes, &FakeInputJournal{FakeFailingJournal: journal})
			desk.waiting(t)
			typed := desk.typedAfter(func() {
				expectRefusal(t, receive(t, desk.send(t.Context(), yes)), unrecordedInputText)
			})
			if desk.expectNoQuestion(t); typed != "" {
				t.Errorf("typed %q", typed)
			}
		})
	}
}

// FakeInputJournal fails only for inputs.
type FakeInputJournal struct{ FakeFailingJournal }

func (f *FakeInputJournal) Begin(ctx context.Context, attempt audit.Attempt) (audit.EntryID, error) {
	if !attempt.IsInput {
		return 1, nil
	}
	return f.FakeFailingJournal.Begin(ctx, attempt)
}

// The keys can leave at the moment the panic button returns the call.
func TestTheEntryOfAnInputEndsAsTheInputDidInAnyOrder(t *testing.T) {
	journal := openAuditJournal(t)
	gate := &auditGate{journal: journal}
	for _, tc := range []struct {
		err  error
		want audit.Outcome
	}{{nil, audit.OutcomeCompleted}, {session.ErrCommandOutcomeUnknown, audit.OutcomeUnknown}, {session.ErrUserInControl, audit.OutcomeNotRun}, {&session.FirstKeyError{Key: "y"}, audit.OutcomeFirstKeyTyped}} {
		for _, isLate := range []bool{false, true} {
			id, err := journal.Begin(t.Context(), audit.Attempt{Command: "x", IsInput: true})
			if err != nil {
				t.Fatal(err)
			}
			call := ToolCall{Input: yes, record: &callRecord{}}
			call.Decide(ApprovedByUser)
			entry := &inputEntry{gate: gate, id: id, call: call, outcome: audit.OutcomeNotRun}
			steps := []func(){func() { noteInputTyped(context.WithValue(t.Context(), inputEntryKey{}, entry), tc.err) }, entry.close}
			if isLate {
				slices.Reverse(steps)
			}
			for _, step := range steps {
				step()
			}
			entries := recorded(t, journal)
			expectEntry(t, entries[len(entries)-1], ApprovedByUser, tc.want, -1)
		}
	}
}

// FakeUnusedTyper fails the test when an input reaches it.
type FakeUnusedTyper struct{ T *testing.T }

func (f FakeUnusedTyper) TypeInput(
	context.Context, session.OwnerID, session.ID, session.AgentInput, session.InputView,
) (session.TypedInput, error) {
	f.T.Error("an input was typed")
	return session.TypedInput{}, errors.New("unused")
}

func TestAnInputWithoutTheGateIsNeverTyped(t *testing.T) {
	for name, gates := range map[string][]Gate{"no gate": nil, "denied": {FakePolicyGate{Decision: DeniedByUser}}} {
		t.Run(name, func(t *testing.T) {
			agent := serve(t, Setup{Tools: []Tool{NewSendInputTool(FakeUnusedTyper{T: t})}, Gates: gates}).connect(t)
			expectRefusal(t, call(t, agent, SendInputName, yes), InternalErrorText)
		})
	}
}

// Whatever lets a call pass, the session layer types only for a screen that somebody
// approved.
func TestAPolicyCannotLetAnInputPass(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	typed := desk.typedAfter(func() {
		_, err := desk.sessions.TypeInput(t.Context(), session.OwnerID(desk.client(t)), desk.id, yes.typed(), inputViewOf(t.Context()))
		if !errors.Is(err, session.ErrScreenChanged) {
			t.Errorf("TypeInput() error = %v, want ErrScreenChanged", err)
		}
	})
	if typed != "" {
		t.Errorf("typed %q", typed)
	}
}

var _ AgentInputTyper = (*session.AgentSessions)(nil)
