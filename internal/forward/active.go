package forward

import (
	"context"
	"io"
	"net"
	"sync"
	"time"
)

// stopGrace is how long stopping waits for the SSH side of the connections.
// Closing a channel only finishes when the server answers, and a silent server
// never does.
const stopGrace = 2 * time.Second

// activeForward is one listening forward. The goroutine that runs run owns the
// listener and every goroutine of the forward, and returns after all of them.
//
// The listener and the local connections close as soon as the forward ends. A
// goroutine blocked on the SSH channel cannot be interrupted: it stays owned by
// run and ends, at the latest, when the session does, because that closes the
// SSH connection and with it every channel.
type activeForward struct {
	runner   *Runner
	saved    Forward
	tunnel   Tunnel
	listener net.Listener
	ctx      context.Context
	cancel   context.CancelFunc
	// released is closed once the local port is free, done once every
	// goroutine has returned.
	released chan struct{}
	done     chan struct{}
	workers  sync.WaitGroup
}

func newActiveForward(runner *Runner, saved Forward, tunnel Tunnel, listener net.Listener) *activeForward {
	ctx, cancel := context.WithCancel(context.Background())
	return &activeForward{
		runner: runner, saved: saved, tunnel: tunnel, listener: listener,
		ctx: ctx, cancel: cancel, released: make(chan struct{}), done: make(chan struct{}),
	}
}

// run accepts connections until the forward is stopped, its session ends or
// the listener fails.
func (a *activeForward) run() {
	defer close(a.done)
	a.workers.Go(a.watch)
	failure := a.accept()
	a.cancel()
	_ = a.listener.Close()
	a.runner.ended(a, failure)
	close(a.released)
	a.workers.Wait()
}

// watch closes the listener when the forward has to end.
func (a *activeForward) watch() {
	select {
	case <-a.ctx.Done():
	case <-a.tunnel.Ended():
		a.cancel()
	}
	_ = a.listener.Close()
}

// accept returns nil when the listener was closed on purpose.
func (a *activeForward) accept() *Failure {
	for {
		local, err := a.listener.Accept()
		if err != nil {
			if a.ctx.Err() != nil {
				return nil
			}
			return listenFailure(a.saved.LocalPort, err)
		}
		a.workers.Go(func() { a.carry(local) })
	}
}

func (a *activeForward) stop() {
	limit, release := context.WithTimeout(context.Background(), stopGrace)
	defer release()
	a.cancel()
	a.awaitEnd(limit)
}

// awaitEnd waits for the local port, and until limit for the SSH side.
func (a *activeForward) awaitEnd(limit context.Context) {
	<-a.released
	select {
	case <-a.done:
	case <-limit.Done():
	}
}

// carry connects one local connection to the remote service.
func (a *activeForward) carry(local net.Conn) {
	defer func() { _ = local.Close() }()
	remote, err := a.tunnel.DialTCP(a.ctx, a.saved.remote())
	if a.ctx.Err() == nil {
		a.runner.reached(a, unreachable(a.saved, err))
	}
	if err == nil {
		a.relay(local, remote)
	}
}

// relay copies both ways until both sides end or the forward does.
func (a *activeForward) relay(local, remote net.Conn) {
	// Local first: it never blocks, closing the SSH channel may.
	closeBoth := func() {
		_ = local.Close()
		_ = remote.Close()
	}
	defer closeBoth()
	copied := make(chan struct{})
	defer close(copied)
	a.workers.Go(func() {
		select {
		case <-a.ctx.Done():
			closeBoth()
		case <-copied:
		}
	})
	var upload sync.WaitGroup
	upload.Go(func() { pipe(remote, local, closeBoth) })
	pipe(local, remote, closeBoth)
	upload.Wait()
}

func unreachable(saved Forward, err error) *Failure {
	if err == nil {
		return nil
	}
	params := map[string]string{"target": saved.remote().String()}
	return &Failure{code: "forward.remote_unreachable", params: params, cause: err}
}

// halfCloser is a connection that can say it has nothing more to send, as TCP
// connections and SSH channels can.
type halfCloser interface {
	CloseWrite() error
}

// pipe copies until source ends. A clean end is passed on as a half close, so
// that the answer still arrives; anything else closes both sides.
func pipe(destination, source net.Conn, closeBoth func()) {
	_, err := io.Copy(destination, source)
	half, ok := destination.(halfCloser)
	if err != nil || !ok || half.CloseWrite() != nil {
		closeBoth()
	}
}
