package update_test

import (
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

func replaceWith(t *testing.T, database update.Database, version string) update.Replaced {
	t.Helper()
	replaced, err := update.NewSeenVersion(database).Replace(t.Context(), update.NewBuild(version, update.InstalledPath))
	if err != nil {
		t.Fatalf("Replace(%s) error = %v", version, err)
	}
	return replaced
}

func TestAnUpdateIsToldOnce(t *testing.T) {
	database := openDatabase(t, filepath.Join(t.TempDir(), "a.db"))
	updated := func(from string) update.Replaced { return update.Replaced{IsUpdate: true, Previous: from} }
	for _, step := range []struct {
		version string
		want    update.Replaced
	}{
		{"0.11.0", update.Replaced{}}, {"0.11.0", update.Replaced{}},
		{"0.12.0", updated("0.11.0")}, {"0.12.0", update.Replaced{}},
		{"0.11.0", update.Replaced{}}, {"0.11.1", updated("0.11.0")},
	} {
		if got := replaceWith(t, database, step.version); got != step.want {
			t.Errorf("Replace(%s) = %+v, want %+v", step.version, got, step.want)
		}
	}
}

// Up to 0.10.0 no version was saved, but their databases have later migrations.
func TestAnUpdateFromAVersionThatSavedNothingIsTold(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	later := fstest.MapFS{"migrations/0106_later.sql": {Data: []byte("SELECT 1")}}
	before := sqlitedb.New(path, later)
	if _, err := before.Handle(t.Context()); err != nil {
		t.Fatal(err)
	}
	_ = before.Close()
	existing := sqlitedb.New(path, later, update.Migrations())
	t.Cleanup(func() { _ = existing.Close() })
	if got := replaceWith(t, existing, "0.11.0"); got != (update.Replaced{IsUpdate: true}) {
		t.Errorf("Replace() over an old database = %+v, want an update from an unknown version", got)
	}
	fresh := sqlitedb.New(filepath.Join(t.TempDir(), "b.db"), later, update.Migrations())
	t.Cleanup(func() { _ = fresh.Close() })
	if got := replaceWith(t, fresh, "0.11.0"); got.IsUpdate {
		t.Errorf("Replace() in a first installation = %+v, want nothing to tell", got)
	}
}

func TestADevelopmentBuildSavesNothing(t *testing.T) {
	database := openDatabase(t, filepath.Join(t.TempDir(), "a.db"))
	if _, err := update.NewSeenVersion(database).Replace(t.Context(), update.NewBuild("0.9.0", "/tmp/pegasus")); err != nil {
		t.Fatal(err)
	}
	if got := replaceWith(t, database, "0.11.0"); got.IsUpdate {
		t.Errorf("Replace() = %+v, want the development build forgotten", got)
	}
	if _, err := update.NewSeenVersion(openDatabase(t, "relative.db")).Replace(t.Context(), update.NewBuild("0.11.0", update.InstalledPath)); err == nil {
		t.Error("Replace() without a database succeeded")
	}
}
