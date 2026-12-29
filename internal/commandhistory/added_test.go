package commandhistory_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/commandhistory"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func add(t *testing.T, history *commandhistory.Repository, id host.ID, commands ...string) {
	t.Helper()
	for _, command := range commands {
		if err := history.Add(t.Context(), id, command); err != nil {
			t.Fatalf("Add(%q) error = %v", command, err)
		}
	}
}

func expectAdded(t *testing.T, history *commandhistory.Repository, id host.ID, want ...string) {
	t.Helper()
	if got, err := history.List(t.Context(), id); err != nil || !slices.Equal(got.Added, want) {
		t.Errorf("List().Added = %q, %v; want %q", got.Added, err, want)
	}
}

func TestAddTakesOverACommandThatRan(t *testing.T) {
	history, _, ids := newHistory(t)
	remember(t, history, ids[0], "ls", "df -h")
	add(t, history, ids[0], " uptime ", "ls")
	expectAdded(t, history, ids[0], "ls", "uptime")
	expectCommands(t, history, ids[0], "df -h")
	expectAdded(t, history, ids[1])
}

func TestAnAddedCommandStaysWhereItIsWhenItRuns(t *testing.T) {
	history, _, ids := newHistory(t)
	add(t, history, ids[0], "ls", "uptime")
	remember(t, history, ids[0], "ls")
	expectAdded(t, history, ids[0], "uptime", "ls")
	expectCommands(t, history, ids[0])
}

func TestAddedCommandsOutliveTheOthers(t *testing.T) {
	history, _, ids := newHistory(t)
	add(t, history, ids[0], "uptime")
	for number := range commandhistory.MaxCommands + 1 {
		remember(t, history, ids[0], fmt.Sprintf("echo %d", number))
	}
	got, err := history.List(t.Context(), ids[0])
	if err != nil || len(got.Ran) != commandhistory.MaxCommands {
		t.Errorf("List() has %d that ran, %v; want %d", len(got.Ran), err, commandhistory.MaxCommands)
	}
	if err := history.Forget(t.Context(), ids[0]); err != nil {
		t.Fatalf("Forget() error = %v", err)
	}
	expectAdded(t, history, ids[0], "uptime")
	expectCommands(t, history, ids[0])
}

func TestReplaceKeepsThePlace(t *testing.T) {
	history, _, ids := newHistory(t)
	add(t, history, ids[0], "one", "two", "three")
	remember(t, history, ids[0], "ran", "other")
	for _, change := range [][2]string{{"two", "2"}, {"one", "one"}, {"ran", "ran it"}, {"three", "other"}} {
		if err := history.Replace(t.Context(), ids[0], change[0], change[1]); err != nil {
			t.Fatalf("Replace(%q) error = %v", change, err)
		}
	}
	expectAdded(t, history, ids[0], "ran it", "other", "2", "one")
	expectCommands(t, history, ids[0])
}

func TestAddRefusesWithoutQuoting(t *testing.T) {
	history, _, ids := newHistory(t)
	add(t, history, ids[0], "ls", "uptime")
	for command, want := range map[string]error{
		"  ": commandhistory.ErrNotSuggestable, "a\nb": commandhistory.ErrNotSuggestable,
		strings.Repeat("a", 1001): commandhistory.ErrNotSuggestable,
		"mysql -phunter2":         commandhistory.ErrMayHoldSecret,
		"uptime":                  commandhistory.ErrAlreadyAdded,
	} {
		err := history.Replace(t.Context(), ids[0], "ls", command)
		if !errors.Is(err, want) || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("Replace(%q) error = %v, want %v", command, err, want)
		}
	}
	if err := history.Add(t.Context(), ids[0], "ls"); !errors.Is(err, commandhistory.ErrAlreadyAdded) {
		t.Errorf("Add() error = %v, want %v", err, commandhistory.ErrAlreadyAdded)
	}
	expectAdded(t, history, ids[0], "uptime", "ls")
}

func TestRemoveTakesOneOfEitherKind(t *testing.T) {
	history, _, ids := newHistory(t)
	add(t, history, ids[0], "ls", "uptime")
	remember(t, history, ids[0], "df -h", "free")
	for _, command := range []string{"ls", "free", "gone"} {
		if err := history.Remove(t.Context(), ids[0], command); err != nil {
			t.Fatalf("Remove(%q) error = %v", command, err)
		}
	}
	expectAdded(t, history, ids[0], "uptime")
	expectCommands(t, history, ids[0], "df -h")
}
