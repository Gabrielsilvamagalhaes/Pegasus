package session_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeServerProbe answers every check with Err.
type FakeServerProbe struct {
	Err     error
	Checked []ssh.Endpoint
}

func (f *FakeServerProbe) Reach(_ context.Context, server ssh.Endpoint) error {
	f.Checked = append(f.Checked, server)
	return f.Err
}

// reconnectionRun opens one session in place of a lost one of the saved host.
type reconnectionRun struct {
	secrets  FakeHostSecrets
	probe    FakeServerProbe
	dialer   sshtest.FakeSSHDialer
	registry *session.Registry
}

func (r *reconnectionRun) open(t *testing.T, wanted session.Reconnection) error {
	t.Helper()
	r.dialer.Connection = &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}
	r.registry = session.NewRegistry(&r.dialer, sessiontest.NewFakeObserver())
	t.Cleanup(r.registry.Sessions().CloseAll)
	opener := session.NewHostSessions(FakeSavedHosts{}, r.registry, nil)
	sources := func(prompter session.CredentialPrompter) session.HostSources {
		return session.NewHostPasswords(&r.secrets, prompter)
	}
	wanted.HostID = savedHostID
	_, err := session.NewHostReconnections(opener, sources, &r.probe).Open(t.Context(), wanted)
	return err
}

func TestAReconnectionUsesTheSavedPassword(t *testing.T) {
	run := reconnectionRun{secrets: FakeHostSecrets{Password: "saved"}}
	if err := run.open(t, session.Reconnection{}); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	listed := run.registry.List()
	if len(listed) != 1 || listed[0].Opener != session.OpenerUser || listed[0].HostID != savedHostID {
		t.Errorf("registered = %+v, want one session of the user on the host", listed)
	}
	if len(run.probe.Checked) != 0 {
		t.Errorf("checked %v, want no connection besides the login", run.probe.Checked)
	}
}

func TestAReconnectionTheUserAskedForAsksThem(t *testing.T) {
	run := reconnectionRun{secrets: FakeHostSecrets{Password: "stale"}}
	run.dialer.Failures = []error{fmt.Errorf("log in: %w", ssh.ErrAuthRejected)}
	prompter := &FakeCredentialPrompter{Answers: []session.CredentialAnswer{{Secret: "fresh", Save: true}}}
	if err := run.open(t, session.Reconnection{Lost: "old", Prompter: prompter}); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if len(prompter.Questions) != 1 || run.secrets.Password != "fresh" {
		t.Errorf("asked %d times, want once and the accepted password saved", len(prompter.Questions))
	}
	if listed := run.registry.List(); len(listed) != 1 || listed[0].Replaces != "old" {
		t.Errorf("registered = %+v, want one that replaces old", listed)
	}
}

func TestAReconnectionSaysThatItNeedsAPasswordOnceTheServerAnswers(t *testing.T) {
	run := reconnectionRun{}
	err := run.open(t, session.Reconnection{})
	var needed *session.CredentialNeededError
	if !errors.As(err, &needed) || needed.FailureCode() != "reconnect.credential_needed" {
		t.Fatalf("Open() error = %v, want a CredentialNeededError", err)
	}
	if got := needed.FailureParams(); got["kind"] != "password" || got["user"] != "deploy" {
		t.Errorf("FailureParams() = %v, want the password of deploy", got)
	}
	if len(run.probe.Checked) != 1 || len(run.dialer.Credentials) != 0 {
		t.Errorf("checked %v and offered %d credentials, want one check and none", run.probe.Checked, len(run.dialer.Credentials))
	}
}

func TestAReconnectionWithoutAPasswordToAnAbsentServerIsUnreachable(t *testing.T) {
	run := reconnectionRun{probe: FakeServerProbe{Err: fmt.Errorf("connect: %w", ssh.ErrUnreachable)}}
	if err := run.open(t, session.Reconnection{}); !errors.Is(err, ssh.ErrUnreachable) {
		t.Errorf("Open() error = %v, want ErrUnreachable", err)
	}
}

func TestAReconnectionOffersWhatTheUserTypedAndDoesNotSaveIt(t *testing.T) {
	run := reconnectionRun{}
	if err := run.open(t, session.Reconnection{Secret: "typed"}); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if got := run.dialer.Credentials; len(got) != 1 || got[0] != ssh.Password("typed") {
		t.Errorf("offered %d credentials, want only what was typed", len(got))
	}
	if run.secrets.Password != "" {
		t.Error("the typed password was saved, want it forgotten")
	}
}

func TestAReconnectionOffersARefusedPasswordOnce(t *testing.T) {
	for name, secrets := range map[string]FakeHostSecrets{"saved": {Password: "stale"}, "typed": {}} {
		t.Run(name, func(t *testing.T) {
			run := reconnectionRun{secrets: secrets}
			run.dialer.Failures = []error{fmt.Errorf("log in: %w", ssh.ErrAuthRejected)}
			wanted := session.Reconnection{}
			if secrets.Password == "" {
				wanted.Secret = vault.Secret("typo")
			}
			if err := run.open(t, wanted); !errors.Is(err, ssh.ErrAuthRejected) {
				t.Errorf("Open() error = %v, want ErrAuthRejected", err)
			}
			if len(run.dialer.Credentials) != 1 {
				t.Errorf("offered %d credentials, want 1: a server may ban who insists", len(run.dialer.Credentials))
			}
		})
	}
}
