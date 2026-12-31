package transfer

import (
	"context"
	"io"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// RemoteFiles are the files of a server, until closed.
//
//	remote, err := remotes.Open(ctx, id)
//	defer remote.Close()
type RemoteFiles interface {
	FolderFiles
	io.Closer
}

// SessionRemotes reaches the server of a live session over its own connection.
// It checks no ownership: find the session with session.AgentSessions first.
//
//	remotes := transfer.NewSessionRemotes(registry)
type SessionRemotes struct {
	channels sftpchannel.Sessions
}

// NewSessionRemotes returns the remotes of the sessions in registry.
//
//	remotes := transfer.NewSessionRemotes(registry)
func NewSessionRemotes(registry *session.Registry) SessionRemotes {
	return SessionRemotes{channels: sftpchannel.NewSessions(registry)}
}

// Open starts SFTP on the connection of the session.
//
//	remote, err := remotes.Open(ctx, found.ID)
func (r SessionRemotes) Open(ctx context.Context, id session.ID) (RemoteFiles, error) {
	client, err := r.channels.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	return NewSFTP(ctx, client), nil
}
