package serverports

import (
	"context"
	"fmt"
	"net"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Server is one account on a server. Tabs of the same one share its open ports.
//
//	server := serverports.ServerOf(entry)
type Server struct {
	Address string
	Port    int
	User    string
}

// ServerOf returns the server of a session.
//
//	server := serverports.ServerOf(entry)
func ServerOf(entry session.Entry) Server {
	return Server{Address: entry.Address, Port: entry.Port, User: entry.User}
}

// Sessions finds a live session to a server. It fails when there is none.
//
//	tunnel, err := sessions.TunnelTo(server)
type Sessions interface {
	TunnelTo(server Server) (forward.Tunnel, error)
}

type registrySessions struct{ registry forward.Registry }

// OverSessions finds the oldest live session to a server.
//
//	ports := serverports.NewOpenPorts(network, serverports.OverSessions(registry), notify)
func OverSessions(registry forward.Registry) Sessions { return registrySessions{registry} }

// TunnelTo implements Sessions.
func (r registrySessions) TunnelTo(server Server) (forward.Tunnel, error) {
	for _, entry := range r.registry.List() {
		if ServerOf(entry) != server {
			continue
		}
		// One that ended since the list was read leaves the next to try.
		if tunnel, err := r.registry.Tunnel(entry.SessionID); err == nil {
			return tunnel, nil
		}
	}
	return nil, fmt.Errorf("no open session to %s@%s:%d", server.User, server.Address, server.Port)
}

// way goes through whichever session to the server is open, so that closing one tab ends
// no port while another tab is there.
type way struct {
	sessions Sessions
	server   Server
	ended    chan struct{}
}

func newWay(sessions Sessions, server Server) *way {
	return &way{sessions: sessions, server: server, ended: make(chan struct{})}
}

// DialTCP implements forward.Tunnel.
func (w *way) DialTCP(ctx context.Context, remote ssh.Endpoint) (net.Conn, error) {
	tunnel, err := w.sessions.TunnelTo(w.server)
	if err != nil {
		return nil, err
	}
	return tunnel.DialTCP(ctx, remote)
}

// SessionID implements forward.Tunnel. It is empty: no session in particular carries the port.
func (w *way) SessionID() session.ID { return "" }

// Ended implements forward.Tunnel. It is closed when the last session ended.
func (w *way) Ended() <-chan struct{} { return w.ended }

// follow returns when ctx does or the last session ended.
func (w *way) follow(ctx context.Context) {
	defer close(w.ended)
	for {
		tunnel, err := w.sessions.TunnelTo(w.server)
		if err != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-tunnel.Ended():
		}
	}
}
