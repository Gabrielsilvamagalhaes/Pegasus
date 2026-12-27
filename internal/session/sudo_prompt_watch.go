package session

import (
	"bytes"
	"context"
	"regexp"
	"slices"
	"strings"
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

	run *commandRun
	// isApproved is whether the user approved run knowing that it runs sudo.
	isApproved bool
	// isUsed is set by the one time the saved password is typed for run.
	isUsed bool
	// afterUse is the start of the output since then, to tell a refusal, and
	// isRefused is what it told. isReported is set once the source knows.
	afterUse              []byte
	isRefused, isReported bool
	isNoticed             bool

	// tail is the end of the output, and isAsking whether it is the prompt.
	// prompts counts them, and isOpen is set until somebody looked at this one.
	tail             []byte
	isAsking, isOpen bool
	prompts          int
	// isConfirmed means that sudo itself reads the terminal and waits for the
	// user, whose keys are a password then.
	isConfirmed bool
	// isSecret is set from there, or from typing the password, to the end of the
	// line: the agent reads nothing of that.
	isSecret bool
	state    SudoPromptState
}

// maxAfterUse is far more than what sudo says about a wrong password.
const maxAfterUse = 512

// sudoGaveUp is how sudo ends after the last try: "sudo: 1 incorrect password
// attempt", or "sudo: Maximum 3 incorrect ..." for sudo-rs, in any language.
var sudoGaveUp = regexp.MustCompile(`(?m)^sudo: (?:\S+ )?[0-9]+ `)

// beginSudo runs under the mutex, with the command that was just taken.
func (t *commandTerminal) beginSudo(ctx context.Context) {
	t.sudo = sudoWatch{
		source: t.sudo.source, told: t.sudo.told, run: t.run, isApproved: isApprovedSudo(ctx, t.run.command),
	}
}

// showWatched is show, which records the output for the agent, without what is on
// the line of a password.
func (t *commandTerminal) showWatched(raw []byte) []byte {
	if t.phase != phaseRunning || t.control == nil || t.control.isUser() || t.run == nil || t.sudo.run != t.run {
		return t.show(raw)
	}
	before, secret := len(t.run.raw), t.sudo.secretPart(raw)
	shown := t.show(raw)
	t.run.raw = slices.Delete(t.run.raw, before, before+secret)
	if t.sudo.note(raw, t.sudoPrompt) {
		t.enter(t.phase) // wakes followSudo
	}
	return shown
}

// secretPart returns how much of the output is still on the line of a password.
func (s *sudoWatch) secretPart(raw []byte) int {
	if !s.isSecret {
		return 0
	}
	end := bytes.IndexAny(raw, "\r\n")
	if end < 0 {
		return len(raw)
	}
	s.isSecret = false
	return end
}

// note returns whether something changed that somebody has to look at.
func (s *sudoWatch) note(raw []byte, prompt string) (isNews bool) {
	wasAsking, wasRefused := s.isAsking, s.isRefused
	s.noteOutcome(raw, prompt)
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

// noteOutcome tells a refusal from a line with more than one sudo by the one line
// that sudo prints before it asks again. The words depend on the language. Output
// that forges it only has the user type the password.
func (s *sudoWatch) noteOutcome(raw []byte, prompt string) {
	if !s.isUsed || s.isRefused || len(s.afterUse) >= maxAfterUse {
		return
	}
	s.afterUse = append(s.afterUse, raw[:min(len(raw), maxAfterUse-len(s.afterUse))]...)
	said, isAskingAgain := strings.CutSuffix(string(s.afterUse), prompt)
	lines := strings.FieldsFunc(said, func(char rune) bool { return char == '\r' || char == '\n' })
	s.isRefused = isAskingAgain && len(lines) == 1 || sudoGaveUp.MatchString(said)
}

// isSudoAsking runs under the mutex.
func (t *commandTerminal) isSudoAsking() bool {
	return t.sudo.isAsking && t.sudo.run == t.run && t.phase == phaseRunning && !isClosed(t.run.ended) &&
		t.control != nil && !t.control.isUser()
}

func (t *commandTerminal) sudoState() SudoPromptState {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.shownSudoState()
}

// shownSudoState runs under the mutex.
func (t *commandTerminal) shownSudoState() SudoPromptState {
	if !t.isSudoAsking() {
		return SudoNotAsking
	}
	return t.sudo.state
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
		t.enter(t.phase)
	}
	return true
}

// isNoPasswordKey leaves the keys that correct the line: Backspace and Ctrl+U.
func isNoPasswordKey(char rune) bool {
	return char < ' ' && char != '\b' && char != '\x15'
}
