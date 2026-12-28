package session

import (
	"context"
	"errors"
	"fmt"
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

// ErrHidden is an ErrSecretAsked that only showed once the first letter was typed: the
// program did not show it. Nothing followed it, and Ctrl+U took it back. A program that
// takes every key by itself has got both.
//
//	if errors.Is(err, session.ErrHidden) { explainTheFirstLetter() }
var ErrHidden = fmt.Errorf("%w: it does not show the first letter", ErrSecretAsked)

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
	return nil, t.takeFirstBack(ctx, owner, run)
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
	line := before.lastLine() + letter
	if before.column == 0 {
		line = letter
	}
	return s.run == before.run && s.column == before.column+1 && s.lastLine() == line
}

func (s inputScreen) lastLine() string { return s.lines[strings.LastIndexByte(s.lines, '\n')+1:] }

// takeFirstBack returns why the rest is not typed. The program may still be read by the
// user, whose line must not start with a letter of the agent.
func (t *commandTerminal) takeFirstBack(ctx context.Context, owner OwnerID, run *commandRun) error {
	t.typing.Lock()
	defer t.typing.Unlock()
	t.mutex.Lock()
	refusal, isSameRun := t.inputRefusal(context.WithoutCancel(ctx), owner), t.run == run
	run.line = AgentLine{}
	t.mutex.Unlock()
	if refusal != nil {
		return refusal
	}
	if isSameRun {
		_, _ = t.shell.Write([]byte(eraseLineKey)) // the end of the session follows a failure
	}
	return ErrHidden
}
