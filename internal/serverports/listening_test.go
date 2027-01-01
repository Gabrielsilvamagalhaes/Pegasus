package serverports_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serverports"
)

// FakeExecutor prints Output for every command.
type FakeExecutor struct {
	Output string
	Err    error
}

func (f FakeExecutor) Exec(context.Context, string) (string, error) { return f.Output, f.Err }

const ofSS = `State  Recv-Q Send-Q   Local Address:Port  Peer Address:Port Process
LISTEN 0      4096     127.0.0.53%lo:53         0.0.0.0:*
LISTEN 0      511            0.0.0.0:443        0.0.0.0:*    users:(("nginx",pid=812,fd=6),("nginx",pid=811,fd=6))
LISTEN 0      511               [::]:443           [::]:*    users:(("nginx",pid=812,fd=7))
LISTEN 0      511              [::1]:5173          [::]:*    users:(("node",pid=9,fd=20))
LISTEN 0      511                  *:9100             *:*
LISTEN 0      100 [::ffff:127.0.0.1]:8005             *:*    users:(("java",pid=7,fd=1))
LISTEN 0      100          10.0.4.12:7000       0.0.0.0:*
LISTEN 0      100          127.0.0.1:7000       0.0.0.0:*
pegasus-listed
`

const ofNetstat = `Active Internet connections (only servers)
Proto Recv-Q Send-Q Local Address           Foreign Address         State       PID/Program name
tcp        0      0 0.0.0.0:80              0.0.0.0:*               LISTEN      31/nginx: master pr
tcp        0      0 :::8080                 :::*                    LISTEN      -
pegasus-listed
`

func TestReadListeners(t *testing.T) {
	const local = "127.0.0.1"
	for output, want := range map[string][]serverports.Listener{
		ofSS: {
			{Port: 53, Address: "127.0.0.53"}, {Port: 443, Address: local, Name: "nginx"},
			{Port: 5173, Address: "::1", Name: "node"}, {Port: 7000, Address: local},
			{Port: 8005, Address: local, Name: "java"}, {Port: 9100, Address: local},
		},
		ofNetstat:          {{Port: 80, Address: local, Name: "nginx"}, {Port: 8080, Address: local}},
		"pegasus-listed\n": {},
	} {
		got, err := serverports.ReadListeners(t.Context(), FakeExecutor{Output: output})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("ReadListeners() = %+v, %v; want %+v", got, err, want)
		}
	}
}

func TestReadListenersSaysWhyItFailed(t *testing.T) {
	_, err := serverports.ReadListeners(t.Context(), FakeExecutor{})
	expectKind(t, err, serverports.Unreadable)
	lost := errors.New("connection lost")
	if _, err := serverports.ReadListeners(t.Context(), FakeExecutor{Err: lost}); !errors.Is(err, lost) {
		t.Errorf("ReadListeners() error = %v, want %v", err, lost)
	}
}

func TestAContainerNamesItsPort(t *testing.T) {
	listening := []serverports.Listener{{Port: 3000, Name: "docker-proxy"}, {Port: 22}}
	got := serverports.Named(listening, []serverports.Listener{{Port: 3000, Name: "grafana"}, {Port: 81, Name: "web"}})
	want := []serverports.Listener{{Port: 22}, {Port: 81, Name: "web"}, {Port: 3000, Name: "grafana"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Named() = %+v, want %+v", got, want)
	}
}

func expectKind(t *testing.T, err error, want serverports.FailureKind) {
	t.Helper()
	var failure *serverports.Failure
	if !errors.As(err, &failure) || failure.Kind != want || failure.FailureCode() != "serverports."+string(want) {
		t.Errorf("error = %v, want %s", err, want)
	}
}
