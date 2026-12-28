package session

import (
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

// HandBackBlock is why the user cannot hand the terminal back right now. The
// interface explains each one under takeover.blocked.
//
//	if control.Blocked == session.BlockCommandRunning { explainThatACommandRuns() }
type HandBackBlock string

// The user hands a terminal back at a clean prompt only: one of the shell itself,
// that came after every key they typed. Anywhere else the first command of the
// agent would be typed into whatever runs there.
const (
	// NotBlocked is also for a session without shell integration, where nothing is
	// ever typed for the agent.
	NotBlocked HandBackBlock = ""
	// BlockCommandRunning means that no prompt came since the last line.
	BlockCommandRunning HandBackBlock = "command_running"
	// BlockOtherPrompt means that something else than the shell of the session
	// shows a prompt: a program, or a shell in its place. After "exec bash", or
	// when the shell lost its prompt hook, the terminal never goes back.
	BlockOtherPrompt HandBackBlock = "other_prompt"
	// BlockLineWaiting means that keys waited for the shell when it showed its
	// prompt. A line among them runs next, and brings another prompt. Keys that were
	// no line bring none, and the one after Ctrl+C will do.
	BlockLineWaiting HandBackBlock = "line_waiting"
	// BlockPromptUnknown means that something changed the hooks the shell tells
	// about its prompt with. They are back since, so the next prompt will do.
	BlockPromptUnknown HandBackBlock = "prompt_unknown"
	// BlockPromptOutdated means that the prompt may be older than a key of the
	// user. The one after Ctrl+C will do.
	BlockPromptOutdated HandBackBlock = "prompt_outdated"
)

// ErrPromptNotClean means that the terminal was not handed back, see
// HandBackBlock. It comes in a *HandBackError.
var ErrPromptNotClean = errors.New("the terminal shows no clean prompt")

// HandBackError tells why a terminal was not handed back.
//
//	var refused *session.HandBackError
//	if errors.As(err, &refused) { explain(refused.Block) }
type HandBackError struct{ Block HandBackBlock }

// Error implements error.
//
//	(&session.HandBackError{Block: session.BlockLineWaiting}).Error()
func (e *HandBackError) Error() string { return ErrPromptNotClean.Error() + ": " + string(e.Block) }

// Unwrap returns ErrPromptNotClean.
//
//	errors.Is(&session.HandBackError{}, session.ErrPromptNotClean) // true
func (e *HandBackError) Unwrap() error { return ErrPromptNotClean }

// What the prompt marker says about the prompt. The shell finds out before it
// shows it, by itself: Pegasus sends nothing to ask.
const (
	promptWithInput = 0
	promptIsClean   = 1
)

// noteLineStart is the shell taking a line of the user: the one that takes a
// command of the agent prints no such marker. If they handed the terminal back in
// between, it is theirs again, as with any key. Until the shell says that it got
// the keys that announce a command, they may be going to that line, and then the
// command is not given to anybody.
func (t *commandTerminal) noteLineStart() {
	isSending := t.phase == phaseSending && !t.run.isAsked
	if t.phase != phaseIdle && t.phase != phaseBusy && !isSending {
		return
	}
	t.noted = &Mark{Kind: MarkLineStarted}
	t.lines.take()
	if t.control.take() {
		t.yieldToUser()
	}
	if t.phase == phaseSending {
		t.loseTrigger()
		return
	}
	t.enter(phaseBusy)
}

// loseTrigger ends the wait for a shell that does something else, which must get
// the keys of the user and be seen.
func (t *commandTerminal) loseTrigger() {
	t.takeBack()
	t.endRun(t.run, 0, false)
	t.enter(phaseBusy)
	t.stopHiding()
	t.releaseHeld()
}

// noteOtherPrompt runs with all output.
func (t *commandTerminal) noteOtherPrompt(raw []byte) {
	isProgram := t.phase == phaseRunning || t.phase == phaseBusy && t.lines.isTaken
	if isProgram && t.lines.noteEditor(raw) {
		t.control.noteBlock(t.handBackBlock())
	}
}

// notePrompt frees the terminal at a clean prompt that is past the user, and at
// any while they typed nothing: then nothing of theirs can be waiting.
func (t *commandTerminal) notePrompt(marker osc133.Marker) {
	t.lines.pass(t.phase != phaseIdle && t.phase != phaseBusy)
	isClean := marker.HasNumber && marker.Number == promptIsClean
	isUntouched := !t.lines.isEntered && t.lines.arePast()
	switch {
	case isUntouched, isClean && t.lines.arePast():
		t.lines.isEntered = false
		t.recordReadable(t.passwordLine.pass()) // from before this prompt
		t.isUnseen = t.isUnseen && !isClean
		t.enter(phaseIdle)
		return
	case isClean:
		t.lines.block = BlockPromptOutdated
	case marker.HasNumber && marker.Number == promptWithInput:
		t.lines.block = BlockLineWaiting
	default:
		t.lines.block = BlockPromptUnknown
	}
	t.enter(phaseBusy)
}

func (t *commandTerminal) handBackBlock() HandBackBlock {
	isProgram := t.phase == phaseRunning || t.phase == phaseBusy && t.lines.block == BlockCommandRunning
	switch {
	case t.phase == phaseUnavailable, t.phase == phaseIdle && t.lines.arePast():
		return NotBlocked
	case t.phase == phaseIdle:
		return BlockPromptOutdated
	case isProgram && t.lines.hasOtherPrompt:
		return BlockOtherPrompt
	case t.phase == phaseBusy && t.lines.block != NotBlocked:
		return t.lines.block
	default:
		return BlockCommandRunning
	}
}

// handBack lets the agent type again, once sudo forgot the user, and read what the
// terminal showed since they took over. A key that is being typed comes first.
func (t *commandTerminal) handBack() error {
	t.typing.Lock()
	defer t.typing.Unlock()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	isHandOver := t.control.isUser() && t.control.hasAgent()
	if block := t.handBackBlock(); block != NotBlocked && isHandOver {
		return &HandBackError{Block: block}
	}
	if err := t.control.giveBack(); err != nil || !isHandOver {
		return err
	}
	t.ticket = ticketOfUser
	t.enter(t.phase) // wakes followTicket
	return nil
}
