package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"

	gossh "golang.org/x/crypto/ssh"
)

// maxExecOutput holds a list of some thousand containers (pull request #84).
const maxExecOutput = 1024 * 1024

// Executor runs a command beside the shells of a connection, without a PTY and
// out of the sight of the user. It is for questions about the server, such as
// which login shell the user has (issue #13), never for commands of the agent.
//
//	output, err := connection.Exec(ctx, `echo "$SHELL"`)
type Executor interface {
	// Exec returns the standard output, cut at 1 MiB, of a command that ended by
	// itself, with any exit code. It fails with ErrConnectionLost when the server
	// does not say that it did, because the output may lack its end. It returns
	// as soon as ctx ends, which kills the command, and leaves the connection open.
	Exec(ctx context.Context, command string) (string, error)
	// ExecInput is Exec for a command that reads input and then the end of it. This is how
	// a secret gets to a command: every user of the server can read the command itself.
	ExecInput(ctx context.Context, command, input string) (string, error)
}

// execAnswer is what Exec returns.
type execAnswer struct {
	output string
	err    error
}

// Exec implements Executor.
func (c *clientConnection) Exec(ctx context.Context, command string) (string, error) {
	return c.ExecInput(ctx, command, "")
}

// ExecInput implements Executor.
func (c *clientConnection) ExecInput(ctx context.Context, command, input string) (string, error) {
	answers := make(chan execAnswer, 1)
	isOpen := c.commands.start(func() {
		output, err := c.runCommand(ctx, command, input)
		if err != nil {
			output = "" // it may lack its end
		}
		answers <- execAnswer{output: output, err: err}
	})
	if !isOpen {
		return "", fmt.Errorf("run a command on a closed connection: %w", ErrConnectionLost)
	}
	select {
	case answer := <-answers:
		if ctx.Err() == nil {
			return answer.output, answer.err
		}
	case <-ctx.Done():
	}
	return "", ctx.Err()
}

// runCommand can go on after ctx ended, see runningCommands.
func (c *clientConnection) runCommand(ctx context.Context, command, input string) (string, error) {
	channel, err := c.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("open a channel for a command: %w", err)
	}
	defer func() { _ = channel.Close() }()
	defer killWith(ctx, channel)()
	return readCommand(channel, command, input)
}

func readCommand(channel *gossh.Session, command, input string) (string, error) {
	stdout, err := channel.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("open the output of a command: %w", err)
	}
	if err := startWithInput(channel, command, input); err != nil {
		return "", err
	}
	output, err := io.ReadAll(io.LimitReader(stdout, maxExecOutput))
	if err != nil {
		return "", fmt.Errorf("read the output of a command: %w", err)
	}
	if len(output) == maxExecOutput {
		return string(output), nil // the command may still be printing
	}
	return string(output), awaitExit(channel)
}

// startWithInput does not mind a command that ends without reading its input, which
// Session.Stdin would report as a failure of the command.
func startWithInput(channel *gossh.Session, command, input string) error {
	stdin, err := channel.StdinPipe()
	if err != nil {
		return fmt.Errorf("open the input of a command: %w", err)
	}
	if err := channel.Start(command); err != nil {
		return fmt.Errorf("start a command: %w", err)
	}
	_, _ = io.WriteString(stdin, input)
	_ = stdin.Close()
	return nil
}

// awaitExit tells output that is complete from the one of a channel that closed,
// or a connection that dropped, under the command: both end the output without an
// error (issue #22, f82).
func awaitExit(channel *gossh.Session) error {
	err := channel.Wait()
	var exit *gossh.ExitError
	if err == nil || errors.As(err, &exit) && exit.Signal() == "" {
		return nil
	}
	return fmt.Errorf("wait for a command: %w: %w", ErrConnectionLost, err)
}
