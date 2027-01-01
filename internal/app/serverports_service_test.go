package app

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serverports"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakePortServer is the server of the session "s", on SSH port 2222. It answers a question
// about Docker with Docker, and any other with Listed.
type FakePortServer struct {
	Listed, Docker string
	// Target is where every port of it leads.
	Target string
}

func (f *FakePortServer) entry(id session.ID) (session.Entry, error) {
	if id != "s" {
		return session.Entry{}, session.ErrUnknownSession
	}
	return session.Entry{SessionID: id, Address: "web", Port: 2222, User: "deploy"}, nil
}

func (f *FakePortServer) dockerServer(session.ID) (docker.Server, error) { return f, nil }

func (f *FakePortServer) dockerUser(context.Context, session.ID) (docker.User, error) { return "", nil }

func (f *FakePortServer) Exec(_ context.Context, command string) (string, error) {
	if strings.Contains(command, "docker") {
		return f.Docker, nil
	}
	return f.Listed, nil
}

func (f *FakePortServer) TunnelTo(serverports.Server) (forward.Tunnel, error) { return f, nil }

func (f *FakePortServer) DialTCP(ctx context.Context, _ ssh.Endpoint) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "tcp", f.Target)
}

func (f *FakePortServer) SessionID() session.ID { return "s" }

func (f *FakePortServer) Ended() <-chan struct{} { return nil }

func portsServiceOf(t *testing.T, server *FakePortServer) *ServerPortsService {
	t.Helper()
	service := NewServerPortsService(server, serverports.NewOpenPorts(&net.ListenConfig{}, server, func() {}))
	t.Cleanup(func() { _ = service.ServiceShutdown() })
	return service
}

const listedPorts = `LISTEN 0 9 0.0.0.0:2222 0.0.0.0:*
LISTEN 0 9 0.0.0.0:3000 0.0.0.0:*
LISTEN 0 9 0.0.0.0:5173 0.0.0.0:* users:(("node",pid=9,fd=20))
pegasus-listed
`

const grafanaRow = `["1","grafana","g:1","running","Up","127.0.0.1:3000->3000/tcp","bridge","","",""]`

func TestServerPortsHaveTheNamesOfContainers(t *testing.T) {
	node := serverports.Listener{Port: 5173, Address: "127.0.0.1", Name: "node"}
	for said, name := range map[string]string{
		"29\npegasus-exit:0\n2\npegasus-exit:0\n" + grafanaRow + "\npegasus-exit:0\n": "grafana",
		strings.Repeat("sh: docker: not found\npegasus-exit:127\n", 3):                "",
	} {
		service := portsServiceOf(t, &FakePortServer{Listed: listedPorts, Docker: said})
		got, err := service.ServerPorts(t.Context(), "s")
		want := []serverports.Listener{{Port: 3000, Address: "127.0.0.1", Name: name}, node}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("ServerPorts() = %+v, %v; want %+v", got, err, want)
		}
	}
}

func TestServerPortsServiceOpensAndCloses(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "hi") }))
	t.Cleanup(page.Close)
	service := portsServiceOf(t, &FakePortServer{Target: page.Listener.Addr().String()})
	opened, err := service.OpenServerPort(t.Context(), "s", serverports.Listener{Port: 3000, Name: "grafana"})
	if err != nil || opened.Scheme != serverports.HTTP {
		t.Fatalf("OpenServerPort() = %+v, %v; want http", opened, err)
	}
	if open := service.OpenServerPorts("s"); len(open) != 1 || open[0] != opened {
		t.Errorf("OpenServerPorts() = %+v, want %+v", open, opened)
	}
	service.CloseServerPort(opened.ID)
	if open := service.OpenServerPorts("s"); len(open) != 0 {
		t.Errorf("open after closing: %+v", open)
	}
}

func TestServerPortsServiceCodesItsFailures(t *testing.T) {
	service := portsServiceOf(t, &FakePortServer{})
	_, err := service.ServerPorts(t.Context(), "gone")
	expectCode(t, err, codePortsSessionEnded)
	_, err = service.OpenServerPort(t.Context(), "gone", serverports.Listener{Port: 3000})
	expectCode(t, err, codePortsSessionEnded)
	_, err = service.ServerPorts(t.Context(), "s")
	expectCode(t, err, "serverports.unreadable")
	_, err = service.OpenServerPort(t.Context(), "s", serverports.Listener{Port: 3000})
	expectCode(t, err, "serverports.no_answer")
	if open := service.OpenServerPorts("gone"); len(open) != 0 {
		t.Errorf("OpenServerPorts() = %+v, want none", open)
	}
}
