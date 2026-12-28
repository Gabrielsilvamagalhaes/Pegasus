package session

import (
	"bytes"
	"context"
	"regexp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

// sudoWatch follows the prompt of sudo through the output of one command of an
// agent. The mutex of the terminal guards it.
//
// The output is hostile: a program can read SUDO_PROMPT and print it. So the text
// alone only raises the question, which answerSudo looks into.
type sudoWatch struct {
	source sudoSource
	// told is the state that was announced last.
	told SudoPromptState

	// isApproved is whether the user approved the command knowing that it runs
	// sudo, and the agent typed nothing into it since.
	isApproved bool
	// isSole is whether the command is that sudo and nothing else, so that nothing but
	// the shell can read what sudo did not.
	isSole bool
	// typedTo is the sudo that got the saved password, which is typed only once
	// for a command.
	typedTo processID
	// afterUse is the start of the output since then, to tell a refusal, and
	// isRefused is what it told. isSettled is set by the next prompt: what a sudo
	// says from there on is about another password. isReported is set once the
	// source knows of the refusal.
	afterUse                         []byte
	isRefused, isSettled, isReported bool
	isNoticed                        bool

	// tail is the end of the output, and isAsking whether it is the prompt.
	// prompts counts them, and isOpen is set until somebody looked at this one.
	tail             []byte
	isAsking, isOpen bool
	prompts          int
	// isConfirmed means that sudo itself reads the terminal and waits for the
	// user, whose keys are a password then.
	isConfirmed bool
	// isAnswering is set while followSudo looks for the password and for who reads
	// the terminal.
	isAnswering bool
	state       SudoPromptState
}

// maxAfterUse is far more than what sudo says about a wrong password.
const maxAfterUse = 512

// sudoGaveUp is how sudo ends after the last try: "sudo: 1 incorrect password
// attempt", or "sudo: Maximum 3 incorrect ..." for sudo-rs, in any language.
var sudoGaveUp = regexp.MustCompile(`(?m)^sudo: (?:\S+ )?[0-9]+ `)

// beginSudo runs under the mutex, with the command that was just taken.
func (t *commandTerminal) beginSudo(ctx context.Context) {
	t.sudo = sudoWatch{
		source: t.sudo.source, told: t.sudo.told,
		isApproved: isApprovedSudo(ctx, t.run.command), isSole: policy.IsSoleSudo(t.run.command),
	}
	t.run.isApprovedSudo = t.sudo.isApproved
	if t.sudo.isApproved {
		t.ticket = ticketInUse
	}
}

// showWatched is show, which records the output for the agent and leaves the line of
// the password out, see sudoFilter. It then looks for the prompt in all of it.
func (t *commandTerminal) showWatched(raw []byte) []byte {
	if t.phase != phaseRunning || t.control == nil || t.control.isUser() {
		return t.show(raw)
	}
	shown := t.show(raw)
	if t.sudo.note(raw, t.sudoPrompt) {
		t.enter(t.phase) // wakes followSudo
	}
	return shown
}

// note returns whether something changed that somebody has to look at.
func (s *sudoWatch) note(raw []byte, prompt string) (isNews bool) {
	wasAsking, wasRefused := s.isAsking, s.isRefused
	s.noteOutcome(raw)
	if wasAsking && s.isConfirmed && isPasswordFeedback(raw) {
		return false
	}
	s.tail = append(s.tail, raw...)
	s.tail = bytes.Clone(s.tail[max(0, len(s.tail)-len(prompt)):])
	s.isAsking = string(s.tail) == prompt
	if s.isAsking {
		s.prompts++
		s.isOpen, s.isConfirmed, s.state = true, false, SudoNotAsking
	}
	return s.isAsking || wasAsking || s.isRefused != wasRefused
}

// isPasswordFeedback holds for what sudo draws with the option pwfeedback.
func isPasswordFeedback(raw []byte) bool { return len(bytes.Trim(raw, "*\b ")) == 0 }

// noteOutcome finds the line of a sudo that gave up on the password it got. A sudo
// that asks again is told by its process, in settleSudo. Output that forges the
// line only has the user type the password.
func (s *sudoWatch) noteOutcome(raw []byte) {
	if s.typedTo == "" || s.isSettled || len(s.afterUse) >= maxAfterUse {
		return
	}
	s.afterUse = append(s.afterUse, raw[:min(len(raw), maxAfterUse-len(s.afterUse))]...)
	s.isRefused = sudoGaveUp.Match(s.afterUse)
}

// isSudoAsking runs under the mutex.
func (t *commandTerminal) isSudoAsking() bool {
	return t.sudo.isAsking && t.phase == phaseRunning && t.control != nil && !t.control.isUser()
}

func (t *commandTerminal) sudoState() SudoPromptState {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.shownSudoState()
}

// shownSudoState runs under the mutex.
func (t *commandTerminal) shownSudoState() SudoPromptState {
	switch {
	case t.isSudoAsking():
		return t.sudo.state
	case t.isWithholding():
		return SudoPasswordMisdirected
	case t.ticket == ticketLeft:
		return SudoTicketLeft
	default:
		return SudoNotAsking
	}
}

// takesPassword holds for keys the user types for the sudo they approved. They do
// not take the terminal from the agent, so that the command ends as any other and
// its call returns. The agent reads nothing of that line. It needs a confirmed
// prompt: at any other one the first key takes the terminal. So do the keys that
// are no password, such as Ctrl+C.
func (t *commandTerminal) takesPassword(keys []byte) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if !t.isSudoAsking() || !t.sudo.isConfirmed {
		return false
	}
	typed, isEntered := bytes.CutSuffix(keys, []byte("\r"))
	if bytes.ContainsFunc(typed, isNoPasswordKey) {
		return false
	}
	if isEntered {
		t.sudo.isConfirmed, t.sudo.state = false, SudoNotAsking
		t.restartSilence()
		t.enter(t.phase)
	}
	return true
}

// isNoPasswordKey leaves the keys that correct the line: Backspace and Ctrl+U.
func isNoPasswordKey(char rune) bool {
	return char < ' ' && char != '\b' && char != '\x15'
}
