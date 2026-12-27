package ssh

import (
	"context"
	"fmt"
	"io"

	gossh "golang.org/x/crypto/ssh"
)

// maxExecOutput is far above the one line Exec is for.
const maxExecOutput = 64 * 1024

// Executor runs a command beside the shells of a connection, without a PTY and
// out of the sight of the user. It is for questions about the server, such as
// which login shell the user has (issue #13), never for commands of the agent.
//
//	output, err := connection.Exec(ctx, `echo "$SHELL"`)
type Executor interface {
	// Exec returns the standard output, cut at 64 KiB. It returns when ctx ends
	// and leaves the connection open.
	Exec(ctx context.Context, command string) (string, error)
}

// Exec implements Executor.
func (c *clientConnection) Exec(ctx context.Context, command string) (string, error) {
	channel, err := c.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("open a channel for a command: %w", err)
	}
	defer func() { _ = channel.Close() }()
	defer context.AfterFunc(ctx, func() { _ = channel.Close() })()
	output, err := readCommand(channel, command)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return output, err
}

func readCommand(channel *gossh.Session, command string) (string, error) {
	stdout, err := channel.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("open the output of a command: %w", err)
	}
	if err := channel.Start(command); err != nil {
		return "", fmt.Errorf("start a command: %w", err)
	}
	output, err := io.ReadAll(io.LimitReader(stdout, maxExecOutput))
	if err != nil {
		return "", fmt.Errorf("read the output of a command: %w", err)
	}
	return string(output), nil
}
