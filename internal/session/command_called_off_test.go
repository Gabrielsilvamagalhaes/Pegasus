package session

import (
	"context"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeTypedShell records what is typed and prints nothing.
type FakeTypedShell struct {
	ssh.Shell
	typed strings.Builder
}

func (f *FakeTypedShell) Write(keys []byte) (int, error) { return f.typed.Write(keys) }

// idleTerminal has no serve goroutine, so the test decides when keys leave.
func idleTerminal() (*commandTerminal, *FakeTypedShell) {
	shell := &FakeTypedShell{}
	terminal := newCommandTerminal("s", shell, nil, CommandLimits{})
	terminal.phase = phaseIdle
	return terminal, shell
}

func TestATriggerOfACalledOffCommandIsNeverTyped(t *testing.T) {
	terminal, shell := idleTerminal()
	ctx, cancel := context.WithCancel(t.Context())
	run, err := terminal.begin(ctx, "agent", "rm x")
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	terminal.typeOutbox()
	if shell.typed.Len() != 0 || !isClosed(run.ended) || terminal.phase != phaseIdle {
		t.Errorf("typed %q, ended %t, phase %d; want nothing and an idle shell",
			shell.typed.String(), isClosed(run.ended), terminal.phase)
	}
}

func TestAQueuedCommandIsNotTypedAfterItsCallEnded(t *testing.T) {
	terminal, shell := idleTerminal()
	ctx, cancel := context.WithCancel(t.Context())
	run, err := terminal.begin(ctx, "agent", "rm x")
	if err != nil {
		t.Fatal(err)
	}
	terminal.typeOutbox()
	terminal.giveCommand()
	cancel()
	terminal.typeOutbox()
	if want := triggerKeys + abortPayload; shell.typed.String() != want || run.sent {
		t.Errorf("typed %q, sent %t; want %q", shell.typed.String(), run.sent, want)
	}
}
