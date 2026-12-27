package session

import (
	"bytes"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// editorOn is what a line editor prints when it starts reading, in zsh 5.1,
	// bash 5.1 and later.
	editorOn  = "\x1b[?2004h"
	editorOff = "\x1b[?2004l"

	// editorQuiet and guessQuiet are how long the output must have stopped. A
	// prompt that is only guessed from its looks gets more time.
	editorQuiet = 100 * time.Millisecond
	guessQuiet  = time.Second

	// promptEnds are the last characters of common prompts. "Password:" and
	// questions are not among them.
	promptEnds = "$#%>❯➜»λ"
	// keptScreen is more than a prompt, colours included.
	keptScreen = 4096
)

// fullScreenSwitches start what surrounds a program that takes the screen over,
// such as tmux started by the profile of the user.
var fullScreenSwitches = [...]string{"\x1b[?1049", "\x1b[?1047", "\x1b[?47"}

// firstPrompt tells from the output of a new session whether its shell waits at
// a prompt. Typing any earlier could answer a question of a startup file, as
// the one zsh asks users without a configuration.
type firstPrompt struct {
	recent     []byte
	fullScreen bool
	// editing is whether a line editor is reading.
	editing bool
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
	if excess := len(p.recent) - keptScreen; excess > 0 {
		p.recent = append([]byte(nil), p.recent[excess:]...)
	}
}

// quiet returns how long the output must stop for the shell to be ready, and
// false while what is on screen is no prompt.
func (p *firstPrompt) quiet(shell loginShell) (time.Duration, bool) {
	if p.fullScreen {
		return 0, false
	}
	if p.editing {
		return editorQuiet, true
	}
	// Every zsh that runs the integration says when it reads.
	return guessQuiet, shell == bashShell && p.looksLikePrompt()
}

func (p *firstPrompt) looksLikePrompt() bool {
	screen := outputBuffer{}
	screen.write(p.recent)
	line := strings.TrimRight(string(screen.cells), " ")
	last, _ := utf8.DecodeLastRuneInString(line)
	return line != "" && strings.ContainsRune(promptEnds, last)
}
