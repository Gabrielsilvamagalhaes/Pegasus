package forward_test

import (
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward/forwardtest"
)

const waitLimit = 5 * time.Second

type recorder struct {
	mutex    sync.Mutex
	statuses []forward.Status
}

func (r *recorder) notify(status forward.Status) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.statuses = append(r.statuses, status)
}

func (r *recorder) last() forward.Status {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if len(r.statuses) == 0 {
		return forward.Status{}
	}
	return r.statuses[len(r.statuses)-1]
}

func (r *recorder) await(t *testing.T, state forward.State, code string) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for r.last().State != state || r.last().Code != code {
		if time.Now().After(deadline) {
			t.Fatalf("status = %+v, want %s %q", r.last(), state, code)
		}
		time.Sleep(time.Millisecond)
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	address, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("address %v is not TCP", listener.Addr())
	}
	return address.Port
}

func saved(t *testing.T) forward.Forward {
	t.Helper()
	details := forward.Details{Label: "db", LocalPort: freePort(t), RemoteHost: "db", RemotePort: 5432}
	return forward.Forward{ID: "f1", HostID: "h1", Details: details}
}

func started(t *testing.T, tunnel *forwardtest.FakeTunnel) (*forward.Runner, *recorder, forward.Forward) {
	t.Helper()
	heard, one := &recorder{}, saved(t)
	runner := forward.NewRunner(&net.ListenConfig{}, &forwardtest.FakeSessions{Tunnel: tunnel}, heard.notify)
	t.Cleanup(runner.Close)
	if err := runner.Start(t.Context(), one); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	return runner, heard, one
}

func dial(t *testing.T, port int) (net.Conn, error) {
	t.Helper()
	conn, err := (&net.Dialer{Timeout: waitLimit}).DialContext(t.Context(), "tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err == nil {
		_ = conn.SetDeadline(time.Now().Add(waitLimit))
		t.Cleanup(func() { _ = conn.Close() })
	}
	return conn, err
}

func echo(t *testing.T, port int) net.Conn {
	t.Helper()
	conn, err := dial(t, port)
	if err != nil {
		t.Fatalf("dial the forward: %v", err)
	}
	if _, err := io.WriteString(conn, "ping"); err != nil {
		t.Fatal(err)
	}
	reply := make([]byte, 4)
	if _, err := io.ReadFull(conn, reply); err != nil || string(reply) != "ping" {
		t.Fatalf("reply = %q, %v; want ping", reply, err)
	}
	return conn
}

func expectClosed(t *testing.T, conn net.Conn, port int) {
	t.Helper()
	if _, err := conn.Read(make([]byte, 1)); err == nil {
		t.Error("open connection survived the forward")
	}
	if _, err := dial(t, port); err == nil {
		t.Errorf("port %d still accepts connections", port)
	}
}

func TestStopClosesTheListenerAndTheOpenConnections(t *testing.T) {
	runner, heard, one := started(t, forwardtest.NewFakeTunnel())
	conn := echo(t, one.LocalPort)
	if err := runner.Start(t.Context(), one); err != nil || len(runner.Statuses()) != 1 {
		t.Errorf("second Start() = %v, statuses %+v", err, runner.Statuses())
	}
	runner.Stop(one.ID)
	expectClosed(t, conn, one.LocalPort)
	heard.await(t, forward.StateStopped, "")
	if got := runner.Statuses(); len(got) != 0 {
		t.Errorf("Statuses() = %+v, want none", got)
	}
}

func TestForwardEndsWithItsSession(t *testing.T) {
	tunnel := forwardtest.NewFakeTunnel()
	_, heard, one := started(t, tunnel)
	conn := echo(t, one.LocalPort)
	tunnel.End()
	heard.await(t, forward.StateStopped, "")
	expectClosed(t, conn, one.LocalPort)
}

func TestCloseStopsEverythingAndRefusesNewForwards(t *testing.T) {
	runner, _, one := started(t, forwardtest.NewFakeTunnel())
	conn := echo(t, one.LocalPort)
	runner.Close()
	expectClosed(t, conn, one.LocalPort)
	if err := runner.Start(t.Context(), one); !errors.Is(err, forward.ErrClosed) {
		t.Errorf("Start() after Close() = %v, want ErrClosed", err)
	}
}

func TestAPortInUseNamesThePort(t *testing.T) {
	_, _, one := started(t, forwardtest.NewFakeTunnel())
	heard := &recorder{}
	sessions := &forwardtest.FakeSessions{Tunnel: forwardtest.NewFakeTunnel()}
	other := forward.NewRunner(&net.ListenConfig{}, sessions, heard.notify)
	err := other.Start(t.Context(), one)
	var failure *forward.Failure
	if !errors.As(err, &failure) || !errors.Is(err, forward.ErrPortInUse) {
		t.Fatalf("Start() error = %v, want ErrPortInUse", err)
	}
	port := strconv.Itoa(one.LocalPort)
	if failure.FailureCode() != "forward.port_in_use" || failure.FailureParams()["port"] != port {
		t.Errorf("failure = %s %v, want port %s", failure.FailureCode(), failure.FailureParams(), port)
	}
	heard.await(t, forward.StateFailed, "forward.port_in_use")
	other.Stop(one.ID)
	heard.await(t, forward.StateStopped, "")
}

func TestStartNeedsASession(t *testing.T) {
	heard := &recorder{}
	runner := forward.NewRunner(&net.ListenConfig{}, &forwardtest.FakeSessions{}, heard.notify)
	if err := runner.Start(context.Background(), saved(t)); !errors.Is(err, forward.ErrNoSession) {
		t.Errorf("Start() error = %v, want ErrNoSession", err)
	}
	heard.await(t, forward.StateFailed, "forward.no_session")
}

func TestAnUnreachableServiceShowsWhileTheForwardStaysActive(t *testing.T) {
	tunnel := forwardtest.NewFakeTunnel()
	tunnel.Err = errors.New("connection refused")
	_, heard, one := started(t, tunnel)
	conn, err := dial(t, one.LocalPort)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Read(make([]byte, 1)); err == nil {
		t.Error("connection stayed open without a remote service")
	}
	heard.await(t, forward.StateActive, "forward.remote_unreachable")
	if got := heard.last().Params["target"]; got != "db:5432" {
		t.Errorf("target = %q, want db:5432", got)
	}
}

func TestStartThroughNeedsNoSessions(t *testing.T) {
	heard, one, tunnel := &recorder{}, saved(t), forwardtest.NewFakeTunnel()
	runner := forward.NewRunner(&net.ListenConfig{}, nil, heard.notify)
	t.Cleanup(runner.Close)
	if err := runner.StartThrough(t.Context(), one, tunnel); err != nil {
		t.Fatalf("StartThrough() error = %v", err)
	}
	echo(t, one.LocalPort)
	tunnel.End()
	heard.await(t, forward.StateStopped, "")
}
