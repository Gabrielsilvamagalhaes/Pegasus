package session

import (
	"errors"
	"fmt"
)

// InterruptAgentSessions types Ctrl+C in every session an agent opened, also
// one whose agent left, and never in one of the user. It returns how many got
// it. Sessions that ended meanwhile are no failure (issue #17).
//
//	sent, err := registry.InterruptAgentSessions()
func (r *Registry) InterruptAgentSessions() (int, error) {
	sent := 0
	var failures []error
	for _, entry := range r.List() {
		if entry.Opener != OpenerAgent {
			continue
		}
		err := r.sessions.Write(entry.SessionID, []byte(interruptKey))
		switch {
		case err == nil:
			sent++
		case !errors.Is(err, ErrUnknownSession):
			failures = append(failures, fmt.Errorf("interrupt session %q: %w", entry.SessionID, err))
		}
	}
	return sent, errors.Join(failures...)
}
