package sftpchannel

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// ErrNoSFTP means that the server of a session offers no SFTP.
var ErrNoSFTP = errors.New("the server offers no SFTP")

// Sessions opens SFTP channels on the connections of live sessions, without a login of
// their own. It checks no ownership.
//
//	channels := sftpchannel.NewSessions(registry)
type Sessions struct {
	registry *session.Registry
}

// NewSessions returns the channels of the sessions in registry.
//
//	channels := sftpchannel.NewSessions(registry)
func NewSessions(registry *session.Registry) Sessions { return Sessions{registry: registry} }

// Open starts SFTP on the connection of the session. It returns once ctx ends, whatever
// the server does.
//
//	client, err := channels.Open(ctx, entry.SessionID)
func (s Sessions) Open(ctx context.Context, id session.ID) (*Client, error) {
	tunnel, err := s.registry.Tunnel(id)
	if err != nil {
		return nil, err
	}
	stream, err := openStream(ctx, func() (io.ReadWriteCloser, error) { return tunnel.OpenSubsystem(ctx, "sftp") })
	if err != nil {
		return nil, fmt.Errorf("open SFTP in session %q: %w", id, err)
	}
	client, err := Start(ctx, stream)
	if err != nil {
		return nil, s.explain(ctx, id, err)
	}
	return client, nil
}

// explain tells a server that starts something else than SFTP, or nothing, from a
// session that ended or did not answer in time.
func (s Sessions) explain(ctx context.Context, id session.ID, failure error) error {
	if _, err := s.registry.Tunnel(id); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return failure
	}
	return fmt.Errorf("%w: session %q: %w", ErrNoSFTP, id, failure)
}

// opening is how the start of a subsystem or a command went.
type opening struct {
	stream io.ReadWriteCloser
	err    error
}

// openStream leaves a goroutine behind when the server does not answer at all. That one
// ends with the connection.
func openStream(ctx context.Context, open func() (io.ReadWriteCloser, error)) (io.ReadWriteCloser, error) {
	opened := make(chan opening)
	go func() {
		stream, err := open()
		select {
		case opened <- opening{stream, err}:
		case <-ctx.Done():
			if err == nil {
				_ = stream.Close()
			}
		}
	}()
	select {
	case arrived := <-opened:
		return arrived.stream, noSFTP(arrived.err)
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
}

func noSFTP(err error) error {
	if errors.Is(err, ssh.ErrNoSubsystem) {
		return fmt.Errorf("%w: %w", ErrNoSFTP, err)
	}
	return err
}
