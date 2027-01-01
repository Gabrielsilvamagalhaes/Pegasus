package ssh_test

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

const typedPassword = "correct horse"

func testTarget() ssh.Target {
	return ssh.Target{Endpoint: ssh.Endpoint{Address: "test.invalid", Port: 22}, User: "deploy"}
}

func newServer(t *testing.T) *sshtest.LoopbackServer {
	t.Helper()
	server := sshtest.NewLoopbackServer(typedPassword)
	t.Cleanup(server.Close)
	return server
}

func TestDialAcceptsPassword(t *testing.T) {
	for name, promptOnly := range map[string]bool{"password": false, "keyboard-interactive": true} {
		t.Run(name, func(t *testing.T) {
			server := newServer(t)
			server.PromptOnly = promptOnly
			dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{})
			connection, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
			if err != nil {
				t.Fatalf("Dial() error = %v", err)
			}
			_ = connection.Close()
		})
	}
}

func TestDialReportsRejectedPasswordWithoutLeakingIt(t *testing.T) {
	dialer := ssh.NewDialer(newServer(t), ssh.AcceptAnyHostKey{})
	_, err := dialer.Dial(t.Context(), testTarget(), ssh.Password("wrong-secret"))
	if !errors.Is(err, ssh.ErrAuthRejected) {
		t.Fatalf("Dial() error = %v, want ErrAuthRejected", err)
	}
	if strings.Contains(err.Error(), "wrong-secret") {
		t.Errorf("Dial() error contains the password: %v", err)
	}
}

func TestDialShowsHostKeyToVerifier(t *testing.T) {
	server := newServer(t)
	verifier := &sshtest.FakeHostKeyVerifier{}
	connection, err := ssh.NewDialer(server, verifier).Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = connection.Close() }()
	if len(verifier.Keys) != 1 || verifier.Endpoints[0] != testTarget().Endpoint {
		t.Fatalf("verifier saw %v at %v, want one key at %v", verifier.Keys, verifier.Endpoints, testTarget().Endpoint)
	}
	key := verifier.Keys[0]
	if key.Fingerprint != server.Fingerprint() || key.Algorithm != "ssh-ed25519" || len(key.Marshaled) == 0 {
		t.Errorf("verifier saw key %+v, want ssh-ed25519 %s", key, server.Fingerprint())
	}
}

func TestDialStopsWhenVerifierRefuses(t *testing.T) {
	refusal := errors.New("key changed")
	verifier := &sshtest.FakeHostKeyVerifier{Err: refusal}
	_, err := ssh.NewDialer(newServer(t), verifier).Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	if !errors.Is(err, ssh.ErrHostKeyRejected) || !errors.Is(err, refusal) {
		t.Errorf("Dial() error = %v, want ErrHostKeyRejected wrapping %v", err, refusal)
	}
}

// refusingNetwork and silentNetwork are the two ways a host can be absent.
type refusingNetwork struct{}

func (refusingNetwork) DialContext(context.Context, string, string) (net.Conn, error) {
	return nil, errors.New("connection refused")
}

type silentNetwork struct{ remote net.Conn }

func (s *silentNetwork) DialContext(context.Context, string, string) (net.Conn, error) {
	client, remote := net.Pipe()
	s.remote = remote
	return client, nil
}

func TestDialReportsUnreachableHost(t *testing.T) {
	_, err := ssh.NewDialer(refusingNetwork{}, ssh.AcceptAnyHostKey{}).Dial(t.Context(), testTarget(), ssh.Password("x"))
	if !errors.Is(err, ssh.ErrUnreachable) {
		t.Errorf("Dial() error = %v, want ErrUnreachable", err)
	}
}

func TestDialStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	_, err := ssh.NewDialer(&silentNetwork{}, ssh.AcceptAnyHostKey{}).Dial(ctx, testTarget(), ssh.Password("x"))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Dial() error = %v, want context.DeadlineExceeded", err)
	}
}

func TestReachTellsAServerThatAnswersFromOneThatDoesNot(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("address %v is not TCP", listener.Addr())
	}
	dialer := ssh.NewDialer(&net.Dialer{}, ssh.AcceptAnyHostKey{})
	server := ssh.Endpoint{Address: "127.0.0.1", Port: address.Port}
	if err := dialer.Reach(t.Context(), server); err != nil {
		t.Errorf("Reach() error = %v, want nil for a listening server", err)
	}
	_ = listener.Close()
	if err := dialer.Reach(t.Context(), server); !errors.Is(err, ssh.ErrUnreachable) {
		t.Errorf("Reach() error = %v, want ErrUnreachable", err)
	}
}
