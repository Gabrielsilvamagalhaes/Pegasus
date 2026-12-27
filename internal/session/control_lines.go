package session

import "bytes"

// Keys that end a line, or could. entersLine makes a shell leave its prompt:
// Enter, Ctrl+J, Ctrl+O and Ctrl+D.
const (
	entersLine = "\r\n\x0f\x04"
	endsLine   = entersLine + interruptKey
)

// maxPendingLines is how many ends of lines can be pending, up to the last one
// with text. A program that was left again took most of what was typed since, and
// nothing tells which part. It is more than fit in the time a key and a prompt take
// to cross each other.
const maxPendingLines = 4

// What a key of the user that ends a line can do to a shell that gets it late.
const (
	// emptyLine is Enter or Ctrl+C with nothing typed before it. The shell only
	// shows its prompt again.
	emptyLine byte = 'e'
	// textLine had keys before it, which can start something.
	textLine byte = 't'
)

// userLines follows the lines the user sent, to tell whether a prompt came after
// all of them. A prompt and a line can cross each other on the network, and the
// shell can be slow to draw a prompt that it already told about (issue #20, f64).
//
// The proof is a count. The shell takes keys in the order they were sent, and
// shows no prompt without a reason: the end of a command that Pegasus knows of,
// or one more line taken. So a prompt after pending lines accounts for the oldest
// alone, although a program may have taken all of them.
type userLines struct {
	// pending are the ends of lines nothing accounted for yet, oldest first.
	pending []byte
	// hasText is set by any key since the last of them. A key may have started a
	// program all by itself, through a key binding.
	hasText bool
	// isEntered is set by a line, until a clean prompt after it.
	isEntered bool
	// isTaken is set when the shell said that it runs a line, until its prompt.
	isTaken bool
	// hasOtherPrompt is set when something else than that prompt followed.
	hasOtherPrompt bool
	// recent is the end of the output since the line was taken.
	recent []byte
	// block is why the terminal is busy.
	block HandBackBlock
}

// send takes in what the user typed.
func (l *userLines) send(keys []byte) {
	for _, key := range keys {
		if bytes.IndexByte([]byte(endsLine), key) < 0 {
			l.hasText = true
			continue
		}
		l.end(!l.hasText && bytes.IndexByte([]byte("\r\n"+interruptKey), key) >= 0)
	}
	if bytes.ContainsAny(keys, entersLine) {
		l.isEntered, l.block = true, BlockCommandRunning
	}
}

// end keeps the oldest of the empty lines at the end, since only what comes before
// a line with text matters.
func (l *userLines) end(isEmpty bool) {
	l.hasText = false
	if !isEmpty {
		l.pending = append(l.pending, textLine)
		l.pending = bytes.Clone(l.pending[max(0, len(l.pending)-maxPendingLines):])
		return
	}
	if !bytes.HasSuffix(l.pending, bytes.Repeat([]byte{emptyLine}, maxPendingLines)) {
		l.pending = append(l.pending, emptyLine)
	}
}

// take is the shell running a line, which had text. It shows no prompt between
// two of them only when it lost the hook that tells about the prompt.
func (l *userLines) take() {
	first := bytes.IndexByte(l.pending, textLine)
	l.pending = l.pending[first+1:]
	l.hasOtherPrompt = l.isTaken
	l.isEntered, l.isTaken, l.block = true, true, BlockCommandRunning
}

// pass is a prompt. hasReason says that the end of a command of the agent brought
// it.
func (l *userLines) pass(hasReason bool) {
	if !hasReason && !l.isTaken && len(l.pending) > 0 {
		l.pending = l.pending[1:]
	}
	l.isTaken, l.hasOtherPrompt, l.recent = false, false, nil
}

// arePast tells whether the shell is past every key of the user that could start
// something.
func (l *userLines) arePast() bool {
	return !l.hasText && bytes.IndexByte(l.pending, textLine) < 0
}

// noteEditor finds a line editor that is not the one of the shell: that shows its
// prompt first. It may be a program, or a shell that took the place of this one.
func (l *userLines) noteEditor(raw []byte) (isNews bool) {
	if l.hasOtherPrompt {
		return false
	}
	seen := append(l.recent, raw...)
	l.hasOtherPrompt = bytes.Contains(seen, []byte(editorOn))
	l.recent = bytes.Clone(seen[max(0, len(seen)-len(editorOn)+1):])
	return l.hasOtherPrompt
}
