package host_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func expectIntegration(t *testing.T, repository *host.Repository, id host.ID, want bool) {
	t.Helper()
	if isOn, err := repository.ShellIntegration(context.Background(), id); isOn != want || err != nil {
		t.Errorf("ShellIntegration(%q) = %t, %v; want %t", id, isOn, err, want)
	}
}

func TestShellIntegrationIsOnUntilTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	repository := openRepository(t, path)
	off, other := create(t, repository, "web-1"), create(t, repository, "web-2")
	expectIntegration(t, repository, off.ID, true)
	if err := repository.SetShellIntegration(context.Background(), off.ID, false); err != nil {
		t.Fatalf("SetShellIntegration() error = %v", err)
	}
	expectIntegration(t, repository, off.ID, false)
	expectIntegration(t, repository, other.ID, true)
	if _, err := repository.Update(context.Background(), off.ID, off.Details); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	expectIntegration(t, repository, off.ID, false)
}

func TestShellIntegrationOfAMissingHost(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	_, readErr := repository.ShellIntegration(context.Background(), "gone")
	for _, err := range []error{readErr, repository.SetShellIntegration(context.Background(), "gone", false)} {
		if !errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	}
}

func TestShellIntegrationReportsAStorageFailure(t *testing.T) {
	repository := openRepository(t, "relative.db")
	_, readErr := repository.ShellIntegration(context.Background(), "x")
	for _, err := range []error{readErr, repository.SetShellIntegration(context.Background(), "x", true)} {
		if err == nil || errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want the database failure", err)
		}
	}
}
