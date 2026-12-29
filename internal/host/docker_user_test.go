package host_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func loginTo(saved host.Host) ssh.Target {
	return ssh.Target{Endpoint: ssh.Endpoint{Address: saved.Address, Port: saved.Port}, User: saved.User}
}

func expectDockerUser(t *testing.T, repository *host.Repository, saved host.Host, want string) {
	t.Helper()
	user, err := repository.DockerUser(context.Background(), saved.ID, loginTo(saved))
	if err != nil || user != want {
		t.Errorf("DockerUser() = %q, %v; want %q", user, err, want)
	}
}

func TestDockerUserIsKeptForOneLogin(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	expectDockerUser(t, repository, saved, "")
	for _, user := range []string{"root", "ops", "", "ops"} {
		if err := repository.SetDockerUser(ctx, saved.ID, loginTo(saved), user); err != nil {
			t.Fatalf("SetDockerUser(%q) error = %v", user, err)
		}
		expectDockerUser(t, repository, saved, user)
	}
	before := saved
	saved.User = "backup"
	if _, err := repository.Update(ctx, saved.ID, saved.Details); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	expectDockerUser(t, repository, before, "")
	expectDockerUser(t, repository, saved, "")
	if err := repository.SetDockerUser(ctx, saved.ID, loginTo(before), "ops"); !errors.Is(err, host.ErrNotFound) {
		t.Errorf("SetDockerUser() for the login before error = %v, want ErrNotFound", err)
	}
	if _, err := repository.Update(ctx, before.ID, before.Details); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	expectDockerUser(t, repository, before, "")
}

func TestDockerUserReportsAStorageFailure(t *testing.T) {
	ctx, repository := context.Background(), openRepository(t, "relative.db")
	_, readErr := repository.DockerUser(ctx, "x", ssh.Target{})
	if saveErr := repository.SetDockerUser(ctx, "x", ssh.Target{}, "ops"); readErr == nil || saveErr == nil {
		t.Errorf("errors = %v, %v; want the database failure", readErr, saveErr)
	}
}
