package app

import (
	"context"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// What the menu of the tray asks of the interface, which is on screen by then.
const (
	trayRequestsWanted = "tray:requests-wanted"
	trayAllowWanted    = "tray:allow-wanted"
)

// waitingRequests is the part of approval.Queue the tray shows.
type waitingRequests interface{ Pending() []approval.Pending }

// agentStopper is the part of PanicService the tray uses.
type agentStopper interface {
	PanicStatus() mcp.PanicStatus
	BlockAgent(ctx context.Context) error
}

// quittableWindow is the part of WindowCloseGuard the tray uses.
type quittableWindow interface {
	showWindow()
	requestQuit()
}

// trayPanel is what the icon in the tray shows and does (issue #41). The agent can be
// stopped from there at once. Allowing it again takes the question of the window.
type trayPanel struct {
	sessions sessionLister
	requests waitingRequests
	agent    agentStopper
	window   quittableWindow
	// emit is (*application.EventManager).Emit, whose data is untyped.
	emit func(name string, data ...any) bool

	mutex     sync.Mutex
	onChanged func()
}

func (p *trayPanel) look() trayLook {
	look := trayLook{sessions: len(p.sessions.List()), isAgentStopped: p.agent.PanicStatus().Blocked}
	for _, pending := range p.requests.Pending() {
		// One that is approved waits for the terminal, not for the user.
		if !pending.IsApproved {
			look.waiting++
		}
	}
	return look
}

// follow calls onChanged now and whenever look may have changed. It must not block.
func (p *trayPanel) follow(onChanged func()) {
	p.mutex.Lock()
	p.onChanged = onChanged
	p.mutex.Unlock()
	onChanged()
}

// noteChange is for whoever changes what look reads.
func (p *trayPanel) noteChange() {
	p.mutex.Lock()
	onChanged := p.onChanged
	p.mutex.Unlock()
	if onChanged != nil {
		onChanged()
	}
}

func (p *trayPanel) open() { p.window.showWindow() }

func (p *trayPanel) quit() { p.window.requestQuit() }

func (p *trayPanel) showRequests() {
	p.window.showWindow()
	p.emit(trayRequestsWanted)
}

func (p *trayPanel) stopOrAllowAgent() {
	if p.agent.PanicStatus().Blocked {
		p.window.showWindow()
		p.emit(trayAllowWanted)
		return
	}
	// The agent is stopped even then. The window says that a restart forgets it.
	if err := p.agent.BlockAgent(context.Background()); err != nil {
		slog.Error("tray_block_not_saved", "error", err.Error())
		p.window.showWindow()
	}
}
