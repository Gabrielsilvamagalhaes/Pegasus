package ssh_test

import (
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

const (
	shortTimeout = 100 * time.Millisecond
	// plenty is a timeout that a passing test never reaches.
	plenty = 10 * time.Second
)

// within fails the test instead of hanging when call never returns.
func within(t *testing.T, call func() error) error {
	t.Helper()
	returned := make(chan error, 1)
	go func() { returned <- call() }()
	select {
	case err := <-returned:
		return err
	case <-time.After(plenty / 2):
		t.Fatal("the call is still blocked on a stuck server")
		return nil
	}
}

// expectKill waits for the signal: the server closes the channel of a command before it
// has told of the signal, so the client can be done first (pull request #100).
func expectKill(t *testing.T, server *sshtest.LoopbackServer) {
	t.Helper()
	_ = within(t, func() error {
		if got := <-server.Signals; got != "KILL" {
			t.Errorf("the command got the signal %q, want it killed", got)
		}
		return nil
	})
}

func TestOpenShellGivesUpOnStuckServer(t *testing.T) {
	for _, stall := range []sshtest.StallPoint{sshtest.StallChannel, sshtest.StallShell} {
		t.Run(string(stall), func(t *testing.T) {
			server := newServer(t)
			server.Stall = stall
			dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{}).WithTimeouts(plenty, shortTimeout)
			connection, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
			if err != nil {
				t.Fatalf("Dial() error = %v", err)
			}
			err = within(t, func() error {
				_, err := connection.OpenShell(t.Context(), ssh.WindowSize{Columns: 80, Rows: 24})
				return err
			})
			if !errors.Is(err, ssh.ErrShellTimeout) {
				t.Errorf("OpenShell() error = %v, want ErrShellTimeout", err)
			}
		})
	}
}

func TestShellOutlivesTheTimeouts(t *testing.T) {
	dialer := ssh.NewDialer(newServer(t), ssh.AcceptAnyHostKey{}).WithTimeouts(shortTimeout, shortTimeout)
	connection, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = connection.Close() }()
	shell, err := connection.OpenShell(t.Context(), ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatalf("OpenShell() error = %v", err)
	}
	time.Sleep(2 * shortTimeout)
	typeInto(t, shell, "alive")
	echoed := make([]byte, 5)
	if _, err := io.ReadFull(shell, echoed); err != nil || string(echoed) != "alive" {
		t.Errorf("Read() after the timeouts = %q, %v, want %q", echoed, err, "alive")
	}
}

func TestHandshakeTimeoutIsPausedWhileVerifying(t *testing.T) {
	verifier := &sshtest.FakeHostKeyVerifier{Delay: 3 * shortTimeout}
	dialer := ssh.NewDialer(newServer(t), verifier).WithTimeouts(shortTimeout, plenty)
	connection, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	if err != nil {
		t.Fatalf("Dial() with a verifier slower than the handshake timeout: error = %v", err)
	}
	_ = connection.Close()
}

func TestHandshakeTimeoutResumesAfterVerifying(t *testing.T) {
	server := newServer(t)
	server.Stall = sshtest.StallAuthentication
	dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{}).WithTimeouts(shortTimeout, plenty)
	err := within(t, func() error {
		_, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
		return err
	})
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("Dial() error = %v, want os.ErrDeadlineExceeded", err)
	}
	if errors.Is(err, ssh.ErrAuthRejected) {
		t.Errorf("Dial() error = %v, which blames a correct password", err)
	}
}
