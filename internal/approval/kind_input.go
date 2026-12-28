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
	// Screen is the end of what the terminal shows, as the agent reads it.
	Screen string
}

// RequestText returns the summary line by line, in the order the interface reads it in: how
// many lines the command has comes before it, and the screen takes the rest.
//
//	request.Text = summary.RequestText()
func (s InputSummary) RequestText() string {
	state := "first"
	if s.IsRepeated {
		state = "repeated"
	}
	commandLines := strings.Count(s.Command, "\n") + 1
	return strings.Join([]string{state, s.Text, s.Keys, strconv.Itoa(commandLines), s.Command, s.Screen}, "\n")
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
