package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// FakeLateDirectory is the registry of a desk that exists only after its gates.
type FakeLateDirectory struct{ registry *session.Registry }

func (f *FakeLateDirectory) List() []session.Entry { return f.registry.List() }

// FakeFailingJournal fails the writes that have an error set.
type FakeFailingJournal struct {
	BeginErr, FinishErr, DescribeErr error
}

func (f FakeFailingJournal) Begin(context.Context, audit.Attempt) (audit.EntryID, error) {
	return 1, f.BeginErr
}

func (f FakeFailingJournal) Finish(context.Context, audit.EntryID, audit.Result) error {
	return f.FinishErr
}

func openAuditJournal(t *testing.T) *audit.Repository {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "audit.db"), audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return audit.NewRepository(database)
}

func newAuditedDesk(t *testing.T, journal AuditJournal, decision CallDecision) *commandDesk {
	t.Helper()
	directory := &FakeLateDirectory{}
	desk := newCommandDesk(t, repeating, NewAuditGate(journal, directory, FakeSharedTabs{}), FakePolicyGate{Decision: decision})
	directory.registry = desk.registry
	return desk.open(t)
}

// recorded returns the entries, oldest first.
func recorded(t *testing.T, journal *audit.Repository) []audit.Entry {
	t.Helper()
	page, err := journal.List(t.Context(), audit.Query{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	slices.Reverse(page.Entries)
	return page.Entries
}

func expectEntry(t *testing.T, entry audit.Entry, decision CallDecision, outcome audit.Outcome, exitCode int) {
	t.Helper()
	got := -1
	if entry.ExitCode != nil {
		got = *entry.ExitCode
	}
	if entry.Decision != audit.Decision(decision) || entry.Outcome != outcome || got != exitCode {
		t.Errorf("entry of %.40q = %q, %q, exit %d; want %q, %q, exit %d",
			entry.Command, entry.Decision, entry.Outcome, got, decision, outcome, exitCode)
	}
}

func TestACommandThePolicyAllowsIsRecorded(t *testing.T) {
	journal := openAuditJournal(t)
	desk := newAuditedDesk(t, journal, AllowedByPolicy)
	answered[RunCommandOutput](t, receive(t, desk.start(t.Context(), "ls\n-l")))
	entries := recorded(t, journal)
	if len(entries) != 1 {
		t.Fatalf("entries = %+v, want one: open_session is no command", entries)
	}
	expectEntry(t, entries[0], AllowedByPolicy, audit.OutcomeCompleted, 7)
	if got := entries[0]; got.Command != "ls\n-l" || got.HostID != desk.hostID || got.HostName != "web-1" ||
		got.SessionID != desk.id || got.ClientID == "" || got.At.IsZero() {
		t.Errorf("entry = %+v, want who ran what where and when", got)
	}
}

func TestApprovedDeniedAndExpiredCommandsAreRecorded(t *testing.T) {
	journal := openAuditJournal(t)
	desk := newAuditedDesk(t, journal, Undecided)
	desk.approved(t, "uptime")
	results := desk.start(t.Context(), "reboot")
	desk.answer(t, approval.Denied)
	receive(t, results)
	// The session is paused after a denial, which is a refusal by a limit.
	receive(t, desk.start(t.Context(), "halt"))
	entries := recorded(t, journal)
	if len(entries) != 3 {
		t.Fatalf("entries = %+v, want 3", entries)
	}
	expectEntry(t, entries[0], ApprovedByUser, audit.OutcomeCompleted, 7)
	expectEntry(t, entries[1], DeniedByUser, audit.OutcomeNotRun, -1)
	expectEntry(t, entries[2], Undecided, audit.OutcomeNotRun, -1)

	expiring := newAuditedDesk(t, journal, Undecided)
	results = expiring.start(t.Context(), "date")
	receive(t, expiring.asked)
	if entry := recorded(t, journal)[3]; entry.Outcome != audit.OutcomePending {
		t.Errorf("outcome while the user is asked = %q, want pending", entry.Outcome)
	}
	expiring.alarm <- time.Time{}
	receive(t, results)
	expectEntry(t, recorded(t, journal)[3], ApprovalExpired, audit.OutcomeNotRun, -1)
}

func TestACallWithInvalidArgumentsIsRecordedBounded(t *testing.T) {
	journal := openAuditJournal(t)
	desk := newAuditedDesk(t, journal, AllowedByPolicy)
	long := strings.Repeat("x", 2*audit.MaxCommandBytes)
	result, err := desk.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
		Name: string(RunCommandName), Arguments: json.RawMessage(`{"commando":"` + long + `"}`),
	})
	if err != nil || !result.IsError {
		t.Fatalf("CallTool() = %+v, %v, want a refusal", result, err)
	}
	entry := recorded(t, journal)[0]
	expectEntry(t, entry, Undecided, audit.OutcomeNotRun, -1)
	if !entry.InvalidInput || !entry.Cut || len(entry.Command) != audit.MaxCommandBytes || entry.HostID != "" {
		t.Errorf("entry: invalid %v, cut %v, %d bytes", entry.InvalidInput, entry.Cut, len(entry.Command))
	}
}

