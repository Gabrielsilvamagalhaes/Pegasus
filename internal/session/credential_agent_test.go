package session_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

const agentFingerprint = "SHA256:chosen"

// FakeUserAgent offers a credential without keys, or fails with Err.
type FakeUserAgent struct{ Err error }

func (f FakeUserAgent) Credential(context.Context, string) (ssh.HeldKeys, error) {
	return ssh.HeldKeys{}, f.Err
}

func anyHeldKey() host.Authentication { return host.Authentication{Method: host.UserAgentAuth} }

func chosenHeldKey() host.Authentication {
	return host.Authentication{Method: host.UserAgentAuth, AgentKey: agentFingerprint, AgentKeyName: "ana@laptop"}
}

func assertUserAgentError(t *testing.T, err error, code, name string) {
	t.Helper()
	var failure *session.UserAgentError
	if !errors.As(err, &failure) || failure.FailureCode() != code || failure.FailureParams()["name"] != name {
		t.Fatalf("error = %v, want %s about %q", err, code, name)
	}
}

func TestAHostLogsInWithTheKeysOfTheUserAgent(t *testing.T) {
	run := newKeyRun(t, "")
	run.methods.Current = anyHeldKey()
	if err := run.open(t, 0); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if _, isHeld := run.dialer.Credentials[0].(ssh.HeldKeys); !isHeld || len(run.files.Reads) != 0 {
		t.Errorf("offered %T after reading %v, want ssh.HeldKeys and no file", run.dialer.Credentials[0], run.files.Reads)
	}
	if len(run.prompter.Questions) != 0 {
		t.Errorf("questions = %v, want none", run.prompter.Questions)
	}
}

// A chosen key that is gone must not be replaced by the others.
func TestTheUserAgentSaysWhyItOpensNoHost(t *testing.T) {
	cases := []struct {
		login host.Authentication
		err   error
		code  string
		name  string
	}{
		{anyHeldKey(), ssh.ErrNoUserAgent, "keyauth.agent_missing", ""},
		{anyHeldKey(), ssh.ErrNoHeldKey, "keyauth.agent_empty", ""},
		{chosenHeldKey(), ssh.ErrNoHeldKey, "keyauth.agent_key_gone", "ana@laptop"},
	}
	for _, tc := range cases {
		run := newKeyRun(t, "")
		run.methods.Current, run.held.Err = tc.login, tc.err
		assertUserAgentError(t, run.open(t, 0), tc.code, tc.name)
		trial, candidate := trialRun{held: run.held}, savedCandidate()
		candidate.Authentication = tc.login
		assertUserAgentError(t, trial.try(t, candidate), tc.code, tc.name)
		if len(run.dialer.Credentials)+len(trial.dialer.Credentials) != 0 {
			t.Errorf("%s: the server was dialed", tc.code)
		}
	}
}

func TestRefusedKeysOfTheUserAgentAreNotOfferedAgain(t *testing.T) {
	for code, login := range map[string]host.Authentication{
		"keyauth.agent_rejected": anyHeldKey(), "keyauth.agent_key_rejected": chosenHeldKey(),
	} {
		run := newKeyRun(t, "")
		run.methods.Current = login
		assertUserAgentError(t, run.open(t, 1), code, login.AgentKeyName)
		if len(run.dialer.Credentials) != 1 {
			t.Errorf("%s: dialed %d times, want 1", code, len(run.dialer.Credentials))
		}
		trial := trialRun{dialer: sshtest.FakeSSHDialer{Failures: []error{ssh.ErrAuthRejected}}}
		candidate := savedCandidate()
		candidate.Authentication = login
		assertUserAgentError(t, trial.try(t, candidate), code, login.AgentKeyName)
	}
}
