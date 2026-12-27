//go:build integration

package integration

import (
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const forwardedHost host.ID = "forwarded-host"

type forwarding struct {
	server   *Server
	registry *session.Registry
	runner   *forward.Runner
	saved    forward.Forward
	id       session.ID
}

// startForwarding connects to a server and forwards a free local port to a
// service only the container can reach.
func startForwarding(t *testing.T) forwarding {
	t.Helper()
	server := Start(t.Context(), t)
	remote := server.StartTCPService(t.Context(), t, 7000)
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
	registry := session.NewRegistry(dialer, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	id, err := registry.Open(t.Context(), session.Origin{HostID: forwardedHost, Opener: session.OpenerUser},
		session.OpenRequest{
			Target:      server.Target(PasswordUser),
			Credentials: session.TypedPassword{Password: TestPassword},
			Size:        ssh.WindowSize{Columns: 80, Rows: 24},
		})
	check(t, err)
	runner := forward.NewRunner(&net.ListenConfig{}, forward.OverSessions(registry), func(forward.Status) {})
	t.Cleanup(runner.Close)
	details := forward.Details{Label: "echo", LocalPort: freeLocalPort(t), RemoteHost: remote.Address, RemotePort: remote.Port}
	saved := forward.Forward{ID: "echo", HostID: forwardedHost, Details: details}
	check(t, runner.Start(t.Context(), saved))
	return forwarding{server: server, registry: registry, runner: runner, saved: saved, id: id}
}

func freeLocalPort(t *testing.T) int {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	check(t, err)
	defer func() { _ = listener.Close() }()
	address, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("address %v is not TCP", listener.Addr())
	}
	return address.Port
}

func (f forwarding) dial(t *testing.T) (net.Conn, error) {
	t.Helper()
	network := net.Dialer{Timeout: waitLimit}
	conn, err := network.DialContext(t.Context(), "tcp", "127.0.0.1:"+strconv.Itoa(f.saved.LocalPort))
	if err == nil {
		check(t, conn.SetDeadline(time.Now().Add(waitLimit)))
		t.Cleanup(func() { _ = conn.Close() })
	}
	return conn, err
}

func (f forwarding) ping(t *testing.T) net.Conn {
	t.Helper()
	conn, err := f.dial(t)
	check(t, err)
	_, err = io.WriteString(conn, "ping")
	check(t, err)
	reply := make([]byte, 4)
	_, err = io.ReadFull(conn, reply)
	check(t, err)
	if string(reply) != "ping" {
		t.Fatalf("forwarded service replied %q, want %q", reply, "ping")
	}
	return conn
}

func (f forwarding) expectGone(t *testing.T, open net.Conn) {
	t.Helper()
	check(t, WaitFor(t.Context(), "the forward to stop", func(context.Context) error {
		if statuses := f.runner.Statuses(); len(statuses) != 0 {
			return errors.New("forward still active")
		}
		return nil
	}))
	if _, err := open.Read(make([]byte, 1)); err == nil {
		t.Error("open connection survived the forward")
	}
	if _, err := f.dial(t); err == nil {
		t.Errorf("port %d still accepts connections", f.saved.LocalPort)
	}
}

func TestPortForwardReachesAServiceInTheContainerUntilStopped(t *testing.T) {
	forwarded := startForwarding(t)
	forwarded.ping(t)
	open := forwarded.ping(t)
	forwarded.runner.Stop(forwarded.saved.ID)
	forwarded.expectGone(t, open)
}

// The half close must reach the service and its answer must still come back.
func TestPortForwardPassesOnAHalfClose(t *testing.T) {
	forwarded := startForwarding(t)
	conn := forwarded.ping(t)
	tcp, ok := conn.(*net.TCPConn)
	if !ok {
		t.Fatalf("connection %T is not TCP", conn)
	}
	_, err := io.WriteString(tcp, "last")
	check(t, err)
	check(t, tcp.CloseWrite())
	rest, err := io.ReadAll(tcp)
	check(t, err)
	if string(rest) != "last" {
		t.Errorf("after half close read %q, want %q", rest, "last")
	}
}

func TestPortForwardEndsWhenTheSessionCloses(t *testing.T) {
	forwarded := startForwarding(t)
	open := forwarded.ping(t)
	check(t, forwarded.registry.Sessions().Close(forwarded.id))
	forwarded.expectGone(t, open)
}

func TestPortForwardEndsWhenTheConnectionDrops(t *testing.T) {
	forwarded := startForwarding(t)
	open := forwarded.ping(t)
	forwarded.server.DropConnections(t.Context(), t)
	forwarded.expectGone(t, open)
}

// A paused sshd never answers the channel close, so Stop must not wait for it.
func TestPortForwardStopsWhileTheServerIsSilent(t *testing.T) {
	forwarded := startForwarding(t)
	open := forwarded.ping(t)
	forwarded.server.Pause(t.Context(), t)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		forwarded.runner.Stop(forwarded.saved.ID)
	}()
	select {
	case <-stopped:
	case <-time.After(waitLimit):
		t.Error("Stop() still blocked on a silent server")
	}
	forwarded.expectGone(t, open)
	forwarded.server.Resume(t.Context(), t)
	<-stopped
}
