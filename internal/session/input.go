package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Reasons an input of an agent was not typed that callers branch on with errors.Is.
var (
	// ErrNothingRunning means that no command of the client runs in the session. At a
	// prompt the input would be a command that nobody judged.
	ErrNothingRunning = errors.New("no command of the client is running in the session")
	// ErrSecretAsked means that the program asks for a password or another secret, or
	// hides what is typed. That is for the user.
	ErrSecretAsked = errors.New("the program asks for a secret")
	// ErrEchoUnknown means that the server could not tell whether it does.
	ErrEchoUnknown = errors.New("the server does not tell whether the terminal shows what is typed")
	// ErrScreenChanged means that the screen is not the one the user decided about, or
	// does not stand still.
	ErrScreenChanged = errors.New("the screen changed")
	// ErrAnsweringSudo means that sudo asks for the password, and that Pegasus or the
	// user is about to type it, or that nobody knows yet who read it. Any key of the
	// agent, Ctrl+C first of all, could end sudo and leave the password to the shell.
	ErrAnsweringSudo = errors.New("a password for sudo is being typed in the terminal")
	// ErrInterruptedJustNow means that the last Ctrl+C of the agent was a moment ago.
	ErrInterruptedJustNow = errors.New("the agent sent Ctrl+C a moment ago")
)

// maxInputLooks is how often output that changes nothing on the screen may come
// between the last look and the keys.
const maxInputLooks = 5

// InputView is what an input is about: the running command, and the end of the
// screen as the agent can read it. An approval holds for this view alone.
//
//	view, err := agentSessions.LookAtInput(ctx, owner, id, input)
type InputView struct {
	AgentSession
	Command string
	Screen  string
	// Marked are the parts of the screen in reverse video, as the entry that a menu is
	// at, from the top.
	Marked []string
	// IsUnproven is set when only typing can tell whether the program hides what is
	// typed, as in a command that sudo runs. The text may be a secret then.
	IsUnproven bool
	// Line is what the agent typed before and did not end, which the input goes on with.
	Line AgentLine
	// IsEditing is set while a line editor, such as that of a shell, reads the input.
	IsEditing bool
	// IsSudoUnlocked is set while sudo may run something without asking for the password: the
	// user approved the command as one with sudo, or KeepsSudoTicket holds.
	IsSudoUnlocked bool
	// Asked is the whole screen while a program draws on it, or nil. It says more than Screen
	// and Marked then, and goes on while the question waits.
	Asked *AskedScreen
	seen  inputScreen
}

// LastLine returns the last line of the screen, where the cursor is as a rule.
//
//	line := view.LastLine() + input.Text
func (v InputView) LastLine() string { return v.seen.lastLine() }

// LookAtInput tells whether TypeInput would type the input now, and what the user
// has to see before they decide. It waits up to three seconds for a program that
// still prints. It fails as Find does, with ErrUserInControl, ErrHandedBack,
// ErrNothingRunning, ErrAnsweringSudo, ErrScreenChanged, ErrSecretAsked, ErrEchoUnknown or
// ErrInvalidInput, in this order: an input that came while a secret is asked for may
// be one, and must not be told apart by its form.
//
//	view, err := agentSessions.LookAtInput(ctx, owner, id, session.AgentInput{Text: "y", Keys: "enter"})
func (a *AgentSessions) LookAtInput(ctx context.Context, owner OwnerID, id ID, input AgentInput) (InputView, error) {
	found, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return InputView{}, err
	}
	seen, err := terminal.seeStillInputScreen(ctx, owner)
	if err != nil {
		return InputView{}, err
	}
	verdict, err := terminal.judgeSecret(ctx, seen, input)
	if err := cmp.Or(err, input.validate()); err != nil {
		return InputView{IsUnproven: verdict == echoToProve}, err
	}
	return InputView{
		AgentSession: found, Command: seen.run.command, Screen: seen.readable(), Marked: seen.marked,
		IsUnproven: verdict == echoToProve,
		Line:       seen.line, IsEditing: seen.isEditing, IsSudoUnlocked: seen.isSudoUnlocked,
		Asked: newAskedScreen(seen), seen: seen,
	}, nil
}

