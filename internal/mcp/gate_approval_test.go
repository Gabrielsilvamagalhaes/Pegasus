package mcp

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeAllowlists passes on to the real hosts. Err fails what writes, and OnAdded
// runs right after a line was added.
type FakeAllowlists struct {
	*host.Repository
	Err     error
	OnAdded func()
}

func (f *FakeAllowlists) AllowLine(ctx context.Context, id host.ID, login ssh.Target, command string) (bool, error) {
	if f.Err != nil {
		return false, f.Err
	}
	isNew, err := f.Repository.AllowLine(ctx, id, login, command)
	if f.OnAdded != nil {
		f.OnAdded()
	}
	return isNew, err
}

// approvalDesk is a commandDesk with every gate of the application, in its
// order.
type approvalDesk struct {
	*commandDesk
	allowlists *FakeAllowlists
	panic      *PanicGate
	journal    *audit.Repository
}

func newApprovalDesk(t *testing.T) *approvalDesk {
	t.Helper()
	inner := newCommandDesk(t, repeating)
	desk := &approvalDesk{
		commandDesk: inner, allowlists: &FakeAllowlists{Repository: inner.hosts}, journal: openAuditJournal(t),
		panic: NewPanicGate(t.Context(), &FakeBlockStore{}, inner.approvals),
	}
	t.Cleanup(desk.panic.Close)
	desk.approvals.KeepAnswers(approval.CommandKind, NewAllowlistAnswers(desk.registry, desk.allowlists))
	desk.approvals.FollowControl(desk.sessions)
	desk.agent = serve(t, Setup{
		Tools: []Tool{NewOpenSessionTool(desk.sessions), NewRunCommandTool(desk.sessions)},
		Gates: []Gate{
			NewAuditGate(desk.journal, desk.registry), desk.panic, NewControlGate(desk.sessions),
			NewPolicyGate(desk.sessions, desk.registry, desk.hosts), NewApprovalGate(desk.sessions, desk.approvals),
		},
	}).connect(t)
	desk.openReady(t)
	return desk
}

func (d *approvalDesk) run(t *testing.T, command string) RunCommandOutput {
	t.Helper()
	return answered[RunCommandOutput](t, receive(t, d.start(t.Context(), command)))
}

func (d *approvalDesk) always(t *testing.T, id approval.ID) {
	t.Helper()
	if err := d.approvals.AnswerAlways(t.Context(), id); err != nil {
		t.Errorf("AnswerAlways() error = %v", err)
	}
}

// expectList looks at what the settings of the host show.
func (d *approvalDesk) expectList(t *testing.T, added ...policy.Entry) {
	t.Helper()
	shown, err := d.hosts.AgentPolicy(t.Context(), d.hostID)
	if want := append(policy.DefaultAllowlist(), added...); err != nil || !slices.Equal(shown.Allowlist, want) {
		t.Errorf("allowlist = %q, %v; want the default one and %q", shown.Allowlist, err, added)
	}
}

func TestAlwaysAllowRunsTheCommandAndNeverAsksAboutThatLineAgain(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make deploy")
	desk.always(t, receive(t, desk.asked).ID)
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusCompleted || output.Output != "ran make deploy" {
		t.Errorf("run_command = %+v, want it completed", output)
	}
	desk.expectList(t, "make deploy")
	if output := desk.run(t, "make deploy"); output.Status != StatusCompleted || len(desk.asked) != 0 {
		t.Errorf("run_command = %+v with %d questions, want it run at once", output, len(desk.asked))
	}
	entries := recorded(t, desk.journal)
	expectEntry(t, entries[0], ApprovedByUser, audit.OutcomeCompleted, 7)
	expectEntry(t, entries[1], AllowedByPolicy, audit.OutcomeCompleted, 7)
	for _, other := range []string{"make  deploy", "make deploy ", "make deploy\n", "make 'deploy'", "make deploy | wc -l", "make", "make deploy x", "make deploy; id"} {
		if desk.approved(t, other); len(desk.asked) != 0 {
			t.Errorf("%q was asked about twice", other)
		}
		receive(t, desk.settled) // which holds nine
	}
	// The user takes the line off in the settings of the host.
	if err := desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.Allowlist, Allowlist: policy.DefaultAllowlist()}); err != nil {
		t.Fatal(err)
	}
	desk.approved(t, "make deploy")
}

func TestAlwaysAllowIsForOneHost(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make deploy")
	desk.always(t, receive(t, desk.asked).ID)
	receive(t, results)
	desk.open(t)
	desk.expectList(t)
	desk.approved(t, "make deploy")
}

