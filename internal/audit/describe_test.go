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
