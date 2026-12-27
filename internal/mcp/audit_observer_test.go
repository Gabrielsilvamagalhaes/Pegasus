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
	BeginErr, FinishErr error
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
	desk := newCommandDesk(t, repeating, NewAuditGate(journal, directory), FakePolicyGate{Decision: decision})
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

func TestTheEndOfALongCommandIsRecordedWhenItIsSeen(t *testing.T) {
	journal := openAuditJournal(t)
	release := make(chan struct{})
	directory := &FakeLateDirectory{}
	desk := newCommandDesk(t, func(string, func(string)) int { <-release; return 3 },
		NewAuditGate(journal, directory), FakePolicyGate{Decision: AllowedByPolicy})
	directory.registry = desk.registry
	desk.open(t)
	receive(t, desk.start(t.Context(), "sleep 300"))
	expectEntry(t, recorded(t, journal)[0], AllowedByPolicy, audit.OutcomeRunning, -1)
	// A command refused meanwhile leaves the first one followed.
	receive(t, desk.start(t.Context(), "ls"))
	close(release)
	read := ReadCommandInput{SessionID: desk.id}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		output := answered[RunCommandOutput](t, call(t, desk.agent, RunCommandOutputName, read))
		if output.Status == StatusCompleted {
			break
		}
	}
	entries := recorded(t, journal)
	expectEntry(t, entries[0], AllowedByPolicy, audit.OutcomeCompleted, 3)
	expectEntry(t, entries[1], AllowedByPolicy, audit.OutcomeNotRun, -1)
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
	gate := NewAuditGate(FakeFailingJournal{FinishErr: errors.New("disk full")}, &FakeLateDirectory{session.NewRegistry(nil, nil)})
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

func TestAnEndReadWhileAnotherCommandIsInFlightIsNotAttributed(t *testing.T) {
	gate := NewAuditGate(FakeFailingJournal{}, &FakeLateDirectory{}).(*auditGate)
	held := runningEntry{id: 1}
	gate.follow("s", held, audit.OutcomeRunning)
	gate.enter("s")
	if gate.release("s", held) {
		t.Error("release() = true while a command is in flight")
	}
	gate.leave("s")
	if !gate.release("s", held) || gate.release("s", held) {
		t.Error("release() must succeed once")
	}
}
