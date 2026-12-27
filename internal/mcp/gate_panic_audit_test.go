package mcp

import (
	"context"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeAuditJournal keeps the results it was given.
type FakeAuditJournal struct {
	mutex   sync.Mutex
	results []audit.Result
	// descriptions is what the entries were described as.
	descriptions []string
}

func (f *FakeAuditJournal) Begin(context.Context, audit.Attempt) (audit.EntryID, error) {
	return 1, nil
}

func (f *FakeAuditJournal) Finish(_ context.Context, _ audit.EntryID, result audit.Result) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.results = append(f.results, result)
	return nil
}

// Results returns what was finished, in order.
func (f *FakeAuditJournal) Results() []audit.Result {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]audit.Result(nil), f.results...)
}

// FakeSessionDirectory knows no session.
type FakeSessionDirectory struct{}

func (FakeSessionDirectory) List() []session.Entry { return nil }

// FakeSharedTabs is for a user who shares no tab.
type FakeSharedTabs struct{}

func (FakeSharedTabs) IsSharedWith(session.OwnerID, session.ID) bool { return false }

func auditedPanicDesk(t *testing.T) (*commandDesk, *PanicGate, *FakeAuditJournal) {
	t.Helper()
	gate, denier := newPanicGate(t, &FakeBlockStore{})
	journal := &FakeAuditJournal{}
	desk := newCommandDesk(t, repeating, NewAuditGate(journal, FakeSessionDirectory{}, FakeSharedTabs{}), gate).open(t)
	denier.Queue = desk.approvals
	return desk, gate, journal
}

func TestTheAuditSaysThatTheUserBlockedACall(t *testing.T) {
	want := audit.Result{Decision: audit.DecisionBlockedByUser, Outcome: audit.OutcomeNotRun}
	t.Run("new call", func(t *testing.T) {
		desk, gate, journal := auditedPanicDesk(t)
		block(t, gate)
		expectRefusal(t, receive(t, desk.start(t.Context(), "ls")), AgentBlockedText)
		if got := journal.Results(); len(got) != 1 || got[0] != want {
			t.Errorf("recorded %+v, want %+v", got, want)
		}
	})
	t.Run("waiting for approval", func(t *testing.T) {
		desk, gate, journal := auditedPanicDesk(t)
		results := desk.start(t.Context(), "rm x")
		receive(t, desk.asked)
		block(t, gate)
		expectRefusal(t, receive(t, results), AgentBlockedText)
		if got := journal.Results(); len(got) != 1 || got[0] != want {
			t.Errorf("recorded %+v, want %+v", got, want)
		}
	})
}

func TestALateDecisionDoesNotHideTheBlock(t *testing.T) {
	call := ToolCall{Input: RunCommandInput{Command: "ls"}, record: &callRecord{}}
	call.noteBlocked()
	call.Decide(DeniedByUser)
	if got := call.Decision(); got != BlockedByUser {
		t.Errorf("Decision() = %q, want %q", got, BlockedByUser)
	}
	approved := ToolCall{Input: RunCommandInput{Command: "ls"}, record: &callRecord{}}
	approved.Decide(ApprovedByUser)
	approved.noteBlocked()
	if got := approved.Decision(); got != ApprovedByUser {
		t.Errorf("Decision() = %q: who allowed a command that may have run must stay", got)
	}
}
