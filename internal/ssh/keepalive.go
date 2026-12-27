package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync/atomic"
	"time"
)

// How an idle connection is kept alive and found dead. A silent server is given
// up on between KeepaliveLimit and KeepaliveLimit+1 intervals after it stops
// answering.
const (
	// KeepaliveInterval is the time between two keepalive probes.
	KeepaliveInterval = 15 * time.Second
	// KeepaliveLimit is how many intervals a probe may stay unanswered.
	KeepaliveLimit = 3
)

// keepaliveRequest is the global request OpenSSH sends for the same purpose. A
// server that does not know it still replies, with a refusal (RFC 4254 §4).
const keepaliveRequest = "keepalive@openssh.com"

// ErrNoReply means the server stopped answering keepalive probes.
//
//	if errors.Is(err, ssh.ErrNoReply) { /* the network is gone */ }
var ErrNoReply = errors.New("SSH server stopped answering keepalive probes")

// Prober tells whether the other end of a connection is alive.
//
//	err := connection.Probe()
type Prober interface {
	// Probe waits for the server to answer, so it can block for as long as the
	// connection stays open. It fails when the connection is closed.
	Probe() error
	// BytesReceived is how much has arrived from the server so far. It grows
	// with any traffic: output, forwarded data and replies.
	BytesReceived() uint64
}

// ProbedConnection is what Keepalive watches. A Connection is one. Close must
// make a pending Probe return.
//
//	var watched ssh.ProbedConnection = connection
type ProbedConnection interface {
	Prober
	io.Closer
}

// Clock is where the keepalive gets its beat.
//
//	ticks, stop := clock.Every(ssh.KeepaliveInterval)
//	defer stop()
type Clock interface {
	Every(interval time.Duration) (ticks <-chan time.Time, stop func())
}

// Keepalive probes a connection after each interval in which nothing arrived. A zero field takes its
// default: KeepaliveInterval, KeepaliveLimit and the system clock.
//
//	err := ssh.Keepalive{}.Watch(ctx, connection, markUnanswered)
type Keepalive struct {
	Interval time.Duration
	Limit    int
	Clock    Clock
}

// Watch keeps an eye on connection until ctx ends, a probe fails or the server stops
// answering. In the last case it calls onSilence, closes the connection and
// returns ErrNoReply. A probe still pending when Watch ends is aborted by
// closing the connection, and waited for.
//
//	err := keepalive.Watch(ctx, connection, func() { unanswered.Store(true) })
func (k Keepalive) Watch(ctx context.Context, connection ProbedConnection, onSilence func()) error {
	k = k.withDefaults()
	ticks, stop := k.Clock.Every(k.Interval)
	defer stop()
	probes := probeState{connection: connection, limit: k.Limit, seen: connection.BytesReceived()}
	defer probes.abort()
	return probes.run(ctx, ticks, onSilence)
}

func (k Keepalive) withDefaults() Keepalive {
	if k.Interval <= 0 {
		k.Interval = KeepaliveInterval
	}
	if k.Limit <= 0 {
		k.Limit = KeepaliveLimit
	}
	if k.Clock == nil {
		k.Clock = systemClock{}
	}
	return k
}

// probeState has at most one probe in flight. pending is nil when there is none.
type probeState struct {
	connection ProbedConnection
	limit      int
	missed     int
	pending    chan error
	// seen is BytesReceived as of the last beat or reply.
	seen uint64
}

func (p *probeState) run(ctx context.Context, ticks <-chan time.Time, onSilence func()) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-p.pending:
			if p.pending = nil; err != nil {
				return err
			}
			// The reply itself is no reason to skip the next probe.
			p.seen = p.connection.BytesReceived()
		case <-ticks:
			if err := p.beat(); err != nil {
				onSilence()
				return err
			}
		}
	}
}

// beat ends an interval. Data that arrived in it proves the server alive, even
// with a reply still queued behind that data. In silence it sends a probe, or
// counts one more interval without an answer to the pending one.
func (p *probeState) beat() error {
	if received := p.connection.BytesReceived(); received != p.seen {
		p.seen, p.missed = received, 0
		return nil
	}
	if p.pending == nil {
		p.send()
		return nil
	}
	if p.missed++; p.missed >= p.limit {
		return fmt.Errorf("%w: no reply for %d intervals", ErrNoReply, p.missed)
	}
	return nil
}

func (p *probeState) send() {
	// Buffered, so the goroutine never blocks on a reply nobody reads yet.
	reply := make(chan error, 1)
	p.pending, p.missed = reply, 0
	go func() { reply <- p.connection.Probe() }()
}

func (p *probeState) abort() {
	if p.pending == nil {
		return
	}
	_ = p.connection.Close()
	<-p.pending //nolint:errcheck // only the end of the probe matters: it failed by the hang-up above
}

type systemClock struct{}

func (systemClock) Every(interval time.Duration) (<-chan time.Time, func()) {
	ticker := time.NewTicker(interval)
	return ticker.C, ticker.Stop
}

// inboundConn counts what arrives on the socket. It sits under the SSH
// transport, so traffic no consumer has read yet counts too.
type inboundConn struct {
	net.Conn
	received atomic.Uint64
}

func (c *inboundConn) Read(buffer []byte) (int, error) {
	count, err := c.Conn.Read(buffer)
	c.received.Add(uint64(count))
	return count, err
}

// BytesReceived implements Prober.
func (c *clientConnection) BytesReceived() uint64 { return c.inbound.received.Load() }

// Probe implements Prober. A refusal is an answer too.
func (c *clientConnection) Probe() error {
	if _, _, err := c.client.SendRequest(keepaliveRequest, true, nil); err != nil {
		return fmt.Errorf("send keepalive: %w", err)
	}
	return nil
}
