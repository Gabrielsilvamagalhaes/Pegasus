package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"slices"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serverports"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Failure codes of this service, translated under errors in locales/en/serverports.json.
// The others come from package serverports.
const (
	codePortsSessionEnded ErrorCode = "serverports.session_ended"
	codePortsUnknown      ErrorCode = "serverports.unknown"
)

const (
	// serverPortsChanged carries nothing: the open ports are to be read again.
	serverPortsChanged = "serverports:changed"

	portsReadLimit = 15 * time.Second
	portOpenLimit  = 20 * time.Second
	// containerNamesLimit is short: the names are worth no long wait.
	containerNamesLimit = 5 * time.Second
)

// portServers finds the server of a session.
type portServers interface {
	entry(id session.ID) (session.Entry, error)
	dockerServer(id session.ID) (docker.Server, error)
	dockerUser(ctx context.Context, id session.ID) (docker.User, error)
}

// ServerPortsService shows the user the ports of a server and opens them on this computer,
// over the connection of a live session. It has no MCP counterpart: no agent reaches it.
//
//	service := NewServerPortsService(sessionServers{registry, hosts}, ports)
type ServerPortsService struct {
	servers portServers
	ports   *serverports.OpenPorts
}

// NewServerPortsService returns the service.
//
//	application.NewService(NewServerPortsService(servers, ports))
func NewServerPortsService(servers portServers, ports *serverports.OpenPorts) *ServerPortsService {
	return &ServerPortsService{servers: servers, ports: ports}
}

// composeServerPorts builds the service over the sessions of the registry.
func composeServerPorts(servers sessionServers, emit func(string, ...any) bool) *ServerPortsService {
	notify := func() { emit(serverPortsChanged) }
	sessions := serverports.OverSessions(servers.registry)
	return NewServerPortsService(servers, serverports.NewOpenPorts(&net.ListenConfig{}, sessions, notify))
}

// ServerPorts reads the ports that listen on the server of a session, without the one of
// its SSH server. Those of a container have its name.
//
//	listeners, err := service.ServerPorts(ctx, id)
func (s *ServerPortsService) ServerPorts(ctx context.Context, id session.ID) ([]serverports.Listener, error) {
	ctx, cancel := context.WithTimeout(ctx, portsReadLimit)
	defer cancel()
	entry, err := s.servers.entry(id)
	if err != nil {
		return nil, codeError(err, portsFailureCode)
	}
	server, err := s.servers.dockerServer(id)
	if err != nil {
		return nil, codeError(err, portsFailureCode)
	}
	published := make(chan []serverports.Listener, 1)
	go func() { published <- s.containerPorts(ctx, id, server) }()
	listeners, err := serverports.ReadListeners(ctx, server)
	ofContainers := <-published
	if err != nil {
		return nil, codeError(err, portsFailureCode)
	}
	return slices.DeleteFunc(serverports.Named(listeners, ofContainers), func(one serverports.Listener) bool {
		return one.Port == entry.Port || one.Name == "sshd"
	}), nil
}

// containerPorts is empty for a server without Docker, or whose Docker does not answer.
func (s *ServerPortsService) containerPorts(
	ctx context.Context, id session.ID, server docker.Server,
) []serverports.Listener {
	ctx, cancel := context.WithTimeout(ctx, containerNamesLimit)
	defer cancel()
	user, err := s.servers.dockerUser(ctx, id)
	if err != nil {
		return nil
	}
	overview, err := docker.ReadOverview(ctx, docker.As(server, user))
	if err != nil {
		slog.Debug("container_ports_unread", "error", err.Error())
		return nil
	}
	ports := []serverports.Listener{}
	for _, container := range overview.Containers {
		for _, port := range container.Published {
			ports = append(ports, serverports.Listener{Port: port.Port, Address: port.Address, Name: container.Name})
		}
	}
	return ports
}

// OpenServerPort opens a port of the server on this computer, once it answers.
//
//	opened, err := service.OpenServerPort(ctx, id, serverports.Listener{Port: 3000})
func (s *ServerPortsService) OpenServerPort(
	ctx context.Context, id session.ID, wanted serverports.Listener,
) (serverports.Opened, error) {
	ctx, cancel := context.WithTimeout(ctx, portOpenLimit)
	defer cancel()
	entry, err := s.servers.entry(id)
	if err != nil {
		return serverports.Opened{}, codeError(err, portsFailureCode)
	}
	opened, err := s.ports.Open(ctx, serverports.ServerOf(entry), wanted)
	if err != nil {
		return serverports.Opened{}, codeError(err, portsFailureCode)
	}
	return opened, nil
}

// CloseServerPort closes an open port. Closing a closed one does nothing.
//
//	service.CloseServerPort(opened.ID)
func (s *ServerPortsService) CloseServerPort(id serverports.ID) { s.ports.Close(id) }

// OpenServerPorts returns what is open of the server of a session, which is nothing once
// the session ended.
//
//	opened := service.OpenServerPorts(id)
func (s *ServerPortsService) OpenServerPorts(id session.ID) []serverports.Opened {
	entry, err := s.servers.entry(id)
	if err != nil {
		return []serverports.Opened{}
	}
	return s.ports.On(serverports.ServerOf(entry))
}

// ServiceShutdown closes every port when the application quits. Wails calls it.
//
//	err := service.ServiceShutdown()
func (s *ServerPortsService) ServiceShutdown() error {
	s.ports.CloseAll()
	return nil
}

// portsFailureCode covers what carries no code of its own.
func portsFailureCode(err error) ErrorCode {
	if errors.Is(err, session.ErrUnknownSession) || errors.Is(err, ssh.ErrConnectionLost) {
		return codePortsSessionEnded
	}
	return codePortsUnknown
}
