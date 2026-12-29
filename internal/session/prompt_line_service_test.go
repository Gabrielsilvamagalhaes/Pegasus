package session_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func TestEnterAtPromptRefusesWhatDoesNotShowAndASessionItKnowsNothingOf(t *testing.T) {
	shell := sshtest.NewFakeShell()
	dialer := &sshtest.FakeSSHDialer{Connection: &sshtest.FakeConnection{Shell: shell}}
	registry := session.NewRegistry(dialer, sessiontest.NewFakeObserver())
	defer registry.Sessions().CloseAll()
	id, err := registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "web", Port: 22}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "x"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := registry.Sessions()
	if err := sessions.EnterAtPrompt(id, "cd '/a'"); !errors.Is(err, session.ErrNotAtPrompt) {
		t.Errorf("EnterAtPrompt() error = %v, want ErrNotAtPrompt", err)
	}
	if err := sessions.EnterAtPrompt(id, "cd '\x1b'"); err == nil || errors.Is(err, session.ErrNotAtPrompt) {
		t.Errorf("EnterAtPrompt() error = %v, want the line refused", err)
	}
	if err := sessions.EnterAtPrompt("none", "ls"); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("EnterAtPrompt() error = %v, want ErrUnknownSession", err)
	}
	if strings.Contains(shell.Typed(), "cd") {
		t.Errorf("typed %q, want nothing", shell.Typed())
	}
}
