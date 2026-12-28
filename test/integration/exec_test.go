//go:build integration

package integration

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Issue #22: sshd closes the channel of a command only when that ended, and Exec waited
// for it.
func TestExecReturnsInTimeFromACommandThatGoesOn(t *testing.T) {
	server := Start(t.Context(), t)
	connection, err := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{}).
		Dial(t.Context(), server.Target(PasswordUser), TestPassword)
	check(t, err)
	defer func() { _ = connection.Close() }()
	for _, command := range []string{"sleep 600", "sleep 600; echo late", "trap '' TERM HUP; sleep 600; sleep 600"} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		started := time.Now()
		_, err := connection.Exec(ctx, command)
		cancel()
		if took := time.Since(started); !errors.Is(err, context.DeadlineExceeded) || took > waitLimit/2 {
			t.Errorf("%q: Exec() error = %v after %s, want context.DeadlineExceeded after a second", command, err, took)
		}
	}
	check(t, WaitFor(t.Context(), "the commands to be killed", func(ctx context.Context) error {
		if left := server.Exec(ctx, t, "sh", "-c", "pgrep sleep || true"); left != "" {
			return errors.New("still running: " + left)
		}
		return nil
	}))
	if output, err := connection.Exec(t.Context(), "echo next"); output != "next\n" || err != nil {
		t.Errorf("Exec() = %q, %v; want the connection to go on", output, err)
	}
}
