package ssh

import "time"

// WithTimeouts shortens the timeouts so tests can reach them.
func (d *Dialer) WithTimeouts(handshake, shell time.Duration) *Dialer {
	d.handshakeTimeout, d.shellTimeout = handshake, shell
	return d
}
