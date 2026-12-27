package ssh

import (
	"context"
	"fmt"

	gossh "golang.org/x/crypto/ssh"
)

// Connection is one authenticated SSH connection.
//
//	shell, err := connection.OpenShell(ctx, ssh.WindowSize{Columns: 80, Rows: 24})
type Connection interface {
	// OpenShell starts the login shell on a new PTY. Cancelling ctx while it
	// is starting closes the whole connection.
	OpenShell(ctx context.Context, size WindowSize) (Shell, error)
	// Close ends the connection and every shell on it.
	Close() error
}

type clientConnection struct {
	client *gossh.Client
}

func (c *clientConnection) OpenShell(ctx context.Context, size WindowSize) (Shell, error) {
	if err := size.Validate(); err != nil {
		return nil, err
	}
	stopWatching := context.AfterFunc(ctx, func() { _ = c.client.Close() })
	defer stopWatching()
	channel, err := c.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("open session channel: %w", err)
	}
	shell, err := startShell(channel, size)
	if err != nil {
		_ = channel.Close()
		return nil, err
	}
	return shell, nil
}

func (c *clientConnection) Close() error {
	return c.client.Close()
}
