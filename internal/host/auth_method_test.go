package host_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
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
		"keyauth.invalid_method": {Method: "agent"},
		"keyauth.path_required":  {Method: host.KeyAuth, KeyPath: "  "},
		"keyauth.path_relative":  {Method: host.KeyAuth, KeyPath: "id_ed25519"},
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
