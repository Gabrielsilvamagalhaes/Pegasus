package session

import (
	"bytes"
	"log/slog"
	"regexp"
	"sync/atomic"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/termscreen"
)

// Sequences by which a program starts to draw on the screen (issue #35). Most switch to a
// screen of their own first. Some, as top does, clear the one of the shell, which "clear"
// does as well: those only count once they also move the cursor to a place.
var (
	startsDrawing = regexp.MustCompile(
		`\x1b\[\?(?:[0-9]+;)*(?:1049|1047|47)(?:;[0-9]+)*h` +
			`|\x1b\[(?:1?;?1?)H\x1b\[[02]?J|\x1b\[2J\x1b\[(?:1?;?1?)H`)
	movesToPlace = regexp.MustCompile(`\x1b\[[0-9;]*[Hf]`)
)

const (
	// keptDrawing is more than those sequences are long.
	keptDrawing = 32
	// The size of a terminal that nobody gave one.
	defaultColumns, defaultRows = 80, 24
)

// drawnScreen is the whole screen while a program draws on it. What reading of its recording
// guards, it guards too, except for isDrawing. A nil one draws nothing.
type drawnScreen struct {
	size ssh.WindowSize
	// screen is nil while nothing draws.
	screen *termscreen.Screen
	// wasAlternate tells whether the program had a screen of its own after the last output,
	// and hasMoved whether one without it moved the cursor to a place.
	wasAlternate, hasMoved bool
	// recent is the end of the output, for a sequence in two chunks.
	recent []byte
	// isOff is set once nothing is drawn anymore, for good.
	isOff bool
	// isDrawing is what isShown returned after the last output.
	isDrawing atomic.Bool
}

func newDrawnScreen() *drawnScreen {
	return &drawnScreen{size: ssh.WindowSize{Columns: defaultColumns, Rows: defaultRows}}
}

func (d *drawnScreen) write(output []byte) {
	if d == nil || d.isOff || len(output) == 0 {
		return
	}
	seen, known := append(d.recent, output...), len(d.recent)
	if d.screen != nil {
		d.noteMoves(seen, known)
		d.draw(output)
	} else if start := firstStart(seen, known); start != nil {
		d.screen = termscreen.New(d.size.Columns, d.size.Rows)
		// One that leaves in the same chunk drew nothing that is still there.
		d.wasAlternate = seen[start[1]-1] == 'h'
		d.noteMoves(seen, start[1])
		d.draw(seen[start[0]:])
	}
	d.recent = bytes.Clone(seen[max(0, len(seen)-keptDrawing):])
	d.isDrawing.Store(d.isShown())
}

// firstStart leaves out what ended in the part that is known.
func firstStart(seen []byte, known int) []int {
	for _, start := range startsDrawing.FindAllIndex(seen, -1) {
		if start[1] > known {
			return start
		}
	}
	return nil
}

func (d *drawnScreen) noteMoves(seen []byte, known int) {
	moves := movesToPlace.FindAllIndex(seen, -1)
	d.hasMoved = d.hasMoved || len(moves) > 0 && moves[len(moves)-1][1] > known
}

// draw drops the screen once the program left it, or when lines scroll out of the one of the
// shell: that is a log, which reads better as lines.
func (d *drawnScreen) draw(output []byte) {
	if err := d.screen.Write(output); err != nil {
		slog.Warn("screen_not_drawn", "error", err.Error())
		d.drop()
		return
	}
	isAlternate := d.screen.IsAlternate()
	if d.wasAlternate && !isAlternate || !isAlternate && d.screen.HasScrolled() {
		d.drop()
		return
	}
	d.wasAlternate = isAlternate
}

// drop is for the end of a program. What it drew before says nothing about the next one.
func (d *drawnScreen) drop() {
	if d == nil || d.screen == nil {
		return
	}
	d.screen.Close()
	d.screen, d.wasAlternate, d.hasMoved = nil, false, false
	d.isDrawing.Store(false)
}

// turnOff is for the end of the session.
func (d *drawnScreen) turnOff() {
	d.drop()
	d.isOff = true
}

func (d *drawnScreen) resize(size ssh.WindowSize) {
	d.size = size
	if d.screen != nil && d.screen.Resize(size.Columns, size.Rows) != nil {
		d.drop()
	}
}

func (d *drawnScreen) isShown() bool { return d.screen != nil && (d.wasAlternate || d.hasMoved) }

// picture returns nil while no program draws.
func (d *drawnScreen) picture() *termscreen.Picture {
	if !d.isShown() {
		return nil
	}
	picture, err := d.screen.Look()
	if err != nil {
		d.drop()
		return nil
	}
	return &picture
}

// resize keeps what is drawn as large as what the user sees.
func (t *commandTerminal) resize(size ssh.WindowSize) {
	t.shown.reading.Lock()
	defer t.shown.reading.Unlock()
	t.mutex.Lock()
	fresh := t.shown.take()
	t.mutex.Unlock()
	t.shown.absorb(fresh)
	t.shown.drawn.resize(size)
}

// maskedPicture returns what the agent may read of a picture, as masked does for a page.
func (t *commandTerminal) maskedPicture(picture termscreen.Picture, commandID string) termscreen.Picture {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.typed.isWiped {
		return termscreen.Picture{}
	}
	secrets := []string{commandID, t.key}
	for _, password := range t.typed.values {
		secrets = append(secrets, string(password))
	}
	return picture.Hide(secrets)
}

// isFullScreen tells whether run draws on the whole screen. It runs under the mutex.
func (t *commandTerminal) isFullScreen(run *commandRun) bool {
	return t.run == run && t.phase == phaseRunning && !isClosed(run.ended) && t.shown.drawn.isDrawing.Load()
}

func (t *commandTerminal) isFullScreenNow(run *commandRun) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.isFullScreen(run)
}

// noteFullScreen wakes the call that waits for the command, see awaitResult.
func (t *commandTerminal) noteFullScreen() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.run != nil && t.isFullScreen(t.run) && !isClosed(t.run.filled) {
		close(t.run.filled)
	}
}
