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
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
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

// policyAfter returns the allowlist of a host whose login was changed by the
// statement, whoever sends it.
func policyAfter(t *testing.T, before []policy.Entry, statement string) []policy.Entry {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	repository := host.NewRepository(database)
	saved := create(t, repository, "web-1")
	setPolicy(t, repository, saved.ID, policy.Policy{Level: policy.Allowlist, Allowlist: before})
	handle, err := database.Handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	spoil(t, handle, statement)
	stored, err := repository.AgentPolicy(context.Background(), saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	return stored.Allowlist
}

// What was allowed for one account must not hold for root, or on another server.
func TestAnotherLoginLosesTheLinesOfTheUser(t *testing.T) {
	mixed := []policy.Entry{"make deploy", "ls", "docker ps", "wc", "make"}
	for _, change := range []string{"user = 'root'", "address = '198.51.100.1'", "port = 2200", "user = user || 'x', port = port + 1"} {
		if got := policyAfter(t, mixed, "UPDATE hosts SET "+change); !slices.Equal(got, []policy.Entry{"ls", "wc"}) {
			t.Errorf("SET %s leaves %q, want ls and wc", change, got)
		}
		// Not NULL, which would bring back what the user took off.
		if got := policyAfter(t, []policy.Entry{"make"}, "UPDATE hosts SET "+change); len(got) != 0 {
			t.Errorf("SET %s leaves %q, want an empty list", change, got)
		}
		if got := policyAfter(t, policy.DefaultAllowlist(), "UPDATE hosts SET "+change); !slices.Equal(got, policy.DefaultAllowlist()) {
			t.Errorf("SET %s leaves %q, want the default list", change, got)
		}
	}
	for _, same := range []string{"name = 'x'", "user = user, address = address, port = port", "agent_allowed = 1"} {
		if got := policyAfter(t, mixed, "UPDATE hosts SET "+same); !slices.Equal(got, mixed) {
			t.Errorf("SET %s leaves %q, want the list as it was", same, got)
		}
	}
}

// The trigger repeats the default list. A name that joins it needs a migration.
func TestTheTriggerKnowsTheWholeDefaultList(t *testing.T) {
	longer := append(policy.DefaultAllowlist(), "make")
	if got := policyAfter(t, longer, "UPDATE hosts SET user = 'x'"); !slices.Equal(got, policy.DefaultAllowlist()) {
		t.Errorf("the trigger leaves %q, want the default list", got)
	}
}

// Someone else can write to the file. The host must still take an edit.
func TestAnOddListDoesNotStopAnEditOfTheLogin(t *testing.T) {
	for _, odd := range []string{`'a"b'`, `'a\b'`, `'ls","make'`, `'ls' || char(1)`, `char(10)`, `''`, `x'ff'`} {
		got := policyAfter(t, []policy.Entry{"ls"}, "UPDATE hosts SET policy_allowlist = "+odd+"; UPDATE hosts SET user = 'root'")
		if slices.ContainsFunc(got, func(entry policy.Entry) bool { return entry != "ls" }) {
			t.Errorf("the list %s leaves %q, want nothing of the user", odd, got)
		}
	}
}

func TestAnEditThroughTheRepositoryTakesTheLinesToo(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	allowLine(t, repository, saved, "make deploy", true)
	edited := loginAs(t, repository, saved, "root")
	expectPolicy(t, repository, edited, shippedPolicy())
	expectPolicy(t, repository, loginAs(t, repository, edited, saved.User), shippedPolicy())
}
