package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

// ErrShellTimeout means the server logged the user in and then did not start a
// shell in time.
//
//	if errors.Is(err, ssh.ErrShellTimeout) { /* the server is up but stuck */ }
var ErrShellTimeout = errors.New("SSH server did not start a shell in time")

// Connection is one authenticated SSH connection.
//
//	shell, err := connection.OpenShell(ctx, ssh.WindowSize{Columns: 80, Rows: 24})
type Connection interface {
	// Prober lets an idle connection be kept alive and found dead (issue #9).
	Prober
	// Executor asks the server about itself (issue #13).
	Executor
	// OpenShell starts the login shell on a new PTY. Cancelling ctx while it
	// is starting closes the whole connection, and so does a server that takes
	// too long, which is reported as ErrShellTimeout.
	OpenShell(ctx context.Context, size WindowSize) (Shell, error)
	// OpenProgram starts command on a new PTY beside the shell. Closing the program
	// kills it and leaves this connection open, which ends it too. Unlike OpenShell,
	// it leaves the connection open when ctx ends (pull request #84).
	OpenProgram(ctx context.Context, command string, size WindowSize) (Program, error)
	// DialTCP asks the server to open a TCP connection to remote and carries it
	// over this connection. It returns when ctx ends, and the returned
	// connection ends with this one (issue #25).
	DialTCP(ctx context.Context, remote Endpoint) (net.Conn, error)
	// OpenSubsystem starts a subsystem of the server, such as "sftp", and
	// returns its standard input and output. It returns when ctx ends, and the
	// stream ends with this connection (issue #24).
	OpenSubsystem(ctx context.Context, name string) (io.ReadWriteCloser, error)
	// OpenCommand starts a command of Pegasus without a PTY and returns its standard
	// input and output, as OpenSubsystem does. Unlike Exec it is for one that is
	// talked to, such as sudo.
	OpenCommand(ctx context.Context, command string) (io.ReadWriteCloser, error)
	// RemoteAddress is the IP address this connection reached. It is the zero Addr
	// where the network under it has none.
	RemoteAddress() netip.Addr
	// Close ends the connection and every shell on it.
	Close() error
}

type clientConnection struct {
	client       *gossh.Client
	shellTimeout time.Duration
	// inbound is the socket under client.
	inbound *inboundConn
	// commands are those of Exec.
	commands runningCommands
}

func (c *clientConnection) OpenShell(ctx context.Context, size WindowSize) (Shell, error) {
	if err := size.Validate(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, c.shellTimeout, ErrShellTimeout)
	defer cancel()
	// x/crypto takes no context, so the end of ctx closes the connection under it.
	stopWatching := context.AfterFunc(ctx, func() { _ = c.client.Close() })
	shell, err := c.startShell(size)
	if !stopWatching() {
		return nil, context.Cause(ctx)
	}
	return shell, err
}

func (c *clientConnection) startShell(size WindowSize) (Shell, error) {
	channel, err := c.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("open session channel: %w", err)
	}
	shell, err := startShell(channel, size, channel.Shell)
	if err != nil {
		_ = channel.Close()
		return nil, err
	}
	return shell, nil
}

func (c *clientConnection) RemoteAddress() netip.Addr {
	reached, isTCP := c.inbound.RemoteAddr().(*net.TCPAddr)
	if !isTCP {
		return netip.Addr{}
	}
	return reached.AddrPort().Addr().Unmap()
}

func (c *clientConnection) Close() error {
	c.commands.close()
	defer c.commands.running.Wait()
	return c.client.Close()
}
