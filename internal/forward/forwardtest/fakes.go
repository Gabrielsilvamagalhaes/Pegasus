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
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeTunnel connects every dial to an echo service, or fails with Err. Set Err
// before the forward starts, and end the session with End.
//
//	tunnel := forwardtest.NewFakeTunnel()
type FakeTunnel struct {
	Err error
	// ID is the session the tunnel belongs to.
	ID session.ID
	// Mute makes the server stop answering: reading, writing and closing a
	// connection block until End, as on a silent SSH channel.
	Mute     bool
	ended    chan struct{}
	released chan struct{}
	once     sync.Once
	release  sync.Once
}

// NewFakeTunnel returns a tunnel over a live session.
//
//	sessions := &forwardtest.FakeSessions{Tunnel: forwardtest.NewFakeTunnel()}
func NewFakeTunnel() *FakeTunnel {
	return &FakeTunnel{ended: make(chan struct{}), released: make(chan struct{})}
}

// Released is closed when a read of a muted connection has returned.
//
//	<-tunnel.Released()
func (f *FakeTunnel) Released() <-chan struct{} { return f.released }

// DialTCP returns a pipe whose far end echoes until it is closed.
//
//	conn, err := tunnel.DialTCP(ctx, ssh.Endpoint{Address: "db", Port: 5432})
func (f *FakeTunnel) DialTCP(context.Context, ssh.Endpoint) (net.Conn, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	if f.Mute {
		return &muteConn{tunnel: f}, nil
	}
	near, far := net.Pipe()
	go func() {
		defer func() { _ = far.Close() }()
		_, _ = io.Copy(far, far)
	}()
	return near, nil
}

// SessionID implements forward.Tunnel.
//
//	carrier := tunnel.SessionID()
func (f *FakeTunnel) SessionID() session.ID { return f.ID }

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

// muteConn is a channel to a server that no longer answers. Only the methods a
// forward calls are implemented.
type muteConn struct {
	net.Conn
	tunnel *FakeTunnel
}

func (m *muteConn) Read([]byte) (int, error) {
	<-m.tunnel.ended
	m.tunnel.release.Do(func() { close(m.tunnel.released) })
	return 0, io.EOF
}

func (m *muteConn) Write([]byte) (int, error) {
	<-m.tunnel.ended
	return 0, io.ErrClosedPipe
}

func (m *muteConn) Close() error {
	<-m.tunnel.ended
	return nil
}
