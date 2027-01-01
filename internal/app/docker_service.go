package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Failure codes of this service, translated under errors in locales/en/docker.json. The
// others come from package docker.
const (
	codeDockerSessionEnded ErrorCode = "docker.session_ended"
	codeDockerUnknown      ErrorCode = "docker.unknown"
)

// The programs that open in a tab of their own.
const (
	dockerShellProgram session.ProgramKind = "docker-shell"
	dockerLogsProgram  session.ProgramKind = "docker-logs"
)

const (
	dockerReadLimit = 30 * time.Second
	// dockerActionLimit is far above the 10 seconds a container gets to stop.
	dockerActionLimit = 5 * time.Minute
)

// dockerServers finds the server of a session, and the user that Docker runs as there.
type dockerServers interface {
	dockerServer(id session.ID) (docker.Server, error)
	// dockerUser is empty for the user that is logged in.
	dockerUser(ctx context.Context, id session.ID) (docker.User, error)
	keepDockerUser(ctx context.Context, id session.ID, user docker.User) error
	// isSaved tells whether there is a host to keep a user for.
	isSaved(id session.ID) bool
}

// programOpener is the part of session.Registry that opens programs in tabs.
type programOpener interface {
	OpenProgram(ctx context.Context, beside session.ID, program session.Program, command string, size ssh.WindowSize) (session.ID, error)
}

// privacyKeeper is the part of session.AgentSessions that keeps a tab from every agent.
type privacyKeeper interface {
	KeepPrivacy(id session.ID)
}

// DockerService is the user's access to the Docker engine of a server, over the
// connection of a live session. It has no MCP counterpart: no agent reaches it.
//
//	service := NewDockerService(sessionServers{registry, hosts}, registry, agentSessions)
type DockerService struct {
	servers  dockerServers
	programs programOpener
	privacy  privacyKeeper
}

// NewDockerService returns the service.
//
//	application.NewService(NewDockerService(servers, deps.registry, deps.agentSessions))
func NewDockerService(servers dockerServers, programs programOpener, privacy privacyKeeper) *DockerService {
	return &DockerService{servers: servers, programs: programs, privacy: privacy}
}

// DockerOverview reads the versions and the containers.
//
//	overview, err := service.DockerOverview(ctx, id)
func (d *DockerService) DockerOverview(ctx context.Context, id session.ID) (docker.Overview, error) {
	overview, err := readDocker(ctx, d, id, docker.ReadOverview)
	if err != nil {
		return docker.Overview{}, err
	}
	overview.User, err = d.servers.dockerUser(ctx, id)
	if err != nil {
		return docker.Overview{}, codeError(err, dockerFailureCode)
	}
	return overview, nil
}

// DockerImages reads the images.
//
//	images, err := service.DockerImages(ctx, id)
func (d *DockerService) DockerImages(ctx context.Context, id session.ID) (docker.Images, error) {
	return readDocker(ctx, d, id, docker.ReadImages)
}

// DockerUsage measures the CPU and the memory of the running containers, which takes Docker
// about 2 seconds.
//
//	usage, err := service.DockerUsage(ctx, id)
func (d *DockerService) DockerUsage(ctx context.Context, id session.ID) (docker.Usage, error) {
	return readDocker(ctx, d, id, docker.ReadUsage)
}

// DockerVolumes reads the volumes.
//
//	volumes, err := service.DockerVolumes(ctx, id)
func (d *DockerService) DockerVolumes(ctx context.Context, id session.ID) ([]docker.Volume, error) {
	return readDocker(ctx, d, id, docker.ReadVolumes)
}

// DockerNetworks reads the networks.
//
//	networks, err := service.DockerNetworks(ctx, id)
func (d *DockerService) DockerNetworks(ctx context.Context, id session.ID) ([]docker.Network, error) {
	return readDocker(ctx, d, id, docker.ReadNetworks)
}

// DockerSwarm reads the nodes and the services of the swarm.
//
//	swarm, err := service.DockerSwarm(ctx, id)
func (d *DockerService) DockerSwarm(ctx context.Context, id session.ID) (docker.Swarm, error) {
	return readDocker(ctx, d, id, docker.ReadSwarm)
}

// ChangeContainers starts, stops, restarts or removes containers, and returns once
// Docker did it.
//
//	err := service.ChangeContainers(ctx, id, docker.Stop, []string{container.ID})
func (d *DockerService) ChangeContainers(
	ctx context.Context, id session.ID, action docker.Action, containers []string,
) error {
	ctx, cancel := context.WithTimeout(ctx, dockerActionLimit)
	defer cancel()
	server, err := d.server(ctx, id)
	if err == nil {
		err = docker.Act(ctx, server, action, containers)
	}
	slog.Info("docker_containers_changed",
		"session_id", id, "action", action, "containers", len(containers), "ok", err == nil)
	if err != nil {
		return codeError(err, dockerFailureCode)
	}
	return nil
}

