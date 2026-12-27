// Package forwardtest holds the named fakes of package forward, for tests of it
// and of the packages that use it. None of them touches the network beyond
// in-memory pipes.
package forwardtest

import (
	"context"
	"io"
	"net"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeTunnel connects every dial to an echo service, or fails with Err. Set Err
// before the forward starts, and end the session with End.
//
//	tunnel := forwardtest.NewFakeTunnel()
type FakeTunnel struct {
	Err   error
	ended chan struct{}
	once  sync.Once
}

// NewFakeTunnel returns a tunnel over a live session.
//
//	sessions := &forwardtest.FakeSessions{Tunnel: forwardtest.NewFakeTunnel()}
func NewFakeTunnel() *FakeTunnel { return &FakeTunnel{ended: make(chan struct{})} }

// DialTCP returns a pipe whose far end echoes until it is closed.
//
//	conn, err := tunnel.DialTCP(ctx, ssh.Endpoint{Address: "db", Port: 5432})
func (f *FakeTunnel) DialTCP(context.Context, ssh.Endpoint) (net.Conn, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	near, far := net.Pipe()
	go func() {
		defer func() { _ = far.Close() }()
		_, _ = io.Copy(far, far)
	}()
	return near, nil
}

// Ended is closed by End.
//
//	<-tunnel.Ended()
func (f *FakeTunnel) Ended() <-chan struct{} { return f.ended }

// End ends the session.
//
//	tunnel.End()
func (f *FakeTunnel) End() { f.once.Do(func() { close(f.ended) }) }

// FakeSessions hands out Tunnel for every host, or forward.ErrNoSession when it
// is nil.
//
//	sessions := &forwardtest.FakeSessions{}
type FakeSessions struct {
	Tunnel *FakeTunnel
}

// TunnelTo implements forward.Sessions.
//
//	tunnel, err := sessions.TunnelTo("host")
func (f *FakeSessions) TunnelTo(host.ID) (forward.Tunnel, error) {
	if f.Tunnel == nil {
		return nil, forward.ErrNoSession
	}
	return f.Tunnel, nil
}
