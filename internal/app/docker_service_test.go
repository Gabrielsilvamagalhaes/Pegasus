package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const testContainerID = "dff66859a8aa"

// FakeDockerHost is the server of the session "s". It prints Output, keeps the commands
// and the programs, and fails every call with Err.
type FakeDockerHost struct {
	Output   string
	Err      error
	Commands []string
	Program  session.Program
	Private  []session.ID
	// User is who Docker runs as, and UserErr fails reading and keeping it.
	User    docker.User
	UserErr error
	Unsaved bool
}

func (f *FakeDockerHost) dockerUser(context.Context, session.ID) (docker.User, error) {
	return f.User, f.UserErr
}

func (f *FakeDockerHost) keepDockerUser(_ context.Context, _ session.ID, user docker.User) error {
	if f.UserErr == nil {
		f.User = user
	}
	return f.UserErr
}

func (f *FakeDockerHost) isSaved(session.ID) bool { return !f.Unsaved }

func (f *FakeDockerHost) dockerServer(id session.ID) (docker.Server, error) {
	if id != "s" {
		return nil, session.ErrUnknownSession
	}
	return f, nil
}

func (f *FakeDockerHost) Exec(_ context.Context, command string) (string, error) {
	f.Commands = append(f.Commands, command)
	return f.Output, f.Err
}

func (f *FakeDockerHost) OpenProgram(
	_ context.Context, _ session.ID, program session.Program, command string, _ ssh.WindowSize,
) (session.ID, error) {
	f.Commands, f.Program = append(f.Commands, command), program
	return "p", f.Err
}

func (f *FakeDockerHost) KeepPrivacy(id session.ID) { f.Private = append(f.Private, id) }

func expectDockerCode(t *testing.T, err error, want ErrorCode) {
	t.Helper()
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != want {
		t.Errorf("error = %v, want code %q", err, want)
	}
}

func dockerReads(service *DockerService, id session.ID) []error {
	ctx := context.Background()
	_, overview := service.DockerOverview(ctx, id)
	_, images := service.DockerImages(ctx, id)
	_, usage := service.DockerUsage(ctx, id)
	_, volumes := service.DockerVolumes(ctx, id)
	_, networks := service.DockerNetworks(ctx, id)
	_, swarm := service.DockerSwarm(ctx, id)
	return []error{overview, images, usage, volumes, networks, swarm}
}

func TestDockerServiceReadsAndChanges(t *testing.T) {
	host := &FakeDockerHost{Output: "29.1\npegasus-exit:0\n2.32\npegasus-exit:0\npegasus-exit:0\n"}
	service := NewDockerService(host, host, host)
	if overview, err := service.DockerOverview(t.Context(), "s"); err != nil || overview.Engine != "29.1" {
		t.Errorf("DockerOverview() = %+v, %v; want engine 29.1", overview, err)
	}
	host.Output = "pegasus-exit:0\n"
	if err := service.ChangeContainers(t.Context(), "s", docker.Stop, []string{testContainerID}); err != nil {
		t.Errorf("ChangeContainers() error = %v", err)
	}
	if last := host.Commands[len(host.Commands)-1]; !strings.Contains(last, "docker stop "+testContainerID) {
		t.Errorf("ran %q, want docker stop", last)
	}
}

func TestDockerServiceRemovesImages(t *testing.T) {
	host := &FakeDockerHost{Output: "pegasus-exit:0\n"}
	service := NewDockerService(host, host, host)
	image := docker.ImageName{ID: "sha256:" + strings.Repeat("a", 64), Repository: "redis", Tag: "7"}
	if err := service.RemoveDockerImages(t.Context(), "s", []docker.ImageName{image}); err != nil {
		t.Errorf("RemoveDockerImages() error = %v", err)
	}
	if len(host.Commands) != 1 || !strings.Contains(host.Commands[0], "docker rmi") {
		t.Errorf("ran %q, want docker rmi", host.Commands)
	}
	expectDockerCode(t, service.RemoveDockerImages(t.Context(), "s", nil), "docker.invalid_image")
	expectDockerCode(t, service.RemoveDockerImages(t.Context(), "gone", nil), codeDockerSessionEnded)
}

func TestDockerServiceRemovesVolumes(t *testing.T) {
	host := &FakeDockerHost{Output: "pegasus-exit:0\n"}
	service := NewDockerService(host, host, host)
	if err := service.RemoveDockerVolumes(t.Context(), "s", []string{"old"}); err != nil {
		t.Errorf("RemoveDockerVolumes() error = %v", err)
	}
	if len(host.Commands) != 1 || !strings.Contains(host.Commands[0], "docker volume rm old") {
		t.Errorf("ran %q, want docker volume rm old", host.Commands)
	}
	expectDockerCode(t, service.RemoveDockerVolumes(t.Context(), "s", nil), "docker.invalid_volume")
	expectDockerCode(t, service.RemoveDockerVolumes(t.Context(), "gone", nil), codeDockerSessionEnded)
}

func TestDockerServiceCodesEveryFailure(t *testing.T) {
	host := &FakeDockerHost{Output: strings.Repeat("sh: docker: not found\npegasus-exit:127\n", 3)}
	service := NewDockerService(host, host, host)
	_, err := service.DockerOverview(t.Context(), "s")
	expectDockerCode(t, err, "docker.not_found")
	for _, err := range dockerReads(service, "gone") {
		expectDockerCode(t, err, codeDockerSessionEnded)
	}
	host.Err = errors.New("no channel")
	for _, err := range dockerReads(service, "s") {
		expectDockerCode(t, err, codeDockerUnknown)
	}
	expectDockerCode(t, service.ChangeContainers(t.Context(), "gone", docker.Stop, nil), codeDockerSessionEnded)
	_, err = service.OpenContainerShell(t.Context(), "s", testContainerID, "web", TerminalSize{})
	expectDockerCode(t, err, codeDockerUnknown)
	_, err = service.FollowContainerLogs(t.Context(), "s", "web", "web", TerminalSize{})
	expectDockerCode(t, err, "docker.invalid_id")
	if len(host.Private) != 0 {
		t.Errorf("kept %q private, want nothing", host.Private)
	}
}

func TestContainerProgramsOpenPrivate(t *testing.T) {
	host := &FakeDockerHost{}
	service := NewDockerService(host, host, host)
	opened, err := service.OpenContainerShell(t.Context(), "s", testContainerID, "web", TerminalSize{Columns: 80, Rows: 24})
	if err != nil || opened != "p" || host.Program != (session.Program{Kind: "docker-shell", Name: "web"}) {
		t.Errorf("OpenContainerShell() = %q, %v with %+v; want the shell of web", opened, err, host.Program)
	}
	if _, err := service.FollowContainerLogs(t.Context(), "s", testContainerID, "web", TerminalSize{}); err != nil {
		t.Errorf("FollowContainerLogs() error = %v", err)
	}
	if host.Program.Kind != dockerLogsProgram || len(host.Private) != 2 {
		t.Errorf("program = %+v, private = %q; want logs, and both private", host.Program, host.Private)
	}
}
