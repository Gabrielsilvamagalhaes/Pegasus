package ssh_test

import (
	"context"
	"errors"
	"io"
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

func TestACommandThatIsTalkedToStreamsItsOutput(t *testing.T) {
	stream, err := connect(t, newServer(t)).OpenCommand(t.Context(), "id -u")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.Close() }()
	if output, err := io.ReadAll(stream); err != nil || string(output) != "ran id -u" {
		t.Errorf("the output = %q, %v; want what the server printed", output, err)
	}
}

func TestExecInputGivesTheCommandItsInputAndTheEndOfIt(t *testing.T) {
	connection := connect(t, newServer(t))
	if output, err := connection.ExecInput(t.Context(), "repeat", "typed\n"); err != nil || output != "ran repeattyped\n" {
		t.Errorf("ExecInput() = %q, %v, want the input back", output, err)
	}
	if output, err := connection.ExecInput(t.Context(), "ignore", "typed\n"); err != nil || output != "ran ignore" {
		t.Errorf("ExecInput() of a command that reads nothing = %q, %v, want its output", output, err)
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

// Issue #22: sshd confirms a closed channel only once the command ended, and nothing
// may wait for that.
func TestExecReturnsWithItsContextWhileTheCommandStillRuns(t *testing.T) {
	server := newServer(t)
	server.Stall = sshtest.StallExit
	connection := connect(t, server)
	ctx, cancel := context.WithCancel(t.Context())
	go func() { <-server.Held; cancel() }()
	if err := within(t, func() error { _, err := connection.Exec(ctx, "hang"); return err }); !errors.Is(err, context.Canceled) {
		t.Errorf("Exec() error = %v, want context.Canceled", err)
	}
	server.EndCommands()
	_ = within(t, func() error { ssh.AwaitCommands(connection); return nil })
	expectKill(t, server)
	if err := connection.Probe(); err != nil {
		t.Errorf("Probe() error = %v, want an open connection", err)
	}
}

// The connection is what ends a read that the server never does.
func TestTheEndOfTheConnectionEndsWhatExecLeft(t *testing.T) {
	for _, stall := range []sshtest.StallPoint{sshtest.StallChannel, sshtest.StallShell, sshtest.StallExit} {
		t.Run(string(stall), func(t *testing.T) {
			server := newServer(t)
			server.Stall = stall
			connection := connect(t, server)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
			defer cancel()
			if err := within(t, func() error { _, err := connection.Exec(ctx, "hang"); return err }); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Exec() error = %v, want context.DeadlineExceeded", err)
			}
			_ = within(t, connection.Close)
			_ = within(t, func() error { ssh.AwaitCommands(connection); return nil })
			if _, err := connection.Exec(t.Context(), "late"); !errors.Is(err, ssh.ErrConnectionLost) {
				t.Errorf("Exec() after Close() error = %v, want ErrConnectionLost", err)
			}
		})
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