// f48: whatever the agent does, the entry of a command ends as the command did.
func TestTheEndOfACommandIsRecordedWithoutTheAgent(t *testing.T) {
	for name, meanwhile := range map[string]func(desk *commandDesk, cancel context.CancelFunc, results <-chan *mcpsdk.CallToolResult){
		"the call is cancelled": func(_ *commandDesk, cancel context.CancelFunc, _ <-chan *mcpsdk.CallToolResult) { cancel() },
		"nobody asks how it ended": func(desk *commandDesk, _ context.CancelFunc, results <-chan *mcpsdk.CallToolResult) {
			receive(t, results)
			receive(t, desk.start(t.Context(), "refused meanwhile"))
		},
		"the agent leaves": func(desk *commandDesk, _ context.CancelFunc, results <-chan *mcpsdk.CallToolResult) {
			receive(t, results)
			_ = desk.agent.Close()
		},
		"the user takes over": func(desk *commandDesk, _ context.CancelFunc, results <-chan *mcpsdk.CallToolResult) {
			desk.press(t, "k")
			receive(t, results)
		},
	} {
		t.Run(name, func(t *testing.T) {
			journal, release := openAuditJournal(t), make(chan struct{})
			desk := newLongDesk(t, journal, release)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			results := desk.start(ctx, "sleep 300")
			desk.awaitShown(t, "started\r\n")
			meanwhile(desk, cancel, results)
			awaitOutcome(t, journal, audit.OutcomeRunning)
			close(release)
			awaitOutcome(t, journal, audit.OutcomeCompleted)
			expectEntry(t, recorded(t, journal)[0], AllowedByPolicy, audit.OutcomeCompleted, 3)
		})
	}
}

func TestTheEndOfTheSessionClosesTheEntry(t *testing.T) {
	journal, release := openAuditJournal(t), make(chan struct{})
	defer close(release)
	desk := newLongDesk(t, journal, release)
	receive(t, desk.start(t.Context(), "sleep 300"))
	awaitOutcome(t, journal, audit.OutcomeRunning)
	if err := desk.registry.Sessions().Close(desk.id); err != nil {
		t.Fatal(err)
	}
	// Close waits for the entry, or an application that quits would lose it.
	expectEntry(t, recorded(t, journal)[0], AllowedByPolicy, audit.OutcomeUnknown, -1)
}

func TestACallCancelledBeforeItsCommandWasTakenDidNotRun(t *testing.T) {
	journal := openAuditJournal(t)
	gate, ctx := NewAuditGate(journal, FakeSessionDirectory{}, FakeSharedTabs{}), t.Context()
	_, _ = gate.Pass(ctx, commandCall(), func(_ context.Context, call ToolCall) (ToolOutput, error) {
		call.Decide(ApprovedByUser)
		return nil, context.Canceled
	})
	expectEntry(t, recorded(t, journal)[0], ApprovedByUser, audit.OutcomeNotRun, -1)
}

// The two may end in any order, also at once.
func TestAnEntryEndsAsItsCommandDidInAnyOrder(t *testing.T) {
	code := 3
	for name, ending := range map[audit.Outcome]session.CommandEnding{
		audit.OutcomeCompleted: {State: session.CommandCompleted, ExitCode: code},
		audit.OutcomeNotRun:    {State: session.CommandNotRun},
		audit.OutcomeUnknown:   {State: session.CommandLost},
	} {
		for range 200 {
			journal := &FakeAuditJournal{}
			entry := &commandEntry{gate: &auditGate{journal: journal}}
			entry.CommandGiven()
			both := sync.WaitGroup{}
			both.Go(func() { entry.CommandEnded(ending) })
			both.Go(func() { entry.callReturned(audit.Result{Decision: "approved", Outcome: audit.OutcomeUnknown}) })
			both.Wait()
			results := journal.Results()
			last := results[len(results)-1]
			if last.Outcome != name || last.Decision != "approved" || (last.ExitCode != nil) != (name == audit.OutcomeCompleted) {
				t.Fatalf("recorded %+v, want %s last", results, name)
			}
		}
	}
}

// The session has the last word about the exit code.
func TestAnEndWithAnotherExitCodeIsWrittenAgain(t *testing.T) {
	seen, journal := 0, &FakeAuditJournal{}
	entry := &commandEntry{gate: &auditGate{journal: journal}}
	entry.CommandGiven()
	entry.callReturned(audit.Result{Outcome: audit.OutcomeCompleted, ExitCode: &seen})
	entry.CommandEnded(session.CommandEnding{State: session.CommandCompleted, ExitCode: 7})
	if got := journal.Results(); len(got) != 2 || *got[1].ExitCode != 7 {
		t.Errorf("recorded %+v, want the exit code of the session last", got)
	}
}

// FakeDeadlineJournal notes until when each result may be written.
type FakeDeadlineJournal struct {
	FakeAuditJournal
	limits []time.Duration
}

