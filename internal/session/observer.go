package session

import "context"

// EndReason is why a session ended.
//
//	if reason == session.EndConnectionLost { /* offer to reconnect */ }
type EndReason string

// The ways a session ends.
const (
	// EndClosed means Close or CloseAll ended it.
	EndClosed EndReason = "closed"
	// EndExited means the remote shell exited.
	EndExited EndReason = "exited"
	// EndConnectionLost means the connection dropped under a running shell.
	EndConnectionLost EndReason = "connection_lost"
)

// Observer is told what happens in every session. For one session the calls
// arrive in order and never overlap: SessionOpened, any number of
// SessionOutput, SessionEnded.
//
// Blocking in SessionOutput is the way to slow a session down: nothing more is
// read from the server until it returns. ctx ends when the session is closed,
// and the call must return then.
//
//	sessions := session.NewService(dialer, observer)
type Observer interface {
	// SessionOpened must return without blocking.
	SessionOpened(id ID)
	// SessionOutput receives raw terminal output. chunk is only valid during
	// the call.
	SessionOutput(ctx context.Context, id ID, chunk []byte)
	SessionEnded(ctx context.Context, id ID, reason EndReason)
}
