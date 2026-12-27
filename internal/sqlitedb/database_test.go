package sqlitedb_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func scripts(files map[string]string) fs.FS {
	source := fstest.MapFS{}
	for name, script := range files {
		source["migrations/"+name] = &fstest.MapFile{Data: []byte(script)}
	}
	return source
}

func columns(t *testing.T, database *sqlitedb.Database) string {
	t.Helper()
	handle, err := database.Handle(context.Background())
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	var names string
	query := `SELECT group_concat(name) FROM pragma_table_info('things')`
	if err := handle.QueryRow(query).Scan(&names); err != nil {
		t.Fatal(err)
	}
	return names
}

func TestMigrationsOfAllSourcesRunInNameOrder(t *testing.T) {
	later := scripts(map[string]string{"0006_color.sql": "ALTER TABLE things ADD color TEXT"})
	first := scripts(map[string]string{"0004_things.sql": "CREATE TABLE things (id TEXT); CREATE TABLE other (id TEXT)"})
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), later, first)
	defer func() { _ = database.Close() }()
	if got := columns(t, database); got != "id,color" {
		t.Errorf("columns = %q, want id,color", got)
	}
}

func TestReopeningAppliesOnlyTheNewMigrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "#1?.db")
	things := scripts(map[string]string{"0004_things.sql": "CREATE TABLE things (id TEXT)"})
	color := scripts(map[string]string{"0006_color.sql": "ALTER TABLE things ADD color TEXT"})
	size := scripts(map[string]string{"0005_size.sql": "ALTER TABLE things ADD size INTEGER"})
	for _, sources := range [][]fs.FS{{things}, {things, color}, {things, color, size}} {
		database := sqlitedb.New(path, sources...)
		columns(t, database)
		if err := database.Close(); err != nil {
			t.Fatal(err)
		}
	}
	database := sqlitedb.New(path, things, color, size)
	defer func() { _ = database.Close() }()
	if got := columns(t, database); got != "id,color,size" {
		t.Errorf("columns = %q, want id,color,size", got)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("database file = %v, %v, want mode 0600", info, err)
	}
}

func TestFailedMigrationLeavesNothingBehind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	broken := scripts(map[string]string{"0004_things.sql": "CREATE TABLE things (id TEXT); NOT SQL"})
	if _, err := sqlitedb.New(path, broken).Handle(context.Background()); err == nil {
		t.Fatal("Handle() = nil error, want the broken script reported")
	}
	fixed := scripts(map[string]string{"0004_things.sql": "CREATE TABLE things (id TEXT)"})
	database := sqlitedb.New(path, fixed)
	defer func() { _ = database.Close() }()
	columns(t, database)
}

func TestRejectedMigrationsAndPaths(t *testing.T) {
	same := scripts(map[string]string{"0004_a.sql": "SELECT 1"})
	path := filepath.Join(t.TempDir(), "a.db")
	cases := map[string]*sqlitedb.Database{
		`duplicate migration "0004_a.sql"`: sqlitedb.New(path, same, same),
		`invalid migration "4_a.sql"`:      sqlitedb.New(path, scripts(map[string]string{"4_a.sql": ""})),
		`invalid database path ""`:         sqlitedb.New(""),
	}
	for want, database := range cases {
		if _, err := database.Handle(context.Background()); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Handle() error = %v, want %q", err, want)
		}
	}
}

func TestDefaultPathFollowsXDG(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	for data, want := range map[string]string{
		"/data":    "/data/pegasus/pegasus.db",
		"":         "/home/someone/.local/share/pegasus/pegasus.db",
		"relative": "/home/someone/.local/share/pegasus/pegasus.db",
	} {
		t.Setenv("XDG_DATA_HOME", data)
		if got := sqlitedb.DefaultPath(); got != want {
			t.Errorf("DefaultPath() with XDG_DATA_HOME=%q = %q, want %q", data, got, want)
		}
	}
}
