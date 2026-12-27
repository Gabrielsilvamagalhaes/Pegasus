package session

import (
	"context"
	"time"
)

// serve puts the shell integration in the shell and then types what the other
// methods ask for, until ctx ends.
func (t *commandTerminal) serve(ctx context.Context) {
	shell, err := findLoginShell(ctx, t.server)
	if err != nil {
		t.fail("the login shell is not known to be bash or zsh")
	} else {
		t.awaitFirstPrompt(ctx, shell)
		t.load(ctx)
	}
	for {
		select {
		case <-t.work:
			t.typeOutbox()
		case <-ctx.Done():
			return
		}
	}
}

// typeOutbox ignores a failure: the end of the session follows it.
func (t *commandTerminal) typeOutbox() {
	t.typing.Lock()
	defer t.typing.Unlock()
	t.mutex.Lock()
	keys := t.outbox
	t.outbox = nil
	t.mutex.Unlock()
	if len(keys) > 0 {
		_, _ = t.shell.Write(keys)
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
	quiet, isPrompt := t.screen.quiet(shell)
	if !isPrompt {
		return time.Hour, false
	}
	remaining = quiet - time.Since(t.lastOutput)
	if remaining > 0 {
		return remaining, false
	}
	t.enter(phaseLoading)
	t.screen = firstPrompt{}
	t.hide()
	t.scriptWanted = true
	t.typeSoon(loader(shell))
	return 0, true
}

// load types what the shell asks for until it shows a prompt with markers.
func (t *commandTerminal) load(ctx context.Context) {
	limit := time.NewTimer(t.limits.Ready)
	defer limit.Stop()
	for {
		changed, phase := t.watch()
		if phase != phaseLoading {
			return
		}
		select {
		case <-t.work:
			t.typeOutbox()
		case <-changed:
		case <-limit.C:
			t.fail("the shell did not answer")
			return
		case <-ctx.Done():
			return
		}
	}
}

// watch returns the phase and a channel that is closed when it changes.
func (t *commandTerminal) watch() (<-chan struct{}, terminalPhase) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.changed, t.phase
}
