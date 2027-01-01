package app

import (
	"fmt"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serveralert"
)

// maxNoticePlace is how long the place of a disk can be in a notification.
const maxNoticePlace = 60

// serverAlertNotices tells the user of an alert once: in the window while they look at
// it, and on the desktop otherwise. Without notifications the window keeps it for them.
type serverAlertNotices struct {
	notifier approval.Notifier
	sessions sessionLister
	focus    *windowFocus
	setting  serverAlertNoticeSetting
	emit     func(string, ...any) bool
}

func (s serverAlertNotices) onChanged(untold []serveralert.Alert) {
	s.emit(serverAlertsChanged)
	if len(untold) == 0 {
		return
	}
	if s.focus.hasFocus.Load() || !s.setting.Enabled() {
		s.emit(serverAlertsRaised, ServerAlertsRaised{Alerts: untold})
		return
	}
	s.notify(untold)
}

// notify sends one notification for each server.
func (s serverAlertNotices) notify(untold []serveralert.Alert) {
	var order []serveralert.Server
	texts := map[serveralert.Server][]string{}
	for _, alert := range untold {
		if texts[alert.Server] == nil {
			order = append(order, alert.Server)
		}
		texts[alert.Server] = append(texts[alert.Server], noticeOf(alert))
	}
	for _, server := range order {
		s.notifier.Notify(s.titleFor(server), strings.Join(texts[server], " "))
	}
}

// titleFor names a saved host only, as savedHostName does.
func (s serverAlertNotices) titleFor(server serveralert.Server) string {
	for _, live := range s.sessions.List() {
		if live.HostID != "" && serverOf(live) == server {
			return live.Label
		}
	}
	return "A connected server"
}

func noticeOf(alert serveralert.Alert) string {
	switch alert.Metric {
	case serveralert.CPU:
		return fmt.Sprintf("The CPU has been above %d%% for 5 minutes.", alert.Limit)
	case serveralert.Memory:
		return fmt.Sprintf("Memory has been above %d%% for 5 minutes.", alert.Limit)
	default:
		return fmt.Sprintf("%s is %d%% full.", noticePlace(alert.MountedOn), alert.Percent)
	}
}

// noticePlace leaves out a place that is not plain text. The server writes it, and a
// desktop can take parts of it for markup.
func noticePlace(mountedOn string) string {
	isOdd := strings.ContainsFunc(mountedOn, func(char rune) bool {
		return char < ' ' || char > '~' || strings.ContainsRune("<>&", char)
	})
	if isOdd || len(mountedOn) > maxNoticePlace {
		return "A disk"
	}
	return mountedOn
}
