package ssh

import (
	"context"
	"fmt"
	"net"
)

// DialTCP opens a direct-tcpip channel to remote, as seen from the server.
func (c *clientConnection) DialTCP(ctx context.Context, remote Endpoint) (net.Conn, error) {
	if remote.Port < 1 || remote.Port > 65535 {
		return nil, fmt.Errorf("invalid remote port %d: expected 1-65535", remote.Port)
	}
	conn, err := c.client.DialContext(ctx, "tcp", remote.String())
	if err != nil {
		return nil, fmt.Errorf("open a channel to %s: %w", remote, err)
	}
	return conn, nil
}
