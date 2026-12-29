package session

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNotAtPrompt means that a line for the shell of the user would go to something else,
// or that nobody can tell: a program runs, the user typed something, the agent has the
// terminal, or the session has no shell integration.
var ErrNotAtPrompt = errors.New("the shell of the user is not at an empty prompt")

// EnterAtPrompt types line and Enter as the user, who asked for it in the interface. It
// types nothing and fails with ErrNotAtPrompt unless the shell is known to wait at an
// empty prompt of theirs.
//
//	err := sessions.EnterAtPrompt(id, "cd '/var/log'")
//	if errors.Is(err, session.ErrNotAtPrompt) { copyInstead() }
func (s *Service) EnterAtPrompt(id ID, line string) error {
	target, err := s.find(id)
	if err != nil {
		return err
	}
	if strings.ContainsFunc(line, func(char rune) bool { return !isVisible(char) }) {
		return fmt.Errorf("line %q for session %q: expected visible characters alone", line, id)
	}
	if target.terminal == nil {
		return fmt.Errorf("%w: session %q has no shell integration", ErrNotAtPrompt, id)
	}
	defer target.control.announce()
	return target.terminal.enterAtPrompt(line)
}

// enterAtPrompt holds typing, so that no key comes between the look at the prompt and
// the line.
func (t *commandTerminal) enterAtPrompt(line string) error {
	t.typing.Lock()
	defer t.typing.Unlock()
	if !t.isAtPromptOfUser() {
		return fmt.Errorf("%w: session %q", ErrNotAtPrompt, t.session)
	}
	return t.passOn([]byte(line + "\r"))
}

func (t *commandTerminal) isAtPromptOfUser() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	isAgents := t.control.current().Controller == ControllerAgent
	return !isAgents && t.phase == phaseIdle && t.lines.arePast() && len(t.outbox) == 0
}
