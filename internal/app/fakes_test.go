package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeTerminalEvents publishes the events it receives on channels.
type FakeTerminalEvents struct {
	Outputs chan TerminalOutput
	Endings chan TerminalEnded
}

func newFakeTerminalEvents() *FakeTerminalEvents {
	return &FakeTerminalEvents{Outputs: make(chan TerminalOutput, 16), Endings: make(chan TerminalEnded, 16)}
}

func (f *FakeTerminalEvents) outputProduced(output TerminalOutput) { f.Outputs <- output }

func (f *FakeTerminalEvents) sessionEnded(ended TerminalEnded) { f.Endings <- ended }

// FakeTerminalSessions records the calls of TerminalService and fails with Err.
type FakeTerminalSessions struct {
	Err       error
	Opened    []session.OpenRequest
	Typed     []byte
	Sizes     []ssh.WindowSize
	ClosedAll bool
}

func (f *FakeTerminalSessions) Open(_ context.Context, request session.OpenRequest) (session.ID, error) {
	f.Opened = append(f.Opened, request)
	return "fake-session", f.Err
}

func (f *FakeTerminalSessions) Write(_ session.ID, typed []byte) error {
	f.Typed = append(f.Typed, typed...)
	return f.Err
}

func (f *FakeTerminalSessions) Resize(_ session.ID, size ssh.WindowSize) error {
	f.Sizes = append(f.Sizes, size)
	return f.Err
}

func (f *FakeTerminalSessions) Close(session.ID) error { return f.Err }

func (f *FakeTerminalSessions) CloseAll() { f.ClosedAll = true }
