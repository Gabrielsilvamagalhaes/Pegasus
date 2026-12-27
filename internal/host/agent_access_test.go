package host_test

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func create(t *testing.T, repository *host.Repository, name string) host.Host {
	t.Helper()
	details := web()
	details.Name = name
	saved, err := repository.Create(context.Background(), details)
	if err != nil {
		t.Fatalf("Create(%q) error = %v", name, err)
	}
	return saved
}

func allowAgent(t *testing.T, repository *host.Repository, id host.ID, allowed bool) {
	t.Helper()
	if err := repository.SetAgentAllowed(context.Background(), id, allowed); err != nil {
		t.Fatalf("SetAgentAllowed(%q, %t) error = %v", id, allowed, err)
	}
}

func assertAgentHosts(t *testing.T, repository *host.Repository, want ...host.Host) {
	t.Helper()
	got, err := repository.ListAgentAllowed(context.Background())
	if err != nil || len(got) != len(want) || (len(want) > 0 && !reflect.DeepEqual(got, want)) {
		t.Errorf("ListAgentAllowed() = %+v, %v; want %+v", got, err, want)
	}
}

func TestAgentAccessIsOffUntilTurnedOn(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	web2, web1 := create(t, repository, "web-2"), create(t, repository, "web-1")
	if allowed, err := repository.AgentAllowed(context.Background(), web1.ID); allowed || err != nil {
		t.Errorf("AgentAllowed() of a new host = %t, %v; want false", allowed, err)
	}
	assertAgentHosts(t, repository)
	allowAgent(t, repository, web2.ID, true)
	assertAgentHosts(t, repository, web2)
	allowAgent(t, repository, web1.ID, true)
	assertAgentHosts(t, repository, web1, web2)
	allowAgent(t, repository, web2.ID, false)
	assertAgentHosts(t, repository, web1)
}

func TestAgentAccessSurvivesAnEditOfTheHost(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	allowAgent(t, repository, saved.ID, true)
	details := saved.Details
	details.Name = "web-9"
	updated, err := repository.Update(context.Background(), saved.ID, details)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	assertAgentHosts(t, repository, updated)
}

func TestAgentAccessOfAMissingHost(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	_, readErr := repository.AgentAllowed(context.Background(), "gone")
	for _, err := range []error{readErr, repository.SetAgentAllowed(context.Background(), "gone", true)} {
		if !errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	}
}

func TestAgentAccessReportsAStorageFailure(t *testing.T) {
	repository := openRepository(t, "relative.db")
	ctx := context.Background()
	_, readErr := repository.AgentAllowed(ctx, "x")
	_, listErr := repository.ListAgentAllowed(ctx)
	for _, err := range []error{readErr, listErr, repository.SetAgentAllowed(ctx, "x", true)} {
		if err == nil {
			t.Error("error = nil, want the database failure")
		}
	}
}

// Hosts saved by a version without the switch must not become visible.
func TestMigrationLeavesExistingHostsOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	const first = "migrations/0004_hosts.sql"
	script, err := fs.ReadFile(host.Migrations(), first)
	if err != nil {
		t.Fatal(err)
	}
	before := sqlitedb.New(path, fstest.MapFS{first: {Data: script}})
	handle, err := before.Handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	insert := `INSERT INTO hosts (id, name, address, port, user) VALUES ('old', 'old', '203.0.113.7', 22, 'me')`
	if _, err := handle.ExecContext(context.Background(), insert); err != nil {
		t.Fatal(err)
	}
	_ = before.Close()
	upgraded := openRepository(t, path)
	assertAgentHosts(t, upgraded)
	allowed, err := upgraded.AgentAllowed(context.Background(), "old")
	if allowed || err != nil {
		t.Errorf("AgentAllowed() = %t, %v; want false", allowed, err)
	}
}
