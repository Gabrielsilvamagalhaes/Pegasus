package serverports_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serverports"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

var web = serverports.Server{Address: "web", Port: 22, User: "deploy"}

// FakeTunnel reaches the service at Target, whatever port is asked for, or fails with Err.
type FakeTunnel struct {
	Target string
	Err    error
	ended  chan struct{}
}

func (f *FakeTunnel) DialTCP(ctx context.Context, _ ssh.Endpoint) (net.Conn, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	return (&net.Dialer{}).DialContext(ctx, "tcp", f.Target)
}

func (f *FakeTunnel) SessionID() session.ID { return "one" }

func (f *FakeTunnel) Ended() <-chan struct{} { return f.ended }

// FakeSessions are the live sessions to web, oldest first.
type FakeSessions struct {
	mutex sync.Mutex
	live  []*FakeTunnel
}

func (f *FakeSessions) connect(target string) *FakeTunnel {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	tunnel := &FakeTunnel{Target: target, ended: make(chan struct{})}
	f.live = append(f.live, tunnel)
	return tunnel
}

func (f *FakeSessions) endOldest() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	close(f.live[0].ended)
	f.live = f.live[1:]
}

func (f *FakeSessions) TunnelTo(server serverports.Server) (forward.Tunnel, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if server != web || len(f.live) == 0 {
		return nil, errors.New("no open session")
	}
	return f.live[0], nil
}

func openPorts(t *testing.T, sessions *FakeSessions) (*serverports.OpenPorts, chan struct{}) {
	t.Helper()
	news := make(chan struct{}, 20)
	ports := serverports.NewOpenPorts(&net.ListenConfig{}, sessions, func() { news <- struct{}{} })
	t.Cleanup(ports.CloseAll)
	return ports, news
}

func page(t *testing.T, serve func(http.Handler) *httptest.Server) string {
	t.Helper()
	server := serve(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "hello") }))
	t.Cleanup(server.Close)
	return server.Listener.Addr().String()
}

func portOf(t *testing.T, address string) int {
	t.Helper()
	_, text, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(text)
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func get(t *testing.T, port int) (string, error) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:"+strconv.Itoa(port), nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Close = true
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	return string(body), err
}

func TestAPageOpensOnTheNextFreePortAndCloses(t *testing.T) {
	sessions := &FakeSessions{}
	address := page(t, httptest.NewServer)
	sessions.connect(address)
	ports, _ := openPorts(t, sessions)
	// The page itself holds the number on this computer.
	taken := portOf(t, address)
	opened, err := ports.Open(t.Context(), web, serverports.Listener{Port: taken, Name: "grafana"})
	if err != nil || opened.Scheme != serverports.HTTP || opened.LocalPort == taken || opened.Address != "127.0.0.1" {
		t.Fatalf("Open() = %+v, %v; want http on another port than %d", opened, err, taken)
	}
	if body, err := get(t, opened.LocalPort); err != nil || body != "hello" {
		t.Errorf("the page is %q, %v; want hello", body, err)
	}
	again, err := ports.Open(t.Context(), web, serverports.Listener{Port: taken, Name: "grafana"})
	if err != nil || again != opened || len(ports.On(web)) != 1 || len(ports.On(serverports.Server{})) != 0 {
		t.Errorf("opened again = %+v, %v with %+v; want the same", again, err, ports.On(web))
	}
	ports.Close(opened.ID)
	if _, err := get(t, opened.LocalPort); err == nil || len(ports.On(web)) != 0 {
		t.Errorf("open after Close: %+v", ports.On(web))
	}
}

func TestAPortSaysWhatItSpeaks(t *testing.T) {
	secure := page(t, httptest.NewTLSServer)
	silent, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = silent.Close() })
	go greet(silent)
	for address, want := range map[string]serverports.Scheme{
		secure: serverports.HTTPS, silent.Addr().String(): serverports.NotWeb,
	} {
		sessions := &FakeSessions{}
		sessions.connect(address)
		ports, _ := openPorts(t, sessions)
		opened, err := ports.Open(t.Context(), web, serverports.Listener{Port: 443})
		if err != nil || opened.Scheme != want || opened.LocalPort < 8443 {
			t.Errorf("Open() = %+v, %v; want %q from 8443 on", opened, err, want)
		}
	}
}

// greet speaks first, as MySQL does, and hangs up.
func greet(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		_, _ = io.WriteString(conn, "J\x00\x00\x008.0.36\n")
		_ = conn.Close()
	}
}

func TestAPortMovesToAnotherSessionAndEndsWithTheLast(t *testing.T) {
	sessions := &FakeSessions{}
	address := page(t, httptest.NewServer)
	sessions.connect("127.0.0.1:1").Target = address
	sessions.connect(address)
	ports, news := openPorts(t, sessions)
	opened, err := ports.Open(t.Context(), web, serverports.Listener{Port: portOf(t, address)})
	if err != nil {
		t.Fatal(err)
	}
	<-news
	sessions.endOldest()
	if body, err := get(t, opened.LocalPort); err != nil || body != "hello" {
		t.Errorf("through the other session the page is %q, %v; want hello", body, err)
	}
	sessions.endOldest()
	select {
	case <-news:
	case <-time.After(5 * time.Second):
		t.Fatal("heard nothing of the end of the last session")
	}
	if left := ports.On(web); len(left) != 0 {
		t.Errorf("still open: %+v", left)
	}
}

func TestOpenSaysWhyItFailed(t *testing.T) {
	sessions := &FakeSessions{}
	ports, _ := openPorts(t, sessions)
	for _, port := range []int{0, 65536} {
		_, err := ports.Open(t.Context(), web, serverports.Listener{Port: port})
		expectKind(t, err, serverports.InvalidPort)
	}
	_, err := ports.Open(t.Context(), web, serverports.Listener{Port: 3000})
	expectKind(t, err, serverports.NoSession)
	tunnel := sessions.connect("")
	for refusal, want := range map[error]serverports.FailureKind{
		errors.New("connection refused"): serverports.NoAnswer, ssh.ErrTunnelForbidden: serverports.Forbidden,
	} {
		tunnel.Err = refusal
		_, err := ports.Open(t.Context(), web, serverports.Listener{Port: 3000})
		expectKind(t, err, want)
	}
	if open := ports.On(web); len(open) != 0 {
		t.Errorf("open after failures: %+v", open)
	}
}

func TestNothingOpensAfterCloseAll(t *testing.T) {
	sessions := &FakeSessions{}
	address := page(t, httptest.NewServer)
	sessions.connect(address)
	ports, _ := openPorts(t, sessions)
	ports.CloseAll()
	_, err := ports.Open(t.Context(), web, serverports.Listener{Port: 3000})
	expectKind(t, err, serverports.NoFreePort)
	if open := ports.On(web); len(open) != 0 {
		t.Errorf("open after CloseAll: %+v", open)
	}
}

// Another program on ::1 would take the page over: browsers ask there first.
func TestAPortTakenOnIPv6LoopbackIsNotFree(t *testing.T) {
	taken, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp6", "[::1]:0")
	if err != nil {
		t.Skipf("no IPv6 here: %v", err)
	}
	t.Cleanup(func() { _ = taken.Close() })
	sessions := &FakeSessions{}
	address := page(t, httptest.NewServer)
	sessions.connect(address)
	ports, _ := openPorts(t, sessions)
	port := portOf(t, taken.Addr().String())
	opened, err := ports.Open(t.Context(), web, serverports.Listener{Port: port})
	if err != nil || opened.LocalPort == port {
		t.Errorf("Open() = %+v, %v; want another port than %d", opened, err, port)
	}
}
