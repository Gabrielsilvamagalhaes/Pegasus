package host_test

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func TestANewHostUsesAPassword(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	got, err := repository.Authentication(context.Background(), saved.ID)
	if err != nil || got != (host.Authentication{Method: host.PasswordAuth}) {
		t.Errorf("Authentication() = %+v, %v; want a password", got, err)
	}
}

func TestSetAuthentication(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	cases := []struct{ set, want host.Authentication }{
		{host.Authentication{Method: host.KeyAuth, KeyPath: " ~/.ssh/id "}, host.Authentication{Method: host.KeyAuth, KeyPath: "~/.ssh/id"}},
		{host.Authentication{Method: host.KeyAuth, KeyPath: "/keys/id"}, host.Authentication{Method: host.KeyAuth, KeyPath: "/keys/id"}},
		{host.Authentication{Method: host.PasswordAuth, KeyPath: "/keys/id"}, host.Authentication{Method: host.PasswordAuth}},
		{
			host.Authentication{Method: host.UserAgentAuth, KeyPath: "/keys/id", AgentKey: "SHA256:abc", AgentKeyName: "ana@laptop"},
			host.Authentication{Method: host.UserAgentAuth, AgentKey: "SHA256:abc", AgentKeyName: "ana@laptop"},
		},
		{host.Authentication{Method: host.UserAgentAuth}, host.Authentication{Method: host.UserAgentAuth}},
		{
			host.Authentication{Method: host.KeyAuth, KeyPath: "/keys/id", AgentKey: "SHA256:abc"},
			host.Authentication{Method: host.KeyAuth, KeyPath: "/keys/id"},
		},
	}
	for _, tc := range cases {
		if err := repository.SetAuthentication(context.Background(), saved.ID, tc.set); err != nil {
			t.Fatalf("SetAuthentication(%+v) error = %v", tc.set, err)
		}
		got, err := repository.Authentication(context.Background(), saved.ID)
		if err != nil || got != tc.want {
			t.Errorf("Authentication() = %+v, %v; want %+v", got, err, tc.want)
		}
	}
}

func TestSetAuthenticationRefusesWhatCannotBeUsed(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	cases := map[string]host.Authentication{
		"keyauth.invalid_method":    {Method: "agent"},
		"keyauth.invalid_agent_key": {Method: host.UserAgentAuth, AgentKey: "abc"},
		"keyauth.path_required":     {Method: host.KeyAuth, KeyPath: "  "},
		"keyauth.path_relative":     {Method: host.KeyAuth, KeyPath: "id_ed25519"},
	}
	for code, authentication := range cases {
		err := repository.SetAuthentication(context.Background(), saved.ID, authentication)
		var failure *host.AuthenticationError
		if !errors.As(err, &failure) || failure.FailureCode() != code {
			t.Errorf("SetAuthentication(%+v) error = %v, want %s", authentication, err, code)
		}
	}
}

func TestAuthenticationOfAMissingHost(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	_, readErr := repository.Authentication(context.Background(), "gone")
	writeErr := repository.SetAuthentication(context.Background(), "gone", host.Authentication{Method: host.PasswordAuth})
	for _, err := range []error{readErr, writeErr} {
		if !errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	}
}

func TestAuthenticationReportsAStorageFailure(t *testing.T) {
	repository := openRepository(t, "relative.db")
	_, readErr := repository.Authentication(context.Background(), "x")
	writeErr := repository.SetAuthentication(context.Background(), "x", host.Authentication{Method: host.PasswordAuth})
	if readErr == nil || writeErr == nil {
		t.Errorf("errors = %v, %v; want the database failure", readErr, writeErr)
	}
}

// The table of the logins is made anew to take ssh-agent (issue 34).
func TestAnUpdateKeepsTheLoginOfEveryHost(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	older := sqlitedb.New(path, migrationsWithout(t, "0034_ssh_agent.sql"))
	key, password := create(t, host.NewRepository(older), "key"), create(t, host.NewRepository(older), "password")
	handle, err := older.Handle(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := handle.ExecContext(t.Context(),
		"UPDATE hosts SET auth_method = 'key', key_path = '/keys/id' WHERE id = ?", key.ID); err != nil {
		t.Fatal(err)
	}
	if err := older.Close(); err != nil {
		t.Fatal(err)
	}
	repository := openRepository(t, path)
	for id, want := range map[host.ID]host.Authentication{
		key.ID: {Method: host.KeyAuth, KeyPath: "/keys/id"}, password.ID: {Method: host.PasswordAuth},
	} {
		if got, err := repository.Authentication(t.Context(), id); err != nil || got != want {
			t.Errorf("Authentication() = %+v, %v; want %+v", got, err, want)
		}
	}
}

func migrationsWithout(t *testing.T, left string) fstest.MapFS {
	t.Helper()
	files, err := fs.Glob(host.Migrations(), "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	others := fstest.MapFS{}
	for _, file := range files {
		script, err := fs.ReadFile(host.Migrations(), file)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Base(file) != left {
			others[file] = &fstest.MapFile{Data: script}
		}
	}
	return others
}
