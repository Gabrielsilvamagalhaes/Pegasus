package systemtray_test

import (
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemtray"
)

func openSettings(t *testing.T, path string) *sqlitedb.Database {
	t.Helper()
	database := sqlitedb.New(path, systemtray.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestPegasusKeepsRunningUntilTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	setting := systemtray.NewClosingSetting(t.Context(), openSettings(t, path))
	if !setting.KeepsRunning() {
		t.Error("KeepsRunning() = false, want true by default")
	}
	for _, wanted := range []bool{false, true, false} {
		if err := setting.SetKeepsRunning(t.Context(), wanted); err != nil || setting.KeepsRunning() != wanted {
			t.Errorf("SetKeepsRunning(%t) = %v and KeepsRunning() = %t", wanted, err, setting.KeepsRunning())
		}
	}
	if systemtray.NewClosingSetting(t.Context(), openSettings(t, path)).KeepsRunning() {
		t.Error("KeepsRunning() after a restart = true, want what was saved")
	}
}

func TestTheFirstTimeComesOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	setting := systemtray.NewClosingSetting(t.Context(), openSettings(t, path))
	if !setting.TakeFirstTime(t.Context()) || setting.TakeFirstTime(t.Context()) {
		t.Error("TakeFirstTime() is not true once and false after")
	}
	restarted := systemtray.NewClosingSetting(t.Context(), openSettings(t, path))
	if restarted.TakeFirstTime(t.Context()) || !restarted.KeepsRunning() {
		t.Error("a restart forgot the notice, or the notice changed the choice")
	}
}

// The notice is remembered in the row of the choice, whichever is saved first.
func TestTheChoiceDoesNotCountAsTold(t *testing.T) {
	setting := systemtray.NewClosingSetting(t.Context(), openSettings(t, filepath.Join(t.TempDir(), "a.db")))
	if err := setting.SetKeepsRunning(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	if !setting.TakeFirstTime(t.Context()) {
		t.Error("TakeFirstTime() after a choice = false, want true")
	}
}

func TestWithoutADatabasePegasusKeepsRunningAndSaysNothing(t *testing.T) {
	setting := systemtray.NewClosingSetting(t.Context(), openSettings(t, "relative.db"))
	if !setting.KeepsRunning() || setting.TakeFirstTime(t.Context()) {
		t.Error("want it to keep running without a notice")
	}
	if err := setting.SetKeepsRunning(t.Context(), false); err == nil || !setting.KeepsRunning() {
		t.Errorf("SetKeepsRunning() = %v and KeepsRunning() = %t, want a failure that changes nothing", err, setting.KeepsRunning())
	}
}
