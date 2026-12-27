package host_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func allowLine(t *testing.T, repository *host.Repository, saved host.Host, command string, want bool) {
	t.Helper()
	isNew, err := repository.AllowLine(context.Background(), saved.ID, targetOf(saved.Details), command)
	if err != nil || isNew != want {
		t.Errorf("AllowLine(%q) = %t, %v; want %t", command, isNew, err, want)
	}
}

func TestALineIsAddedToOneHostOnceAndCanBeTakenBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	repository := openRepository(t, path)
	saved, other := create(t, repository, "web-1"), create(t, repository, "web-2")
	allowLine(t, repository, saved, "docker  ps", true)
	allowLine(t, repository, saved, "docker  ps", false)
	allowLine(t, repository, saved, "ls -la", false)
	want := shippedPolicy()
	want.Allowlist = append(want.Allowlist, "docker  ps")
	expectPolicy(t, openRepository(t, path), saved, want)
	expectPolicy(t, repository, other, shippedPolicy())
	for range 2 {
		if err := repository.DisallowLine(context.Background(), saved.ID, targetOf(saved.Details), "docker  ps"); err != nil {
			t.Errorf("DisallowLine() error = %v", err)
		}
		expectPolicy(t, repository, saved, shippedPolicy())
	}
}

func TestALineLeavesTheLevelAlone(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	setPolicy(t, repository, saved.ID, policy.Policy{Level: policy.ApproveAll, Allowlist: []policy.Entry{"ls"}})
	_, err := repository.AllowLine(context.Background(), saved.ID, targetOf(saved.Details), "make")
	var refusal *policy.Refusal
	if !errors.As(err, &refusal) || refusal.FailureCode() != "policy.line_without_effect" {
		t.Errorf("AllowLine() error = %v, want policy.line_without_effect", err)
	}
	expectPolicy(t, repository, saved, policy.Policy{Level: policy.ApproveAll, Allowlist: []policy.Entry{"ls"}})
}

// The session is still the one of the old login, so the line is not for the
// host as it is now.
func TestALineIsNotForAHostWithAnotherLogin(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	edited := loginAs(t, repository, saved, "someone")
	_, err := repository.AllowLine(context.Background(), saved.ID, targetOf(saved.Details), "make")
	if !errors.Is(err, host.ErrLoginChanged) {
		t.Errorf("AllowLine() error = %v, want ErrLoginChanged", err)
	}
	expectPolicy(t, repository, edited, shippedPolicy())
	if _, err := repository.AllowLine(context.Background(), "gone", ssh.Target{}, "make"); !errors.Is(err, host.ErrNotFound) {
		t.Errorf("AllowLine() of a missing host = %v, want ErrNotFound", err)
	}
}

func TestLinesAddedAtOnceAreAllKept(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	lines := []string{"make a", "make b", "make c", "make d", "make e", "make f"}
	var adding sync.WaitGroup
	for _, line := range lines {
		adding.Go(func() { allowLine(t, repository, saved, line, true) })
	}
	adding.Wait()
	stored, err := repository.AgentPolicy(context.Background(), saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range lines {
		if !slices.Contains(stored.Allowlist, policy.Entry(line)) {
			t.Errorf("%q was lost, the list is %q", line, stored.Allowlist)
		}
	}
}

func TestALineReportsAStorageFailure(t *testing.T) {
	repository := openRepository(t, "relative.db")
	if isNew, err := repository.AllowLine(context.Background(), "x", ssh.Target{}, "make"); err == nil || isNew {
		t.Errorf("AllowLine() = %t, %v; want the database failure", isNew, err)
	}
	if repository.DisallowLine(context.Background(), "x", ssh.Target{}, "make") == nil {
		t.Error("DisallowLine() hides the database failure")
	}
}
