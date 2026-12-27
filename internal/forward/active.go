package forward

import (
	"context"
	"io"
	"net"
	"sync"
)

// activeForward is one listening forward. The goroutine that runs run owns the
// listener and every connection: stop ends it and waits for all of them.
type activeForward struct {
	runner   *Runner
	saved    Forward
	tunnel   Tunnel
	listener net.Listener
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	workers  sync.WaitGroup
}

func newActiveForward(runner *Runner, saved Forward, tunnel Tunnel, listener net.Listener) *activeForward {
	ctx, cancel := context.WithCancel(context.Background())
	return &activeForward{
		runner: runner, saved: saved, tunnel: tunnel, listener: listener,
		ctx: ctx, cancel: cancel, done: make(chan struct{}),
	}
}

// run accepts connections until the forward is stopped, its session ends or
// the listener fails.
func (a *activeForward) run() {
	defer close(a.done)
	a.workers.Go(a.watch)
	failure := a.accept()
	a.cancel()
	a.workers.Wait()
	a.runner.ended(a, failure)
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
	a.cancel()
	<-a.done
}

// carry connects one local connection to the remote service.
func (a *activeForward) carry(local net.Conn) {
	defer func() { _ = local.Close() }()
	remote, err := a.tunnel.DialTCP(a.ctx, a.saved.remote())
	if a.ctx.Err() == nil {
		a.runner.reached(a, unreachable(a.saved, err))
	}
	if err != nil {
		return
	}
	defer func() { _ = remote.Close() }()
	closeBoth := func() { _, _ = local.Close(), remote.Close() }
	defer context.AfterFunc(a.ctx, closeBoth)()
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
