package session

import (
	"context"
	"strings"
	"time"
)

const (
	// inputScreenLines and maxInputScreenBytes are how much of the end of the screen
	// the user reads beside an input.
	inputScreenLines    = 12
	maxInputScreenBytes = 4096
	// cutScreenMark stands for the start of lines too long to show.
	cutScreenMark = "[...]"

	// stillPeriod is how long a screen that asks something shows nothing new, and
	// stillPatience how long to wait for that.
	stillPeriod   = 300 * time.Millisecond
	stillPatience = 3 * time.Second
	// changeSpacing keeps a program that prints without end, and changes nothing one
	// can read, from being looked at all the time.
	changeSpacing = 20 * time.Millisecond
)

// inputScreen is the end of the screen as the agent can read it, while a command of
// it runs.
type inputScreen struct {
	run *commandRun
	// revision is the one of inputWatch that the rest is at least as new as.
	revision int
	// lines are the last ones, total counts all, and column is where the cursor is.
	lines  string
	total  int
	column int
	// look is how all of it looks, see lineStyles, and marked what is in reverse video.
	look   string
	marked []string
	// isEditing is the one of inputWatch.
	isEditing bool
	// line is the one of the run by then.
	line AgentLine
	// isSudoUnlocked is what the user has to know about sudo, see InputView.
	isSudoUnlocked bool
}

// isSame tells whether nothing changed that somebody could see, or was told beside it. A colour that nothing is
// drawn with yet, a title and a question to the terminal emulator are no change.
func (s inputScreen) isSame(other inputScreen) bool {
	return s.run == other.run && s.lines == other.lines && s.total == other.total && s.column == other.column &&
		s.look == other.look && s.isEditing == other.isEditing && s.isSudoUnlocked == other.isSudoUnlocked
}

// readable is what the user is shown: the end counts, so the start is cut.
func (s inputScreen) readable() string {
	if len(s.lines) <= maxInputScreenBytes {
		return s.lines
	}
	return cutScreenMark + s.lines[len(s.lines)-maxInputScreenBytes:]
}

// seeInputScreen fails when nothing can be typed for the agent now.
func (t *commandTerminal) seeInputScreen(ctx context.Context, owner OwnerID) (inputScreen, error) {
	seen, refusal := inputScreen{}, error(nil)
	t.digest(&t.shown, func() {
		if refusal = t.inputRefusal(ctx, owner); refusal == nil {
			seen = inputScreen{
				run: t.run, revision: t.input.revision, isEditing: t.input.isEditing, line: t.run.line, isSudoUnlocked: t.isSudoUnlocked(),
			}
		}
	})
	if refusal != nil {
		return inputScreen{}, refusal
	}
	page := t.drawInputScreen(&seen)
	lines := strings.Split(t.masked(page, seen.run.id).Text, "\n")
	seen.lines = strings.Join(lines[max(0, len(lines)-inputScreenLines):], "\n")
	for index, text := range seen.marked {
		seen.marked[index] = t.masked(OutputPage{Text: text}, seen.run.id).Text
	}
	return seen, nil
}

// drawInputScreen reads all of the screen at one moment. The page and what is marked are
// not masked yet.
func (t *commandTerminal) drawInputScreen(seen *inputScreen) OutputPage {
	t.shown.reading.Lock()
	defer t.shown.reading.Unlock()
	output := &t.shown.output
	page := output.page(0)
	seen.total, seen.column, seen.look, seen.marked = page.TotalLines, output.column, output.styles.look(), output.reversed()
	return page
}

// isAtSudoPrompt also holds once something came after the prompt, such as the signs
// sudo can show for the letters of a password. It runs under the mutex.
func (t *commandTerminal) isAtSudoPrompt() bool {
	return t.isSudoAsking() || t.passwordLine.isAsking || t.run.passwordLine.isAsking
}

// seeStillInputScreen waits for a program that still prints: it asks nothing yet, and
// a question about it would be outdated at once.
func (t *commandTerminal) seeStillInputScreen(ctx context.Context, owner OwnerID) (inputScreen, error) {
	for limit := time.Now().Add(stillPatience); ; {
		seen, err := t.seeInputScreen(ctx, owner)
		quiet := t.quietFor()
		switch {
		case err != nil || quiet >= stillPeriod:
			return seen, err
		case time.Now().After(limit):
			return inputScreen{}, ErrScreenChanged
		}
		select {
		case <-time.After(stillPeriod - quiet):
		case <-ctx.Done():
			return inputScreen{}, ctx.Err()
		}
	}
}

func (t *commandTerminal) quietFor() time.Duration {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return time.Since(t.lastOutput)
}

// awaitOtherScreen returns true once the screen is not the one seen anymore, or
// nothing can be typed at it. It returns false when ctx ends first.
func (t *commandTerminal) awaitOtherScreen(ctx context.Context, owner OwnerID, seen inputScreen) bool {
	for {
		shown, changed := t.inputSignals()
		now, err := t.seeInputScreen(ctx, owner)
		if ctx.Err() != nil {
			return false
		}
		if err != nil || !now.isSame(seen) {
			return true
		}
		select {
		case <-shown:
		case <-changed:
		case <-t.closed:
		case <-ctx.Done():
		}
		time.Sleep(changeSpacing)
	}
}

func (t *commandTerminal) inputSignals() (shown, changed <-chan struct{}) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.input.next(), t.changed
}