// RemoveDockerImages removes images, and returns once Docker did it. It forces nothing.
//
//	err := service.RemoveDockerImages(ctx, id, []docker.ImageName{{ID: image.ID, Repository: "redis", Tag: "7"}})
func (d *DockerService) RemoveDockerImages(ctx context.Context, id session.ID, images []docker.ImageName) error {
	ctx, cancel := context.WithTimeout(ctx, dockerActionLimit)
	defer cancel()
	server, err := d.server(ctx, id)
	if err == nil {
		err = docker.RemoveImages(ctx, server, images)
	}
	slog.Info("docker_images_removed", "session_id", id, "images", len(images), "ok", err == nil)
	if err != nil {
		return codeError(err, dockerFailureCode)
	}
	return nil
}

// RemoveDockerVolumes removes volumes with their files, and returns once Docker did it. It
// forces nothing.
//
//	err := service.RemoveDockerVolumes(ctx, id, []string{volume.Name})
func (d *DockerService) RemoveDockerVolumes(ctx context.Context, id session.ID, names []string) error {
	ctx, cancel := context.WithTimeout(ctx, dockerActionLimit)
	defer cancel()
	server, err := d.server(ctx, id)
	if err == nil {
		err = docker.RemoveVolumes(ctx, server, names)
	}
	slog.Info("docker_volumes_removed", "session_id", id, "volumes", len(names), "ok", err == nil)
	if err != nil {
		return codeError(err, dockerFailureCode)
	}
	return nil
}

// OpenContainerShell opens a shell of a container in a tab of its own, which no agent can
// use until the user says so. name is the title of the tab.
//
//	opened, err := service.OpenContainerShell(ctx, id, container.ID, "web-api", size)
func (d *DockerService) OpenContainerShell(
	ctx context.Context, id session.ID, container, name string, size TerminalSize,
) (session.ID, error) {
	command, err := docker.ShellCommand(container)
	return d.openProgram(ctx, id, dockerProgram{dockerShellProgram, name, command, err}, size)
}

// FollowContainerLogs is OpenContainerShell for the logs of a container.
//
//	opened, err := service.FollowContainerLogs(ctx, id, container.ID, "web-api", size)
func (d *DockerService) FollowContainerLogs(
	ctx context.Context, id session.ID, container, name string, size TerminalSize,
) (session.ID, error) {
	command, err := docker.LogsCommand(container)
	return d.openProgram(ctx, id, dockerProgram{dockerLogsProgram, name, command, err}, size)
}

// dockerProgram is a command for a tab, or why there is none.
type dockerProgram struct {
	kind    session.ProgramKind
	name    string
	command string
	err     error
}

func (d *DockerService) openProgram(
	ctx context.Context, beside session.ID, wanted dockerProgram, size TerminalSize,
) (session.ID, error) {
	if wanted.err != nil {
		return "", codeError(wanted.err, dockerFailureCode)
	}
	ctx, cancel := context.WithTimeout(ctx, dockerReadLimit)
	defer cancel()
	command, err := d.commandFor(ctx, beside, wanted.command)
	if err != nil {
		return "", codeError(err, dockerFailureCode)
	}
	program := session.Program{Kind: wanted.kind, Name: wanted.name}
	opened, err := d.programs.OpenProgram(ctx, beside, program, command, ssh.WindowSize(size))
	if err != nil {
		return "", codeError(err, dockerFailureCode)
	}
	d.privacy.KeepPrivacy(opened)
	return opened, nil
}

func readDocker[T any](
	ctx context.Context, service *DockerService, id session.ID,
	read func(context.Context, docker.Server) (T, error),
) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, dockerReadLimit)
	defer cancel()
	var nothing T
	server, err := service.server(ctx, id)
	if err != nil {
		return nothing, codeError(err, dockerFailureCode)
	}
	found, err := read(ctx, server)
	if err != nil {
		return nothing, codeError(err, dockerFailureCode)
	}
	return found, nil
}

// dockerFailureCode covers what carries no code of its own.
func dockerFailureCode(err error) ErrorCode {
	if errors.Is(err, session.ErrUnknownSession) || errors.Is(err, ssh.ErrConnectionLost) {
		return codeDockerSessionEnded
	}
	return codeDockerUnknown
}
