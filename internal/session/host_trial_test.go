package session_test

import (
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// trialRun tries one host against a server that answers as the dialer says.
type trialRun struct {
	dialer  sshtest.FakeSSHDialer
	files   FakeKeyFiles
	held    FakeUserAgent
	secrets FakeHostSecrets
}

func (r *trialRun) try(t *testing.T, candidate session.HostCandidate) error {
	t.Helper()
	r.dialer.Connection = &sshtest.FakeConnection{}
	sources := session.KeySources{Files: &r.files, Held: r.held, Made: session.NewKeyMaker(&FakeKeyFolder{}, &r.secrets)}
	return session.NewHostTrials(&r.dialer, FakeSavedHosts{}, sources, &r.secrets).Try(t.Context(), candidate)
}

// savedCandidate is the host of FakeSavedHosts as its form shows it.
func savedCandidate() session.HostCandidate {
	return session.HostCandidate{
		ID: savedHostID, Address: "203.0.113.7", Port: 2222, User: "deploy",
		Authentication: host.Authentication{Method: host.PasswordAuth},
	}
}

func keyCandidate() session.HostCandidate {
	candidate := savedCandidate()
	candidate.Authentication = host.Authentication{Method: host.KeyAuth, KeyPath: keyPath}
	return candidate
}

func TestTrialOffersTheTypedPasswordBeforeTheSavedOne(t *testing.T) {
	for typed, want := range map[vault.Secret]ssh.Password{"typed": "typed", "": "saved"} {
		run := trialRun{secrets: FakeHostSecrets{Password: "saved"}}
		candidate := savedCandidate()
		candidate.Password = typed
		if err := run.try(t, candidate); err != nil {
			t.Fatalf("Try() error = %v", err)
		}
		if len(run.dialer.Credentials) != 1 || run.dialer.Credentials[0] != want {
			t.Errorf("the server was not offered the %q password alone", string(want))
		}
	}
}

// The saved password belongs to a login. A form that names another server, by a
// mistake too, must not hand it over.
func TestTrialKeepsTheSavedPasswordFromAnotherLogin(t *testing.T) {
	changes := map[string]func(*session.HostCandidate){
		"address":  func(c *session.HostCandidate) { c.Address = "198.51.100.9" },
		"port":     func(c *session.HostCandidate) { c.Port = 22 },
		"user":     func(c *session.HostCandidate) { c.User = "root" },
		"new host": func(c *session.HostCandidate) { c.ID = "" },
	}
	for name, change := range changes {
		run := trialRun{secrets: FakeHostSecrets{Password: "saved"}}
		candidate := savedCandidate()
		change(&candidate)
		if err := run.try(t, candidate); !errors.Is(err, session.ErrNoTrialPassword) {
			t.Errorf("%s: Try() error = %v, want ErrNoTrialPassword", name, err)
		}
		if len(run.dialer.Credentials) != 0 {
			t.Errorf("%s: the other login was offered a credential", name)
		}
	}
}

func TestTrialReportsWhyTheServerRefused(t *testing.T) {
	for _, want := range []error{ssh.ErrAuthRejected, ssh.ErrUnreachable, ssh.ErrHostKeyRejected} {
		run := trialRun{dialer: sshtest.FakeSSHDialer{Failures: []error{want}}}
		candidate := savedCandidate()
		candidate.Password = "typed"
		if err := run.try(t, candidate); !errors.Is(err, want) {
			t.Errorf("Try() error = %v, want %v", err, want)
		}
	}
}

func TestTrialRefusesAnInvalidTargetBeforeDialing(t *testing.T) {
	run := trialRun{}
	candidate := savedCandidate()
	candidate.Address = "root@web"
	if err := run.try(t, candidate); !errors.Is(err, ssh.ErrInvalidTarget) {
		t.Errorf("Try() error = %v, want ErrInvalidTarget", err)
	}
}

func TestTrialOpensTheKeyWithTheSavedPassphrase(t *testing.T) {
	for passphrase, want := range map[vault.Secret]error{keyPassphrase: nil, "": session.ErrNoTrialPassphrase} {
		run := trialRun{
			files:   FakeKeyFiles{Files: map[string][]byte{keyPath: generatedKey(t, keyPassphrase)}},
			secrets: FakeHostSecrets{Password: passphrase},
		}
		if err := run.try(t, keyCandidate()); !errors.Is(err, want) {
			t.Errorf("Try() error = %v, want %v", err, want)
		}
	}
}

func TestTrialNamesTheKeyThatCannotBeUsed(t *testing.T) {
	missing := trialRun{}
	assertKeyError(t, missing.try(t, keyCandidate()), "keyauth.missing")
	locked := trialRun{
		files:   FakeKeyFiles{Files: map[string][]byte{keyPath: generatedKey(t, keyPassphrase)}},
		secrets: FakeHostSecrets{Password: "another"},
	}
	assertKeyError(t, locked.try(t, keyCandidate()), "keyauth.passphrase")
	rejected := trialRun{
		dialer: sshtest.FakeSSHDialer{Failures: []error{ssh.ErrAuthRejected}},
		files:  FakeKeyFiles{Files: map[string][]byte{keyPath: generatedKey(t, "")}},
	}
	assertKeyError(t, rejected.try(t, keyCandidate()), "keyauth.rejected")
}