func (f *FakeDeadlineJournal) Finish(ctx context.Context, id audit.EntryID, result audit.Result) error {
	deadline, _ := ctx.Deadline()
	f.limits = append(f.limits, time.Until(deadline))
	return f.FakeAuditJournal.Finish(ctx, id, result)
}

// Closing a session waits for the write, which a locked database can hold.
func TestTheWriteOfAResultHasALimit(t *testing.T) {
	journal := &FakeDeadlineJournal{}
	entry := &commandEntry{gate: &auditGate{journal: journal}}
	entry.CommandGiven()
	entry.callReturned(audit.Result{Outcome: audit.OutcomeRunning})
	entry.CommandEnded(session.CommandEnding{State: session.CommandLost})
	for _, limit := range journal.limits {
		if limit <= 0 || limit > auditWriteLimit {
			t.Errorf("limit = %s, want up to %s", limit, auditWriteLimit)
		}
	}
	if len(journal.limits) != 2 {
		t.Errorf("%d writes, want 2", len(journal.limits))
	}
}

func TestAnEndThatTheCallKnewIsWrittenOnce(t *testing.T) {
	code, journal := 0, &FakeAuditJournal{}
	entry := &commandEntry{gate: &auditGate{journal: journal}}
	entry.CommandGiven()
	entry.callReturned(audit.Result{Outcome: audit.OutcomeCompleted, ExitCode: &code})
	entry.CommandEnded(session.CommandEnding{State: session.CommandCompleted})
	if got := journal.Results(); len(got) != 1 {
		t.Errorf("recorded %+v, want one result", got)
	}
}

func TestACommandThatCannotBeRecordedDoesNotRun(t *testing.T) {
	desk := newAuditedDesk(t, FakeFailingJournal{BeginErr: errors.New("disk full")}, AllowedByPolicy)
	expectRefusal(t, receive(t, desk.start(t.Context(), "ls")), unrecordedText)
	desk.expectNothingTyped(t)
}

func TestAResultThatCannotBeRecordedStillReachesTheAgent(t *testing.T) {
	var logged bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	gate := NewAuditGate(FakeFailingJournal{FinishErr: errors.New("disk full")}, &FakeLateDirectory{session.NewRegistry(nil, nil)}, FakeSharedTabs{})
	call := ToolCall{Tool: RunCommandName, Input: RunCommandInput{Command: "secret-command"}, record: &callRecord{}}
	code := 0
	output, err := gate.Pass(t.Context(), call, func(context.Context, ToolCall) (ToolOutput, error) {
		return RunCommandOutput{Status: StatusCompleted, ExitCode: &code}, nil
	})
	if err != nil || output.(RunCommandOutput).Status != StatusCompleted {
		t.Errorf("Pass() = %+v, %v, want the result of the tool", output, err)
	}
	if !strings.Contains(logged.String(), "audit_write_failed") || strings.Contains(logged.String(), "secret-command") {
		t.Errorf("log = %s, want the failure without the command", logged.String())
	}
}

func TestAFailureAfterAnAllowedCommandIsNotTakenForNotRun(t *testing.T) {
	for _, tc := range []struct {
		decision CallDecision
		err      error
		want     audit.Outcome
	}{
		{AllowedByPolicy, &AgentError{Message: commandOutcomeUnknownText}, audit.OutcomeUnknown},
		{ApprovedByUser, context.Canceled, audit.OutcomeUnknown},
		{ApprovedByUser, &AgentError{Message: commandRunningText}, audit.OutcomeNotRun},
		{ApprovedByUser, &AgentError{Message: unknownSessionText}, audit.OutcomeNotRun},
		{Undecided, context.Canceled, audit.OutcomeNotRun},
	} {
		call := ToolCall{Input: RunCommandInput{}, record: &callRecord{}}
		call.Decide(tc.decision)
		if got := auditResult(call, nil, tc.err).Outcome; got != tc.want {
			t.Errorf("outcome after %q and %v = %q, want %q", tc.decision, tc.err, got, tc.want)
		}
	}
}

// newLongDesk has commands that end with the exit code 3 once release is closed.
func newLongDesk(t *testing.T, journal AuditJournal, release <-chan struct{}) *commandDesk {
	t.Helper()
	directory := &FakeLateDirectory{}
	desk := newCommandDesk(t, func(_ string, print func(string)) int {
		print("started\r\n")
		<-release
		return 3
	}, NewAuditGate(journal, directory, FakeSharedTabs{}), FakePolicyGate{Decision: AllowedByPolicy})
	directory.registry = desk.registry
	return desk.open(t)
}

func commandCall() ToolCall {
	return ToolCall{Tool: RunCommandName, Input: RunCommandInput{Command: "ls"}, record: &callRecord{}}
}

// awaitOutcome waits for the outcome of the first command.
func awaitOutcome(t *testing.T, journal *audit.Repository, want audit.Outcome) {
	t.Helper()
	for limit := time.Now().Add(5 * time.Second); recorded(t, journal)[0].Outcome != want; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("entry = %+v, want the outcome %s", recorded(t, journal)[0], want)
		}
	}
}
