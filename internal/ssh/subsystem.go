package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"

	gossh "golang.org/x/crypto/ssh"
)

// ErrNoSubsystem means that the server refused to start a subsystem, as one without SFTP
// does.
var ErrNoSubsystem = errors.New("the server does not offer the subsystem")

// subsystemStream is the standard input and output of one subsystem channel.
type subsystemStream struct {
	io.Reader
	io.WriteCloser
	channel *gossh.Session
}

// Close ends the channel, which also releases a Read that waits.
func (s subsystemStream) Close() error { return s.channel.Close() }

// OpenSubsystem starts a named subsystem, such as "sftp", on a channel of its
// own (issue #24).
func (c *clientConnection) OpenSubsystem(ctx context.Context, name string) (io.ReadWriteCloser, error) {
	channel, err := c.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("open a channel for the subsystem %q: %w", name, err)
	}
	stopWatching := context.AfterFunc(ctx, func() { _ = channel.Close() })
	stream, err := startSubsystem(channel, name)
	if !stopWatching() {
		return nil, context.Cause(ctx)
	}
	if err != nil {
		_ = channel.Close()
		return nil, err
	}
	return stream, nil
}

func startSubsystem(channel *gossh.Session, name string) (io.ReadWriteCloser, error) {
	input, err := channel.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open the input of the subsystem %q: %w", name, err)
	}
	output, err := channel.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open the output of the subsystem %q: %w", name, err)
	}
	if err := channel.RequestSubsystem(name); err != nil {
		return nil, fmt.Errorf("start the subsystem %q: %w", name, refusedSubsystem(err))
	}
	return subsystemStream{Reader: output, WriteCloser: input, channel: channel}, nil
}

// refusedSubsystem tells the answer of the server from a connection that ended.
func refusedSubsystem(err error) error {
	if errors.Is(err, io.EOF) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrNoSubsystem, err)
}