// AwaitOutdated returns true once view is not how things are anymore: the screen
// changed, the command ended, or the user took the terminal. It returns false when
// ctx ends first.
//
//	if agentSessions.AwaitOutdated(asking, owner, view) { withdrawTheQuestion() }
func (a *AgentSessions) AwaitOutdated(ctx context.Context, owner OwnerID, view InputView) bool {
	live, err := a.registry.sessions.find(view.ID)
	if err != nil || live.terminal == nil {
		return true
	}
	return live.terminal.awaitOtherScreen(ctx, owner, view.seen, view.Asked)
}

// TypeInput types an input into the running command of owner, if everything still is
// as in approved, the view the user decided about. It fails as LookAtInput does, and
// then typed nothing, except for ErrCommandOutcomeUnknown and a FirstKeyError. Ctrl+C alone needs no view
// and is typed whatever the program asks, unless that is sudo, but only once in two
// seconds.
//
// The look at the screen and the keys are one step for the user, the panic button and
// the end of the command. The switch of the host is read right before it.
//
//	typed, err := agentSessions.TypeInput(ctx, owner, id, input, view)
func (a *AgentSessions) TypeInput(
	ctx context.Context, owner OwnerID, id ID, input AgentInput, approved InputView,
) (TypedInput, error) {
	_, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return TypedInput{}, err
	}
	screen := approved.approvedScreen()
	verdict, err := terminal.confirmInput(ctx, owner, input, screen)
	if err := cmp.Or(input.validate(), err); err != nil {
		return TypedInput{}, err
	}
	// The question about the echo took a moment.
	if _, err := a.Find(ctx, owner, id); err != nil {
		return TypedInput{}, err
	}
	run, err := terminal.typerFor(verdict)(ctx, owner, input, screen)
	if err != nil {
		return TypedInput{}, err
	}
	slog.Info("agent_input_typed", "session_id", id, "is_interrupt", input.IsInterrupt())
	return TypedInput{sessions: a, terminal: terminal, run: run, owner: owner, id: id}, nil
}

// confirmInput is the slow part of the last look.
func (t *commandTerminal) confirmInput(
	ctx context.Context, owner OwnerID, input AgentInput, approved inputScreen,
) (echoVerdict, error) {
	if input.IsInterrupt() {
		return echoShown, nil
	}
	seen, err := t.seeInputScreen(ctx, owner)
	if err != nil {
		return echoRefused, err
	}
	if !seen.isSame(approved) {
		return echoRefused, ErrScreenChanged
	}
	return t.judgeSecret(ctx, seen, input)
}

// typeInput looks again whenever something was shown since the last look.
func (t *commandTerminal) typeInput(
	ctx context.Context, owner OwnerID, input AgentInput, approved inputScreen,
) (*commandRun, error) {
	seen := approved
	for range maxInputLooks {
		run, err := t.typeInputAt(ctx, owner, input, seen)
		if run != nil || err != nil {
			return run, err
		}
		if seen, err = t.seeInputScreen(ctx, owner); err != nil {
			return nil, err
		}
		if !seen.isSame(approved) {
			break
		}
	}
	return nil, ErrScreenChanged
}

// typeInputAt holds the typing lock, as the keys of the user do. It returns no run
// when something was shown since seen.
func (t *commandTerminal) typeInputAt(
	ctx context.Context, owner OwnerID, input AgentInput, seen inputScreen,
) (*commandRun, error) {
	t.typing.Lock()
	defer t.typing.Unlock()
	run, keys, err := t.takeInput(ctx, owner, input, seen)
	if run == nil || err != nil {
		return nil, err
	}
	if _, err := t.shell.Write([]byte(keys)); err != nil {
		return nil, fmt.Errorf("%w: type an input: %w", ErrCommandOutcomeUnknown, err)
	}
	return run, nil
}

