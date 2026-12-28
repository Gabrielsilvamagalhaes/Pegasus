package audit_test

import (
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func TestDescribeReplacesWhatAnEntrySays(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "audit.db"), audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	journal := audit.NewRepository(database)
	id, err := journal.Begin(t.Context(), audit.Attempt{ClientID: "a", Command: "asked"})
	if err != nil {
		t.Fatal(err)
	}
	if err := journal.Describe(t.Context(), id, "found"); err != nil {
		t.Fatalf("Describe() error = %v", err)
	}
	page, err := journal.List(t.Context(), audit.Query{})
	if err != nil || len(page.Entries) != 1 || page.Entries[0].Command != "found" {
		t.Errorf("List() = %+v, %v; want the description", page.Entries, err)
	}
}

func reopen(t *testing.T, path string) *audit.Repository {
	t.Helper()
	database := sqlitedb.New(path, audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return audit.NewRepository(database)
}

// The application was gone before these transfers had a result: one waited for
// the user and one was being copied. The command may have run (issue #22, f87).
func TestTransfersOfAnEarlierRunGetAResult(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.db")
	journal, ids := reopen(t, path), []audit.EntryID{}
	for _, isTransfer := range []bool{true, true, false} {
		id, err := journal.Begin(t.Context(), audit.Attempt{ClientID: "a", Command: "upload_file", IsTransfer: isTransfer})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := journal.Finish(t.Context(), ids[1], audit.Result{Decision: "approved", Outcome: audit.OutcomeRunning}); err != nil {
		t.Fatal(err)
	}
	reopened := reopen(t, path)
	if closed, err := reopened.CloseInterrupted(t.Context()); closed != 3 || err != nil {
		t.Errorf("CloseInterrupted() = %d, %v; want three", closed, err)
	}
	page, err := reopened.List(t.Context(), audit.Query{})
	if err != nil {
		t.Fatal(err)
	}
	want := map[audit.EntryID]audit.Outcome{ids[0]: audit.OutcomeNotRun, ids[1]: audit.OutcomeUnknown, ids[2]: audit.OutcomeUnknown}
	for _, entry := range page.Entries {
		if entry.Outcome != want[entry.ID] || entry.IsTransfer != (entry.ID != ids[2]) {
			t.Errorf("entry = %+v, want %q", entry, want[entry.ID])
		}
	}
}

// Issue #21: a command and an input can say the same.
func TestAnInputIsToldFromACommand(t *testing.T) {
	journal := reopen(t, filepath.Join(t.TempDir(), "audit.db"))
	for _, isInput := range []bool{false, true} {
		if _, err := journal.Begin(t.Context(), audit.Attempt{ClientID: "a", Command: "y", IsInput: isInput}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := journal.List(t.Context(), audit.Query{})
	if err != nil || len(page.Entries) != 2 || !page.Entries[0].IsInput || page.Entries[1].IsInput {
		t.Errorf("List() = %+v, %v; want the newest to be an input", page.Entries, err)
	}
}

// The two marks say nothing about each other: an input can be for a shared tab.
func TestTheMarksOfAnEntryAreKeptApart(t *testing.T) {
	journal := reopen(t, filepath.Join(t.TempDir(), "audit.db"))
	for _, marks := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		id, err := journal.Begin(t.Context(), audit.Attempt{ClientID: "a", Command: "y", IsInput: marks[0], Shared: marks[1]})
		if err != nil {
			t.Fatal(err)
		}
		page, err := journal.List(t.Context(), audit.Query{})
		if err != nil || page.Entries[0].ID != id || page.Entries[0].IsInput != marks[0] || page.Entries[0].Shared != marks[1] {
			t.Errorf("List() = %+v, %v; want the input %t and shared %t first", page.Entries, err, marks[0], marks[1])
		}
	}
}
