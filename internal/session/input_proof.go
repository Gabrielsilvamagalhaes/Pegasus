package session

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// echoPatience is how long the first letter may take to the server and back.
	echoPatience = 3 * time.Second
	// eraseLineKey is Ctrl+U, which empties the line that a program gathers.
	eraseLineKey = "\x15"
)

// FirstKeyError means that the first letter of an input was typed and the rest was not: the
// program did not show it, as at a question for a password, or something came in between. A
// program that takes every key by itself may have acted on it, and also on Ctrl+U. It wraps
// no other error, as those of TypeInput say that nothing was typed (issue #21).
//
//	if first := (*session.FirstKeyError)(nil); errors.As(err, &first) { tellWhatWasTyped(first.Key) }
type FirstKeyError struct {
	Key string
	// IsErased is set when Ctrl+U followed, to take it back.
	IsErased bool
}

// Error implements error. It does not quote the key, which belongs in no log.
func (*FirstKeyError) Error() string { return "only the first key of the input was typed" }

type inputTyper func(ctx context.Context, owner OwnerID, input AgentInput, approved inputScreen) (*commandRun, error)

func (t *commandTerminal) typerFor(verdict echoVerdict) inputTyper {
	if verdict == echoToProve {
		return t.typeProven
	}
	return t.typeInput
}

// typeProven is typeInput for a program whose echo nobody but root can ask about, see
// echoToProve. It types the first letter, and the rest once the screen shows that one
// where the cursor was. The user can take the terminal in between.
func (t *commandTerminal) typeProven(
	ctx context.Context, owner OwnerID, input AgentInput, approved inputScreen,
) (*commandRun, error) {
	first, rest := input.splitFirst()
	run, err := t.typeInput(ctx, owner, first, approved)
	if err != nil {
		return nil, err
	}
	shown, isShown := t.awaitEcho(ctx, owner, approved, first.Text)
	if isShown && rest == (AgentInput{}) {
		return run, nil
	}
	if isShown {
		_, err = t.typeInput(ctx, owner, rest, shown)
	}
	if isShown && (err == nil || errors.Is(err, ErrCommandOutcomeUnknown)) {
		return run, err
	}
	return nil, &FirstKeyError{Key: first.Text, IsErased: t.takeFirstBack(ctx, owner, run)}
}

func (i AgentInput) splitFirst() (first, rest AgentInput) {
	_, size := utf8.DecodeRuneInString(i.Text)
	return AgentInput{Text: i.Text[:size]}, AgentInput{Text: i.Text[size:], Keys: i.Keys}
}

// awaitEcho returns the screen with the letter on it, or false when the screen changes in
// any other way or not at all.
func (t *commandTerminal) awaitEcho(
	ctx context.Context, owner OwnerID, before inputScreen, letter string,
) (shown inputScreen, isShown bool) {
	ctx, cancel := context.WithTimeout(ctx, echoPatience)
	defer cancel()
	for {
		drawn, changed := t.inputSignals()
		now, err := t.seeInputScreen(ctx, owner)
		if err != nil || !now.isSame(before) {
			return now, err == nil && now.isEchoOf(before, letter)
		}
		select {
		case <-drawn:
		case <-changed:
		case <-t.closed:
		case <-ctx.Done():
		}
	}
}

func (s inputScreen) isEchoOf(before inputScreen, letter string) bool {
	if s.picture != nil {
		// Such a program can show the letter at another place than where the cursor was.
		return s.run == before.run && strings.HasSuffix(s.picture.BeforeCursor(), letter)
	}
	line := before.lastLine() + letter
	if before.column == 0 {
		line = letter
	}
	return s.run == before.run && s.column == before.column+1 && s.lastLine() == line
}

// lastLine ends at the cursor of a full-screen program.
func (s inputScreen) lastLine() string {
	if s.picture != nil {
		return s.picture.BeforeCursor()
	}
	return s.lines[strings.LastIndexByte(s.lines, '\n')+1:]
}

// takeFirstBack returns whether it could try. The program may still be read by the user,
// whose line must not start with a letter of the agent. The line counts as edited: nothing
// tells whether the program knows Ctrl+U.
func (t *commandTerminal) takeFirstBack(ctx context.Context, owner OwnerID, run *commandRun) (isTried bool) {
	t.typing.Lock()
	defer t.typing.Unlock()
	t.mutex.Lock()
	isTheirs := t.inputRefusal(context.WithoutCancel(ctx), owner) == nil && t.run == run
	run.line.IsEdited = true
	t.mutex.Unlock()
	if isTheirs {
		_, _ = t.shell.Write([]byte(eraseLineKey)) // the end of the session follows a failure
	}
	return isTheirs
}
