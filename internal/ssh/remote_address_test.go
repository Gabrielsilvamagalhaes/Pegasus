package ssh_test

import (
	"context"
	"net"
	"net/netip"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// addressedConn is a connection that says it reached Remote.
type addressedConn struct {
	net.Conn
	Remote net.Addr
}

func (c addressedConn) RemoteAddr() net.Addr { return c.Remote }

// FakeAddressedNetwork dials Server and says that it reached Remote.
type FakeAddressedNetwork struct {
	Server *sshtest.LoopbackServer
	Remote net.Addr
}

func (f FakeAddressedNetwork) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	conn, err := f.Server.DialContext(ctx, network, address)
	return addressedConn{conn, f.Remote}, err
}

func TestRemoteAddressIsTheOneThatWasReached(t *testing.T) {
	cases := map[netip.Addr]net.Addr{
		netip.MustParseAddr("203.0.113.7"): &net.TCPAddr{IP: net.ParseIP("203.0.113.7"), Port: 22},
		{}:                                 &net.UnixAddr{Name: "socket"},
	}
	for want, remote := range cases {
		dialer := ssh.NewDialer(FakeAddressedNetwork{newServer(t), remote}, ssh.AcceptAnyHostKey{})
		connection, err := dialer.Dial(t.Context(), testTarget(), ssh.Password(typedPassword))
		if err != nil {
			t.Fatalf("Dial() error = %v", err)
		}
		if got := connection.RemoteAddress(); got != want {
			t.Errorf("RemoteAddress() = %v, want %v", got, want)
		}
		_ = connection.Close()
	}
}
