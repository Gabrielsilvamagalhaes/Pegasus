package host_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func TestTheLoginOfASessionIsComparedWithItsHost(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	if err := repository.CheckLogin(t.Context(), saved.ID, targetOf(saved.Details)); err != nil {
		t.Errorf("CheckLogin() error = %v", err)
	}
	edited := loginAs(t, repository, saved, "someone")
	if err := repository.CheckLogin(t.Context(), saved.ID, targetOf(saved.Details)); !errors.Is(err, host.ErrLoginChanged) {
		t.Errorf("CheckLogin() of the old login = %v, want ErrLoginChanged", err)
	}
	if err := repository.CheckLogin(t.Context(), saved.ID, targetOf(edited.Details)); err != nil {
		t.Errorf("CheckLogin() of the new login = %v", err)
	}
	if err := repository.CheckLogin(t.Context(), "gone", ssh.Target{}); !errors.Is(err, host.ErrNotFound) {
		t.Errorf("CheckLogin() of a missing host = %v, want ErrNotFound", err)
	}
}
