package app

import (
	"context"
	"embed"
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemtray"
)

// The .svg beside each .png is its source.
//
//go:embed trayicons/*.png
var trayIconFiles embed.FS

var trayIconNames = map[trayMark]string{
	trayMarkNone: "idle", trayMarkWaiting: "waiting", trayMarkStopped: "stopped",
}

// trayImage returns the PNG of a mark.
func trayImage(mark trayMark) ([]byte, error) {
	return fs.ReadFile(trayIconFiles, "trayicons/"+trayIconNames[mark]+".png")
}

// wailsTrayIcon is the trayIcon of the desktop. Once it runs, only the main thread
// may use it.
type wailsTrayIcon struct {
	tray                     *application.SystemTray
	sessions, waiting, agent *application.MenuItem
	shown                    trayLook
}

// offerTrayIcon puts the icon in the tray and keeps it up to date. Without a session
// bus there is no icon, because Wails would end the application once it changes.
func offerTrayIcon(wails *application.App, panel *trayPanel) {
	if !(systemtray.Desktop{}).HasBus(context.Background()) {
		return
	}
	icon := newWailsTrayIcon(wails, panel)
	icon.draw(panel.look())
	wails.Window.OnCreate(func(created application.Window) {
		// Not before: Wails starts the icon by itself, and changing it meanwhile fails.
		created.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
			panel.follow(func() { application.InvokeAsync(func() { icon.show(panel.look()) }) })
		})
	})
}

func newWailsTrayIcon(wails *application.App, panel *trayPanel) *wailsTrayIcon {
	menu := application.NewMenu()
	add := func(text string, onClick func()) *application.MenuItem {
		return menu.Add(text).OnClick(func(*application.Context) { onClick() })
	}
	icon := &wailsTrayIcon{tray: wails.SystemTray.New()}
	add(trayOpenText, panel.open)
	menu.AddSeparator()
	icon.sessions = menu.Add("").SetEnabled(false)
	icon.waiting = add("", panel.showRequests)
	menu.AddSeparator()
	icon.agent = add("", panel.stopOrAllowAgent)
	menu.AddSeparator()
	add(trayQuitText, panel.quit)
	icon.tray.SetLabel("Pegasus")
	icon.tray.SetMenu(menu)
	return icon
}

// show changes nothing that is shown already: each change is a signal to the desktop.
func (w *wailsTrayIcon) show(look trayLook) {
	if look != w.shown {
		w.draw(look)
	}
}

func (w *wailsTrayIcon) draw(look trayLook) {
	w.sessions.SetLabel(look.sessionsText())
	w.waiting.SetLabel(look.waitingText()).SetHidden(look.waiting == 0)
	w.agent.SetLabel(look.agentText())
	w.tray.SetTooltip(look.tooltip())
	if image, err := trayImage(look.mark()); err == nil {
		w.tray.SetIcon(image)
	}
	w.shown = look
}
