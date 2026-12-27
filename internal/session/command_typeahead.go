package session

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

const (
	// freeQuestionLimit is how long the server may take to pass the question on.
	freeQuestionLimit = 10 * time.Second
	// freeQuestionRepeat is how long to wait for the answer before asking again.
	freeQuestionRepeat = 200 * time.Millisecond
)

// The answers of a shell that is asked whether it is free.
const (
	// shellIsFree means that it waits at its prompt and that no key is on its way
	// from the terminal to it.
	shellIsFree = 1
	// shellWasResized means that a new window size got in the way of the answer.
	shellWasResized = 2
)

// typedAhead is about lines the user entered while the shell was not at its
// prompt. A prompt after them proves nothing: the shell may take such a line
// right then, and the next keys go to what that starts (issue #19). Output cannot
// tell either that a line is gone, for instance read by a program as a password.
//
// So the shell is asked, by a signal on a channel of its own, that every program
// ignores unless told otherwise. The server gets it after the keys typed before,
// and only a shell that waits for a key and has none answers that it is free. See
// __pegasus_look in shell_integration.sh. No answer means busy.
type typedAhead struct {
	// pending is set from such a line until the shell said that it is free.
	pending bool
	// asked is set until the answer, isSending until the server got the signal.
	asked     bool
	isSending bool
	// isOutdated is set by a line entered after the question.
	isOutdated bool
	// waiting counts the calls that want to know.
	waiting int
}

func (a *typedAhead) noteLine() { a.pending, a.isOutdated = true, a.asked }

// wantFree has the shell asked for as long as somebody waits for a busy terminal.
func (t *commandTerminal) wantFree() (stop func()) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.ahead.waiting++
	t.askIfFree()
	return func() {
		t.mutex.Lock()
		defer t.mutex.Unlock()
		t.ahead.waiting--
	}
}

// askOnceMore repeats a question without an answer. Bash keeps a signal for later
// that comes right before it waits for a key, until the next one wakes it up. This
// never frees the terminal by itself. It runs under the mutex.
func (t *commandTerminal) askOnceMore() {
	if t.phase == phaseBusy && t.ahead.asked && !t.ahead.isSending {
		t.ahead.isSending = true
		t.questions <- t.shellProcess // nothing waits there, or isSending were set
	}
}

func (t *commandTerminal) repeatQuestion() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.askOnceMore()
}

// askIfFree runs under the mutex.
func (t *commandTerminal) askIfFree() {
	if t.phase != phaseBusy || t.ahead.waiting == 0 || t.ahead.asked || t.shellProcess == 0 {
		return
	}
	t.ahead.asked, t.ahead.isSending, t.ahead.isOutdated = true, true, false
	select {
	case t.questions <- t.shellProcess:
	default: // the one that still waits there will be sent late enough
	}
}

// serveQuestions passes the questions on until ctx ends.
func (t *commandTerminal) serveQuestions(ctx context.Context) {
	for {
		select {
		case process := <-t.questions:
			t.ask(ctx, process)
		case <-ctx.Done():
			return
		}
	}
}

// ask sends the two signals that zsh and bash can answer while they read keys.
// Neither does anything to a shell without the integration. The keys noted before
// the question have to leave first, or the answer would not know of them.
func (t *commandTerminal) ask(ctx context.Context, process int) {
	t.typeOutbox()
	ctx, cancel := context.WithTimeout(ctx, freeQuestionLimit)
	defer cancel()
	_, err := t.server.Exec(ctx, fmt.Sprintf("kill -URG %d; kill -WINCH %d", process, process))
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.ahead.isSending = len(t.questions) > 0
	if err != nil {
		slog.Warn("shell_question_failed", "session_id", t.session, "error", err.Error())
		t.ahead.asked = false
	}
}

// noteAnswer frees the terminal, or asks again when the answer is worth nothing.
func (t *commandTerminal) noteAnswer(marker osc133.Marker) {
	if !t.ahead.asked {
		return
	}
	t.ahead.asked = false
	isFree := marker.Number == shellIsFree && !t.ahead.isOutdated
	switch {
	case t.phase != phaseBusy:
	case isFree:
		t.ahead.pending = false
		t.enter(phaseIdle)
	case marker.Number == shellIsFree || marker.Number == shellWasResized:
		t.askIfFree()
	}
}

// notePrompt asks at every prompt that may not be the last. A question that a
// program outlived was answered before the prompt, or never will be.
func (t *commandTerminal) notePrompt() {
	if !t.ahead.pending {
		t.enter(phaseIdle)
		return
	}
	t.enter(phaseBusy)
	if !t.ahead.isSending {
		t.ahead.asked = false
	}
	t.askIfFree()
}
