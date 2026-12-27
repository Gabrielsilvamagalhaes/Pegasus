package session

import (
	"bytes"
	"time"
)

const (
	// editorOn and editorOff are what a line editor prints when it starts and
	// stops reading, in zsh 5.1, bash 5.1 and later.
	editorOn  = "\x1b[?2004h"
	editorOff = "\x1b[?2004l"

	// editorQuiet lets the prompt be drawn before the loader is typed at it.
	editorQuiet = 100 * time.Millisecond

	// keptSwitch is more than the longest sequence firstPrompt looks for.
	keptSwitch = 16
)

// fullScreenSwitches start what surrounds a program that takes the screen over,
// such as tmux started by the profile of the user.
var fullScreenSwitches = [...]string{"\x1b[?1049", "\x1b[?1047", "\x1b[?47"}

// firstPrompt tells from the output of a new session whether a line editor
// reads. It never guesses from what the screen looks like: a startup file that
// asks "Delete old logs> " would take what is typed for the answer.
//
// It cannot tell whose line editor it is. A shell that a startup file starts,
// and a question asked with "read -e" or vared, print the same.
type firstPrompt struct {
	recent     []byte
	fullScreen bool
	editing    bool
}

func (p *firstPrompt) note(chunk []byte) {
	p.recent = append(p.recent, chunk...)
	for _, switched := range fullScreenSwitches {
		last := bytes.LastIndex(p.recent, []byte(switched))
		if end := last + len(switched); last >= 0 && end < len(p.recent) {
			p.fullScreen = p.recent[end] == 'h'
		}
	}
	on, off := bytes.LastIndex(p.recent, []byte(editorOn)), bytes.LastIndex(p.recent, []byte(editorOff))
	if on != off {
		p.editing = on > off
	}
	if excess := len(p.recent) - keptSwitch; excess > 0 {
		p.recent = append([]byte(nil), p.recent[excess:]...)
	}
}

func (p *firstPrompt) isReading() bool { return p.editing && !p.fullScreen }
