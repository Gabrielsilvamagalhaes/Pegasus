package session

import "context"

// CommandNotRun is for a CommandEnding: the shell never got the command, and
// never will.
const CommandNotRun CommandState = "not_run"

// CommandEnding is how a command of an agent ended.
//
//	session.CommandEnding{State: session.CommandCompleted, ExitCode: 1}
type CommandEnding struct {
	// State is CommandCompleted, CommandNotRun or CommandLost. The last is for a
	// command that may have run, and whose end nobody can tell anymore.
	State CommandState
	// ExitCode only means something for a completed command.
	ExitCode int
}

// CommandObserver hears what becomes of one command, also after the call that
// asked for it returned, and after its agent left (issue #20).
//
//	report, err := agentSessions.RunCommand(session.WithCommandObserver(ctx, entry), owner, id, "uptime")
type CommandObserver interface {
	// CommandGiven means that the session took the command and is about to type
	// it. It runs under a lock and must return at once.
	CommandGiven()
	// CommandEnded comes exactly once after CommandGiven, at the latest when the
	// session ends. Closing the session waits for it.
	CommandEnded(ending CommandEnding)
}

type commandObserverKey struct{}

// WithCommandObserver has observer hear about the command that RunCommand gives to
// a session with this ctx. It hears nothing when the session takes no command.
//
//	ctx = session.WithCommandObserver(ctx, entry)
func WithCommandObserver(ctx context.Context, observer CommandObserver) context.Context {
	return context.WithValue(ctx, commandObserverKey{}, observer)
}

// observeRun is called when the terminal takes the command, under the mutex.
func (c *commandRun) observeRun(ctx context.Context) {
	observer, isObserved := ctx.Value(commandObserverKey{}).(CommandObserver)
	if !isObserved {
		return
	}
	c.observer = observer
	observer.CommandGiven()
}

func (c *commandRun) ending() CommandEnding {
	switch {
	case c.completed:
		return CommandEnding{State: CommandCompleted, ExitCode: c.exitCode}
	case c.sent:
		return CommandEnding{State: CommandLost}
	default:
		return CommandEnding{State: CommandNotRun}
	}
}

// endRun is the one way a command ends. It runs under the mutex, so whoever
// observes it hears from serve.
func (t *commandTerminal) endRun(run *commandRun, exitCode int, completed bool) {
	run.end(exitCode, completed)
	if run.observer != nil {
		t.unreported = append(t.unreported, run)
	}
	t.wake()
}

// reportEndings runs without a lock held: the observer writes to a disk.
func (t *commandTerminal) reportEndings() {
	t.mutex.Lock()
	ended := t.unreported
	t.unreported = nil
	t.mutex.Unlock()
	for _, run := range ended {
		run.observer.CommandEnded(run.ending())
	}
	t.reportLeftInputs()
}

// settle runs after the shell and serve are over.
func (t *commandTerminal) settle() {
	t.mutex.Lock()
	if t.run != nil && !isClosed(t.run.ended) {
		t.endRun(t.run, 0, false)
	}
	t.mutex.Unlock()
	t.reportEndings()
}
