package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// FakeAgentBlock keeps the block in memory and fails to save with Err.
type FakeAgentBlock struct {
	Err     error
	Blocked bool
	Closed  bool
}

func (f *FakeAgentBlock) Status() mcp.PanicStatus {
	return mcp.PanicStatus{Blocked: f.Blocked, Saved: f.Err == nil}
}

func (f *FakeAgentBlock) Block(context.Context) error {
	f.Blocked = true
	return f.Err
}

func (f *FakeAgentBlock) Unblock(context.Context) error {
	f.Blocked = f.Blocked && f.Err != nil
	return f.Err
}

func (f *FakeAgentBlock) Close() { f.Closed = true }

// FakeAgentInterrupter reports Sent sessions and fails with Err.
type FakeAgentInterrupter struct {
	Sent int
	Err  error
}

func (f FakeAgentInterrupter) InterruptAgentSessions() (int, error) { return f.Sent, f.Err }

func TestPanicServiceBlocksAndUnblocks(t *testing.T) {
	block := &FakeAgentBlock{}
	service := NewPanicService(block, FakeAgentInterrupter{Sent: 2})
	if err := service.BlockAgent(t.Context()); err != nil || !service.PanicStatus().Blocked {
		t.Errorf("BlockAgent() = %v, status %+v; want blocked", err, service.PanicStatus())
	}
	if sent, err := service.InterruptAgentSessions(); sent != 2 || err != nil {
		t.Errorf("InterruptAgentSessions() = %d, %v; want 2", sent, err)
	}
	if err := service.UnblockAgent(t.Context()); err != nil || service.PanicStatus().Blocked {
		t.Errorf("UnblockAgent() = %v, status %+v; want unblocked", err, service.PanicStatus())
	}
	if err := service.ServiceShutdown(); err != nil || !block.Closed {
		t.Errorf("ServiceShutdown() = %v, closed %t", err, block.Closed)
	}
}

func TestPanicServiceCodesEveryFailure(t *testing.T) {
	broken := errors.New("disk full")
	service := NewPanicService(&FakeAgentBlock{Err: broken}, FakeAgentInterrupter{Err: broken})
	_, interruptErr := service.InterruptAgentSessions()
	for want, err := range map[ErrorCode]error{
		codePanicBlockNotSaved:   service.BlockAgent(t.Context()),
		codePanicUnblockNotSaved: service.UnblockAgent(t.Context()),
		codePanicInterrupt:       interruptErr,
	} {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != want {
			t.Errorf("error = %v, want code %s", err, want)
		}
	}
}

func TestPanicServiceTellsOfEveryChange(t *testing.T) {
	block, told := &FakeAgentBlock{Err: errors.New("disk full")}, []bool{}
	service := NewPanicService(block, FakeAgentInterrupter{})
	service.withNews(func() { told = append(told, service.PanicStatus().Blocked) })
	_ = service.BlockAgent(t.Context())
	block.Err = nil
	_ = service.UnblockAgent(t.Context())
	if len(told) != 2 || !told[0] || told[1] {
		t.Errorf("told = %v, want blocked, then not", told)
	}
}
