package ssh_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func connect(t *testing.T, server *sshtest.LoopbackServer) ssh.Connection {
	t.Helper()
	connection, err := ssh.NewDialer(server, ssh.AcceptAnyHostKey{}).
		Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return connection
}

func TestExecReturnsTheOutputOfTheCommand(t *testing.T) {
	output, err := connect(t, newServer(t)).Exec(t.Context(), `echo "$SHELL"`)
	if err != nil || output != `ran echo "$SHELL"` {
		t.Errorf("Exec() = %q, %v, want what the server printed", output, err)
	}
}

// A server that closes the channel under a command, or a connection that drops, also
// ends the output. That must not pass for a command that printed nothing: it
// would decide the login shell (issue #22, f82).
func TestExecFailsWhenTheCommandDidNotEndByItself(t *testing.T) {
	output, err := connect(t, newServer(t)).Exec(t.Context(), "cut off")
	if output != "" || !errors.Is(err, ssh.ErrConnectionLost) {
		t.Errorf("Exec() = %q, %v; want ErrConnectionLost and no output", output, err)
	}
}

func TestExecGivesUpWithItsContextAndKeepsTheConnection(t *testing.T) {
	server := newServer(t)
	server.Stall = sshtest.StallShell
	connection := connect(t, server)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, err := connection.Exec(ctx, "hang"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Exec() error = %v, want context.DeadlineExceeded", err)
	}
	if err := connection.Probe(); err != nil {
		t.Errorf("Probe() after a command that hung error = %v, want an open connection", err)
	}
}
