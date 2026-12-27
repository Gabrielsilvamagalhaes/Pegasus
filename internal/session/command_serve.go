package session

import (
	"context"
	"time"
)

// serve puts the shell integration in the shell and then types what the other
// methods ask for, until ctx ends. showLate shows what takeLate returns.
func (t *commandTerminal) serve(ctx context.Context, showLate func()) {
	defer t.followSudo(ctx)()
	defer t.followTicket(ctx)()
	t.integrate(ctx)
	for {
		silence := t.watchCommand()
		select {
		case <-t.work:
			t.typeOutbox()
			showLate()
			t.reportEndings()
		case <-silence:
		case <-ctx.Done():
			return
		}
	}
}

func (t *commandTerminal) integrate(ctx context.Context) {
	shell, err := findLoginShell(ctx, t.server)
	if err != nil {
		t.fail("the login shell is not known to be bash or zsh")
		return
	}
	t.awaitFirstPrompt(ctx, shell)
	t.loadScript(ctx)
}

func (t *commandTerminal) takeLate() []byte {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	late := t.recordShown(t.late)
	t.late = nil
	return late
}

// typeOutbox ignores a failure: the end of the session follows it.
func (t *commandTerminal) typeOutbox() {
	t.typing.Lock()
	defer t.typing.Unlock()
	if keys := t.takeOutbox(); len(keys) > 0 {
		_, _ = t.shell.Write([]byte(keys))
	}
}

func (t *commandTerminal) fail(reason string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.phase != phaseUnavailable {
		t.giveUp(reason)
	}
}

// awaitFirstPrompt types the loader once the shell can take it. It waits for as
// long as the startup files of the user take.
func (t *commandTerminal) awaitFirstPrompt(ctx context.Context, shell loginShell) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.work:
		case <-timer.C:
		}
		remaining, isOver := t.untilFirstPrompt(shell)
		if isOver {
			return
		}
		timer.Reset(remaining)
	}
}

// untilFirstPrompt returns how long to wait before looking again. Any output
// before that makes serve look earlier.
func (t *commandTerminal) untilFirstPrompt(shell loginShell) (remaining time.Duration, isOver bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.phase != phaseOpening {
		return 0, true
	}
	if !t.screen.isReading() {
		return time.Hour, false
	}
	remaining = editorQuiet - time.Since(t.lastOutput)
	if remaining > 0 {
		return remaining, false
	}
	t.beginLoad(shell)
	return 0, true
}

// watch returns the phase and a channel that is closed when it changes.
func (t *commandTerminal) watch() (<-chan struct{}, terminalPhase) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.changed, t.phase
}