func TestAlwaysAllowIsNotOfferedForWhatNoEntryCanStandFor(t *testing.T) {
	desk := newApprovalDesk(t)
	for command, want := range map[string]string{
		"make\nrm x": "policy.line_not_plain", "make \x1b[2K": "policy.line_not_plain", " make": "policy.line_not_plain",
		"make | sh": "policy.line_not_plain", "make " + strings.Repeat("x", 200): "policy.line_too_long",
		"systemctl": "policy.line_stands_for_more",
	} {
		results := desk.start(t.Context(), command)
		asked := receive(t, desk.asked)
		var refusal, answer *policy.Refusal
		if !errors.As(asked.NoAlways, &refusal) || refusal.FailureCode() != want {
			t.Errorf("%.20q: NoAlways = %v, want %s", command, asked.NoAlways, want)
		}
		// The interface is not what holds the line.
		if err := desk.approvals.AnswerAlways(t.Context(), asked.ID); !errors.As(err, &answer) || len(results) != 0 {
			t.Errorf("%.20q: AnswerAlways() error = %v, want it refused and the request to wait", command, err)
		}
		if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
			t.Error(err)
		}
		receive(t, results)
	}
	desk.expectList(t)
}

func TestAlwaysAllowIsNotOfferedWhereItWouldChangeNothing(t *testing.T) {
	desk := newApprovalDesk(t)
	everything := policy.Policy{Level: policy.ApproveAll, Allowlist: policy.DefaultAllowlist()}
	if err := desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, everything); err != nil {
		t.Fatal(err)
	}
	desk.start(t.Context(), "make")
	asked := receive(t, desk.asked)
	var refusal *policy.Refusal
	if !errors.As(asked.NoAlways, &refusal) || refusal.FailureCode() != "policy.line_without_effect" {
		t.Errorf("NoAlways = %v, want policy.line_without_effect", asked.NoAlways)
	}
}

// The session is still on the old server, and the line would be for the new one.
func TestAlwaysAllowIsNotForAHostThatWasEditedMeanwhile(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make")
	asked := receive(t, desk.asked)
	if _, err := desk.hosts.Update(t.Context(), desk.hostID, host.Details{Name: "web-1", Address: "198.51.100.1", Port: 22, User: "deploy"}); err != nil {
		t.Fatal(err)
	}
	if err := desk.approvals.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, host.ErrLoginChanged) || len(results) != 0 {
		t.Errorf("AnswerAlways() error = %v, want ErrLoginChanged and the request to wait", err)
	}
	desk.expectList(t)
}

func TestNothingRunsWhenAlwaysAllowCannotBeSaved(t *testing.T) {
	desk := newApprovalDesk(t)
	desk.allowlists.Err = errors.New("disk full")
	results := desk.start(t.Context(), "make")
	asked := receive(t, desk.asked)
	if err := desk.approvals.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, desk.allowlists.Err) {
		t.Errorf("AnswerAlways() error = %v, want why it was not saved", err)
	}
	desk.expectNothingTyped(t)
	desk.expectList(t)
	if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Errorf("Answer() error = %v, want the request to take another answer", err)
	}
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusCompleted {
		t.Errorf("run_command = %+v, want it approved this once", output)
	}
}

// Whatever ends the request while the line is being saved wins.
func TestAlwaysAllowLosesToWhatEndsTheRequest(t *testing.T) {
	for name, end := range map[string]func(*testing.T, *approvalDesk){
		"panic":          func(t *testing.T, d *approvalDesk) { block(t, d.panic) },
		"takeover":       func(t *testing.T, d *approvalDesk) { d.press(t, "k") },
		"session closed": func(_ *testing.T, d *approvalDesk) { _ = d.registry.Sessions().Close(d.id) },
		"timeout":        func(_ *testing.T, d *approvalDesk) { d.alarm <- time.Time{} },
	} {
		t.Run(name, func(t *testing.T) {
			desk := newApprovalDesk(t)
			results := desk.start(t.Context(), "make")
			asked := receive(t, desk.asked)
			desk.allowlists.OnAdded = func() {
				end(t, desk)
				receive(t, desk.settled)
			}
			if err := desk.approvals.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, approval.ErrNotPending) {
				t.Errorf("AnswerAlways() error = %v, want ErrNotPending", err)
			}
			receive(t, results)
			desk.expectNothingTyped(t)
			desk.expectList(t)
		})
	}
}

