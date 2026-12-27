package host_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func targetOf(details host.Details) ssh.Target {
	return ssh.Target{Endpoint: ssh.Endpoint{Address: details.Address, Port: details.Port}, User: details.User}
}

// expectPolicy reads the policy both ways: for the settings and for a session.
func expectPolicy(t *testing.T, repository *host.Repository, saved host.Host, want policy.Policy) {
	t.Helper()
	shown, err := repository.AgentPolicy(context.Background(), saved.ID)
	if err != nil || shown.Level != want.Level || !slices.Equal(shown.Allowlist, want.Allowlist) {
		t.Errorf("AgentPolicy() = %+v, %v; want %+v", shown, err, want)
	}
	applied, err := repository.SessionPolicy(context.Background(), saved.ID, targetOf(saved.Details))
	if err != nil || applied.Level != want.Level || !slices.Equal(applied.Allowlist, want.Allowlist) {
		t.Errorf("SessionPolicy() = %+v, %v; want %+v", applied, err, want)
	}
}

func setPolicy(t *testing.T, repository *host.Repository, id host.ID, chosen policy.Policy) {
	t.Helper()
	if err := repository.SetAgentPolicy(context.Background(), id, chosen); err != nil {
		t.Fatalf("SetAgentPolicy() error = %v", err)
	}
}

func shippedPolicy() policy.Policy {
	return policy.Policy{Level: policy.Allowlist, Allowlist: policy.DefaultAllowlist()}
}

func TestAHostStartsWithTheDefaultAllowlist(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	expectPolicy(t, repository, create(t, repository, "web-1"), shippedPolicy())
}

func TestThePolicyIsOfOneHostAndSurvivesARestartAndAnEdit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	repository := openRepository(t, path)
	edited, other := create(t, repository, "web-1"), create(t, repository, "web-2")
	setPolicy(t, repository, edited.ID, policy.Policy{Level: policy.Automatic, Allowlist: []policy.Entry{" docker ps ", "", "ls", "ls"}})
	want := policy.Policy{Level: policy.Automatic, Allowlist: []policy.Entry{"docker ps", "ls"}}
	expectPolicy(t, repository, edited, want)
	expectPolicy(t, repository, other, shippedPolicy())
	if _, err := repository.Update(context.Background(), edited.ID, edited.Details); err != nil {
		t.Fatal(err)
	}
	expectPolicy(t, openRepository(t, path), edited, want)
}

func TestAnEmptyAllowlistIsNotTheDefaultOne(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	setPolicy(t, repository, saved.ID, policy.Policy{Level: policy.Allowlist})
	expectPolicy(t, repository, saved, policy.Policy{Level: policy.Allowlist})
	setPolicy(t, repository, saved.ID, shippedPolicy())
	expectPolicy(t, repository, saved, shippedPolicy())
}

func TestAnInvalidPolicyIsNotSaved(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	for _, invalid := range []policy.Policy{{Level: "x"}, {Level: policy.Allowlist, Allowlist: []policy.Entry{"ls; rm"}}} {
		if err := repository.SetAgentPolicy(context.Background(), saved.ID, invalid); !errors.Is(err, policy.ErrInvalidPolicy) {
			t.Errorf("SetAgentPolicy(%+v) = %v, want ErrInvalidPolicy", invalid, err)
		}
	}
	expectPolicy(t, repository, saved, shippedPolicy())
}

func loginAs(t *testing.T, repository *host.Repository, saved host.Host, user string) host.Host {
	t.Helper()
	details := saved.Details
	details.User = user
	updated, err := repository.Update(context.Background(), saved.ID, details)
	if err != nil {
		t.Fatal(err)
	}
	return updated
}

func TestARootLoginCannotBecomeAutomatic(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	automatic := policy.Policy{Level: policy.Automatic, Allowlist: policy.DefaultAllowlist()}
	for _, user := range []string{"root", "Root", "root:x", "root/r", "deploy:x"} {
		saved = loginAs(t, repository, saved, user)
		err := repository.SetAgentPolicy(context.Background(), saved.ID, automatic)
		var refusal *policy.Refusal
		if !errors.As(err, &refusal) || refusal.FailureCode() != "policy.automatic_unavailable" {
			t.Errorf("SetAgentPolicy() for %s = %v, want policy.automatic_unavailable", user, err)
		}
		expectPolicy(t, repository, saved, shippedPolicy())
		if shown, _ := repository.AgentPolicy(context.Background(), saved.ID); shown.CanBeAutomatic {
			t.Errorf("CanBeAutomatic for %s = true", user)
		}
	}
}

// The level must not come back by itself when the user changes again.
func TestAnAutomaticHostThatBecomesRootLosesTheLevel(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	setPolicy(t, repository, saved.ID, policy.Policy{Level: policy.Automatic, Allowlist: []policy.Entry{"ls"}})
	want := policy.Policy{Level: policy.Allowlist, Allowlist: []policy.Entry{"ls"}}
	expectPolicy(t, repository, loginAs(t, repository, saved, "ROOT"), want)
	saved = loginAs(t, repository, saved, "deploy")
	expectPolicy(t, repository, saved, want)
	if shown, err := repository.AgentPolicy(context.Background(), saved.ID); err != nil || !shown.CanBeAutomatic {
		t.Errorf("AgentPolicy() = %+v, %v; want automatic to be possible again", shown, err)
	}
}

