package session_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const savedHostID host.ID = "h1"

// FakeCredentialPrompter gives its Answers in order, then ErrCredentialNotGiven.
type FakeCredentialPrompter struct {
	Answers   []session.CredentialAnswer
	Questions []session.CredentialQuestion
	NotSaved  []error
}

func (f *FakeCredentialPrompter) AskCredential(
	_ context.Context, question session.CredentialQuestion,
) (session.CredentialAnswer, error) {
	f.Questions = append(f.Questions, question)
	if len(f.Questions) > len(f.Answers) {
		return session.CredentialAnswer{}, session.ErrCredentialNotGiven
	}
	return f.Answers[len(f.Questions)-1], nil
}

func (f *FakeCredentialPrompter) CredentialNotSaved(_ session.CredentialQuestion, reason error) {
	f.NotSaved = append(f.NotSaved, reason)
}

// FakeHostSecrets holds the password of one host. An empty one is not saved.
type FakeHostSecrets struct {
	Password vault.Secret
	Err      error
}

func (f *FakeHostSecrets) Read(context.Context, host.ID, host.SecretKind) (vault.Secret, error) {
	if f.Err == nil && f.Password == "" {
		return "", vault.ErrNotFound
	}
	return f.Password, f.Err
}

func (f *FakeHostSecrets) Save(_ context.Context, _ host.ID, _ host.SecretKind, secret vault.Secret) error {
	if f.Err == nil {
		f.Password = secret
	}
	return f.Err
}

// FakeSavedHosts lists one host.
type FakeSavedHosts struct{}

func (FakeSavedHosts) List(context.Context) ([]host.Host, error) {
	details := host.Details{Name: "web-1", Address: "203.0.113.7", Port: 2222, User: "deploy"}
	return []host.Host{{ID: savedHostID, Details: details}}, nil
}

// savedHostRun opens one session on the saved host. rejections is how many
// credentials the server refuses first.
type savedHostRun struct {
	secrets  FakeHostSecrets
	prompter FakeCredentialPrompter
	dialer   sshtest.FakeSSHDialer
	entries  []session.Entry
}

func (r *savedHostRun) open(t *testing.T, id host.ID, rejections int) error {
	t.Helper()
	for range rejections {
		r.dialer.Failures = append(r.dialer.Failures, fmt.Errorf("log in: %w", ssh.ErrAuthRejected))
	}
	r.dialer.Connection = &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}
	registry := session.NewRegistry(&r.dialer, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	sources := session.NewHostPasswords(&r.secrets, &r.prompter)
	size := ssh.WindowSize{Columns: 80, Rows: 24}
	_, err := session.NewHostSessions(FakeSavedHosts{}, registry, sources).Open(t.Context(), id, session.OpenerAgent, size)
	r.entries = registry.List()
	return err
}

func (r *savedHostRun) assertOffered(t *testing.T, want ...ssh.Credential) {
	t.Helper()
	if !slices.Equal(r.dialer.Credentials, want) {
		t.Errorf("the server was offered %d credentials, want %d in another order or value",
			len(r.dialer.Credentials), len(want))
	}
}

func TestASavedPasswordConnectsWithoutAPrompt(t *testing.T) {
	run := savedHostRun{secrets: FakeHostSecrets{Password: "saved"}}
	if err := run.open(t, savedHostID, 0); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	run.assertOffered(t, ssh.Password("saved"))
	if len(run.prompter.Questions) != 0 {
		t.Errorf("the user was asked %+v, want nothing", run.prompter.Questions)
	}
	if len(run.entries) != 1 || run.entries[0].HostID != savedHostID || run.entries[0].Opener != session.OpenerAgent {
		t.Errorf("registered = %+v, want the host and the agent", run.entries)
	}
}

func TestARejectedPasswordIsAskedForAndReplaced(t *testing.T) {
	run := savedHostRun{secrets: FakeHostSecrets{Password: "stale"}}
	run.prompter.Answers = []session.CredentialAnswer{{Secret: "typo", Save: true}, {Secret: "fresh", Save: true}}
	if err := run.open(t, savedHostID, 2); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	run.assertOffered(t, ssh.Password("stale"), ssh.Password("typo"), ssh.Password("fresh"))
	if string(run.secrets.Password) != "fresh" {
		t.Error("the saved password is not the one the server accepted")
	}
	want := session.CredentialQuestion{
		HostID: savedHostID, Label: "web-1", Address: "203.0.113.7", Port: 2222, User: "deploy",
		Kind: host.PasswordSecret, Opener: session.OpenerAgent, Attempt: 2, Reason: session.ReasonRejected, Saved: true,
	}
	if run.prompter.Questions[0] != want {
		t.Errorf("question = %+v, want %+v", run.prompter.Questions[0], want)
	}
}

func TestAPasswordIsSavedOnlyWhenAskedAndAccepted(t *testing.T) {
	cases := map[string]struct {
		save       bool
		rejections int
	}{"not asked to save": {save: false}, "never accepted": {save: true, rejections: 1}}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			run := savedHostRun{}
			run.prompter.Answers = []session.CredentialAnswer{{Secret: "typed", Save: tc.save}}
			_ = run.open(t, savedHostID, tc.rejections)
			if run.secrets.Password != "" || run.prompter.Questions[0].Reason != session.ReasonMissing {
				t.Errorf("saved = %t, first question = %+v", run.secrets.Password != "", run.prompter.Questions[0])
			}
		})
	}
}

func TestWithoutAKeyringThePasswordIsAskedAndTheSessionOpens(t *testing.T) {
	run := savedHostRun{secrets: FakeHostSecrets{Err: vault.ErrUnavailable}}
	run.prompter.Answers = []session.CredentialAnswer{{Secret: "typed", Save: true}}
	if err := run.open(t, savedHostID, 0); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if run.prompter.Questions[0].Reason != session.ReasonUnreadable {
		t.Errorf("reason = %q, want %q", run.prompter.Questions[0].Reason, session.ReasonUnreadable)
	}
	if len(run.prompter.NotSaved) != 1 || !errors.Is(run.prompter.NotSaved[0], vault.ErrUnavailable) {
		t.Errorf("told %v, want why the password was not saved", run.prompter.NotSaved)
	}
}

func TestOpeningAHostCanFail(t *testing.T) {
	if err := new(savedHostRun).open(t, "gone", 0); !errors.Is(err, host.ErrNotFound) {
		t.Errorf("Open() of an unknown host error = %v, want ErrNotFound", err)
	}
	run := savedHostRun{}
	if err := run.open(t, savedHostID, 0); !errors.Is(err, session.ErrCredentialNotGiven) {
		t.Errorf("Open() without an answer error = %v, want ErrCredentialNotGiven", err)
	}
	run.assertOffered(t)
}