// takeInput is the last look before the keys leave. From here on no saved sudo
// password is typed for this command: a program that takes commands could have got
// another sudo to run, which the user approved nothing of.
func (t *commandTerminal) takeInput(
	ctx context.Context, owner OwnerID, input AgentInput, seen inputScreen,
) (run *commandRun, keys string, err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if err := t.inputRefusal(ctx, owner); err != nil {
		return nil, "", err
	}
	if input.IsInterrupt() {
		err = t.input.takeInterrupt(t.watching.clock.Now())
	} else {
		err = t.answerRefusal(seen)
	}
	if err != nil || !input.IsInterrupt() && t.input.revision != seen.revision {
		return nil, "", err
	}
	t.sudo.isApproved = false
	t.restartSilence()
	t.run.redraws.noteKeys(t.run.lastOutput)
	t.noteAgentInput(ctx, input)
	return t.run, input.typed(t.input.hasCursorKeys), nil
}

// answerRefusal is about what is typed for one screen alone. It runs under the mutex.
func (t *commandTerminal) answerRefusal(seen inputScreen) error {
	if t.run != seen.run || t.isSudoUnlocked() != seen.isSudoUnlocked {
		return ErrScreenChanged
	}
	return nil
}

// inputRefusal returns why nothing can be typed for the agent, whatever it is. It
// runs under the mutex.
func (t *commandTerminal) inputRefusal(ctx context.Context, owner OwnerID) error {
	isTheirs := t.run != nil && t.run.owner == owner && !isClosed(t.run.ended)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case isClosed(t.closed):
		return ErrUnknownSession
	case t.control == nil || t.control.isUser():
		return ErrUserInControl
	case t.control.isOutdated(ctx):
		return ErrHandedBack
	case t.phase == phaseUnavailable:
		return ErrNoShellIntegration
	case t.phase != phaseRunning || !isTheirs:
		return ErrNothingRunning
	case t.isAtSudoPrompt() || t.delivery.isOpen:
		return ErrAnsweringSudo
	default:
		return nil
	}
}

// TypedInput is an input that reached a running command.
//
//	report, err := typed.Await(ctx)
type TypedInput struct {
	sessions *AgentSessions
	terminal *commandTerminal
	run      *commandRun
	owner    OwnerID
	id       ID
}

// Await returns the state of the command once it ended, fell silent, was taken over
// by the user, or after CommandLimits.Run. A full-screen program answers by what it draws, and
// Await returns once that is over. It fails as RunCommand does for a command that started.
//
//	report, err := typed.Await(ctx)
func (i TypedInput) Await(ctx context.Context) (CommandReport, error) {
	if err := i.terminal.awaitReaction(ctx, i.run); err != nil {
		return CommandReport{}, err
	}
	if _, err := i.sessions.Find(ctx, i.owner, i.id); err != nil {
		return CommandReport{}, fmt.Errorf("%w: the session was taken away: %w", ErrCommandOutcomeUnknown, err)
	}
	return i.terminal.reportOf(i.run)
}

func (t *commandTerminal) awaitReaction(ctx context.Context, run *commandRun) error {
	limit := time.NewTimer(t.limits.Run)
	defer limit.Stop()
	for {
		silence, isOver := t.untilSilence(run)
		if isOver {
			return nil
		}
		select {
		case <-silence:
		case <-run.ended:
		case <-run.seized:
		case <-limit.C:
			return nil
		case <-t.closed:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// lookSpacing is for an input that starts a full-screen program, as one to a shell can. No
// channel tells of that.
const lookSpacing = time.Second

// untilSilence returns when to look again. The first silence of a command closes a
// channel, and this one may not be the first.
func (t *commandTerminal) untilSilence(run *commandRun) (silence <-chan time.Time, isOver bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if isClosed(run.ended) || isClosed(run.seized) {
		return nil, true
	}
	now := t.watching.clock.Now()
	wait := run.lastOutput.Add(t.limits.Quiet).Sub(now)
	if wait <= 0 {
		run.fallQuiet()
		return nil, true
	}
	if t.isFullScreen(run) {
		wait = min(wait, run.redraws.untilAnswered(now))
	}
	if wait <= 0 {
		return nil, true
	}
	return t.watching.clock.After(min(wait, lookSpacing)), false
}
