package update_test

import (
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

func openDatabase(t *testing.T, path string) *sqlitedb.Database {
	t.Helper()
	database := sqlitedb.New(path, update.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestAutomaticChecksAreOnUntilTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	automatic := update.NewAutomaticChecks(t.Context(), openDatabase(t, path))
	if !automatic.Enabled() {
		t.Error("Enabled() = false, want true by default")
	}
	for _, wanted := range []bool{false, true, false} {
		if err := automatic.SetEnabled(t.Context(), wanted); err != nil || automatic.Enabled() != wanted {
			t.Errorf("SetEnabled(%t) = %v and Enabled() = %t", wanted, err, automatic.Enabled())
		}
	}
	if update.NewAutomaticChecks(t.Context(), openDatabase(t, path)).Enabled() {
		t.Error("Enabled() after a restart = true, want what was saved")
	}
}

// The user may have said no: without the answer Pegasus does not go online.
func TestAnUnreadableChoiceTurnsAutomaticChecksOff(t *testing.T) {
	automatic := update.NewAutomaticChecks(t.Context(), openDatabase(t, "relative.db"))
	if automatic.Enabled() {
		t.Error("Enabled() without a database = true, want false")
	}
	if err := automatic.SetEnabled(t.Context(), true); err == nil || automatic.Enabled() {
		t.Errorf("SetEnabled() = %v and Enabled() = %t, want a failure that changes nothing", err, automatic.Enabled())
	}
	loose := fstest.MapFS{"migrations/0076_loose.sql": &fstest.MapFile{Data: []byte(
		"CREATE TABLE update_settings (id INTEGER PRIMARY KEY, automatic_checks); INSERT INTO update_settings VALUES (1, 'maybe');")}}
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), loose)
	t.Cleanup(func() { _ = database.Close() })
	if update.NewAutomaticChecks(t.Context(), database).Enabled() {
		t.Error("Enabled() with an unknown value stored = true, want false")
	}
}
