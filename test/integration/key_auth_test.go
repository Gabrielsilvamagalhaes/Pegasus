//go:build integration

package integration

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// fixedAuthentication is the saved authentication of the one host of a test.
type fixedAuthentication struct{ keyPath string }

func (f fixedAuthentication) Authentication(context.Context, host.ID) (host.Authentication, error) {
	return host.Authentication{Method: host.KeyAuth, KeyPath: f.keyPath}, nil
}

// emptySecrets has nothing saved.
type emptySecrets struct{}

func (emptySecrets) Read(context.Context, host.ID, host.SecretKind) (vault.Secret, error) {
	return "", vault.ErrNotFound
}

func (emptySecrets) Save(context.Context, host.ID, host.SecretKind, vault.Secret) error { return nil }

// typingPrompter types the passphrase of the harness.
type typingPrompter struct{ asked int }

func (p *typingPrompter) AskCredential(
	context.Context, session.CredentialQuestion,
) (session.CredentialAnswer, error) {
	p.asked++
	return session.CredentialAnswer{Secret: vault.Secret(KeyPassphrase)}, nil
}

func (p *typingPrompter) CredentialNotSaved(session.CredentialQuestion, error) {}

func openWithKey(t *testing.T, server *Server, keyPath string, prompter *typingPrompter) (openedShell, error) {
	t.Helper()
	observer := sessiontest.NewFakeObserver()
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
	sessions := session.NewService(dialer, observer)
	t.Cleanup(sessions.CloseAll)
	passwords := session.NewHostPasswords(emptySecrets{}, prompter)
	keys := session.NewHostKeys(
		fixedAuthentication{keyPath}, session.NewDiskKeyFiles(), noUserAgent(), emptySecrets{}, prompter, passwords)
	saved := host.Host{ID: "h1", Details: host.Details{
		Name: "key", Address: server.Endpoint.Address, Port: server.Endpoint.Port, User: KeyUser,
	}}
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	id, err := sessions.Open(ctx, session.OpenRequest{
		Target:      server.Target(KeyUser),
		Credentials: keys.SourceOf(saved, session.OpenerUser),
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	return openedShell{sessions: sessions, observer: observer, id: id}, err
}

func writeKey(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "id_ed25519")
	check(t, os.WriteFile(path, content, 0o600))
	return path
}

func TestKeyAuthLogsInToTheKeyUser(t *testing.T) {
	server := Start(t.Context(), t)
	cases := map[string]struct {
		content []byte
		asked   int
	}{
		"plain":     {server.ClientKey.PrivateKey, 0},
		"encrypted": {server.ClientKey.EncryptedPrivateKey, 1},
	}
	for name, tc := range cases {
		prompter := &typingPrompter{}
		shell, err := openWithKey(t, server, writeKey(t, tc.content), prompter)
		if err != nil {
			t.Fatalf("%s: Open() error = %v", name, err)
		}
		shell.enter(t, "echo $((6*7))-$(whoami)")
		shell.expect(t, "42-"+KeyUser)
		if prompter.asked != tc.asked {
			t.Errorf("%s: asked %d times, want %d", name, prompter.asked, tc.asked)
		}
	}
}

func TestKeyAuthReportsAKeyTheServerRefuses(t *testing.T) {
	server := Start(t.Context(), t)
	other := newKeyPair(t)
	_, err := openWithKey(t, server, writeKey(t, other.PrivateKey), &typingPrompter{})
	var failure *session.KeyError
	if !errors.As(err, &failure) || failure.FailureCode() != "keyauth.rejected" || !errors.Is(err, ssh.ErrAuthRejected) {
		t.Errorf("Open() error = %v, want keyauth.rejected", err)
	}
}
