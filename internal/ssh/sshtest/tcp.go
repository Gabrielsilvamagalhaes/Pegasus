package sshtest

import (
	"context"
	"io"
	"net"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// DialTCP returns a connection to an in-memory echo service, or DialErr. The
// service ends when the returned connection is closed.
//
//	conn, err := connection.DialTCP(ctx, ssh.Endpoint{Address: "db", Port: 5432})
func (f *FakeConnection) DialTCP(_ context.Context, _ ssh.Endpoint) (net.Conn, error) {
	if f.DialErr != nil {
		return nil, f.DialErr
	}
	near, far := net.Pipe()
	go func() {
		defer func() { _ = far.Close() }()
		_, _ = io.Copy(far, far)
	}()
	return near, nil
}
