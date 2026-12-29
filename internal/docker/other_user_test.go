package docker_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
)

// FakeSudoServer runs the questions in the shell of this computer, with its own sudo,
// getent, id and docker. Its sudo lets the logged in user, deploy, act as Allowed alone.
type FakeSudoServer struct {
	Allowed string
	folder  string
}

const (
	fakeSudo = `#!/bin/sh
allowed=%q
is_list=
while [ $# -gt 0 ]; do
	case $1 in
		-u) user=$2; shift ;;
		-l) is_list=1 ;;
		-*) ;;
		*) break ;;
	esac
	shift
done
[ "$user" = "$allowed" ] || { echo 'sudo: a password is required' >&2; exit 1; }
[ -n "$is_list" ] || FAKE_USER=$user exec "$@"
`
	fakeID = `#!/bin/sh
echo "${FAKE_USER:-deploy}"
`
	fakeGetent = `#!/bin/sh
echo 'docker:x:987:deploy,ana,ops'
`
	fakeDocker = `#!/bin/sh
[ "$FAKE_USER" = ops ] || { echo 'permission denied while trying to connect to the docker API at unix:///var/run/docker.sock' >&2; exit 1; }
echo "$1 as $FAKE_USER"
`
)

func newFakeSudoServer(t *testing.T, allowed string) *FakeSudoServer {
	t.Helper()
	server := &FakeSudoServer{Allowed: allowed, folder: t.TempDir()}
	programs := map[string]string{"sudo": fmt.Sprintf(fakeSudo, allowed), "id": fakeID, "getent": fakeGetent, "docker": fakeDocker}
	for name, script := range programs {
		if err := os.WriteFile(filepath.Join(server.folder, name), []byte(script), 0o700); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
	}
	return server
}

func (f *FakeSudoServer) Exec(ctx context.Context, command string) (string, error) {
	shell := exec.CommandContext(ctx, "sh", "-c", command)
	shell.Env = []string{"PATH=" + f.folder + ":/usr/bin:/bin"}
	output, err := shell.Output()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		err = nil
	}
	return string(output), err
}

func TestOtherUserIsOneThatSudoAllows(t *testing.T) {
	for allowed, want := range map[string]docker.User{"ops": "ops", "ana": "ana", "root": "root", "nobody": "", "deploy": ""} {
		user, err := docker.OtherUser(t.Context(), newFakeSudoServer(t, allowed))
		if err != nil || user != want {
			t.Errorf("OtherUser() with sudo for %s = %q, %v; want %q", allowed, user, err, want)
		}
	}
	user, err := docker.OtherUser(t.Context(), serverThatSays("ops; reboot"))
	if err != nil || user != "" {
		t.Errorf("OtherUser() of a strange name = %q, %v; want none", user, err)
	}
	lost := errors.New("connection lost")
	if _, err := docker.OtherUser(t.Context(), &FakeDockerServer{Err: lost}); !errors.Is(err, lost) {
		t.Errorf("OtherUser() error = %v, want the one of the connection", err)
	}
}

func actKind(t *testing.T, server docker.Server) docker.FailureKind {
	t.Helper()
	err := docker.Act(t.Context(), server, docker.Start, []string{webID})
	var failure *docker.Failure
	if err != nil && !errors.As(err, &failure) {
		t.Fatalf("Act() error = %v, want a *Failure", err)
	}
	if failure == nil {
		return ""
	}
	return failure.Kind
}

func TestDockerRunsAsAnotherUser(t *testing.T) {
	server := newFakeSudoServer(t, "ops")
	for user, want := range map[docker.User]docker.FailureKind{
		"": docker.NoPermission, "ops": "", "ana": docker.UserRefused, "ops; reboot": docker.InvalidUser, "-i": docker.InvalidUser,
	} {
		if got := actKind(t, docker.As(server, user)); got != want {
			t.Errorf("Act() as %q failed with %q, want %q", user, got, want)
		}
	}
	lost := errors.New("connection lost")
	_, err := docker.ReadOverview(t.Context(), docker.As(&FakeDockerServer{Err: lost}, "ops"))
	if !errors.Is(err, lost) {
		t.Errorf("ReadOverview() error = %v, want the one of the connection", err)
	}
}

func TestCommandAs(t *testing.T) {
	logs, err := docker.LogsCommand(webID)
	if err != nil {
		t.Fatalf("LogsCommand() error = %v", err)
	}
	if same, err := docker.CommandAs("", logs); err != nil || same != logs {
		t.Errorf("CommandAs() of nobody = %q, %v; want it unchanged", same, err)
	}
	command, err := docker.CommandAs("ops", logs)
	if err != nil {
		t.Fatalf("CommandAs() error = %v", err)
	}
	output, err := newFakeSudoServer(t, "ops").Exec(t.Context(), command)
	if err != nil || strings.TrimSpace(output) != "logs as ops" {
		t.Errorf("%q printed %q, %v; want the logs as ops", command, output, err)
	}
	if _, err := docker.CommandAs("$(reboot)", logs); err == nil {
		t.Error("CommandAs() of a strange name error = nil, want an error")
	}
}
