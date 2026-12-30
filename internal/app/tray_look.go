package app

import "fmt"

// trayLook is what the icon in the system tray and its menu show. The menu is drawn
// by the desktop, so its text is here and not with the one of the interface.
type trayLook struct {
	sessions int
	// waiting counts the requests that the user has to answer.
	waiting        int
	isAgentStopped bool
}

// trayMark is what the icon says at a glance.
type trayMark int

const (
	trayMarkNone trayMark = iota
	trayMarkWaiting
	trayMarkStopped
)

const (
	trayOpenText  = "Open Pegasus"
	trayStopText  = "Stop agent"
	trayAllowText = "Allow agent again"
	trayQuitText  = "Quit Pegasus"
)

// mark puts the stopped agent first: none of its requests can wait then.
func (l trayLook) mark() trayMark {
	switch {
	case l.isAgentStopped:
		return trayMarkStopped
	case l.waiting > 0:
		return trayMarkWaiting
	default:
		return trayMarkNone
	}
}

func (l trayLook) sessionsText() string {
	switch l.sessions {
	case 0:
		return "No open sessions"
	case 1:
		return "1 session open"
	default:
		return fmt.Sprintf("%d sessions open", l.sessions)
	}
}

func (l trayLook) waitingText() string {
	if l.waiting == 1 {
		return "1 request waits for approval"
	}
	return fmt.Sprintf("%d requests wait for approval", l.waiting)
}

func (l trayLook) agentText() string {
	if l.isAgentStopped {
		return trayAllowText
	}
	return trayStopText
}

// tooltip is what the desktop shows under the name of the application.
func (l trayLook) tooltip() string {
	switch l.mark() {
	case trayMarkStopped:
		return "Agent stopped"
	case trayMarkWaiting:
		return l.waitingText()
	default:
		return l.sessionsText()
	}
}
