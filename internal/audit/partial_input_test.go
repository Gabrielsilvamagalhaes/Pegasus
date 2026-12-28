package audit

import (
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

const partialInputs = "migrations/0021_audit_partial_inputs.sql"

// Issue #21: the outcomes of a log that is there already were checked by an older list.
func TestALogOfBeforeThePartialInputsTakesThem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	old := sqlitedb.New(path, migrationsWithout(t, partialInputs))
	journal, code := NewRepository(old), 4
	done, open := begin(t, journal, Attempt{Command: "ls", Shared: true}), begin(t, journal, Attempt{Command: "y", IsInput: true})
	if err := journal.Finish(t.Context(), done, Result{"approved", OutcomeCompleted, &code}); err != nil {
		t.Fatal(err)
	}
	if err := journal.Finish(t.Context(), open, Result{Outcome: OutcomeFirstKeyTyped}); err == nil {
		t.Fatal("the old list took the new outcome")
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	journal = openJournal(t, path)
	if err := journal.Finish(t.Context(), open, Result{"approved", OutcomeFirstKeyTyped, nil}); err != nil {
		t.Errorf("Finish() error = %v", err)
	}
	if err := journal.Finish(t.Context(), open, Result{Outcome: "anything"}); err == nil {
		t.Error("Finish() took an outcome that is none")
	}
	entries := listed(t, journal, Query{}).Entries
	if entries[0].Outcome != OutcomeFirstKeyTyped || entries[1].Outcome != OutcomeCompleted || *entries[1].ExitCode != 4 || !entries[1].Shared {
		t.Errorf("entries = %+v, want both as they were written", entries)
	}
}

func migrationsWithout(t *testing.T, left string) fs.FS {
	t.Helper()
	paths, err := fs.Glob(Migrations(), "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	kept := fstest.MapFS{}
	for _, path := range paths {
		script, err := fs.ReadFile(Migrations(), path)
		if err != nil {
			t.Fatal(err)
		}
		if path != left {
			kept[path] = &fstest.MapFile{Data: script}
		}
	}
	return kept
}
