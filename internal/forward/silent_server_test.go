package forward_test

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward/forwardtest"
)

// mutedForward has one open connection to a server that no longer answers.
func mutedForward(t *testing.T) (*forward.Runner, *forwardtest.FakeTunnel, forward.Forward, net.Conn) {
	t.Helper()
	tunnel := forwardtest.NewFakeTunnel()
	tunnel.Mute = true
	t.Cleanup(tunnel.End)
	runner, _, one := started(t, tunnel)
	conn, err := dial(t, one.LocalPort)
	if err != nil {
		t.Fatal(err)
	}
	// The write is only carried once the channel is open.
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	return runner, tunnel, one, conn
}

func expectReturn(t *testing.T, name string, call func()) {
	t.Helper()
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		call()
	}()
	select {
	case <-returned:
	case <-time.After(waitLimit):
		t.Fatalf("%s still blocked after %s", name, waitLimit)
	}
}

func expectPortFree(t *testing.T, port int) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		t.Fatalf("port %d was not freed: %v", port, err)
	}
	_ = listener.Close()
}

func TestStoppingASilentServerForwardReturnsAndTheSessionEndsTheRest(t *testing.T) {
	for _, name := range []string{"Stop", "Close"} {
		t.Run(name, func(t *testing.T) {
			runner, tunnel, one, conn := mutedForward(t)
			stop := map[string]func(){"Stop": func() { runner.Stop(one.ID) }, "Close": runner.Close}
			expectReturn(t, name, stop[name])
			expectPortFree(t, one.LocalPort)
			if _, err := conn.Read(make([]byte, 1)); err == nil {
				t.Error("local connection survived")
			}
			if got := runner.Statuses(); len(got) != 0 {
				t.Errorf("Statuses() = %+v, want none", got)
			}
			tunnel.End()
			expectReturn(t, "the blocked read", func() { <-tunnel.Released() })
		})
	}
}