// The statements do not trim, as another writer of the file would not.
func TestAnyOddLoginLowersAnAutomaticHost(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	repository := host.NewRepository(database)
	saved := create(t, repository, "web-1")
	handle, err := database.Handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	levels := map[string]policy.Level{"Web_1.x-y": policy.Automatic, "rooty": policy.Automatic, "_x": policy.Automatic}
	for _, odd := range []string{
		"root", "RooT", " root", "root ", "\troot", "root:x", "root/r", "deploy:x", "deploy/x", "x y", "1x", "-x", "", "root\x00x", "x\n", "\u00e9", "x$",
	} {
		levels[odd] = policy.Allowlist
	}
	for user, want := range levels {
		if policy.CanBeAutomatic(user) != (want == policy.Automatic) {
			t.Errorf("CanBeAutomatic(%q) is not what the trigger is tested for", user)
		}
		spoil(t, handle, "UPDATE hosts SET user = 'deploy', policy_level = 'approve_all'")
		setPolicy(t, repository, saved.ID, policy.Policy{Level: policy.Automatic})
		if _, err := handle.ExecContext(context.Background(), "UPDATE hosts SET user = ?", user); err != nil {
			t.Fatal(err)
		}
		if shown, err := repository.AgentPolicy(context.Background(), saved.ID); err != nil || shown.Level != want {
			t.Errorf("level as %q = %q, %v; want %q", user, shown.Level, err, want)
		}
	}
}

// FakeRacingDatabase changes the user of every host right before the statement
// that follows the first one.
type FakeRacingDatabase struct {
	host.Database
	User  string
	calls int
}

func (f *FakeRacingDatabase) Handle(ctx context.Context) (*sql.DB, error) {
	handle, err := f.Database.Handle(ctx)
	if f.calls++; err != nil || f.calls != 2 {
		return handle, err
	}
	_, err = handle.ExecContext(ctx, "UPDATE hosts SET user = ?", f.User)
	return handle, err
}

func TestAUserChangedWhileThePolicyIsSavedIsNotAutomatic(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	repository := host.NewRepository(database)
	saved := create(t, repository, "web-1")
	racing := host.NewRepository(&FakeRacingDatabase{Database: database, User: "root:x"})
	err := racing.SetAgentPolicy(context.Background(), saved.ID, policy.Policy{Level: policy.Automatic})
	if !errors.Is(err, host.ErrLoginChanged) {
		t.Errorf("SetAgentPolicy() = %v, want ErrLoginChanged", err)
	}
	if shown, err := repository.AgentPolicy(context.Background(), saved.ID); err != nil || shown.Level != policy.Allowlist {
		t.Errorf("AgentPolicy() = %+v, %v; want the level as it was", shown, err)
	}
	racing = host.NewRepository(&FakeRacingDatabase{Database: database, User: "root"})
	if err := racing.SetAgentPolicy(context.Background(), saved.ID, policy.Policy{Level: policy.ApproveAll}); err != nil {
		t.Errorf("SetAgentPolicy() of a level for any user = %v", err)
	}
}

// A session keeps the login it was opened with, also after the host was edited.
func TestThePolicyIsNotForASessionOfAnotherLogin(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	saved := create(t, repository, "web-1")
	for name, change := range map[string]func(*ssh.Target){
		"user":    func(target *ssh.Target) { target.User = "root" },
		"address": func(target *ssh.Target) { target.Endpoint.Address = "198.51.100.1" },
		"port":    func(target *ssh.Target) { target.Endpoint.Port++ },
	} {
		target := targetOf(saved.Details)
		change(&target)
		if _, err := repository.SessionPolicy(context.Background(), saved.ID, target); !errors.Is(err, host.ErrLoginChanged) {
			t.Errorf("SessionPolicy() with another %s = %v, want ErrLoginChanged", name, err)
		}
	}
}

func TestThePolicyOfAMissingHost(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	_, readErr := repository.AgentPolicy(context.Background(), "gone")
	_, sessionErr := repository.SessionPolicy(context.Background(), "gone", ssh.Target{})
	for _, err := range []error{readErr, sessionErr, repository.SetAgentPolicy(context.Background(), "gone", shippedPolicy())} {
		if !errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	}
}

func TestThePolicyReportsAStorageFailure(t *testing.T) {
	repository := openRepository(t, "relative.db")
	_, readErr := repository.AgentPolicy(context.Background(), "x")
	_, sessionErr := repository.SessionPolicy(context.Background(), "x", ssh.Target{})
	for _, err := range []error{readErr, sessionErr, repository.SetAgentPolicy(context.Background(), "x", shippedPolicy())} {
		if err == nil || errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want the database failure", err)
		}
	}
}

// Someone else can write to the file. The settings still show such a list, so
// the user can repair it, and it allows nothing.
func TestAStoredListThatIsNotValidAllowsNothing(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	repository := host.NewRepository(database)
	saved := create(t, repository, "web-1")
	handle, err := database.Handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	spoil(t, handle, "UPDATE hosts SET policy_allowlist = 'ls' || char(10) || 'a;b'")
	read, err := repository.SessionPolicy(context.Background(), saved.ID, targetOf(saved.Details))
	if err != nil || len(read.Allowlist) != 2 || read.Allows(saved.User, "ls") {
		t.Errorf("SessionPolicy() = %+v, %v; want both entries and nothing allowed", read, err)
	}
	if _, err := handle.ExecContext(context.Background(), "UPDATE hosts SET policy_level = 'x'"); err == nil {
		t.Error("the database took an unknown level")
	}
}

func spoil(t *testing.T, handle *sql.DB, statement string) {
	t.Helper()
	if _, err := handle.ExecContext(context.Background(), statement); err != nil {
		t.Fatal(err)
	}
}
