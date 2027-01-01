package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// codeLastConnectionsStorage is translated under errors in locales/en/hostcards.json.
const codeLastConnectionsStorage ErrorCode = "hostcards.storage"

// lastConnectionsChanged is the event about a connection that the user just opened.
const lastConnectionsChanged = "lastconnections:changed"

// lastConnections is the part of host.Repository this service uses.
type lastConnections interface {
	LastConnections(ctx context.Context) ([]host.LastConnection, error)
}

// LastConnectionService tells the frontend when the user last connected to each host.
//
//	service := NewLastConnectionService(repository, diary.Close)
type LastConnectionService struct {
	connections lastConnections
	// close ends what notes the connections.
	close func()
}

// NewLastConnectionService returns the service over connections. It calls closeDiary with
// the application.
//
//	application.NewService(NewLastConnectionService(deps.hosts, diary.Close))
func NewLastConnectionService(connections lastConnections, closeDiary func()) *LastConnectionService {
	return &LastConnectionService{connections: connections, close: closeDiary}
}

func composeLastConnections(
	registry *session.Registry, hosts *host.Repository, emit func(string, ...any) bool,
) *LastConnectionService {
	diary := session.NewConnectionDiary(registry, hosts, func() { emit(lastConnectionsChanged) })
	return NewLastConnectionService(hosts, diary.Close)
}

// ServiceShutdown is called by Wails when the application ends.
//
//	err := service.ServiceShutdown()
func (l *LastConnectionService) ServiceShutdown() error {
	l.close()
	return nil
}

// ListLastConnections returns one for every host the user connected to.
//
//	listed, err := service.ListLastConnections(ctx)
func (l *LastConnectionService) ListLastConnections(ctx context.Context) ([]host.LastConnection, error) {
	listed, err := l.connections.LastConnections(ctx)
	if err != nil {
		return nil, codeError(err, func(error) ErrorCode { return codeLastConnectionsStorage })
	}
	return listed, nil
}
