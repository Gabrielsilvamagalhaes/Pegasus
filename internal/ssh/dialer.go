// Package ssh is the transport: it opens authenticated SSH connections and
// interactive shells on them. It wraps golang.org/x/crypto/ssh, whose types do
// not appear in its exported API.
package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

// Timeouts of the phases between dialing and a usable shell.
const (
	// ConnectTimeout bounds the TCP connection.
	ConnectTimeout = 15 * time.Second
	// handshakeTimeout bounds key exchange plus authentication, without the
	// time a HostKeyVerifier spends asking the user.
	handshakeTimeout = 20 * time.Second
	// shellTimeout bounds opening the channel, the PTY and the login shell.
	shellTimeout = 20 * time.Second
)

// Reasons a connection attempt fails that callers branch on with errors.Is.
var (
	// ErrUnreachable means no TCP connection could be established.
	ErrUnreachable = errors.New("SSH server unreachable")
	// ErrAuthRejected means the server refused the credential.
	ErrAuthRejected = errors.New("SSH credential rejected")
	// ErrHostKeyRejected means the HostKeyVerifier refused the server's key, or
	// the server had only a certificate to present.
	ErrHostKeyRejected = errors.New("SSH host key rejected")
)

// NetworkDialer opens the TCP connection under an SSH connection.
// *net.Dialer implements it.
//
//	var network ssh.NetworkDialer = &net.Dialer{Timeout: ssh.ConnectTimeout}
type NetworkDialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// Dialer opens SSH connections, checking every server with one HostKeyVerifier.
//
//	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, verifier)
type Dialer struct {
	network          NetworkDialer
	verifier         HostKeyVerifier
	handshakeTimeout time.Duration
	shellTimeout     time.Duration
}

// NewDialer returns a Dialer that connects through network and trusts the
// servers verifier accepts.
//
//	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
func NewDialer(network NetworkDialer, verifier HostKeyVerifier) *Dialer {
	return &Dialer{
		network: network, verifier: verifier, handshakeTimeout: handshakeTimeout, shellTimeout: shellTimeout,
	}
}

// Dial makes one connection attempt with one credential. Trying another
// credential after ErrAuthRejected means calling Dial again. Cancelling ctx
// aborts the attempt; it has no effect on a connection already returned.
//
//	connection, err := dialer.Dial(ctx, target, ssh.Password(typed))
func (d *Dialer) Dial(ctx context.Context, target Target, credential Credential) (Connection, error) {
	if err := target.Validate(); err != nil {
		return nil, err
	}
	conn, err := d.network.DialContext(ctx, "tcp", target.Endpoint.String())
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w: %w", target.Endpoint, ErrUnreachable, err)
	}
	inbound := &inboundConn{Conn: conn}
	client, err := d.handshake(ctx, inbound, target, credential)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("log in to %s as %q: %w", target.Endpoint, target.User, err)
	}
	return &clientConnection{client: client, shellTimeout: d.shellTimeout, inbound: inbound}, nil
}

// Reach fails with ErrUnreachable when nothing accepts a connection at server. It
// sends nothing and logs in to nothing.
//
//	if err := dialer.Reach(ctx, target.Endpoint); errors.Is(err, ssh.ErrUnreachable) { retryLater() }
func (d *Dialer) Reach(ctx context.Context, server Endpoint) error {
	conn, err := d.network.DialContext(ctx, "tcp", server.String())
	if err != nil {
		return fmt.Errorf("connect to %s: %w: %w", server, ErrUnreachable, err)
	}
	_ = conn.Close()
	return nil
}

func (d *Dialer) handshake(
	ctx context.Context, conn net.Conn, target Target, credential Credential,
) (*gossh.Client, error) {
	deadline := startDeadline(conn, d.handshakeTimeout)
	config, err := d.clientConfig(ctx, target, credential, deadline)
	if err != nil {
		return nil, err
	}
	var progress authProgress
	config.AuthCallback = progress.observe
	// NewClientConn takes no context, so cancelling closes the connection under it.
	stopWatching := context.AfterFunc(ctx, func() { _ = conn.Close() })
	clientConn, channels, requests, err := gossh.NewClientConn(conn, target.Endpoint.String(), config)
	if !stopWatching() {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, progress.classify(explainMissingHostKey(target.Endpoint, err))
	}
	deadline.clear()
	return gossh.NewClient(clientConn, channels, requests), nil
}

// clientConfig says who logs in and which host keys are asked for and accepted.
func (d *Dialer) clientConfig(
	ctx context.Context, target Target, credential Credential, deadline handshakeDeadline,
) (*gossh.ClientConfig, error) {
	methods, err := credential.authMethods(deadline)
	if err != nil {
		return nil, fmt.Errorf("prepare credential: %w", err)
	}
	algorithms, err := d.hostKeyAlgorithms(ctx, target.Endpoint)
	if err != nil {
		return nil, err
	}
	return &gossh.ClientConfig{
		User:              target.User,
		Auth:              methods,
		HostKeyAlgorithms: algorithms,
		HostKeyCallback:   d.hostKeyCallback(ctx, target.Endpoint, deadline),
	}, nil
}

func (d *Dialer) hostKeyCallback(
	ctx context.Context, endpoint Endpoint, deadline handshakeDeadline,
) gossh.HostKeyCallback {
	return func(_ string, _ net.Addr, key gossh.PublicKey) error {
		if err := refuseHostCertificate(endpoint, key); err != nil {
			return fmt.Errorf("%w: %w", ErrHostKeyRejected, err)
		}
		deadline.clear()
		defer deadline.start()
		if err := d.verifier.VerifyHostKey(ctx, endpoint, newHostKey(key)); err != nil {
			return fmt.Errorf("%w: %w", ErrHostKeyRejected, err)
		}
		return nil
	}
}

// handshakeDeadline limits how long a silent server can hold a connection
// attempt. Errors from SetDeadline are ignored: they only happen on a closed
// connection, which the handshake itself reports.
type handshakeDeadline struct {
	conn    net.Conn
	timeout time.Duration
}

func startDeadline(conn net.Conn, timeout time.Duration) handshakeDeadline {
	deadline := handshakeDeadline{conn: conn, timeout: timeout}
	deadline.start()
	return deadline
}

func (h handshakeDeadline) start() { _ = h.conn.SetDeadline(time.Now().Add(h.timeout)) }

func (h handshakeDeadline) clear() { _ = h.conn.SetDeadline(time.Time{}) }
