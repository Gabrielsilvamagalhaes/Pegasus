package host_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func lastConnections(t *testing.T, repository *host.Repository) []host.LastConnection {
	t.Helper()
	listed, err := repository.LastConnections(context.Background())
	if err != nil {
		t.Fatalf("LastConnections() error = %v", err)
	}
	return listed
}

func TestLastConnectionIsTheLatestOne(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	create(t, repository, "never-used")
	later := time.UnixMilli(1_798_768_600_123)
	for _, at := range []time.Time{later.Add(-time.Hour), later, later.Add(-time.Minute)} {
		if err := repository.NoteConnection(ctx, saved.ID, saved.Address, saved.Port, at); err != nil {
			t.Fatalf("NoteConnection() error = %v", err)
		}
	}
	want := host.LastConnection{HostID: saved.ID, At: later.UnixMilli()}
	if listed := lastConnections(t, repository); len(listed) != 1 || listed[0] != want {
		t.Errorf("LastConnections() = %+v, want only %+v", listed, want)
	}
}

func TestLastConnectionStaysWithItsServer(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	if err := repository.NoteConnection(ctx, saved.ID, saved.Address, saved.Port, time.Now()); err != nil {
		t.Fatalf("NoteConnection() error = %v", err)
	}
	saved.Name = "web-one"
	if _, err := repository.Update(ctx, saved.ID, saved.Details); err != nil {
		t.Fatalf("Update() of the name error = %v", err)
	}
	if listed := lastConnections(t, repository); len(listed) != 1 {
		t.Errorf("LastConnections() after a new name = %+v, want one", listed)
	}
	saved.Port++
	if _, err := repository.Update(ctx, saved.ID, saved.Details); err != nil {
		t.Fatalf("Update() of the port error = %v", err)
	}
	if listed := lastConnections(t, repository); len(listed) != 0 {
		t.Errorf("LastConnections() of another server = %+v, want none", listed)
	}
}

func TestNoteConnectionOfAMissingHostOrAnotherServer(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	for name, err := range map[string]error{
		"missing host": repository.NoteConnection(ctx, "gone", saved.Address, saved.Port, time.Now()),
		"another port": repository.NoteConnection(ctx, saved.ID, saved.Address, saved.Port+1, time.Now()),
	} {
		if !errors.Is(err, host.ErrNotFound) {
			t.Errorf("NoteConnection() of %s error = %v, want ErrNotFound", name, err)
		}
	}
}

func TestLastConnectionsReportAStorageFailure(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, "relative.db")
	_, listErr := repository.LastConnections(ctx)
	for _, err := range []error{listErr, repository.NoteConnection(ctx, "x", "a", 22, time.Now())} {
		if err == nil || errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want one of the storage", err)
		}
	}
}
