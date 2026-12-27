package forward

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Registry is the part of session.Registry that says which sessions are live.
//
//	var registry forward.Registry = session.NewRegistry(dialer, observer)
type Registry interface {
	List() []session.Entry
	Tunnel(id session.ID) (session.Tunnel, error)
}

type registrySessions struct {
	registry Registry
}

// OverSessions picks the oldest live session of a host to carry its forwards.
//
//	runner := forward.NewRunner(network, forward.OverSessions(registry), notify)
func OverSessions(registry Registry) Sessions {
	return registrySessions{registry: registry}
}

// TunnelTo implements Sessions.
func (s registrySessions) TunnelTo(hostID host.ID) (Tunnel, error) {
	for _, entry := range s.registry.List() {
		if entry.HostID != hostID || hostID == "" {
			continue
		}
		// One that ended since the list was read leaves the next to try.
		if tunnel, err := s.registry.Tunnel(entry.SessionID); err == nil {
			return tunnel, nil
		}
	}
	return nil, fmt.Errorf("%w: host %q: expected an open session", ErrNoSession, hostID)
}
