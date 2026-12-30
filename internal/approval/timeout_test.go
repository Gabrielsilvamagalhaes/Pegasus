package approval_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func openSettings(t *testing.T, path string) *sqlitedb.Database {
	t.Helper()
	database := sqlitedb.New(path, approval.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestTheChosenTimeoutCountsFromTheNextRequestAndSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	d := newDesk(t)
	setting := approval.NewTimeoutSetting(t.Context(), openSettings(t, path), d.Queue)
	if setting.Minutes() != 5 {
		t.Errorf("Minutes() = %d, want 5 by default", setting.Minutes())
	}
	first := d.ask(t.Context(), command("a", "ls"))
	receive(t, d.asked)
	if err := setting.SetMinutes(t.Context(), 2); err != nil {
		t.Fatal(err)
	}
	second := d.ask(t.Context(), command("b", "ls"))
	receive(t, d.asked)
	d.clock.advance(2*time.Minute - time.Second)
	if len(d.Pending()) != 2 {
		t.Error("a request expired too early")
	}
	d.clock.advance(time.Second)
	expect(t, receive(t, second), approval.Expired, nil)
	if len(first) != 0 {
		t.Error("the change reached a request that was already waiting")
	}
	d.clock.advance(3 * time.Minute)
	expect(t, receive(t, first), approval.Expired, nil)
	restarted := approval.NewTimeoutSetting(t.Context(), openSettings(t, path), approval.NewQueue())
	if restarted.Minutes() != 2 {
		t.Errorf("Minutes() after a restart = %d, want 2", restarted.Minutes())
	}
}

func TestWithoutATimeoutARequestWaitsUntilItIsAnswered(t *testing.T) {
	path, d := filepath.Join(t.TempDir(), "a.db"), newDesk(t)
	setting := approval.NewTimeoutSetting(t.Context(), openSettings(t, path), d.Queue)
	if err := setting.SetMinutes(t.Context(), approval.NoTimeout); err != nil {
		t.Fatal(err)
	}
	waiting := d.ask(t.Context(), command("a", "ls"))
	asked := receive(t, d.asked)
	d.clock.advance(1000 * time.Hour)
	if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Errorf("Answer() error = %v, want the request to wait still", err)
	}
	expect(t, receive(t, waiting), approval.Approved, nil)
	restarted := approval.NewTimeoutSetting(t.Context(), openSettings(t, path), approval.NewQueue())
	if restarted.Minutes() != approval.NoTimeout {
		t.Errorf("Minutes() after a restart = %d, want no limit", restarted.Minutes())
	}
}

func TestATimeoutOutOfRangeIsRefused(t *testing.T) {
	setting := approval.NewTimeoutSetting(t.Context(), openSettings(t, filepath.Join(t.TempDir(), "a.db")), approval.NewQueue())
	for _, minutes := range []int{-1, approval.MaxTimeoutMinutes + 1, 1 << 40} {
		var invalid *approval.InvalidTimeout
		err := setting.SetMinutes(t.Context(), minutes)
		if !errors.As(err, &invalid) || invalid.FailureCode() != "approval.invalid_timeout" || invalid.FailureParams()["max"] != "60" {
			t.Errorf("SetMinutes(%d) = %v, want an InvalidTimeout", minutes, err)
		}
	}
	for _, minutes := range []int{approval.MinTimeoutMinutes, approval.NoTimeout, approval.MaxTimeoutMinutes} {
		if err := setting.SetMinutes(t.Context(), minutes); err != nil || setting.Minutes() != minutes {
			t.Errorf("SetMinutes(%d) = %v and Minutes() = %d", minutes, err, setting.Minutes())
		}
	}
}

// The table of another version, or another writer, may let anything in.
func TestAStoredTimeoutOutOfRangeIsNotApplied(t *testing.T) {
	for _, stored := range []string{"0", "-5", "100000", "'soon'"} {
		script := "CREATE TABLE approval_settings (id INTEGER PRIMARY KEY, timeout_minutes, is_unlimited DEFAULT 0);" +
			"INSERT INTO approval_settings (id, timeout_minutes) VALUES (1, " + stored + ");"
		database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"),
			fstest.MapFS{"migrations/0015_loose.sql": &fstest.MapFile{Data: []byte(script)}})
		t.Cleanup(func() { _ = database.Close() })
		if setting := approval.NewTimeoutSetting(t.Context(), database, approval.NewQueue()); setting.Minutes() != 5 {
			t.Errorf("Minutes() = %d with %s stored, want the default", setting.Minutes(), stored)
		}
	}
}

func TestATimeoutThatCannotBeStoredChangesNothing(t *testing.T) {
	setting := approval.NewTimeoutSetting(context.Background(), openSettings(t, "relative.db"), approval.NewQueue())
	if err := setting.SetMinutes(t.Context(), 9); err == nil || setting.Minutes() != 5 {
		t.Errorf("SetMinutes() = %v and Minutes() = %d, want a failure and the default", err, setting.Minutes())
	}
}
