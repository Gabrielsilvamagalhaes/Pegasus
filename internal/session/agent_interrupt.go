package session

import (
	"errors"
	"fmt"
)

// InterruptAgentSessions types Ctrl+C in every session an agent opened, also one
// whose agent left, and in those of the user that an agent controls at that moment.
// It never does in another one of the user: what runs there is theirs. It returns
// how many got it. Sessions that ended meanwhile are no failure (issue #17).
//
//	sent, err := registry.InterruptAgentSessions()
func (r *Registry) InterruptAgentSessions() (int, error) {
	sent := 0
	var failures []error
	for _, entry := range r.List() {
		isSent, err := r.interrupt(entry)
		if isSent {
			sent++
		}
		if err != nil && !errors.Is(err, ErrUnknownSession) {
			failures = append(failures, fmt.Errorf("interrupt session %q: %w", entry.SessionID, err))
		}
	}
	return sent, errors.Join(failures...)
}

func (r *Registry) interrupt(entry Entry) (isSent bool, err error) {
	if entry.Opener == OpenerAgent {
		err := r.sessions.Write(entry.SessionID, []byte(interruptKey))
		return err == nil, err
	}
	live, err := r.sessions.find(entry.SessionID)
	if err != nil || live.terminal == nil {
		return false, err
	}
	defer live.control.announce()
	return live.terminal.interruptAgent()
}

// interruptAgent decides while it holds the keys of the user back, so that Ctrl+C
// never ends something they started in between.
func (t *commandTerminal) interruptAgent() (isSent bool, err error) {
	t.typing.Lock()
	defer t.typing.Unlock()
	if t.control == nil || t.control.isUser() {
		return false, nil
	}
	err = t.passOn([]byte(interruptKey))
	return err == nil, err
}
