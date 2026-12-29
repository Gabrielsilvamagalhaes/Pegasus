package commandhistory_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/commandhistory"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func newHistory(t *testing.T) (*commandhistory.Repository, *host.Repository, []host.ID) {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "pegasus.db"), host.Migrations(), commandhistory.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	hosts, ids := host.NewRepository(database), []host.ID{}
	for _, name := range []string{"one", "two"} {
		saved, err := hosts.Create(t.Context(), host.Details{Name: name, Address: "203.0.113.7", Port: 22, User: "deploy"})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		ids = append(ids, saved.ID)
	}
	return commandhistory.NewRepository(database), hosts, ids
}

func remember(t *testing.T, history *commandhistory.Repository, id host.ID, commands ...string) {
	t.Helper()
	for _, command := range commands {
		if isKept, err := history.Remember(t.Context(), id, command); err != nil || !isKept {
			t.Fatalf("Remember(%q) = %t, %v", command, isKept, err)
		}
	}
}

func expectCommands(t *testing.T, history *commandhistory.Repository, id host.ID, want ...string) {
	t.Helper()
	if got, err := history.List(t.Context(), id); err != nil || !slices.Equal(got.Ran, want) {
		t.Errorf("List().Ran = %q, %v; want %q", got.Ran, err, want)
	}
}

func TestListHasTheLatestOfTheHostFirst(t *testing.T) {
	history, _, ids := newHistory(t)
	remember(t, history, ids[0], "ls", "df -h", "ls")
	remember(t, history, ids[1], "uptime")
	expectCommands(t, history, ids[0], "ls", "df -h")
	expectCommands(t, history, ids[1], "uptime")
}

func TestRememberLeavesOutWhatIsNotToSuggest(t *testing.T) {
	history, _, ids := newHistory(t)
	for _, command := range []string{"", " ls", "a\nb", "\x1b[2J", "\xff", strings.Repeat("a", 1001), "mysql -phunter2"} {
		if isKept, err := history.Remember(t.Context(), ids[0], command); isKept || err != nil {
			t.Errorf("Remember(%q) = %t, %v; want it left out", command, isKept, err)
		}
	}
	expectCommands(t, history, ids[0])
}

func TestRememberDropsTheOldest(t *testing.T) {
	history, _, ids := newHistory(t)
	for number := range commandhistory.MaxCommands + 2 {
		remember(t, history, ids[0], fmt.Sprintf("echo %d", number))
	}
	got, err := history.List(t.Context(), ids[0])
	if err != nil || len(got.Ran) != commandhistory.MaxCommands || got.Ran[len(got.Ran)-1] != "echo 2" {
		t.Errorf("List() has %d, %v; want %d without the first two", len(got.Ran), err, commandhistory.MaxCommands)
	}
}

func TestForgetAndTheDeletionOfAHost(t *testing.T) {
	history, hosts, ids := newHistory(t)
	remember(t, history, ids[0], "ls")
	remember(t, history, ids[1], "ls")
	if err := history.Forget(t.Context(), ids[0]); err != nil {
		t.Fatalf("Forget() error = %v", err)
	}
	expectCommands(t, history, ids[0])
	expectCommands(t, history, ids[1], "ls")
	if err := hosts.Delete(t.Context(), ids[1]); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	expectCommands(t, history, ids[1])
}

func TestRememberFailsWithoutTheHostAndWithoutQuoting(t *testing.T) {
	history, _, _ := newHistory(t)
	if _, err := history.Remember(t.Context(), "gone", "ls /srv"); err == nil || strings.Contains(err.Error(), "ls /srv") {
		t.Errorf("Remember() error = %v, want one that does not quote the command", err)
	}
}
