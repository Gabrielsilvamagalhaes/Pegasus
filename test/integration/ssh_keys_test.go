//go:build integration

package integration

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"testing"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// quietSigning tells nobody about signatures.
type quietSigning struct{}

func (quietSigning) SigningStarted(func()) func() { return func() {} }

func noUserAgent() *ssh.UserAgent { return ssh.NewUserAgent(&net.Dialer{}, "", quietSigning{}) }

// keySources has no ssh-agent and makes its keys in folder.
func keySources(folder string) session.KeySources {
	return session.KeySources{
		Files: session.NewDiskKeyFiles(), Held: noUserAgent(),
		Made: session.NewKeyMaker(session.NewDiskKeyFolder(folder), emptySecrets{}),
	}
}

func acceptingDialer() *ssh.Dialer {
	return ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
}

// serveUserAgent holds the keys behind a socket, as ssh-agent does.
func serveUserAgent(t *testing.T, keys ...[]byte) *ssh.UserAgent {
	t.Helper()
	keyring := agent.NewKeyring()
	for _, content := range keys {
		private, err := gossh.ParseRawPrivateKey(content)
		check(t, err)
		check(t, keyring.Add(agent.AddedKey{PrivateKey: private, Comment: "test"}))
	}
	socket := filepath.Join(t.TempDir(), "agent.sock")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	check(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			go func() { _ = agent.ServeAgent(keyring, connection) }()
		}
	}()
	return ssh.NewUserAgent(&net.Dialer{}, socket, quietSigning{})
}

func TestTheUserAgentLogsInWithAnyOfItsKeys(t *testing.T) {
	server := Start(t.Context(), t)
	other := newKeyPair(t).PrivateKey
	cases := map[string]struct {
		keys [][]byte
		want error
	}{
		"second key": {[][]byte{other, server.ClientKey.PrivateKey}, nil},
		"wrong key":  {[][]byte{other}, ssh.ErrAuthRejected},
	}
	for name, tc := range cases {
		sources := keySources(t.TempDir())
		sources.Held = serveUserAgent(t, tc.keys...)
		trials := session.NewHostTrials(acceptingDialer(), noSavedHosts{}, sources, emptySecrets{})
		candidate := session.HostCandidate{
			Address: server.Endpoint.Address, Port: server.Endpoint.Port, User: KeyUser,
			Authentication: host.Authentication{Method: host.UserAgentAuth},
		}
		if err := trials.Try(t.Context(), candidate); !errors.Is(err, tc.want) {
			t.Errorf("%s: Try() error = %v, want %v", name, err, tc.want)
		}
	}
}

func TestANewKeyOpensTheServerItWasPutOn(t *testing.T) {
	server := Start(t.Context(), t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	sources := keySources(filepath.Join(home, ".ssh"))
	trials := session.NewHostTrials(acceptingDialer(), noSavedHosts{}, sources, emptySecrets{})
	installs := session.NewKeyInstalls(fixedAuthentication{}, trials)
	candidate := session.HostCandidate{
		Address: server.Endpoint.Address, Port: server.Endpoint.Port, User: PasswordUser, Password: vault.Secret(TestPassword),
	}
	for _, kind := range []ssh.KeyKind{ssh.ED25519Key, ssh.RSAKey} {
		made, err := sources.Made.Make(session.KeyWish{Name: "id_" + string(kind), Kind: kind, Passphrase: "opens"})
		check(t, err)
		ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
		if err := installs.Install(ctx, made.Path, candidate); err != nil {
			t.Errorf("%s: Install() error = %v", kind, err)
		}
		cancel()
	}
}
