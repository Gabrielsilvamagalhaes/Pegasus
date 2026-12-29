package ssh

import (
	"context"
	"fmt"

	gossh "golang.org/x/crypto/ssh"
)

// Program is a command on a PTY of its own, see Connection.OpenProgram.
//
//	program, err := connection.OpenProgram(ctx, "top", ssh.WindowSize{Columns: 80, Rows: 24})
//	defer program.Close()
type Program interface {
	Shell
	// Close kills the program.
	Close() error
}

type channelProgram struct{ *channelShell }

// Close signals too: sshd ends a channel only once its program ended (issue #22). A
// server that knows no signals still hangs up the PTY.
func (p channelProgram) Close() error {
	_ = p.channel.Signal(gossh.SIGKILL)
	return p.channel.Close()
}

// OpenProgram implements Connection.
func (c *clientConnection) OpenProgram(ctx context.Context, command string, size WindowSize) (Program, error) {
	if err := size.Validate(); err != nil {
		return nil, err
	}
	channel, err := c.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("open a channel for a program: %w", err)
	}
	stopWatching := context.AfterFunc(ctx, func() { _ = channel.Close() })
	shell, err := startShell(channel, size, func() error { return channel.Start(command) })
	if !stopWatching() {
		return nil, context.Cause(ctx)
	}
	if err != nil {
		_ = channel.Close()
		return nil, err
	}
	return channelProgram{shell}, nil
}
