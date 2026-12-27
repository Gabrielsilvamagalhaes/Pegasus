package ssh_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

type watched struct {
	clock      *sshtest.FakeClock
	connection *sshtest.ProbedConnection
	silences   int
	result     chan error
	cancel     context.CancelFunc
}

// watch runs a Keepalive of two intervals inside the synctest bubble.
func watch(t *testing.T) *watched {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	w := &watched{
		clock:      sshtest.NewFakeClock(),
		connection: sshtest.NewProbedConnection(sshtest.NewFakeShell()),
		result:     make(chan error, 1),
		cancel:     cancel,
	}
	keepalive := ssh.Keepalive{Interval: time.Minute, Limit: 2, Clock: w.clock}
	go func() { w.result <- keepalive.Watch(ctx, w.connection, func() { w.silences++ }) }()
	synctest.Wait()
	return w
}

func (w *watched) beat() {
	w.clock.Advance()
	synctest.Wait()
}

func (w *watched) expectEnd(t *testing.T, wanted error) {
	t.Helper()
	synctest.Wait()
	select {
	case err := <-w.result:
		if !errors.Is(err, wanted) {
			t.Errorf("Watch() error = %v, want %v", err, wanted)
		}
	default:
		t.Fatalf("Watch() still running, want %v", wanted)
	}
	if w.clock.Stopped() != 1 {
		t.Errorf("stopped tickers = %d, want 1", w.clock.Stopped())
	}
}

func TestKeepaliveGivesUpOnASilentServer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch(t)
		w.beat()
		w.beat()
		if w.connection.Probes() != 1 || w.connection.HungUp() {
			t.Fatalf("probes = %d, hung up = %t; want one pending probe", w.connection.Probes(), w.connection.HungUp())
		}
		w.beat()
		w.expectEnd(t, ssh.ErrNoReply)
		if w.silences != 1 || !w.connection.HungUp() {
			t.Errorf("silences = %d, hung up = %t; want 1 and true", w.silences, w.connection.HungUp())
		}
	})
}

func TestKeepaliveStaysWhileTheServerAnswers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch(t)
		for range 5 {
			w.beat() // sends
			w.beat() // one interval late
			w.connection.Answers <- nil
			synctest.Wait()
		}
		if w.connection.Probes() != 5 || w.silences != 0 {
			t.Errorf("probes = %d, silences = %d; want 5 and 0", w.connection.Probes(), w.silences)
		}
		w.cancel()
		w.expectEnd(t, context.Canceled)
	})
}

func TestKeepaliveAbortsThePendingProbeWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch(t)
		w.beat()
		w.cancel()
		w.expectEnd(t, context.Canceled)
		if !w.connection.HungUp() || w.silences != 0 {
			t.Errorf("hung up = %t, silences = %d; want true and 0", w.connection.HungUp(), w.silences)
		}
	})
}

// A broken connection is the shell's to report: it is not a silent server.
func TestKeepaliveStopsWhenAProbeFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch(t)
		broken := errors.New("broken pipe")
		w.beat()
		w.connection.Answers <- broken
		w.expectEnd(t, broken)
		if w.silences != 0 {
			t.Errorf("silences = %d, want 0", w.silences)
		}
	})
}

func TestKeepaliveBeatsAtTheDefaultInterval(t *testing.T) {
	clock := sshtest.NewFakeClock()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := ssh.Keepalive{Clock: clock}.Watch(ctx, sshtest.NewProbedConnection(sshtest.NewFakeShell()), func() {})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Watch() error = %v, want %v", err, context.Canceled)
	}
	if got := clock.Intervals(); len(got) != 1 || got[0] != ssh.KeepaliveInterval {
		t.Errorf("intervals = %v, want [%s]", got, ssh.KeepaliveInterval)
	}
}

func TestConnectionProbeIsAnsweredUntilClosed(t *testing.T) {
	server := sshtest.NewLoopbackServer("s3cret")
	defer server.Close()
	target := ssh.Target{Endpoint: ssh.Endpoint{Address: "test.invalid", Port: 22}, User: "root"}
	connection, err := ssh.NewDialer(server, ssh.AcceptAnyHostKey{}).Dial(t.Context(), target, ssh.Password("s3cret"))
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	before := connection.BytesReceived()
	if err := connection.Probe(); err != nil {
		t.Errorf("Probe() error = %v, want nil: a refusal is an answer", err)
	}
	if after := connection.BytesReceived(); before == 0 || after <= before {
		t.Errorf("BytesReceived() = %d then %d; want the handshake and the reply counted", before, after)
	}
	_ = connection.Close()
	if err := connection.Probe(); err == nil {
		t.Error("Probe() after Close() = nil, want an error")
	}
}

// On a slow link the reply waits behind the output the server already queued.
func TestKeepaliveCountsAnyInboundDataAsLife(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch(t)
		w.beat() // silence: probes
		for range 6 {
			w.connection.Receive(1024)
			w.beat()
		}
		if w.connection.HungUp() || w.silences != 0 {
			t.Fatalf("hung up = %t, silences = %d; want a live connection", w.connection.HungUp(), w.silences)
		}
		w.beat()
		w.beat()
		w.expectEnd(t, ssh.ErrNoReply)
	})
}

func TestKeepaliveProbesOnlyInSilence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch(t)
		for range 3 {
			w.connection.Receive(1024)
			w.beat()
		}
		if got := w.connection.Probes(); got != 0 {
			t.Errorf("probes while data arrives = %d, want 0", got)
		}
		w.beat()
		if got := w.connection.Probes(); got != 1 {
			t.Errorf("probes after silence = %d, want 1", got)
		}
		w.cancel()
		w.expectEnd(t, context.Canceled)
	})
}

// The reply is inbound data too, and must not space the probes of an idle link.
func TestKeepaliveProbesEveryIntervalOfAnIdleConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch(t)
		for range 4 {
			w.beat()
			w.connection.Receive(64)
			w.connection.Answers <- nil
			synctest.Wait()
		}
		if got := w.connection.Probes(); got != 4 {
			t.Errorf("probes = %d, want 4", got)
		}
		w.cancel()
		w.expectEnd(t, context.Canceled)
	})
}
