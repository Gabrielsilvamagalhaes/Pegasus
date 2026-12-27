package transfer

import (
	"context"
	"fmt"
	"io"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// RemoteFiles are the files of a server, until closed.
//
//	remote, err := remotes.Open(ctx, id)
//	defer remote.Close()
type RemoteFiles interface {
	Files
	io.Closer
}

// SessionRemotes reaches the server of a live session over its own connection.
// It checks no ownership: find the session with session.AgentSessions first.
//
//	remotes := transfer.NewSessionRemotes(registry)
type SessionRemotes struct {
	registry *session.Registry
}

// NewSessionRemotes returns the remotes of the sessions in registry.
//
//	remotes := transfer.NewSessionRemotes(registry)
func NewSessionRemotes(registry *session.Registry) SessionRemotes {
	return SessionRemotes{registry: registry}
}

// Open starts SFTP on the connection of the session.
//
//	remote, err := remotes.Open(ctx, found.ID)
func (r SessionRemotes) Open(ctx context.Context, id session.ID) (RemoteFiles, error) {
	tunnel, err := r.registry.Tunnel(id)
	if err != nil {
		return nil, err
	}
	stream, err := tunnel.OpenSubsystem(ctx, "sftp")
	if err != nil {
		return nil, fmt.Errorf("open SFTP in session %q: %w", id, err)
	}
	remote, err := NewSFTP(ctx, stream)
	if err != nil {
		return nil, err
	}
	return remote, nil
}
