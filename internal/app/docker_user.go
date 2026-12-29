package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// dockerUserStore is the part of host.Repository that keeps who Docker runs as.
type dockerUserStore interface {
	DockerUser(ctx context.Context, id host.ID, login ssh.Target) (string, error)
	SetDockerUser(ctx context.Context, id host.ID, login ssh.Target, user string) error
}

// sessionServers reaches the server over the connection of a live session.
type sessionServers struct {
	registry *session.Registry
	users    dockerUserStore
}

func (s sessionServers) dockerServer(id session.ID) (docker.Server, error) {
	return s.registry.Tunnel(id)
}

func (s sessionServers) dockerUser(ctx context.Context, id session.ID) (docker.User, error) {
	entry, err := s.entry(id)
	if err != nil || entry.HostID == "" {
		return "", err
	}
	user, err := s.users.DockerUser(ctx, entry.HostID, loginOf(entry))
	return docker.User(user), err
}

func (s sessionServers) keepDockerUser(ctx context.Context, id session.ID, user docker.User) error {
	entry, err := s.entry(id)
	if err != nil {
		return err
	}
	return s.users.SetDockerUser(ctx, entry.HostID, loginOf(entry), string(user))
}

func (s sessionServers) isSaved(id session.ID) bool {
	entry, err := s.entry(id)
	return err == nil && entry.HostID != ""
}

func (s sessionServers) entry(id session.ID) (session.Entry, error) {
	for _, entry := range s.registry.List() {
		if entry.SessionID == id {
			return entry, nil
		}
	}
	return session.Entry{}, fmt.Errorf("%w: %q: expected the ID of an open session", session.ErrUnknownSession, id)
}

func loginOf(entry session.Entry) ssh.Target {
	return ssh.Target{Endpoint: ssh.Endpoint{Address: entry.Address, Port: entry.Port}, User: entry.User}
}

// DockerOtherUser finds an account that may use Docker and that sudo lets the logged in
// user act as. It is empty for none, and for a session of no saved host.
//
//	user, err := service.DockerOtherUser(ctx, id)
func (d *DockerService) DockerOtherUser(ctx context.Context, id session.ID) (docker.User, error) {
	if !d.servers.isSaved(id) {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(ctx, dockerReadLimit)
	defer cancel()
	server, err := d.servers.dockerServer(id)
	if err != nil {
		return "", codeError(err, dockerFailureCode)
	}
	user, err := docker.OtherUser(ctx, server)
	if err != nil {
		return "", codeError(err, dockerFailureCode)
	}
	return user, nil
}

// UseDockerUser makes every Docker command on the host of the session run as user from now
// on, until its login changes. An empty user goes back to the one that is logged in.
//
//	err := service.UseDockerUser(ctx, id, "ops")
func (d *DockerService) UseDockerUser(ctx context.Context, id session.ID, user docker.User) error {
	if user != "" {
		if err := user.Validate(); err != nil {
			return codeError(err, dockerFailureCode)
		}
	}
	err := d.servers.keepDockerUser(ctx, id, user)
	slog.Info("docker_user_changed", "session_id", id, "is_other", user != "", "ok", err == nil)
	if err != nil {
		return codeError(err, dockerFailureCode)
	}
	return nil
}

// server is the one of the session, as the user that Docker runs as there.
func (d *DockerService) server(ctx context.Context, id session.ID) (docker.Server, error) {
	server, err := d.servers.dockerServer(id)
	if err != nil {
		return nil, err
	}
	user, err := d.servers.dockerUser(ctx, id)
	if err != nil {
		return nil, err
	}
	return docker.As(server, user), nil
}

func (d *DockerService) commandFor(ctx context.Context, id session.ID, command string) (string, error) {
	user, err := d.servers.dockerUser(ctx, id)
	if err != nil {
		return "", err
	}
	return docker.CommandAs(user, command)
}
