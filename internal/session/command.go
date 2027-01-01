package session

import (
	"cmp"
	"context"
	"crypto/rand"
	"fmt"
	"time"
)

const (
	// busyGrace is how long to wait for a prompt that is probably on its way.
	busyGrace = 2 * time.Second
	// promptSettle and promptPatience let the prompt be drawn before a command
	// is typed at it. It is only about looks.
	promptSettle   = 30 * time.Millisecond
	promptPatience = 300 * time.Millisecond
	// firstDrawing is how long a full-screen program may take to draw its screen. One that is
	// gone by then, as less is for a short text, is waited for as any other command.
	firstDrawing = time.Second
)

// CheckCommand tells whether RunCommand would type the command right now, and
// returns the session. Call it before asking the user anything about a command.
//
//	found, err := agentSessions.CheckCommand(ctx, owner, id, "uptime")
func (a *AgentSessions) CheckCommand(
	ctx context.Context, owner OwnerID, id ID, command string,
) (AgentSession, error) {
	if err := validateCommand(command); err != nil {
		return AgentSession{}, err
	}
	found, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return AgentSession{}, err
	}
	return found, terminal.awaitPrompt(ctx)
}

// CheckReturn is CheckCommand while the user controls the terminal, for a command whose
// approval gives it back, see ReturnTo. It does not look for a clean prompt: the user
// may come to one before they answer.
//
//	found, err := agentSessions.CheckReturn(ctx, owner, id, "uptime")
func (a *AgentSessions) CheckReturn(ctx context.Context, owner OwnerID, id ID, command string) (AgentSession, error) {
	if err := validateCommand(command); err != nil {
		return AgentSession{}, err
	}
	found, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return AgentSession{}, err
	}
	if _, phase := terminal.watch(); phase == phaseUnavailable {
		return AgentSession{}, ErrNoShellIntegration
	}
	return found, nil
}

// SessionEnd is closed when a session ends, and already is for one that ended or
// never existed. It tells nothing else, so it needs no owner.
//
//	select { case <-agentSessions.SessionEnd(id): case <-answered: }
func (a *AgentSessions) SessionEnd(id ID) <-chan struct{} {
	a.registry.mutex.Lock()
	defer a.registry.mutex.Unlock()
	if end, isRunning := a.registry.ends[id]; isRunning {
		return end
	}
	ended := make(chan struct{})
	close(ended)
	return ended
}

// RunCommand types a command in a session of owner, where the user sees it, and
// waits for it to end, up to a minute. A command that takes longer keeps
// running in the terminal and is reported as such, and the session takes no
// other until it ends. One that prints nothing for CommandLimits.Quiet is reported
// at once, as CommandMaybeWaiting. While the user controls the terminal it types nothing and
// fails with ErrUserInControl. When they take it from a command that already
// runs, it returns at once with CommandTakenOver and the output so far. It also
// fails, with ErrHandedBack, when they took the terminal and returned it since the
// call was made, see WithHandBacks, and with ErrSudoTicketLeft. What they did before the call comes in Screen
// if the agent did not get it yet. The end
// of ctx only ends the wait. Ownership and the
// switch of the host are read again before the command is typed and before its
// output is returned.
//
//	report, err := agentSessions.RunCommand(ctx, owner, id, "systemctl status nginx")
func (a *AgentSessions) RunCommand(
	ctx context.Context, owner OwnerID, id ID, command string,
) (CommandReport, error) {
	found, err := a.CheckCommand(ctx, owner, id, command)
	if err != nil {
		return CommandReport{}, err
	}
	// Also for a caller that noted nothing: the user may stop sharing the session,
	// and share it with another client, before the command is typed.
	ctx = withFirstHandBacks(ctx, found.HandBacks)
	return a.runAtPrompt(ctx, owner, id, command)
}

// runAtPrompt looks at the session again: the wait for the prompt may have taken
// seconds.
func (a *AgentSessions) runAtPrompt(ctx context.Context, owner OwnerID, id ID, command string) (CommandReport, error) {
	_, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return CommandReport{}, err
	}
	a.serveSudo(terminal, id)
	terminal.clearTicket(ctx, command)
	report, err := terminal.runCommand(ctx, owner, command)
	if err != nil {
		return CommandReport{}, err
	}
	if _, err := a.Find(ctx, owner, id); err != nil {
		return CommandReport{}, fmt.Errorf("%w: the session was taken away: %w", ErrCommandOutcomeUnknown, err)
	}
	report.Screen = terminal.readTurn(ctx)
	return report, nil
}

