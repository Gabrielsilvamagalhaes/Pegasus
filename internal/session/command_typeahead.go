package session

import (
	"bytes"
	"time"
)

const (
	// aheadPatience is how long the shell must stay at a prompt before a line that
	// was typed ahead is taken for gone: the program before read it, or Ctrl+C
	// dropped it. The shell would have started it at once.
	aheadPatience = time.Second
	// aheadRecheck is how often awaitPrompt looks again meanwhile.
	aheadRecheck = 50 * time.Millisecond
)

// typedAhead is about lines the user entered while the shell was not at its
// prompt. A prompt alone does not mean that it is free then: it may take such a
// line right after it, and the next keys go to what that starts (issue #19).
type typedAhead struct {
	// pending is set from the first such line until it is known to be gone.
	pending bool
	entered time.Time
	// isPrompted is set by a prompt of the shell. Without one, a line editor that
	// reads is of a program the user started, as python has.
	isPrompted bool
	// recent is the output since then, as much as it takes to find the signs of
	// the line editor. reading is when it started, isTaken that it got a line.
	recent  []byte
	reading time.Time
	isTaken bool
}

func (a *typedAhead) noteLine() {
	a.pending, a.entered = true, time.Now()
}

func (a *typedAhead) notePrompt() {
	a.isPrompted, a.recent, a.reading, a.isTaken = true, nil, time.Time{}, false
}

// noteOutput looks for the line editor taking a line after it started to read.
func (a *typedAhead) noteOutput(raw []byte) {
	a.recent = append(a.recent, raw...)
	if a.reading.IsZero() {
		at := bytes.Index(a.recent, []byte(editorOn))
		if at < 0 {
			a.keepEnd()
			return
		}
		a.reading, a.recent = time.Now(), a.recent[at+len(editorOn):]
	}
	a.isTaken = a.isTaken || bytes.Contains(a.recent, []byte(editorOff))
	a.keepEnd()
}

func (a *typedAhead) keepEnd() {
	a.recent = bytes.Clone(a.recent[max(0, len(a.recent)-len(editorOff)+1):])
}

// isGone needs a shell that says when it reads. Without that sign the terminal
// stays busy until the prompt after the next line.
func (a *typedAhead) isGone() bool {
	return a.isPrompted && !a.reading.IsZero() && !a.isTaken &&
		time.Since(a.entered) > aheadPatience && time.Since(a.reading) > aheadPatience
}

// settleAhead frees the terminal once no line is left ahead. It runs under the
// mutex.
func (t *commandTerminal) settleAhead() {
	if t.phase == phaseBusy && t.ahead.pending && t.ahead.isGone() {
		t.ahead = typedAhead{}
		t.enter(phaseIdle)
	}
}
