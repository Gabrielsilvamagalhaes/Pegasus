package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// Agents only reach the process that owns the bridge, so the panic button of a
// second one would stop nothing. Two mechanisms keep Pegasus to one process:
//
//   - Wails hands a second launch to the first over the D-Bus session bus. It
//     raises the window, but without a bus Wails starts the second one anyway.
//   - claimInstance needs no bus, and has the last word.

// instanceID names Pegasus on the session bus and to the desktop, and matches
// productIdentifier in build/config.yml. It holds no user name: every user has a bus of their own.
const instanceID = "dev.pegasus.app"

const instanceSocketName = "instance.sock"

const (
	refusalTitle       = "Pegasus did not start"
	alreadyOpenMessage = "Pegasus is already open, or still closing. " +
		"Use the window that is open, or try again in a moment."
)

// raisableWindow is the part of the Wails window a second launch drives.
type raisableWindow interface {
	Show()
	Hide()
	UnMinimise()
	Focus()
}

// mainWindowRaiser brings the main window to the front, on a second launch or from
// the system tray, and hides it. The window comes later: Wails wants the callback
// before any window exists.
type mainWindowRaiser struct {
	mutex    sync.Mutex
	window   raisableWindow
	isHidden bool
}

func (r *mainWindowRaiser) watch(window raisableWindow) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.window = window
}

// hide takes the window off the screen. All that it shows goes on.
func (r *mainWindowRaiser) hide() {
	if window, _ := r.setHidden(true); window != nil {
		window.Hide()
	}
}

// raise calls Show only for a window that hide took away: one that is new shows by
// itself once it loads (see revealOnceLoaded), and while it is still starting Show would
// run it a second time.
func (r *mainWindowRaiser) raise() {
	window, wasHidden := r.setHidden(false)
	if window == nil {
		return
	}
	if wasHidden {
		window.Show()
	}
	window.UnMinimise()
	window.Focus()
}

func (r *mainWindowRaiser) setHidden(isHidden bool) (window raisableWindow, wasHidden bool) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	wasHidden, r.isHidden = r.isHidden, isHidden
	return r.window, wasHidden
}

// wailsRaisableWindow adapts a Wails window, whose calls return the window.
type wailsRaisableWindow struct{ application.Window }

func (w wailsRaisableWindow) Show() { w.Window.Show() }

func (w wailsRaisableWindow) Hide() { w.Window.Hide() }

// singleInstanceOptions ignores what the second launch sends: any program of
// the user can send it, and Pegasus takes no arguments.
func singleInstanceOptions(raiser *mainWindowRaiser) *application.SingleInstanceOptions {
	return &application.SingleInstanceOptions{
		UniqueID: instanceID,
		OnSecondInstanceLaunch: func(application.SecondInstanceData) {
			slog.Info("second_launch_received")
			raiser.raise()
		},
	}
}

// instanceSocketPath is beside the agent socket, so two processes that would
// compete for the bridge always compete for this one too.
func instanceSocketPath() string {
	return filepath.Join(filepath.Dir(agentsocket.DefaultPath()), instanceSocketName)
}

// claimInstance makes this process the only Pegasus of the user until the claim
// is closed or the process dies. Nobody connects to the socket: it is opened
// for the lock and the private directory that come with it. Any failure has to
// stop the start, since a process that cannot tell whether it is alone may be
// showing a panic button that stops nothing.
func claimInstance(ctx context.Context, path string) (io.Closer, error) {
	claim, err := agentsocket.Listen(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("claim the only Pegasus instance: %w", err)
	}
	return claim, nil
}

// refusalMessage says why Pegasus does not start, in words for the user.
func refusalMessage(reason error) string {
	if errors.Is(reason, agentsocket.ErrAlreadyServing) {
		return alreadyOpenMessage
	}
	return "Pegasus could not check that it is the only one open: " + reason.Error()
}

// refuseToStart shows the reason in a native message box, the only thing this
// process opens, and returns it once the user closes the box. Started from the
// desktop menu, Pegasus has no terminal to print it on.
func refuseToStart(wails *application.App, reason error) error {
	// Logged first: without a display GTK ends the process inside Run.
	slog.Error("start_refused", "error", reason.Error())
	wails.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		box := wails.Dialog.Error().SetTitle(refusalTitle).SetMessage(refusalMessage(reason))
		// Cancel is what closing the box answers. Without it nothing would quit.
		box.AddButton("Close").SetAsDefault().SetAsCancel().OnClick(wails.Quit)
		box.Show()
	})
	return errors.Join(reason, wails.Run())
}
