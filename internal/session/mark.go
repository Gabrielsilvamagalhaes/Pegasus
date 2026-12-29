package session

import (
	"context"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

// MarkKind is what a Mark stands for.
//
//	if mark.Kind == session.MarkPrompt { showDirectory(mark.Directory) }
type MarkKind string

// The places in the output of a session where a block of a command starts, or
// one of its parts.
const (
	// MarkPrompt is where the shell draws a new prompt. It has the exit code of the
	// line before it, and the directory. A line before it that ran nothing leaves the
	// exit code of an earlier one.
	MarkPrompt MarkKind = "prompt"
	// MarkLineStarted is where the output of a line of the user starts.
	MarkLineStarted MarkKind = "line_started"
	// MarkCommandStarted is where the output of a command of the agent starts, and
	// MarkCommandEnded where it ends, with its exit code.
	MarkCommandStarted MarkKind = "command_started"
	MarkCommandEnded   MarkKind = "command_ended"
)

// Mark is a place in the output of a session that the shell itself told about, with
// an ID that nothing else has. It goes beside the output and not in it, so nothing
// that a program prints can pass for one.
//
//	session.Mark{Offset: 12, Kind: session.MarkPrompt, ExitCode: 1, HasExitCode: true, Directory: "/srv"}
type Mark struct {
	// Offset is how many bytes of the chunk it came with are before it.
	Offset int      `json:"offset"`
	Kind   MarkKind `json:"kind"`
	// ExitCode is only meaningful with HasExitCode.
	ExitCode    int  `json:"exitCode"`
	HasExitCode bool `json:"hasExitCode"`
	// Directory is for the user to read: what cannot be seen in its name is replaced.
	// It is empty when it is not known, and in all marks but MarkPrompt.
	Directory string `json:"directory"`
	// MayHaveInput is of a MarkPrompt too: something was typed before the prompt, or
	// the shell cannot tell. The prompt may then be drawn with it.
	MayHaveInput bool `json:"mayHaveInput"`
}

// MarkObserver is an Observer that also hears of the marks in the output. Any
// other gets the output alone.
//
//	var observer session.MarkObserver = relay
type MarkObserver interface {
	Observer
	// SessionMarkedOutput takes the place of SessionOutput for a chunk with marks,
	// which are in order. The chunk may be empty, and is only valid during the call.
	SessionMarkedOutput(ctx context.Context, id ID, chunk []byte, marks []Mark)
}

// showOutput tells observer about output in the way it understands.
func showOutput(ctx context.Context, observer Observer, id ID, chunk []byte, marks []Mark) {
	if marking, isMarking := observer.(MarkObserver); isMarking && len(marks) > 0 {
		marking.SessionMarkedOutput(ctx, id, chunk, marks)
		return
	}
	if len(chunk) > 0 {
		observer.SessionOutput(ctx, id, chunk)
	}
}

// cleanPrompt is what the integration says of a prompt that no input waits at.
const cleanPrompt = 1

// promptMark is for a prompt marker of the integration.
func promptMark(marker osc133.Marker) Mark {
	return Mark{
		Kind: MarkPrompt, ExitCode: marker.ExitCode, HasExitCode: marker.HasExitCode,
		Directory: readableDirectory(marker.Directory), MayHaveInput: marker.Number != cleanPrompt,
	}
}

// readableDirectory keeps a name that somebody else chose from drawing anything but
// letters: no line ends, controls or marks that turn the direction of the text.
func readableDirectory(name string) string {
	return strings.Map(func(char rune) rune {
		if isVisible(char) {
			return char
		}
		return '\uFFFD'
	}, name)
}
