package session

import (
	"fmt"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/termscreen"
)

// AskedScreen is the whole screen beside a question about an input, while a program draws on
// it. A program that draws new figures by itself, such as htop, would outdate every question,
// so the screen goes on beside it, and an approval holds for where the program is: the line
// it marks and its cursor (issue #35). It is safe for concurrent use. The zero value is a screen
// without anything on it.
//
//	look := view.Asked.Look()
//	err := view.Asked.Approve(look.Version)
type AskedScreen struct {
	mutex sync.Mutex
	// now is the screen as it is, and decided the one that the user approved, or nil.
	now     inputScreen
	decided *inputScreen
	version int
}

// ScreenLook is an AskedScreen at one moment.
//
//	draw(look.Picture.Spans())
type ScreenLook struct {
	Picture termscreen.Picture
	// IsLive is set while the program draws by itself.
	IsLive bool
	// Version changes with the place the program is at, and with nothing else.
	Version int
}

// newAskedScreen returns nil for a screen of lines.
func newAskedScreen(seen inputScreen) *AskedScreen {
	if seen.picture == nil {
		return nil
	}
	return &AskedScreen{now: seen, version: 1}
}

// Look returns the screen as it is now.
//
//	look := view.Asked.Look()
func (a *AskedScreen) Look() ScreenLook {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	look := ScreenLook{IsLive: a.now.isLive, Version: a.version}
	if a.now.picture != nil {
		look.Picture = *a.now.picture
	}
	return look
}

// Approve keeps the screen as the one that TypeInput may type at. It fails with
// ErrScreenChanged when version is not the one of the last Look anymore.
//
//	err := view.Asked.Approve(look.Version)
func (a *AskedScreen) Approve(version int) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if version != a.version {
		return fmt.Errorf("%w: approved version %d of it, expected %d", ErrScreenChanged, version, a.version)
	}
	decided := a.now
	a.decided = &decided
	return nil
}

// follow takes in what the program drew by itself. It returns false for anything else, which
// outdates the question.
func (a *AskedScreen) follow(now inputScreen) bool {
	if a == nil || !now.isLive {
		return false
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if !now.isSameBeside(a.now) {
		return false
	}
	if now.picture.Focus() != a.now.picture.Focus() {
		a.version++
	}
	a.now = now
	return true
}

// approvedScreen is the one that the user decided about. In auto mode nobody did.
func (v InputView) approvedScreen() inputScreen {
	if v.Asked == nil {
		return v.seen
	}
	v.Asked.mutex.Lock()
	defer v.Asked.mutex.Unlock()
	if v.Asked.decided == nil {
		return v.seen
	}
	return *v.Asked.decided
}
