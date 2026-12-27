package agentsocket

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"path/filepath"
	"syscall"
)

// ErrNotRunning means no application is listening on the socket.
var ErrNotRunning = errors.New("no application is listening on the agent socket")

// Dial connects to the application that listens at path. It fails with
// ErrNotRunning when there is none.
//
//	connection, err := agentsocket.Dial(ctx, agentsocket.DefaultPath())
func Dial(ctx context.Context, path string) (net.Conn, error) {
	connection, err := dialPrivate(ctx, path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) {
		return nil, fmt.Errorf("%w: %w", ErrNotRunning, err)
	}
	if err != nil {
		return nil, fmt.Errorf("connect to the agent socket %q: %w", path, err)
	}
	return connection, nil
}

func dialPrivate(ctx context.Context, path string) (net.Conn, error) {
	if err := requirePrivate(filepath.Dir(path)); err != nil {
		return nil, err
	}
	var dialer net.Dialer
	return dialer.DialContext(ctx, "unix", path)
}
