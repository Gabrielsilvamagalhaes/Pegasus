package mcp

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/refusal"
)

const (
	// maxClients keeps agents from using up the file descriptors that the SSH
	// sessions and the database need. It is far above what a person runs.
	maxClients = 32
	// maxRefusals bounds the agents being told that the server is full.
	maxRefusals = 8

	refusalTimeout = 5 * time.Second
	refusalBytes   = 1 << 20
	tooManyText    = "Pegasus has too many agents connected"

	minAcceptWait = 5 * time.Millisecond
	maxAcceptWait = time.Second
)

// slots counts what may exist at the same time.
type slots chan struct{}

func (s slots) take() bool {
	select {
	case s <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s slots) free() { <-s }

// acceptPatiently waits out failures, such as running out of file descriptors,
// that end by themselves: giving up would cut the agents off until the
// application restarts. Only the end of ctx or a closed listener is final.
func acceptPatiently(ctx context.Context, listener net.Listener) (net.Conn, error) {
	for wait := minAcceptWait; ; wait = min(2*wait, maxAcceptWait) {
		connection, err := listener.Accept()
		if err == nil || errors.Is(err, net.ErrClosed) {
			return connection, err
		}
		slog.Warn("agent_accept_failed", "error", err.Error(), "retry_ms", wait.Milliseconds())
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
}

// admit serves the agent when there is room. Otherwise it says so, and when
// even too many are being told, it hangs up.
func (s *Server) admit(ctx context.Context, connection net.Conn, door Door) {
	if s.seats.take() {
		defer s.seats.free()
		s.serveClient(ctx, connection, door)
		return
	}
	defer func() { _ = connection.Close() }()
	slog.Warn("agent_refused", "reason", tooManyText, "max_clients", maxClients)
	if s.refusals.take() {
		defer s.refusals.free()
		refuseClient(ctx, connection)
	}
}

// refuseClient ends when the agent hangs up, or soon after if it does not.
func refuseClient(ctx context.Context, connection net.Conn) {
	defer context.AfterFunc(ctx, func() { _ = connection.Close() })()
	if err := connection.SetDeadline(time.Now().Add(refusalTimeout)); err != nil {
		return
	}
	// The agent is gone or too slow when this fails, and it is leaving anyway.
	_ = refusal.AnswerRequests(io.LimitReader(connection, refusalBytes), connection, tooManyText)
}
