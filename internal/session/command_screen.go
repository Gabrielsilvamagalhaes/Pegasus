package session

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/termscreen"
)

// ScreenReport is what a terminal showed, and how far the last command of the
// client in it is.
//
//	report, err := agentSessions.ReadScreen(ctx, owner, id, 0)
type ScreenReport struct {
	// State is CommandTakenOver without any Lines while the user has the terminal.
	State CommandState
	// ExitCode only means something for a completed command.
	ExitCode int
	Lines    OutputPage
	// Picture is the whole screen in place of Lines, while a program of the client draws on
	// it (issue #35), or nil.
	Picture *termscreen.Picture
}

// ReadScreen returns the end of what the terminal of a session showed, or the
// lines before the line before. While a program of the client draws on the whole screen, the
// end is that screen, and the lines before a line still are those printed. It is all the user saw, prompts included, except
// that nothing can be read while they control the terminal. Once they hand it back
// that goes for the time they had it too, as for CommandReport.Screen, which this
// does not replace: the next command still brings what the agent did not get there.
// It fails as Find does, and with ErrNoShellIntegration.
//
//	earlier, err := agentSessions.ReadScreen(ctx, owner, id, report.Lines.FirstLine)
func (a *AgentSessions) ReadScreen(ctx context.Context, owner OwnerID, id ID, before int) (ScreenReport, error) {
	_, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return ScreenReport{}, err
	}
	report := terminal.readScreen(owner, before)
	// Somebody else may have the session by now.
	if _, err := a.Find(ctx, owner, id); err != nil {
		return ScreenReport{}, err
	}
	return report, nil
}

// newShownOutput also follows the styles, which an input depends on.
func newShownOutput() outputBuffer { return outputBuffer{styles: &lineStyles{}} }

// recordShown keeps what the user is shown for the agent, and returns it. What
// may be read of it is decided when it is read. Nothing is kept without an agent,
// but the prompt of sudo is followed: the user may share the session right after it.
func (t *commandTerminal) recordShown(drawn []byte) []byte {
	if t.control == nil {
		return drawn
	}
	t.recordReadable(t.passwordLine.readable(drawn))
	// These two are also about what no agent may read: a password that the shell shows
	// is for the user to know, and the modes of the terminal outlive a change of hands.
	t.noteAfterRun(drawn)
	t.input.note(drawn)
	return drawn
}

func (t *commandTerminal) recordReadable(readable []byte) {
	if t.control.hasAgent() && !t.isUnseen {
		t.recordOfScreen(readable)
	}
}

// readScreen looks at who is in control and takes what was shown so far in one
// step. What comes after that waits for reading, so the page has nothing of a user
// who takes over meanwhile.
func (t *commandTerminal) readScreen(owner OwnerID, before int) ScreenReport {
	t.shown.reading.Lock()
	defer t.shown.reading.Unlock()
	report, fresh, commandID := t.takeShown(owner)
	t.shown.absorb(fresh)
	if report.State == CommandTakenOver {
		return report
	}
	if before == 0 && report.State.isRunning() {
		report.Picture = t.pictureFor(commandID)
	}
	if report.Picture == nil {
		report.Lines = t.masked(t.shown.output.page(before), commandID)
	}
	return report
}

// pictureFor returns the whole screen as the agent may read it, or nil while no program draws
// on it. It runs under reading.
func (t *commandTerminal) pictureFor(commandID string) *termscreen.Picture {
	picture := t.shown.drawn.picture()
	if picture == nil {
		return nil
	}
	masked := t.maskedPicture(*picture, commandID)
	return &masked
}

func (t *commandTerminal) takeShown(owner OwnerID) (report ScreenReport, fresh freshOutput, commandID string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	fresh = t.shown.take()
	report.State = CommandNone
	if t.run != nil {
		commandID = t.run.id
	}
	switch {
	case t.control.isUser():
		report.State = CommandTakenOver
	case t.run != nil && t.run.owner == owner && t.run.hasStarted():
		report.State, report.ExitCode = t.stateOf(t.run)
	}
	return report, fresh, commandID
}

// stateOf tells how far a command is that started. It runs under the mutex. How
// one ended that the user took over is theirs until they hand the terminal back.
func (t *commandTerminal) stateOf(run *commandRun) (state CommandState, exitCode int) {
	switch {
	case isClosed(run.seized) && t.control.isUser():
		return CommandTakenOver, 0
	case t.isAnswerOpen(run):
		return CommandStillRunning, 0
	case run.completed:
		return CommandCompleted, run.exitCode
	case isClosed(run.ended):
		return CommandLost, 0
	case run.isQuiet:
		return CommandMaybeWaiting, 0
	default:
		return CommandStillRunning, 0
	}
}
