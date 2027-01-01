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

// channelStream is the standard input and output of what runs on one channel.
type channelStream struct {
	io.Reader
	io.WriteCloser
	channel *gossh.Session
}

// Close ends the channel, which also releases a Read that waits.
func (s channelStream) Close() error { return s.channel.Close() }

// OpenSubsystem starts a named subsystem, such as "sftp", on a channel of its
// own (issue #24).
func (c *clientConnection) OpenSubsystem(ctx context.Context, name string) (io.ReadWriteCloser, error) {
	return c.openStream(ctx, func(channel *gossh.Session) error {
		if err := channel.RequestSubsystem(name); err != nil {
			return fmt.Errorf("start the subsystem %q: %w", name, refusedSubsystem(err))
		}
		return nil
	})
}

// OpenCommand starts command on a channel of its own, without a PTY.
func (c *clientConnection) OpenCommand(ctx context.Context, command string) (io.ReadWriteCloser, error) {
	return c.openStream(ctx, func(channel *gossh.Session) error {
		if err := channel.Start(command); err != nil {
			return fmt.Errorf("start a command: %w", err)
		}
		return nil
	})
}

func (c *clientConnection) openStream(ctx context.Context, start func(*gossh.Session) error) (io.ReadWriteCloser, error) {
	channel, err := c.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("open a channel: %w", err)
	}
	stopWatching := context.AfterFunc(ctx, func() { _ = channel.Close() })
	stream, err := startStream(channel, start)
	if !stopWatching() {
		return nil, context.Cause(ctx)
	}
	if err != nil {
		_ = channel.Close()
		return nil, err
	}
	return stream, nil
}

func startStream(channel *gossh.Session, start func(*gossh.Session) error) (io.ReadWriteCloser, error) {
	input, err := channel.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open the input of a channel: %w", err)
	}
	output, err := channel.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open the output of a channel: %w", err)
	}
	if err := start(channel); err != nil {
		return nil, err
	}
	return channelStream{Reader: output, WriteCloser: input, channel: channel}, nil
}

// refusedSubsystem tells the answer of the server from a connection that ended.
func refusedSubsystem(err error) error {
	if errors.Is(err, io.EOF) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrNoSubsystem, err)
}
