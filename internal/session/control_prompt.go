package session

import (
	"bytes"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

// HandBackBlock is why the user cannot hand the terminal back right now. The
// interface explains each one under takeover.blocked.
//
//	if control.Blocked == session.BlockCommandRunning { explainThatACommandRuns() }
type HandBackBlock string

// The user hands a terminal back at a clean prompt only: one of the shell itself,
// with nothing typed that it still has to read. Anywhere else the first command
// of the agent would be typed into whatever runs there.
const (
	// NotBlocked is also for a session without shell integration, where nothing is
	// ever typed for the agent.
	NotBlocked HandBackBlock = ""
	// BlockCommandRunning means that no prompt came since the last line.
	BlockCommandRunning HandBackBlock = "command_running"
	// BlockLineWaiting means that a line waited for the shell when it showed its
	// prompt. The shell runs it next.
	BlockLineWaiting HandBackBlock = "line_waiting"
	// BlockPromptUnknown means that something changed the hooks the shell tells
	// about its prompt with. They are back since, so the next prompt will do.
	BlockPromptUnknown HandBackBlock = "prompt_unknown"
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

// userLines is about the lines the user entered since the last clean prompt.
type userLines struct {
	// isEntered is set by the first of them.
	isEntered bool
	// isAhead is set by one that the shell was not at its prompt for. It may still
	// be on its way to the server, after the prompt that seems to follow it.
	isAhead bool
	// recent is the end of the output since that prompt.
	recent []byte
	// block is why the terminal is busy.
	block HandBackBlock
}

// noteLines runs before the phase changes. A second line in the same keys is
// ahead of the shell as well.
func (t *commandTerminal) noteLines(keys []byte) {
	at := bytes.IndexAny(keys, entersLine)
	if at < 0 {
		return
	}
	isMore := bytes.ContainsAny(keys[at+1:], entersLine)
	t.lines = userLines{isEntered: true, isAhead: t.phase != phaseIdle || isMore, block: BlockCommandRunning}
}

// noteLineStart is the shell taking a line. At a prompt that seemed clean, it is
// one of the user that was still on its way. If they handed the terminal back in
// between, it is theirs again, as with any key. The line that runs a command of
// the agent starts in phaseSending.
func (t *commandTerminal) noteLineStart() {
	if t.phase != phaseIdle && t.phase != phaseBusy {
		return
	}
	t.lines.isEntered, t.lines.block = true, BlockCommandRunning
	t.enter(phaseBusy)
	if t.control.take() {
		t.yieldToUser()
	}
}

// noteEditorOutput finds a line typed ahead that the shell took and does not run
// yet, because it is only the first of a command. The line editor says so where
// bracketed paste is on, and nothing does where it is off.
func (t *commandTerminal) noteEditorOutput(raw []byte) {
	if t.phase != phaseIdle || !t.lines.isAhead {
		return
	}
	t.lines.recent = append(t.lines.recent, raw...)
	if bytes.Contains(t.lines.recent, []byte(editorOff)) {
		t.noteLineStart()
		return
	}
	t.lines.recent = bytes.Clone(t.lines.recent[max(0, len(t.lines.recent)-len(editorOff)+1):])
}

// notePrompt frees the terminal at a clean prompt, and at any while the user
// entered no line: then none can be waiting.
func (t *commandTerminal) notePrompt(marker osc133.Marker) {
	isClean := marker.HasNumber && marker.Number == promptIsClean
	t.lines.recent = nil
	switch {
	case isClean || !t.lines.isEntered:
		t.lines.isEntered = false
		t.enter(phaseIdle)
		return
	case marker.HasNumber && marker.Number == promptWithInput:
		t.lines.block = BlockLineWaiting
	default:
		t.lines.block = BlockPromptUnknown
	}
	t.enter(phaseBusy)
}

func (t *commandTerminal) handBackBlock() HandBackBlock {
	switch t.phase {
	case phaseIdle, phaseUnavailable:
		return NotBlocked
	case phaseBusy:
		return t.lines.block
	default:
		return BlockCommandRunning
	}
}

// handBack lets the agent type again, and read what the terminal showed since
// the user took over. arrive waits until the server has all that was typed.
func (t *commandTerminal) handBack(arrive func() error) error {
	if t.isLineAhead() {
		if err := arrive(); err != nil {
			return err
		}
	}
	t.typing.Lock()
	defer t.typing.Unlock()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if block := t.handBackBlock(); block != NotBlocked && t.control.isUser() {
		return &HandBackError{Block: block}
	}
	return t.control.giveBack()
}

func (t *commandTerminal) isLineAhead() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.lines.isAhead && t.handBackBlock() == NotBlocked
}
