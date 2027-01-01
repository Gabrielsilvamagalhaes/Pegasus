package session

import (
	"context"
	"fmt"
	"net"
	"net/netip"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Tunnel reaches TCP services through the SSH connection of one live session.
//
//	tunnel, err := registry.Tunnel(entry.SessionID)
type Tunnel struct {
	id         ID
	connection ssh.Connection
	ended      <-chan struct{}
}

// SessionID is the session the tunnel goes through.
//
//	carrier := tunnel.SessionID()
func (t Tunnel) SessionID() ID { return t.id }

// DialTCP opens a connection to remote, as seen from the server.
//
//	conn, err := tunnel.DialTCP(ctx, ssh.Endpoint{Address: "127.0.0.1", Port: 5432})
func (t Tunnel) DialTCP(ctx context.Context, remote ssh.Endpoint) (net.Conn, error) {
	return t.connection.DialTCP(ctx, remote)
}

// RemoteAddress is the IP address the session reached its server at, or the zero Addr.
//
//	country := ipcountry.Lookup(tunnel.RemoteAddress())
func (t Tunnel) RemoteAddress() netip.Addr { return t.connection.RemoteAddress() }

// Ended is closed when the session ends, however it ends.
//
//	<-tunnel.Ended()
func (t Tunnel) Ended() <-chan struct{} { return t.ended }

// Tunnel returns the way through a live session. It fails with
// ErrUnknownSession when the session has ended.
//
//	tunnel, err := registry.Tunnel(id)
func (r *Registry) Tunnel(id ID) (Tunnel, error) {
	live, err := r.sessions.find(id)
	if err != nil {
		return Tunnel{}, err
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	ended, running := r.ends[id]
	if !running {
		return Tunnel{}, fmt.Errorf("%w: %q: expected the ID of an open session", ErrUnknownSession, id)
	}
	return Tunnel{id: id, connection: live.connection, ended: ended}, nil
}

// announceEnd closes the channel every Tunnel of the session watches.
func (r *Registry) announceEnd(id ID) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if ended, running := r.ends[id]; running {
		close(ended)
		delete(r.ends, id)
	}
}