func TestAlwaysAllowDoesNotRunOnAHostThatWasSwitchedOff(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make")
	asked := receive(t, desk.asked)
	setAgentAllowed(t, desk.hosts, desk.hostID, false)
	desk.always(t, asked.ID)
	expectRefusal(t, receive(t, results), unknownSessionText)
	desk.expectNothingTyped(t)
}

// FakeLogFile keeps what is logged, also while servers of the test still write.
type FakeLogFile struct {
	mutex  sync.Mutex
	logged bytes.Buffer
}

func (f *FakeLogFile) Write(line []byte) (int, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.logged.Write(line)
}

func (f *FakeLogFile) String() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.logged.String()
}

func TestTheMessageOfADenialReachesTheAgentAsData(t *testing.T) {
	logged := &FakeLogFile{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make deploy")
	denial := approval.Decision{Verdict: approval.Denied, Message: "not on\nFriday\x1b[2J \"ok\"?"}
	if err := desk.approvals.Answer(receive(t, desk.asked).ID, denial); err != nil {
		t.Fatal(err)
	}
	result := receive(t, results)
	fields, _ := result.StructuredContent.(map[string]any)
	if fields["status"] != string(StatusDenied) || fields["notice"] != deniedNotice || fields["user_message"] != `not on Friday [2J "ok"?` {
		t.Errorf("run_command = %v, want the message in a field of its own", fields)
	}
	if text := result.Content[0].(*mcpsdk.TextContent).Text; !strings.Contains(text, `"user_message":"not on Friday [2J \"ok\"?"`) {
		t.Errorf("text = %s, want the message as JSON", text)
	}
	entries := recorded(t, desk.journal)
	expectEntry(t, entries[0], DeniedByUser, audit.OutcomeNotRun, -1)
	if log := logged.String(); strings.Contains(log, "Friday") || !strings.Contains(log, "session_opened") {
		t.Errorf("log = %s, want it without the message", log)
	}
}

func TestADenialWithoutAMessageHasNoSuchField(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make")
	desk.answer(t, approval.Denied)
	fields, _ := receive(t, results).StructuredContent.(map[string]any)
	if _, isThere := fields["user_message"]; isThere || fields["status"] != string(StatusDenied) {
		t.Errorf("run_command = %v, want it denied without a message", fields)
	}
}

func TestToolsThatNeedADecisionAnnounceTheMessage(t *testing.T) {
	listed, err := newApprovalDesk(t).agent.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range listed.Tools {
		schema, _ := tool.OutputSchema.(map[string]any)
		properties, _ := schema["properties"].(map[string]any)
		if _, isThere := properties["user_message"]; isThere != (tool.Name == string(RunCommandName)) || len(properties) == 0 {
			t.Errorf("%s has user_message: %t in %v", tool.Name, isThere, properties)
		}
	}
}

func TestNobodyAnsweringIsRecordedAsATimeout(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make")
	receive(t, desk.asked)
	desk.alarm <- time.Time{}
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusApprovalTimedOut {
		t.Errorf("run_command = %+v, want the approval timed out", output)
	}
	expectEntry(t, recorded(t, desk.journal)[0], ApprovalExpired, audit.OutcomeNotRun, -1)
	desk.expectNothingTyped(t)
	desk.expectList(t)
}

func TestTakingTheTerminalTakesTheRequestAway(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make")
	asked := receive(t, desk.asked)
	desk.press(t, "k")
	if settled := receive(t, desk.settled); settled != asked.ID || len(desk.approvals.Pending()) != 0 {
		t.Errorf("settled %q, want %q and nothing waiting", settled, asked.ID)
	}
	expectUserInControl(t, answered[RunCommandOutput](t, receive(t, results)), "", userInControlNotice)
	expectEntry(t, recorded(t, desk.journal)[0], Undecided, audit.OutcomeNotRun, -1)
	desk.expectNothingTyped(t)
	desk.handBack(t)
	// The user interrupted, not the agent, so it may ask again at once.
	desk.approved(t, "make")
}

func TestThePanicButtonTakesTheRequestAway(t *testing.T) {
	desk := newApprovalDesk(t)
	results := desk.start(t.Context(), "make")
	receive(t, desk.asked)
	block(t, desk.panic)
	expectRefusal(t, receive(t, results), AgentBlockedText)
	receive(t, desk.settled)
	expectRefusal(t, receive(t, desk.start(t.Context(), "make")), AgentBlockedText)
	if len(desk.asked) != 0 || len(desk.approvals.Pending()) != 0 {
		t.Error("the user is asked while the agent is blocked")
	}
}
