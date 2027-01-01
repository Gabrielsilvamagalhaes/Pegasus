package session

import (
	"context"
	"strings"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/termscreen"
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

	// drawingPause is how long a full-screen program that drew all of its screen is silent, and
	// drawingPatience how long to wait for that.
	drawingPause    = 40 * time.Millisecond
	drawingPatience = 300 * time.Millisecond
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
	// picture is the whole screen while a program draws on it, or nil. lines and marked are
	// those of the picture then, and the rest of what tells the lines apart is empty.
	picture *termscreen.Picture
	// isLive is set while the program draws new figures by itself, see redrawWatch.
	isLive bool
}

// isSame tells whether nothing changed that somebody could see, or was told beside it. A colour that nothing is
// drawn with yet, a title and a question to the terminal emulator are no change.
func (s inputScreen) isSame(other inputScreen) bool {
	if !s.isSameBeside(other) {
		return false
	}
	if s.picture != nil {
		return s.picture.IsSame(*other.picture) || (s.isLive || other.isLive) && s.picture.Focus() == other.picture.Focus()
	}
	return s.lines == other.lines && s.total == other.total && s.column == other.column && s.look == other.look
}

// isSameBeside leaves out what the screen shows.
func (s inputScreen) isSameBeside(other inputScreen) bool {
	return s.run == other.run && s.isEditing == other.isEditing && s.isSudoUnlocked == other.isSudoUnlocked &&
		(s.picture == nil) == (other.picture == nil)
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
	t.awaitWholeDrawing(ctx)
	seen, err := t.startInputScreen(ctx, owner)
	if err != nil {
		return inputScreen{}, err
	}
	if t.pictureInputScreen(&seen) {
		return seen, nil
	}
	page := t.drawInputScreen(&seen)
	lines := strings.Split(t.masked(page, seen.run.id).Text, "\n")
	seen.lines = strings.Join(lines[max(0, len(lines)-inputScreenLines):], "\n")
	for index, text := range seen.marked {
		seen.marked[index] = t.masked(OutputPage{Text: text}, seen.run.id).Text
	}
	return seen, nil
}

// startInputScreen returns what there is to know beside what the screen shows.
func (t *commandTerminal) startInputScreen(ctx context.Context, owner OwnerID) (inputScreen, error) {
	seen, refusal := inputScreen{}, error(nil)
	t.digest(&t.shown, func() {
		if refusal = t.inputRefusal(ctx, owner); refusal == nil {
			seen = inputScreen{
				run: t.run, revision: t.input.revision, isEditing: t.input.isEditing, line: t.run.line, isSudoUnlocked: t.isSudoUnlocked(),
				isLive: t.run.redraws.isLive(t.watching.clock.Now()),
			}
		}
	})
	return seen, refusal
}

// pictureInputScreen returns false while no program draws on the whole screen.
func (t *commandTerminal) pictureInputScreen(seen *inputScreen) bool {
	t.shown.reading.Lock()
	defer t.shown.reading.Unlock()
	seen.picture = t.pictureFor(seen.run.id)
	if seen.picture == nil {
		return false
	}
	seen.lines, seen.marked = seen.picture.Text(), seen.picture.Marked()
	return true
}

// awaitWholeDrawing waits a moment for the rest of what a full-screen program is drawing: in
// between, its cursor and its marked line can be anywhere.
func (t *commandTerminal) awaitWholeDrawing(ctx context.Context) {
	for limit := time.Now().Add(drawingPatience); t.shown.drawn.isDrawing.Load() && time.Now().Before(limit); {
		quiet := t.quietFor()
		if quiet >= drawingPause {
			return
		}
		select {
		case <-time.After(drawingPause - quiet):
		case <-t.closed:
			return
		case <-ctx.Done():
			return
		}
	}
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
		case time.Now().After(limit) && seen.picture != nil:
			return t.asRestless(seen), nil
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

// asRestless is for a full-screen program that draws without a pause, such as a clock.
func (t *commandTerminal) asRestless(seen inputScreen) inputScreen {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	seen.run.redraws.noteRestless(t.watching.clock.Now())
	seen.isLive = true
	return seen
}

func (t *commandTerminal) quietFor() time.Duration {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return time.Since(t.lastOutput)
}

// awaitOtherScreen returns true once the screen is not the one seen anymore, or
// nothing can be typed at it. It returns false when ctx ends first. The screen of a program that
// draws by itself goes on in asked instead, as long as the program does.
func (t *commandTerminal) awaitOtherScreen(ctx context.Context, owner OwnerID, seen inputScreen, asked *AskedScreen) bool {
	for {
		shown, changed := t.inputSignals()
		now, err := t.seeInputScreen(ctx, owner)
		if ctx.Err() != nil {
			return false
		}
		if err != nil || !asked.follow(now) && !now.isSame(seen) {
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
