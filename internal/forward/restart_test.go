package forward

import (
	"net"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

type noSessionTunnel struct{ Tunnel }

func (noSessionTunnel) Ended() <-chan struct{} { return nil }

type oneTunnel struct{}

func (oneTunnel) TunnelTo(host.ID) (Tunnel, error) { return noSessionTunnel{}, nil }

// A forward that was told to stop stays registered until its goroutine says so.
// Holding it there makes the overlap of Start and Stop deterministic.
func TestStartWhileStoppingStartsAnew(t *testing.T) {
	runner := NewRunner(&net.ListenConfig{}, oneTunnel{}, func(Status) {})
	defer runner.Close()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("address %v is not TCP", listener.Addr())
	}
	saved := Forward{ID: "f", Details: Details{LocalPort: address.Port}}
	stopping := newActiveForward(runner, saved, noSessionTunnel{}, listener)
	runner.active[saved.ID] = stopping
	stopping.cancel()
	if err := runner.Start(t.Context(), saved); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	// The old goroutine reporting late must not undo the new forward.
	runner.ended(stopping, nil)
	got := runner.Statuses()
	if runner.active[saved.ID] == stopping || len(got) != 1 || got[0].State != StateActive {
		t.Errorf("Statuses() = %+v, want one new active forward", got)
	}
}
