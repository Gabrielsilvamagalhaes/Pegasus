package app

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func TestDockerRunsAsTheChosenUser(t *testing.T) {
	server := &FakeDockerHost{Output: "ops\npegasus-exit:0\n"}
	service := NewDockerService(server, server, server)
	user, err := service.DockerOtherUser(t.Context(), "s")
	if err != nil || user != "ops" {
		t.Fatalf("DockerOtherUser() = %q, %v; want ops", user, err)
	}
	if err := service.UseDockerUser(t.Context(), "s", user); err != nil {
		t.Fatalf("UseDockerUser() error = %v", err)
	}
	server.Output = "29.1\npegasus-exit:0\n2.32\npegasus-exit:0\npegasus-exit:0\n"
	if overview, err := service.DockerOverview(t.Context(), "s"); err != nil || overview.User != "ops" {
		t.Errorf("DockerOverview() = %+v, %v; want it as ops", overview, err)
	}
	if _, err := service.OpenContainerShell(t.Context(), "s", testContainerID, "web", TerminalSize{}); err != nil {
		t.Errorf("OpenContainerShell() error = %v", err)
	}
	for _, command := range server.Commands[1:] {
		if !strings.Contains(command, "sudo -n -H -u ops ") {
			t.Errorf("ran %q, want it as ops", command)
		}
	}
	if err := service.UseDockerUser(t.Context(), "s", ""); err != nil || server.User != "" {
		t.Errorf("UseDockerUser() of nobody = %v, keeps %q; want none", err, server.User)
	}
}

func TestDockerUserFailures(t *testing.T) {
	server := &FakeDockerHost{Unsaved: true, Output: "ops\npegasus-exit:0\n"}
	service := NewDockerService(server, server, server)
	if user, err := service.DockerOtherUser(t.Context(), "s"); user != "" || err != nil {
		t.Errorf("DockerOtherUser() without a saved host = %q, %v; want none", user, err)
	}
	server.Unsaved = false
	_, err := service.DockerOtherUser(t.Context(), "gone")
	expectDockerCode(t, err, codeDockerSessionEnded)
	expectDockerCode(t, service.UseDockerUser(t.Context(), "s", "ops; reboot"), "docker.invalid_user")
	server.UserErr = errors.New("the disk is full")
	expectDockerCode(t, service.UseDockerUser(t.Context(), "s", "ops"), codeDockerUnknown)
	_, err = service.OpenContainerShell(t.Context(), "s", testContainerID, "web", TerminalSize{})
	expectDockerCode(t, err, codeDockerUnknown)
	for _, err := range dockerReads(service, "s") {
		expectDockerCode(t, err, codeDockerUnknown)
	}
	server.UserErr, server.Err = nil, errors.New("no channel")
	_, err = service.DockerOtherUser(t.Context(), "s")
	expectDockerCode(t, err, codeDockerUnknown)
}

func openSessionOf(t *testing.T, registry *session.Registry, saved host.Host) session.ID {
	t.Helper()
	id, err := registry.Open(t.Context(), session.Origin{HostID: saved.ID, Opener: session.OpenerUser}, session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: saved.Address, Port: saved.Port}, User: saved.User},
		Credentials: session.TypedPassword{Password: "x"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return id
}

func TestSessionServersKeepTheUserOfASavedHost(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	hosts := host.NewRepository(database)
	saved, err := hosts.Create(t.Context(), host.Details{Name: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}
	registry := session.NewRegistry(&sshtest.FakeSSHDialer{Connection: connection}, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	servers, id := sessionServers{registry, hosts}, openSessionOf(t, registry, saved)
	if err := servers.keepDockerUser(t.Context(), id, "ops"); err != nil {
		t.Fatalf("keepDockerUser() error = %v", err)
	}
	if user, err := servers.dockerUser(t.Context(), id); user != docker.User("ops") || err != nil || !servers.isSaved(id) {
		t.Errorf("dockerUser() = %q, %v; want ops of a saved host", user, err)
	}
	if _, err := servers.dockerUser(t.Context(), "gone"); !errors.Is(err, session.ErrUnknownSession) || servers.isSaved("gone") {
		t.Errorf("dockerUser() of an ended session error = %v, want ErrUnknownSession", err)
	}
	if err := servers.keepDockerUser(t.Context(), "gone", "ops"); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("keepDockerUser() of an ended session error = %v, want ErrUnknownSession", err)
	}
}
