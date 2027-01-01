// Package termscreen draws the output of a full-screen program, such as vim or htop, as a
// terminal does, and tells what one sees of it (issue #35). It knows nothing of sessions.
package termscreen

import (
	"errors"
	"fmt"
	"io"
	"sync"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
)

// maxSide is far more than a window has columns or rows. Each cell takes memory.
const maxSide = 1000

// ErrBroken means that the output could not be drawn, and that the screen shows nothing
// anymore.
//
//	if errors.Is(err, termscreen.ErrBroken) { screen.Close() }
var ErrBroken = errors.New("the screen cannot be drawn")

// Screen is the screen of a terminal that nobody sees. It is not safe for concurrent use.
// Close ends its goroutine.
//
//	screen := termscreen.New(80, 24)
//	defer screen.Close()
//	err := screen.Write(output)
type Screen struct {
	emulator *cvt.Emulator
	// replies drains what the emulator answers to questions of the program. The terminal
	// that the user sees answers those, and the emulator waits for a reader.
	replies  sync.WaitGroup
	isBroken bool
}

// New returns an empty screen. Sides out of range become the nearest that fits.
//
//	screen := termscreen.New(size.Columns, size.Rows)
func New(columns, rows int) *Screen {
	emulator := cvt.NewEmulator(inRange(columns), inRange(rows))
	emulator.SetScrollbackSize(1) // enough for HasScrolled
	dropPictures(emulator)
	screen := &Screen{emulator: emulator}
	screen.replies.Go(func() { _, _ = io.Copy(io.Discard, emulator) })
	return screen
}

func inRange(side int) int { return min(max(1, side), maxSide) }

// dropPictures keeps images out, in the protocols of kitty and sixel. Nobody reads them here,
// and a server could fill the memory with them.
func dropPictures(emulator *cvt.Emulator) {
	emulator.RegisterApcHandler(func([]byte) bool { return true })
	emulator.RegisterDcsHandler('q', func(ansi.Params, []byte) bool { return true })
}

// Write draws output, which may end in the middle of a sequence. It fails with ErrBroken, and
// from then on always.
//
//	if err := screen.Write(output); err != nil { screen.Close() }
func (s *Screen) Write(output []byte) error {
	return s.guarded(func() { _, _ = s.emulator.Write(output) })
}

// Resize changes the size, as the window of the user does. It fails as Write does.
//
//	err := screen.Resize(120, 40)
func (s *Screen) Resize(columns, rows int) error {
	return s.guarded(func() { s.emulator.Resize(inRange(columns), inRange(rows)) })
}

// guarded keeps a sequence that the emulator does not survive from ending Pegasus: a server
// chooses what it prints.
func (s *Screen) guarded(draw func()) (err error) {
	if s.isBroken {
		return ErrBroken
	}
	defer func() {
		if cause := recover(); cause != nil {
			s.isBroken, err = true, fmt.Errorf("%w: %v", ErrBroken, cause)
		}
	}()
	draw()
	return nil
}

// IsAlternate tells whether the program switched to the screen that programs take over and
// leave as it was.
//
//	hasLeft := wasAlternate && !screen.IsAlternate()
func (s *Screen) IsAlternate() bool { return s.emulator.IsAltScreen() }

// HasScrolled tells whether lines left the screen at its top, as those of a log do.
//
//	isLog := !screen.IsAlternate() && screen.HasScrolled()
func (s *Screen) HasScrolled() bool { return s.emulator.ScrollbackLen() > 0 }

// Look returns what the screen shows now. It fails as Write does.
//
//	picture, err := screen.Look()
func (s *Screen) Look() (Picture, error) {
	picture := Picture{}
	err := s.guarded(func() { picture = pictureOf(s.emulator) })
	return picture, err
}

// Close ends the screen and waits for its goroutine.
//
//	defer screen.Close()
func (s *Screen) Close() {
	_ = s.emulator.Close()
	s.replies.Wait()
}
