package session_test

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func TestTunnelDialsThroughTheSessionAndHearsItsEnd(t *testing.T) {
	address := netip.MustParseAddr("203.0.113.7")
	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell(), Address: address}
	registry := session.NewRegistry(&sshtest.FakeSSHDialer{Connection: connection}, sessiontest.NewFakeObserver())
	defer registry.Sessions().CloseAll()
	id, err := registry.Open(context.Background(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "web", Port: 22}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "x"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	tunnel, err := registry.Tunnel(id)
	if err != nil {
		t.Fatalf("Tunnel() error = %v", err)
	}
	if got := tunnel.RemoteAddress(); got != address {
		t.Errorf("RemoteAddress() = %v, want %v", got, address)
	}
	conn, err := tunnel.DialTCP(context.Background(), ssh.Endpoint{Address: "db", Port: 5432})
	if err != nil {
		t.Fatalf("DialTCP() error = %v", err)
	}
	_ = conn.Close()
	connection.Shell.Exit()
	select {
	case <-tunnel.Ended():
	case <-time.After(5 * time.Second):
		t.Fatal("Ended() still open after the shell exited")
	}
	if _, err := registry.Tunnel(id); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Tunnel() of an ended session error = %v, want ErrUnknownSession", err)
	}
}
