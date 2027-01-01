package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"

	"golang.org/x/crypto/ssh"
)

// ErrTunnelForbidden means that the SSH server opens no TCP connections for the user, as
// with AllowTcpForwarding off.
var ErrTunnelForbidden = errors.New("SSH server does not allow tunnels")

// DialTCP opens a direct-tcpip channel to remote, as seen from the server.
func (c *clientConnection) DialTCP(ctx context.Context, remote Endpoint) (net.Conn, error) {
	if remote.Port < 1 || remote.Port > 65535 {
		return nil, fmt.Errorf("invalid remote port %d: expected 1-65535", remote.Port)
	}
	conn, err := c.client.DialContext(ctx, "tcp", remote.String())
	if err != nil {
		return nil, fmt.Errorf("open a channel to %s: %w", remote, tunnelError(err))
	}
	return conn, nil
}

func tunnelError(err error) error {
	var refused *ssh.OpenChannelError
	if errors.As(err, &refused) && refused.Reason == ssh.Prohibited {
		return fmt.Errorf("%w: %w", ErrTunnelForbidden, err)
	}
	return err
}
