package session

import (
	"context"
	"log/slog"
	"net"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// HostTunnels opens SSH connections to saved hosts that carry TCP and have no shell. They
// are no sessions: they show in no list, and no agent can get one.
//
//	tunnel, err := session.NewHostTunnels(hosts, dialer, keys).Open(ctx, saved.ID)
type HostTunnels struct {
	hosts     SavedHosts
	dialer    SSHDialer
	sources   HostSources
	keepalive ssh.Keepalive
}

// NewHostTunnels returns the HostTunnels that log in as HostSessions does.
//
//	tunnels := session.NewHostTunnels(hosts, dialer, session.NewHostPasswords(secrets, prompter))
func NewHostTunnels(hosts SavedHosts, dialer SSHDialer, sources HostSources) *HostTunnels {
	return &HostTunnels{hosts: hosts, dialer: dialer, sources: sources}
}

// HostTunnel is one SSH connection of HostTunnels. Its owner closes it.
//
//	defer tunnel.Close()
type HostTunnel struct {
	connection ssh.Connection
	stop       context.CancelFunc
	watching   sync.WaitGroup
	ended      chan struct{}
}

// Open logs in to a saved host with its saved credential, and asks the user when there is
// none. ctx covers only the login.
//
//	tunnel, err := tunnels.Open(ctx, saved.ID)
func (h *HostTunnels) Open(ctx context.Context, id host.ID) (*HostTunnel, error) {
	saved, err := findHost(ctx, h.hosts, id)
	if err != nil {
		return nil, err
	}
	source := h.sources.SourceOf(saved, OpenerUser)
	connection, err := logIn(ctx, h.dialer, targetOf(saved), source)
	if err != nil {
		return nil, err
	}
	source.Accepted(ctx)
	watched, stop := context.WithCancel(context.Background())
	tunnel := &HostTunnel{connection: connection, stop: stop, ended: make(chan struct{})}
	tunnel.watching.Go(func() { tunnel.watch(watched, h.keepalive) })
	return tunnel, nil
}

func (t *HostTunnel) watch(ctx context.Context, keepalive ssh.Keepalive) {
	defer close(t.ended)
	err := keepalive.Watch(ctx, t.connection, func() {})
	if ctx.Err() == nil {
		slog.Warn("host_tunnel_lost", "error", err.Error())
	}
	_ = t.connection.Close()
}

// DialTCP opens a connection to remote, as seen from the server.
//
//	conn, err := tunnel.DialTCP(ctx, ssh.Endpoint{Address: "127.0.0.1", Port: 3306})
func (t *HostTunnel) DialTCP(ctx context.Context, remote ssh.Endpoint) (net.Conn, error) {
	return t.connection.DialTCP(ctx, remote)
}

// Ended is closed once the connection is over, however it ended.
//
//	<-tunnel.Ended()
func (t *HostTunnel) Ended() <-chan struct{} { return t.ended }

// Close ends the connection with all that it carries.
//
//	tunnel.Close()
func (t *HostTunnel) Close() {
	t.stop()
	t.watching.Wait()
}
