package claudecode_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode/claudecodetest"
)

const authStatus = "auth status --json"

func TestProgramsFindsClaudeAndTheRelayBesideTheApplication(t *testing.T) {
	got, err := claudecode.NewClient(installed(), executable).Programs()
	if want := (claudecode.Programs{CLI: "/bin/claude", Relay: beside}); err != nil || got != want {
		t.Errorf("Programs() = %+v, %v; want %+v", got, err, want)
	}
}

func TestProgramsSaysWhichOneIsMissing(t *testing.T) {
	runner := &claudecodetest.FakeCommandRunner{Paths: map[string]string{}}
	client := claudecode.NewClient(runner, executable)
	var cli *claudecode.CLIMissingError
	if _, err := client.Programs(); !errors.As(err, &cli) {
		t.Errorf("Programs() error = %v, want a missing claude", err)
	}
	runner.Paths["claude"] = "/bin/claude"
	var relay *claudecode.RelayMissingError
	if _, err := client.Programs(); !errors.As(err, &relay) {
		t.Errorf("Programs() error = %v, want a missing relay", err)
	}
}

func TestSignInReadsWhetherTheUserIsSignedIn(t *testing.T) {
	for name, test := range map[string]struct {
		reply claudecodetest.Reply
		want  claudecode.SignIn
	}{
		"signed in":       {claudecodetest.Reply{Output: `{"loggedIn": true, "email": "me@example.test"}`}, claudecode.SignedIn},
		"signed out":      {claudecodetest.Reply{Output: `{"loggedIn": false}`, Err: errExit}, claudecode.SignedOut},
		"after a warning": {claudecodetest.Reply{Output: "Warning: old\n{\"loggedIn\": true}\n"}, claudecode.SignedIn},
		"cut off":         {claudecodetest.Reply{Output: `{"loggedIn": tr`}, claudecode.SignInUnknown},
		"without the field": {
			claudecodetest.Reply{Output: `{"authMethod": "none"}`}, claudecode.SignInUnknown,
		},
		"older version": {claudecodetest.Reply{Output: "unknown command auth", Err: errExit}, claudecode.SignInUnknown},
	} {
		t.Run(name, func(t *testing.T) {
			runner := installed()
			runner.Replies[authStatus] = test.reply
			if got := claudecode.NewClient(runner, executable).SignIn(context.Background()); got != test.want {
				t.Errorf("SignIn() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSignInIsUnknownWithoutClaude(t *testing.T) {
	client := claudecode.NewClient(&claudecodetest.FakeCommandRunner{}, executable)
	if got := client.SignIn(context.Background()); got != claudecode.SignInUnknown {
		t.Errorf("SignIn() = %q", got)
	}
}
