package session

import (
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// EndNoReply means the server stopped answering keepalive probes, so the
// connection was given up on.
//
//	if reason == session.EndNoReply { /* the network is gone */ }
const EndNoReply EndReason = "no_reply"

// WithKeepalive changes how sessions are probed, which by default is
// ssh.Keepalive{}. Call it before the first Open.
//
//	sessions := session.NewService(dialer, observer).WithKeepalive(ssh.Keepalive{Interval: time.Second})
func (s *Service) WithKeepalive(keepalive ssh.Keepalive) *Service {
	s.keepalive = keepalive
	return s
}

// watchLiveness probes the connection of a session until it ends. The returned
// function waits for that, after the session's context was cancelled.
func (s *Service) watchLiveness(opened *liveSession) (wait func()) {
	var watching sync.WaitGroup
	watching.Go(func() {
		// The error needs no handling: silence is reported through the callback,
		// and a broken connection ends the shell by itself.
		_ = s.keepalive.Watch(opened.ctx, opened.connection, func() {
			opened.unanswered.Store(true)
			slog.Warn("session_keepalive_unanswered", "session_id", opened.id)
		})
	})
	return watching.Wait
}
