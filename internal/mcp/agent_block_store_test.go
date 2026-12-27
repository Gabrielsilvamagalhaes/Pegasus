package mcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func openBlockStore(t *testing.T, path string) *AgentBlockStore {
	t.Helper()
	database := sqlitedb.New(path, Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return NewAgentBlockStore(database)
}

func TestTheBlockSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	for _, want := range []bool{true, false} {
		before := openBlockStore(t, path)
		if err := before.SaveBlocked(t.Context(), want); err != nil {
			t.Fatalf("SaveBlocked(%t) error = %v", want, err)
		}
		if got, err := openBlockStore(t, path).ReadBlocked(t.Context()); got != want || err != nil {
			t.Errorf("ReadBlocked() = %t, %v; want %t", got, err, want)
		}
	}
}

func TestANewDatabaseIsNotBlocked(t *testing.T) {
	store := openBlockStore(t, filepath.Join(t.TempDir(), "pegasus.db"))
	if blocked, err := store.ReadBlocked(t.Context()); blocked || err != nil {
		t.Errorf("ReadBlocked() = %t, %v; want false", blocked, err)
	}
}

func TestAnUnreadableDatabaseStartsBlocked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	if err := os.WriteFile(path, []byte("this is not a database, not even close to one"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := openBlockStore(t, path)
	gate := NewPanicGate(t.Context(), store, &FakePendingDenier{})
	if got := gate.Status(); got != (PanicStatus{Blocked: true}) {
		t.Errorf("Status() = %+v, want blocked and unsaved", got)
	}
	if err := gate.Unblock(t.Context()); err == nil || !gate.Status().Blocked {
		t.Errorf("Unblock() = %v, status %+v; want it to stay blocked", err, gate.Status())
	}
}
