package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// Failures of the panic button, translated under errors in
// locales/en/panic.json.
const (
	codePanicBlockNotSaved   ErrorCode = "panic.block_not_saved"
	codePanicUnblockNotSaved ErrorCode = "panic.unblock_not_saved"
	codePanicInterrupt       ErrorCode = "panic.interrupt"
)

// agentBlock is the part of mcp.PanicGate this service uses.
type agentBlock interface {
	Status() mcp.PanicStatus
	Block(ctx context.Context) error
	Unblock(ctx context.Context) error
	Close()
}

// agentInterrupter is the part of session.Registry this service uses.
type agentInterrupter interface {
	InterruptAgentSessions() (int, error)
}

// PanicService is the frontend's panic button. Only the interface calls it: no
// tool of the agent reaches it.
//
//	service := NewPanicService(deps.panicGate, deps.registry)
type PanicService struct {
	block    agentBlock
	sessions agentInterrupter
	// stopAnswer ends what the agent of the chat says. It must not block.
	stopAnswer func()
	// onChanged hears of every change of the block, also of one that was not saved.
	onChanged func()
}

// panicChanged says that PanicStatus would answer something else. The window and the
// tray both stop the agent, and each has to show what the other did.
const panicChanged = "panic:changed"

// NewPanicService returns the service over the gate and the sessions.
//
//	application.NewService(NewPanicService(deps.panicGate, deps.registry))
func NewPanicService(block agentBlock, sessions agentInterrupter) *PanicService {
	return &PanicService{block: block, sessions: sessions, stopAnswer: func() {}, onChanged: func() {}}
}

// withAnswers makes the button end the answer in the chat too.
func (p *PanicService) withAnswers(stop func()) *PanicService {
	p.stopAnswer = stop
	return p
}

// withNews has listener told of every change. It must not block.
func (p *PanicService) withNews(listener func()) { p.onChanged = listener }

// PanicStatus returns whether the agent is blocked.
//
//	status := service.PanicStatus()
func (p *PanicService) PanicStatus() mcp.PanicStatus { return p.block.Status() }

// BlockAgent stops the agent. When it fails, the agent is blocked all the same
// and the block is only lost by a restart.
//
//	err := service.BlockAgent(ctx)
func (p *PanicService) BlockAgent(ctx context.Context) error {
	defer p.onChanged()
	p.stopAnswer()
	if err := p.block.Block(ctx); err != nil {
		return &CodedError{Code: codePanicBlockNotSaved, Detail: err.Error()}
	}
	return nil
}

// UnblockAgent lets the agent in again, after the user confirmed it.
//
//	err := service.UnblockAgent(ctx)
func (p *PanicService) UnblockAgent(ctx context.Context) error {
	defer p.onChanged()
	if err := p.block.Unblock(ctx); err != nil {
		return &CodedError{Code: codePanicUnblockNotSaved, Detail: err.Error()}
	}
	return nil
}

// InterruptAgentSessions sends Ctrl+C to the tabs the agent opened, and to those the
// user shares and the agent controls. It returns how many got it.
//
//	sent, err := service.InterruptAgentSessions()
func (p *PanicService) InterruptAgentSessions() (int, error) {
	sent, err := p.sessions.InterruptAgentSessions()
	if err != nil {
		return sent, &CodedError{Code: codePanicInterrupt, Detail: err.Error()}
	}
	return sent, nil
}

// ServiceShutdown ends the calls of the agent that are still running. Wails
// calls it.
//
//	err := service.ServiceShutdown()
func (p *PanicService) ServiceShutdown() error {
	if p.block != nil {
		p.block.Close()
	}
	return nil
}
