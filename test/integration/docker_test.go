//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	engine "github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// standInDocker takes the place of the docker command in the container of the test, which
// has no engine: exec gives a real shell, and everything else finds no engine.
const standInDocker = `cat > /usr/local/bin/docker <<'END'
#!/bin/sh
if [ "$1" = exec ]; then
	test -t 0 && stty size
	PS1='container$ ' exec sh -i
fi
echo 'Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?' >&2
exit 1
END
chmod +x /usr/local/bin/docker`

func overviewCode(t *testing.T, registry *session.Registry, id session.ID) string {
	t.Helper()
	tunnel, err := registry.Tunnel(id)
	check(t, err)
	_, err = engine.ReadOverview(t.Context(), tunnel)
	var failure *engine.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("ReadOverview() error = %v, want a failure with a code", err)
	}
	return failure.FailureCode()
}

func TestDockerIsAskedOverTheSessionAndOpensAShellBesideIt(t *testing.T) {
	server := Start(t.Context(), t)
	observer := sessiontest.NewFakeObserver()
	registry := session.NewRegistry(ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{}), observer)
	t.Cleanup(registry.Sessions().CloseAll)
	login, err := registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target:      server.Target(PasswordUser),
		Credentials: session.TypedPassword{Password: TestPassword},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	check(t, err)
	if code := overviewCode(t, registry, login); code != "docker.not_found" {
		t.Errorf("without docker the code is %q, want docker.not_found", code)
	}
	server.Exec(t.Context(), t, "sh", "-c", standInDocker)
	if code := overviewCode(t, registry, login); code != "docker.not_running" {
		t.Errorf("without an engine the code is %q, want docker.not_running", code)
	}
	command, err := engine.ShellCommand("0123456789ab")
	check(t, err)
	program := session.Program{Kind: "docker-shell", Name: "web"}
	shell, err := registry.OpenProgram(t.Context(), login, program, command, ssh.WindowSize{Columns: 90, Rows: 25})
	check(t, err)
	check(t, registry.Sessions().Write(shell, []byte("echo in-$((20+3))\r")))
	awaitOutput(t, observer, "25 90", "in-23")
	tunnel, err := registry.Tunnel(shell)
	check(t, err)
	answered := make(chan string, 1)
	go func() {
		output, err := tunnel.Exec(t.Context(), "sleep 1; echo stopped")
		answered <- fmt.Sprint(output, err)
	}()
	time.Sleep(300 * time.Millisecond)
	check(t, registry.Sessions().Close(shell))
	// Stopping a container from the tab of its own shell ends that tab before the answer.
	if answer := <-answered; answer != "stopped\n<nil>" {
		t.Errorf("a command outlived by its tab answered %q, want it to go on", answer)
	}
	if code := overviewCode(t, registry, login); code != "docker.not_running" {
		t.Errorf("after the shell closed the code is %q, want the session to go on", code)
	}
}

func awaitOutput(t *testing.T, observer *sessiontest.FakeObserver, wanted ...string) {
	t.Helper()
	err := WaitFor(t.Context(), "the shell of the container", func(context.Context) error {
		for _, text := range wanted {
			if !strings.Contains(observer.Output(), text) {
				return errors.New("no " + text + " in " + observer.Output())
			}
		}
		return nil
	})
	check(t, err)
}
