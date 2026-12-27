//go:build integration

package integration

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// probeInterval replaces ssh.KeepaliveInterval, so no test waits that long. A
// loaded machine still has probeLimit intervals to get an answer through.
const (
	probeInterval = 500 * time.Millisecond
	probeLimit    = 4
)

// openProbedShell is openShell with a keepalive fast enough to be tested.
func openProbedShell(t *testing.T, server *Server) openedShell {
	t.Helper()
	observer := sessiontest.NewFakeObserver()
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
	sessions := session.NewService(dialer, observer).
		WithKeepalive(ssh.Keepalive{Interval: probeInterval, Limit: probeLimit})
	t.Cleanup(sessions.CloseAll)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	id, err := sessions.Open(ctx, session.OpenRequest{
		Target:      server.Target(PasswordUser),
		Credentials: session.TypedPassword{Password: TestPassword},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return openedShell{sessions: sessions, observer: observer, id: id}
}

func (o openedShell) expectAliveFor(t *testing.T, idle time.Duration) {
	t.Helper()
	select {
	case reason := <-o.observer.Ended:
		t.Fatalf("idle session ended with %q within %s, want it alive", reason, idle)
	case <-time.After(idle):
	}
}

func TestConnectionDropByTheServerIsReportedAsLost(t *testing.T) {
	server := Start(t.Context(), t)
	shell := openProbedShell(t, server)
	server.DropConnections(t.Context(), t)
	shell.expectEnd(t, session.EndConnectionLost)
}

// A frozen server leaves the connection open: only the keepalive can tell.
func TestConnectionDropIsFoundByKeepaliveOnAFrozenServer(t *testing.T) {
	server := Start(t.Context(), t)
	shell := openProbedShell(t, server)
	shell.expectAliveFor(t, 2*probeLimit*probeInterval)
	server.Pause(t.Context(), t)
	defer server.Resume(context.WithoutCancel(t.Context()), t)
	shell.expectEnd(t, session.EndNoReply)
}