// CommandOutput returns the state of the last command owner ran in a session,
// with the lines of its output before the line before, or the last ones for 0.
// What the terminal showed since the user took it is in Screen once they handed
// it back, also when the client ran no command yet.
//
//	earlier, err := agentSessions.CommandOutput(ctx, owner, id, report.Output.FirstLine)
func (a *AgentSessions) CommandOutput(ctx context.Context, owner OwnerID, id ID, before int) (CommandReport, error) {
	_, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return CommandReport{}, err
	}
	report, err := terminal.lastReport(ctx, owner, before)
	if _, lost := a.Find(ctx, owner, id); lost != nil {
		return CommandReport{}, lost
	}
	return report, err
}

// findTerminal is Find for what needs the shell integration too.
func (a *AgentSessions) findTerminal(
	ctx context.Context, owner OwnerID, id ID,
) (AgentSession, *commandTerminal, error) {
	found, err := a.Find(ctx, owner, id)
	if err != nil {
		return AgentSession{}, nil, err
	}
	live, err := a.registry.sessions.find(id)
	if err != nil {
		return AgentSession{}, nil, err
	}
	if live.terminal == nil {
		return AgentSession{}, nil, fmt.Errorf("%w: it is switched off", ErrNoShellIntegration)
	}
	return found, live.terminal, nil
}

