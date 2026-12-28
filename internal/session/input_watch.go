package session

import (
	"bytes"
	"regexp"
	"time"
)

// interruptSpacing is how long a session takes no second Ctrl+C from its agent,
// since nobody is asked about it.
const interruptSpacing = 2 * time.Second

// cursorKeysSwitch turns the other form of the arrows on (h) or off, alone or among
// other modes, or resets the terminal.
var cursorKeysSwitch = regexp.MustCompile(`\x1b\[\?(?:[0-9]+;)*1(?:;[0-9]+)*([hl])|\x1bc|\x1b\[!p`)

// keptCursorSwitch is more than a switch is long.
const keptCursorSwitch = 32

// inputWatch is what the input of an agent depends on in the output of a terminal
// (issue #21). The mutex of the terminal guards it.
type inputWatch struct {
	// revision counts the bytes shown. As long as it is the same, so is the screen.
	revision int
	// shown is closed with the next output, and nil while nobody waits for that.
	shown chan struct{}
	// hasCursorKeys is what the program chose, and recent the end of the output, for
	// a switch in two chunks. A switch that is seen twice changes nothing.
	hasCursorKeys bool
	recent        []byte
	// isEditing is set while a line editor reads the terminal, such as that of a shell
	// in the shell. Editors say so, for the paste of a terminal emulator.
	isEditing bool
	// interrupted is when the agent sent Ctrl+C last.
	interrupted time.Time
}

func (w *inputWatch) note(drawn []byte) {
	if len(drawn) == 0 {
		return
	}
	w.revision += len(drawn)
	seen := append(w.recent, drawn...)
	if switches := cursorKeysSwitch.FindAllSubmatch(seen, -1); len(switches) > 0 {
		w.hasCursorKeys = string(switches[len(switches)-1][1]) == "h"
	}
	if on, off := bytes.LastIndex(seen, []byte(editorOn)), bytes.LastIndex(seen, []byte(editorOff)); on != off {
		w.isEditing = on > off
	}
	w.recent = bytes.Clone(seen[max(0, len(seen)-keptCursorSwitch):])
	if w.shown != nil {
		close(w.shown)
		w.shown = nil
	}
}

// next returns a channel that is closed with the next output.
func (w *inputWatch) next() <-chan struct{} {
	if w.shown == nil {
		w.shown = make(chan struct{})
	}
	return w.shown
}

// takeInterrupt lets the agent send Ctrl+C now, and counts it, or fails.
func (w *inputWatch) takeInterrupt(now time.Time) error {
	if !w.interrupted.IsZero() && now.Sub(w.interrupted) < interruptSpacing {
		return ErrInterruptedJustNow
	}
	w.interrupted = now
	return nil
}
