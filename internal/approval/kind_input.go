package approval

import (
	"strconv"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// InputKind is text or keys to type into a command that runs. It is asked about every
// time: no answer to it is kept, as the next question of the program is another one
// (issue #21).
const InputKind Kind = "input"

// Why the request about an input says that it can run as root (issue #21).
const (
	// InputSudoUnlocked means that sudo asks for no password while the command runs, or may
	// not. Any program can use that, so the text of the input does not matter.
	InputSudoUnlocked Reason = "input_sudo_unlocked"
	// InputLineEdited means that keys changed the line that Enter hands over: it can be
	// another than the text shows.
	InputLineEdited Reason = "input_line_edited"
	// InputHiddenCommand means that a shell could build a command of the text that Pegasus
	// does not see, such as sudo. So could it of "it's", which is a common answer.
	InputHiddenCommand Reason = "input_hidden_command"
)

// InputSummary is what the user is shown of an input. Text and Keys hold no line
// break.
//
//	approval.InputSummary{Text: "y", Keys: "enter", Command: "apt upgrade", Screen: "Continue? [Y/n] "}
type InputSummary struct {
	// IsRepeated is set when the screen changed under an earlier request for the same
	// input, which counts for nothing anymore.
	IsRepeated bool
	Text       string
	// Keys are names with spaces in between, pressed after Text.
	Keys    string
	Command string
	// Marked are the parts of Screen in reverse video, one line each.
	Marked []string
	// Screen is the end of what the terminal shows, as the agent reads it. It and Marked are
	// empty beside Request.Screen, which goes on while the request waits.
	Screen string
}

// maxMarkedBytes is far more than the entry of a menu has.
const maxMarkedBytes = 1000

// RequestText returns the summary line by line, in the order the interface reads it in: how
// many lines the command has comes before it, and so for what is marked. The screen takes
// the rest.
//
//	request.Text = summary.RequestText()
func (s InputSummary) RequestText() string {
	state := "first"
	if s.IsRepeated {
		state = "repeated"
	}
	commandLines := strings.Count(s.Command, "\n") + 1
	lines := []string{state, s.Text, s.Keys, strconv.Itoa(commandLines), s.Command, strconv.Itoa(len(s.Marked))}
	for _, marked := range s.Marked {
		lines = append(lines, strings.ToValidUTF8(marked[:min(len(marked), maxMarkedBytes)], ""))
	}
	return strings.Join(append(lines, s.Screen), "\n")
}

// WithdrawInput takes back what waits for the user about an input in a session,
// because the screen they would decide by is gone. The session may ask again at once.
//
//	queue.WithdrawInput(view.ID)
func (q *Queue) WithdrawInput(id session.ID) {
	for _, pending := range q.Pending() {
		if pending.SessionID == id && pending.Kind == InputKind {
			_ = q.settle(pending.ID, Decision{Verdict: Withdrawn})
		}
	}
}
