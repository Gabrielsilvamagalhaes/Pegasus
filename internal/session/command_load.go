package session

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"time"
)

const (
	// loadPatience is how long the shell may take to load the integration, and
	// keyPatience how long the user may wait for keys typed meanwhile.
	loadPatience = 5 * time.Second
	keyPatience  = 2 * time.Second
	// askPatience is how long the loader may take to ask for the script once a
	// line editor took it. The answer to a question of a startup file asks for
	// nothing.
	askPatience = time.Second
	// lateEcho is how long after giving up the echo of the loader can arrive.
	lateEcho = 10 * time.Second
	// maxUnread is far more than anybody types in lateEcho.
	maxUnread = 4096
)

// traceOfPegasus is in the names of all that the integration defines.
const traceOfPegasus = "__pegasus"

// traceOfRefusal is how a shell quotes the word where it gives up on a loader
// that lost its start, on a line without the loader itself.
var traceOfRefusal = regexp.MustCompile("`(?:[});&]|&&)'")

// loaderTaken and scriptEchoed are the ends of the echo of the loader and of what
// answers it. The terminal of the server shows a line end as ^J when the shell
// was reading the script by then, which depends on how fast both are.
var (
	loaderTaken  = regexp.MustCompile(regexp.QuoteMeta(editorOff))
	scriptEchoed = regexp.MustCompile(`(?:\n|\^J)` + scriptEnd + `(?:\r\n|\^J)`)
)

// loadProgress is how far the shell got with the integration.
type loadProgress struct {
	// isAnswered is set once the loader asked for the script.
	isAnswered bool
	// isAbandoned is set when the user took over before the loader asked. It
	// then gets nothing to load.
	isAbandoned bool
	started     time.Time
	// taken is when a line editor took the line of the loader.
	taken  time.Time
	gaveUp time.Time
	// unread is what the user typed after Pegasus gave up on a loader that did
	// not ask yet. If it runs after all, it swallows those keys.
	unread []byte
}

func (t *commandTerminal) beginLoad(shell loginShell) {
	t.enter(phaseLoading)
	t.screen = firstPrompt{}
	t.hide()
	t.load.started = time.Now()
	t.typeForAgent(loader(shell, t.loadID))
}

// loadScript types what the shell asks for until it shows a prompt with
// markers, or gives up.
func (t *commandTerminal) loadScript(ctx context.Context) {
	for {
		changed, phase := t.watch()
		if phase != phaseLoading {
			return
		}
		limit := time.NewTimer(t.loadRemaining())
		select {
		case <-t.work:
			t.typeOutbox()
		case <-changed:
		case <-limit.C:
			t.fail("the shell did not answer")
		case <-ctx.Done():
			return
		}
		limit.Stop()
	}
}

func (t *commandTerminal) loadRemaining() time.Duration {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	remaining := time.Until(t.load.started.Add(min(loadPatience, t.limits.Ready)))
	if len(t.held) > 0 {
		remaining = min(remaining, time.Until(t.heldSince.Add(keyPatience)))
	}
	if !t.load.taken.IsZero() && !t.load.isAnswered {
		remaining = min(remaining, time.Until(t.load.taken.Add(askPatience)))
	}
	return max(0, remaining)
}

// noteTaken runs with every output hidden while the loader may still ask.
func (t *commandTerminal) noteTaken() {
	if t.phase == phaseLoading && t.load.taken.IsZero() && bytes.Contains(t.hidden, []byte(editorOff)) {
		t.load.taken = time.Now()
		t.wake()
	}
}

// giveScript answers the loader. One that asks after Pegasus gave up is
// interrupted, and the keys it would have read are typed again.
func (t *commandTerminal) giveScript() {
	t.load.isAnswered = true
	switch {
	case t.phase != phaseLoading:
		t.typeSoon(interruptKey + string(t.load.unread))
		t.load.unread = nil
	case t.load.isAbandoned:
		t.typeSoon(undoScript())
		t.giveUp("the user took control while it was loading")
	default:
		t.typeForAgent(integrationScript(t.key, t.sudoPrompt, t.directory))
	}
}

// noteUnreadKeys remembers keys only for as long as the loader may still run.
func (t *commandTerminal) noteUnreadKeys(keys []byte) {
	isLate := time.Since(t.load.gaveUp) > lateEcho || len(t.load.unread)+len(keys) > maxUnread
	if t.load.started.IsZero() || t.load.isAnswered || isLate {
		t.load.unread = nil
		return
	}
	t.load.unread = append(t.load.unread, keys...)
}

// giveUp leaves the session as it would be without shell integration.
func (t *commandTerminal) giveUp(reason string) {
	slog.Warn("shell_integration_unavailable", "session_id", t.session, "reason", reason)
	t.enter(phaseUnavailable)
	t.load.gaveUp = time.Now()
	if t.hiding {
		t.late = append(t.late, t.endLoadEcho()...)
	}
	t.releaseHeld()
	t.wake()
}

func (t *commandTerminal) refuseLoad() []byte {
	if t.phase != phaseLoading {
		return nil
	}
	t.giveUp("the shell does not let its prompt be hooked")
	drawn := t.late
	t.late = nil
	return drawn
}

// endLoadEcho ends the hiding after Pegasus gave up, as soon as the echo of what
// it typed is complete, and returns what the user sees in its place. The line
// editor says when it took the loader, and the echo of the script ends with its
// last line. Output that follows is not from Pegasus.
func (t *commandTerminal) endLoadEcho() []byte {
	end, shown := loaderTaken, "\r\n"
	if t.load.isAnswered {
		end, shown = scriptEchoed, t.erasePrompt()
	}
	rest := []byte(nil)
	if at := end.FindIndex(t.hidden); at != nil {
		rest = t.hidden[at[1]:]
	} else if time.Since(t.load.gaveUp) < lateEcho && len(t.hidden) <= maxHidden {
		return nil
	}
	drawn := bytes.Join(modeSwitch.FindAll(t.hidden[:len(t.hidden)-len(rest)], -1), nil)
	drawn = append(append(drawn, shown...), withoutTraces(rest)...)
	t.hiding, t.hidden = false, nil
	return drawn
}

// withoutTraces drops the lines that repeat what Pegasus typed, as an error
// message about it does. The user did not type it and cannot make sense of it.
func withoutTraces(output []byte) []byte {
	kept := []byte(nil)
	for line := range bytes.Lines(output) {
		if !isTraceOfPegasus(line) {
			kept = append(kept, line...)
			continue
		}
		kept = append(kept, bytes.Join(modeSwitch.FindAll(line, -1), nil)...)
	}
	return kept
}

func isTraceOfPegasus(line []byte) bool {
	return bytes.Contains(line, []byte(traceOfPegasus)) || traceOfRefusal.Match(line)
}
