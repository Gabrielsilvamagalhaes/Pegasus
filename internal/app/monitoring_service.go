package app

import (
	"context"
	"errors"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/monitoring"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/region"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Failure codes of this service, translated under errors in locales/en/monitoring.json.
// The others come from package monitoring.
const (
	codeMonitoringSessionEnded ErrorCode = "monitoring.session_ended"
	codeMonitoringUnknown      ErrorCode = "monitoring.unknown"
)

const monitoringReadLimit = 15 * time.Second

// monitoredServers finds the server of a session.
type monitoredServers interface {
	// monitoredServer returns what both monitoring.Read and region.Read ask.
	monitoredServer(id session.ID) (region.Server, error)
}

func (s sessionServers) monitoredServer(id session.ID) (region.Server, error) {
	return s.registry.Tunnel(id)
}

// MonitoringService shows the user what a server has and uses, over the connection of a
// live session. It has no MCP counterpart: no agent reaches it.
//
//	service := NewMonitoringService(sessionServers{registry, hosts})
type MonitoringService struct{ servers monitoredServers }

// NewMonitoringService returns the service.
//
//	application.NewService(NewMonitoringService(sessionServers{deps.registry, deps.hosts}))
func NewMonitoringService(servers monitoredServers) *MonitoringService {
	return &MonitoringService{servers: servers}
}

// ReadServer looks at the server of a session once.
//
//	reading, err := service.ReadServer(ctx, id)
func (m *MonitoringService) ReadServer(ctx context.Context, id session.ID) (monitoring.Reading, error) {
	ctx, cancel := context.WithTimeout(ctx, monitoringReadLimit)
	defer cancel()
	server, err := m.servers.monitoredServer(id)
	if err != nil {
		return monitoring.Reading{}, codeError(err, monitoringFailureCode)
	}
	reading, err := monitoring.Read(ctx, server)
	if err != nil {
		return monitoring.Reading{}, codeError(err, monitoringFailureCode)
	}
	return reading, nil
}

// ReadRegion finds where the server of a session is hosted. It does not change, so one
// call for each session is enough.
//
//	found, err := service.ReadRegion(ctx, id)
func (m *MonitoringService) ReadRegion(ctx context.Context, id session.ID) (region.Region, error) {
	ctx, cancel := context.WithTimeout(ctx, monitoringReadLimit)
	defer cancel()
	server, err := m.servers.monitoredServer(id)
	if err != nil {
		return region.Region{}, codeError(err, monitoringFailureCode)
	}
	found, err := region.Read(ctx, server)
	if err != nil {
		return region.Region{}, codeError(err, monitoringFailureCode)
	}
	return found, nil
}

// monitoringFailureCode covers what carries no code of its own.
func monitoringFailureCode(err error) ErrorCode {
	if errors.Is(err, session.ErrUnknownSession) || errors.Is(err, ssh.ErrConnectionLost) {
		return codeMonitoringSessionEnded
	}
	return codeMonitoringUnknown
}