// awaitPrompt returns nil once the shell is free. It waits for a session that
// just opened and for a command that just ended, but not for a running one. After
// a command with sudo it is free once the ticket of that is gone.
func (t *commandTerminal) awaitPrompt(ctx context.Context) error {
	limits := t.phaseLimits()
	for {
		changed, phase := t.watch()
		if err := t.refusal(ctx, phase); err != nil {
			return err
		}
		if phase == phaseIdle && !t.owesTicket() && !t.isDelivering() {
			return t.awaitDrawnPrompt(ctx)
		}
		select {
		case <-changed:
		case <-limits[phase]:
			return overdue(phase)
		case <-t.closed:
			return ErrUnknownSession
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// phaseLimits returns when waiting for the end of each phase is over.
func (t *commandTerminal) phaseLimits() map[terminalPhase]<-chan time.Time {
	ready := time.After(t.limits.Ready)
	return map[terminalPhase]<-chan time.Time{
		phaseOpening: ready, phaseLoading: ready,
		phaseSettling: time.After(busyGrace), phaseBusy: time.After(busyGrace),
	}
}

// refusal returns why waiting for the prompt is of no use, or nil.
func (t *commandTerminal) refusal(ctx context.Context, phase terminalPhase) error {
	if t.control.isUser() {
		return ErrUserInControl
	}
	if t.control.isOutdated(ctx) {
		return ErrHandedBack
	}
	switch phase {
	case phaseUnavailable:
		return ErrNoShellIntegration
	case phaseSending, phaseRunning:
		return ErrCommandRunning
	default:
		return nil
	}
}

func overdue(phase terminalPhase) error {
	if phase == phaseBusy || phase == phaseSettling {
		return ErrTerminalBusy
	}
	return fmt.Errorf("%w yet: the shell shows no prompt", ErrNoShellIntegration)
}

func (t *commandTerminal) awaitDrawnPrompt(ctx context.Context) error {
	for limit := time.Now().Add(promptPatience); time.Now().Before(limit); {
		t.mutex.Lock()
		quiet := time.Since(t.lastOutput)
		t.mutex.Unlock()
		if quiet >= promptSettle {
			return nil
		}
		select {
		case <-time.After(promptSettle - quiet):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// runCommand returns the state of the command after it ended, or after the
// limit.
func (t *commandTerminal) runCommand(ctx context.Context, owner OwnerID, command string) (CommandReport, error) {
	run, err := t.begin(ctx, owner, command)
	if err != nil {
		return CommandReport{}, err
	}
	if err := t.awaitStart(ctx, run); err != nil {
		return CommandReport{}, err
	}
	if err := t.awaitResult(ctx, run); err != nil {
		return CommandReport{}, err
	}
	return t.reportOf(run)
}

// awaitResult returns nil once there is something to report.
func (t *commandTerminal) awaitResult(ctx context.Context, run *commandRun) error {
	limit := time.NewTimer(t.limits.Run)
	defer limit.Stop()
	if err := t.awaitEndOrScreen(ctx, run, limit.C); err != nil {
		return err
	}
	return t.awaitDelivery(ctx, run, limit.C)
}

// awaitEndOrScreen also returns for a full-screen program that drew its screen: there is
// nothing to wait for then, as it goes on until somebody ends it.
func (t *commandTerminal) awaitEndOrScreen(ctx context.Context, run *commandRun, limit <-chan time.Time) error {
	filled, drawn := (<-chan struct{})(run.filled), (<-chan time.Time)(nil)
	for {
		select {
		case <-filled:
			filled, drawn = nil, t.watching.clock.After(firstDrawing)
			continue
		case <-drawn:
			if drawn = nil; !t.isFullScreenNow(run) {
				continue
			}
		case <-run.ended:
		case <-run.seized:
		case <-run.quieted:
		case <-limit:
		case <-t.closed:
		case <-ctx.Done():
			return ctx.Err()
		}
		return nil
	}
}

// begin takes the terminal for one command. The shell gets it when it says that
// it is ready to read: keys typed at a program would do something else. Whether
// the user has the terminal is decided here, whatever was seen before.
func (t *commandTerminal) begin(ctx context.Context, owner OwnerID, command string) (*commandRun, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if err := cmp.Or(ctx.Err(), t.refusal(ctx, t.phase), t.ticketRefusal(ctx, command)); err != nil {
		return nil, err
	}
	if t.phase != phaseIdle || t.isTicketDue() || t.delivery.isOpen {
		return nil, ErrTerminalBusy
	}
	t.closeTurn()
	t.run = newCommandRun(rand.Text(), owner, command)
	t.run.passwordLine.prompt = []byte(t.sudoPrompt)
	t.run.observeRun(ctx)
	t.run.isCalledOff = func() bool { return ctx.Err() != nil }
	t.enter(phaseSending)
	t.hide()
	t.typeForAgent(triggerKeys)
	t.beginSudo(ctx)
	return t.run, nil
}

// awaitStart returns nil once the shell runs the command. When ctx ends first
// it still waits, for the short time the shell takes to be free again.
func (t *commandTerminal) awaitStart(ctx context.Context, run *commandRun) error {
	limit := time.NewTimer(t.limits.Start)
	defer limit.Stop()
	cancelled := ctx.Done()
	for {
		select {
		case <-run.started:
		case <-run.ended:
		case <-t.closed:
		case <-limit.C:
		case <-cancelled:
			t.withdraw(run)
			cancelled = nil
			continue
		}
		err := t.startOf(run)
		return cmp.Or(ctx.Err(), err)
	}
}

// withdraw keeps the shell from getting a command it did not ask for yet.
func (t *commandTerminal) withdraw(run *commandRun) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	run.withdrawn = !run.sent
}

// startOf returns why the command did not start, and then gives the terminal
// back to the user.
func (t *commandTerminal) startOf(run *commandRun) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if run.hasStarted() {
		return nil
	}
	if t.run == run {
		t.giveUpCommand()
	}
	if run.sent {
		return ErrCommandOutcomeUnknown
	}
	if isClosed(run.seized) {
		return ErrUserInControl
	}
	// The phase says that nobody wants the command when the shell asks for it.
	return ErrCommandNotStarted
}

// giveUpCommand takes back what serve did not get to type: it must not come after
// the call gave up, in front of what the user types next (issue #20). A shell that
// got it is on its own.
func (t *commandTerminal) giveUpCommand() {
	t.dropCommand()
	if t.phase != phaseSending {
		return
	}
	t.lines.block = BlockCommandRunning
	t.enter(phaseBusy)
	t.stopHiding()
	t.releaseHeld()
}

// reportOf keeps saying that the user took over, even if they handed the
// terminal back since: the call was interrupted.
func (t *commandTerminal) reportOf(run *commandRun) (CommandReport, error) {
	if t.isWithheld(run) {
		return CommandReport{State: CommandWithheld}, nil
	}
	if isClosed(run.seized) {
		report := t.report(run, 0)
		report.State, report.ExitCode = CommandTakenOver, 0
		return report, nil
	}
	if (isClosed(run.ended) || isClosed(t.closed)) && !t.hasCompleted(run) {
		return CommandReport{}, ErrCommandOutcomeUnknown
	}
	return t.report(run, 0), nil
}

func (t *commandTerminal) isWithheld(run *commandRun) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return run.isWithheld
}

func (t *commandTerminal) hasCompleted(run *commandRun) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return run.completed
}

func (t *commandTerminal) lastReport(ctx context.Context, owner OwnerID, before int) (CommandReport, error) {
	report, err := t.reportOfLast(owner, before)
	report.Screen = t.readTurn(ctx)
	if report.Screen.TotalLines > 0 {
		return report, nil
	}
	return report, err
}

// reportOfLast fails for a command there is nothing to tell about, with the
// state that stands for that.
func (t *commandTerminal) reportOfLast(owner OwnerID, before int) (CommandReport, error) {
	t.mutex.Lock()
	run, isUser := t.run, t.control.isUser()
	t.mutex.Unlock()
	if run == nil || run.owner != owner || !run.hasStarted() {
		if isUser {
			return CommandReport{State: CommandTakenOver}, nil
		}
		return CommandReport{State: CommandNone}, ErrNoCommandYet
	}
	if t.isWithheld(run) {
		return CommandReport{State: CommandWithheld}, nil
	}
	isTheirs := isUser && isClosed(run.seized)
	if isClosed(run.ended) && !t.hasCompleted(run) && !isTheirs {
		return CommandReport{State: CommandLost}, ErrCommandOutcomeUnknown
	}
	return t.report(run, before), nil
}
