package session

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeTunnelHosts lists one host, and is the source of its credentials.
type FakeTunnelHosts struct{ accepted int }

func (f *FakeTunnelHosts) List(context.Context) ([]host.Host, error) {
	return []host.Host{{ID: "h1", Details: host.Details{Name: "db", Address: "203.0.113.7", Port: 22, User: "me"}}}, nil
}

func (f *FakeTunnelHosts) SourceOf(host.Host, Opener) HostSource { return f }

func (f *FakeTunnelHosts) Credential(context.Context, CredentialRequest) (ssh.Credential, error) {
	return ssh.Password("typed"), nil
}

func (f *FakeTunnelHosts) Accepted(context.Context) { f.accepted++ }

func TestAHostTunnelCarriesTCPUntilItIsClosed(t *testing.T) {
	hosts := &FakeTunnelHosts{}
	dialer := &sshtest.FakeSSHDialer{Failures: []error{ssh.ErrAuthRejected}, Connection: &sshtest.FakeConnection{}}
	tunnel, err := NewHostTunnels(hosts, dialer, hosts).Open(t.Context(), "h1")
	if err != nil || hosts.accepted != 1 || len(dialer.Credentials) != 2 {
		t.Fatalf("Open() error = %v after %d credentials, %d accepted", err, len(dialer.Credentials), hosts.accepted)
	}
	conn, err := tunnel.DialTCP(t.Context(), ssh.Endpoint{Address: "127.0.0.1", Port: 3306})
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	select {
	case <-tunnel.Ended():
		t.Error("the tunnel ended before Close")
	default:
	}
	tunnel.Close()
	<-tunnel.Ended()
}

// FakeDeadConnection fails its probes, as a connection that was cut does.
type FakeDeadConnection struct{ sshtest.FakeConnection }

func (*FakeDeadConnection) Probe() error { return ssh.ErrConnectionLost }

func TestAHostTunnelEndsWithItsConnection(t *testing.T) {
	hosts, clock := &FakeTunnelHosts{}, sshtest.NewFakeClock()
	tunnels := NewHostTunnels(hosts, &sshtest.FakeSSHDialer{Connection: &FakeDeadConnection{}}, hosts)
	tunnels.keepalive = ssh.Keepalive{Clock: clock}
	tunnel, err := tunnels.Open(t.Context(), "h1")
	if err != nil {
		t.Fatal(err)
	}
	clock.Advance()
	<-tunnel.Ended()
	tunnel.Close()
}

func TestAHostTunnelNeedsASavedHost(t *testing.T) {
	hosts := &FakeTunnelHosts{}
	_, err := NewHostTunnels(hosts, &sshtest.FakeSSHDialer{}, hosts).Open(t.Context(), "gone")
	if !errors.Is(err, host.ErrNotFound) {
		t.Errorf("Open() error = %v, want ErrNotFound", err)
	}
}
