package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// startRelay runs the relay between a fake application and a fake agent.
func startRelay(t *testing.T) (app net.Conn, agent net.Conn, ended <-chan error) {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	listener, err := agentsocket.Listen(context.Background(), socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	agent, stdio := net.Pipe()
	t.Cleanup(func() { _, _ = agent.Close(), stdio.Close() })
	result := make(chan error, 1)
	go func() { result <- relay(context.Background(), socket, stdio, stdio) }()
	app, err = listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	return app, agent, result
}

func assertCarries(t *testing.T, from, to net.Conn, line string) {
	t.Helper()
	go func() { _, _ = io.WriteString(from, line) }()
	_ = to.SetReadDeadline(time.Now().Add(10 * time.Second))
	if got, err := bufio.NewReader(to).ReadString('\n'); got != line {
		t.Errorf("received %q, %v; want %q", got, err, line)
	}
}

func assertEnds(t *testing.T, ended <-chan error) {
	t.Helper()
	select {
	case err := <-ended:
		if err != nil {
			t.Errorf("relay() error = %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("relay() did not return within 10s")
	}
}

func TestRelayCopiesBytesItDoesNotUnderstand(t *testing.T) {
	app, agent, _ := startRelay(t)
	assertCarries(t, agent, app, "not json \x00\xff\n")
	assertCarries(t, app, agent, "neither \xfe is this\n")
}

func TestRelayEndsWhenTheApplicationCloses(t *testing.T) {
	app, _, ended := startRelay(t)
	_ = app.Close()
	assertEnds(t, ended)
}

func TestRelayEndsWhenTheAgentCloses(t *testing.T) {
	app, agent, ended := startRelay(t)
	_ = agent.Close()
	assertEnds(t, ended)
	_ = app.SetReadDeadline(time.Now().Add(10 * time.Second))
	if _, err := app.Read(make([]byte, 1)); err != io.EOF { //nolint:errorlint // Read returns it bare
		t.Errorf("application read error = %v, want EOF", err)
	}
}

const sentWithoutApp = `{"jsonrpc":"2.0","id":0,"method":"server/discover","params":{}}
{"jsonrpc":"2.0","id":"two","method":"initialize","params":{}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":3,"result":{}}
`

const refusalsWithoutApp = `{"jsonrpc":"2.0","id":0,"error":{"code":-32000,"message":"Pegasus is not running"}}
{"jsonrpc":"2.0","id":"two","error":{"code":-32000,"message":"Pegasus is not running"}}
`

func TestWithoutTheApplicationEveryRequestIsRefused(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	var stdout strings.Builder
	if err := relay(context.Background(), socket, strings.NewReader(sentWithoutApp), &stdout); err != nil {
		t.Errorf("relay() error = %v", err)
	}
	if stdout.String() != refusalsWithoutApp {
		t.Errorf("stdout = %q, want %q", stdout.String(), refusalsWithoutApp)
	}
}

func TestAnUnsafeSocketIsNotReportedAsNotRunning(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "open")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout strings.Builder
	_ = relay(context.Background(), filepath.Join(directory, "mcp.sock"), strings.NewReader(sentWithoutApp), &stdout)
	if got := stdout.String(); !strings.Contains(got, "cannot be reached") || strings.Contains(got, directory) {
		t.Errorf("stdout = %q, want a refusal that does not name the path", got)
	}
}

// The relay used to die on these, which lost the requests that followed.
func TestMalformedMessagesDoNotEndTheRefusals(t *testing.T) {
	const sent = `[{"jsonrpc":"2.0","id":1,"method":"initialize"}]
{"jsonrpc":"2.0","id":2,"method":5}
garbage
{"jsonrpc":"2.0","id":3,"method":"initialize"}
`
	const reason = `,"error":{"code":-32000,"message":"Pegasus is not running"}}`
	const want = `[{"jsonrpc":"2.0","id":1` + reason + "]\n" + `{"jsonrpc":"2.0","id":2` + reason + "\n" +
		`{"jsonrpc":"2.0","id":3` + reason + "\n"
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	var stdout strings.Builder
	err := relay(context.Background(), socket, strings.NewReader(sent), &stdout)
	if err != nil || stdout.String() != want {
		t.Errorf("stdout = %q, %v; want %q", stdout.String(), err, want)
	}
}

func TestTheRelayConnectsWhereItIsTold(t *testing.T) {
	if got := socketOf([]string{"/run/user/7/pegasus/agent-2.sock"}); got != "/run/user/7/pegasus/agent-2.sock" {
		t.Errorf("socketOf() = %q, want the argument", got)
	}
	if got := socketOf(nil); got != agentsocket.DefaultPath() {
		t.Errorf("socketOf() = %q, want the socket of all agents", got)
	}
}
