package systemtray

import (
	"context"
	"log/slog"
	"time"

	"github.com/godbus/dbus/v5"
)

// The desktop shows tray icons through this service, StatusNotifierWatcher of
// freedesktop.org. Plain GNOME has none, as in Debian.
const (
	watcherName  = "org.kde.StatusNotifierWatcher"
	watcherPath  = "/StatusNotifierWatcher"
	hostProperty = "IsStatusNotifierHostRegistered"
	// answerLimit is how long a closing window can wait for a desktop that hangs.
	answerLimit = time.Second
)

// Desktop is the desktop of the user, asked over its D-Bus session bus.
//
//	if (systemtray.Desktop{}).ShowsIcons(ctx) { hide(window) }
type Desktop struct{}

// HasBus tells whether there is a session bus, without which no icon can be offered.
//
//	if (systemtray.Desktop{}).HasBus(ctx) { offerIcon() }
func (Desktop) HasBus(ctx context.Context) bool {
	connection, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		slog.Warn("session_bus_unavailable", "error", err.Error())
		return false
	}
	_ = connection.Close()
	return true
}

// ShowsIcons tells whether something shows tray icons right now. It is asked each
// time, as an extension of the desktop can be turned on or off meanwhile.
//
//	if !(systemtray.Desktop{}).ShowsIcons(ctx) { quit() }
func (Desktop) ShowsIcons(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, answerLimit)
	defer cancel()
	connection, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return false
	}
	defer func() { _ = connection.Close() }()
	var shows bool
	err = connection.Object(watcherName, watcherPath).
		CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", dbus.FlagNoAutoStart, watcherName, hostProperty).
		Store(&shows)
	return err == nil && shows
}
