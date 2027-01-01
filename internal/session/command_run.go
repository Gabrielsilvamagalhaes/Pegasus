package session

import (
	"errors"
	"strings"
	"sync"
	"time"
)

// Reasons a command was not run, or its outcome is not known, that callers
// branch on with errors.Is.
var (
	// ErrNoShellIntegration means that the shell of the session prints no
	// markers: it is switched off for the host, the shell is neither bash nor
	// zsh, or it did not answer. Nothing was typed for the command.
	ErrNoShellIntegration = errors.New("no shell integration in the session")
	// ErrCommandRunning means that an earlier command of an agent still runs.
	ErrCommandRunning = errors.New("a command is still running in the session")
	// ErrTerminalBusy means that the user started something in the terminal.
	ErrTerminalBusy = errors.New("the terminal is busy with something the user started")
	// ErrCommandNotStarted means that the shell did not take the command, which
	// was not and will not be run.
	ErrCommandNotStarted = errors.New("the shell did not take the command")
	// ErrCommandOutcomeUnknown means that the command was sent and may have run,
	// and that nothing can tell how it ended.
	ErrCommandOutcomeUnknown = errors.New("the outcome of the command is unknown")
	// ErrNoCommandYet means that the client ran no command in the session.
	ErrNoCommandYet = errors.New("no command was run in the session")
)

// CommandLimits is how long the steps of running a command may take. A zero
// field takes its default.
//
//	sessions.WithCommandLimits(session.CommandLimits{Run: time.Second})
type CommandLimits struct {
	// Ready is how long to wait for a session that just opened to show its
	// first prompt and take the shell integration. The default is 15 seconds.
	Ready time.Duration
	// Start is how long a free shell may take to accept a command. The default
	// is 5 seconds.
	Start time.Duration
	// Run is how long to wait for a command to end before reporting that it
	// still runs. The default is 60 seconds.
	Run time.Duration
	// Quiet is how long a command may print nothing before it is reported as
	// possibly waiting for input, and the user is notified. The default is 15
	// seconds.
	Quiet time.Duration
}

func (l CommandLimits) withDefaults() CommandLimits {
	if l.Ready <= 0 {
		l.Ready = 15 * time.Second
	}
	if l.Start <= 0 {
		l.Start = 5 * time.Second
	}
	if l.Run <= 0 {
		l.Run = time.Minute
	}
	if l.Quiet <= 0 {
		l.Quiet = 15 * time.Second
	}
	return l
}

// WithCommandLimits changes how long commands of agents may take. Call it before
// the first Open.
//
//	sessions := session.NewService(dialer, observer).WithCommandLimits(session.CommandLimits{Run: time.Second})
func (s *Service) WithCommandLimits(limits CommandLimits) *Service {
	s.commands = limits
	return s
}

// CommandState is how far a command is.
//
//	if report.State == session.CommandCompleted { use(report.ExitCode) }
type CommandState string

// The states of a command that started.
const (
	CommandStillRunning CommandState = "running"
	// CommandMaybeWaiting means that the command did not end and has printed
	// nothing for CommandLimits.Quiet. Nothing tells work from a question.
	CommandMaybeWaiting CommandState = "running_or_waiting_for_input"
	CommandCompleted    CommandState = "completed"
	// CommandTakenOver means that the user has the terminal, and that they took
	// it before the command ended. The output is what it printed until then.
	CommandTakenOver CommandState = "user_in_control"
	// CommandNone comes with a Screen only: no command of the client started.
	CommandNone CommandState = "none"
	// CommandLost comes with a Screen only: the command was given to the shell,
	// and nothing can tell how it ended.
	CommandLost CommandState = "outcome_unknown"
	// CommandWithheld comes without anything else, for good. The sudo of the command
	// was gone when Pegasus typed the password for it, and the shell got it: what the
	// terminal printed from then on may have the password in it (issue #21).
	CommandWithheld CommandState = "withheld"
)

func (s CommandState) isRunning() bool { return s == CommandStillRunning || s == CommandMaybeWaiting }

// CommandReport is what is known about a command.
//
//	report, err := agentSessions.RunCommand(ctx, owner, id, "uptime")
type CommandReport struct {
	State CommandState
	// ExitCode only means something for a completed command.
	ExitCode int
	Output   OutputPage
	// IsFullScreen is set while a program draws on the whole screen. Output then has what it
	// printed, in the order it did, which reads as nothing: ReadScreen tells how it looks.
	IsFullScreen bool
	// Screen is the end of what the terminal showed since the user last took it.
	// It is empty until they hand it back, and once the agent got it and another
	// command ran.
	Screen OutputPage
}

// commandRun is one command of an agent. The mutex of its terminal guards it,
// except for output.
type commandRun struct {
	id      string
	owner   OwnerID
	command string
	// isCalledOff tells whether the call that asked for the command ended.
	isCalledOff func() bool
	recording
	// passwordLine filters what goes in the recording.
	passwordLine sudoFilter
	// line is what the agent typed into it and did not end yet.
	line AgentLine
	// isApprovedSudo is set when the user approved it knowing that it runs sudo.
	isApprovedSudo bool
	// sent is set once the shell was given the command, and withdrawn when the
	// caller stopped waiting before that. Never both.
	sent      bool
	withdrawn bool
	// isAsked is set once the shell said that it waits for the command.
	isAsked  bool
	exitCode int
	// completed is set when the shell reported the exit code.
	completed bool
	// isWithheld is set when the agent may read nothing of it, see CommandWithheld.
	isWithheld bool
	started    chan struct{}
	ended      chan struct{}
	// seized is closed when the user takes the terminal before the end.
	seized chan struct{}
	// quieted is closed when the command falls silent for the first time, and
	// isQuiet tells whether it is now. isNoticed is set once the user was told.
	quieted    chan struct{}
	isQuiet    bool
	isNoticed  bool
	lastOutput time.Time
	// filled is closed when a program of it draws on the whole screen for the first time, and
	// redraws tells whether it goes on by itself.
	filled  chan struct{}
	redraws redrawWatch
	// observer may be nil.
	observer CommandObserver
}

// recording is terminal output that turns into lines. The mutex of the terminal
// guards raw, which is what is not in output yet.
type recording struct {
	raw []byte
	// startsAt is the place in raw, counted from 1, where the last command started, or 0.
	startsAt int
	// reading guards output, which takes long to read compared to a key press.
	// It is taken before the mutex of the terminal.
	reading sync.Mutex
	output  outputBuffer
	// drawn is nil where only the lines count.
	drawn *drawnScreen
}

// freshOutput is what was recorded since the last look.
type freshOutput struct {
	raw      []byte
	startsAt int
}

// noteStart is for the start of a command: what was drawn before is not of it. It runs under
// the mutex of the terminal, as take does.
func (r *recording) noteStart() { r.startsAt = len(r.raw) + 1 }

func (r *recording) take() freshOutput {
	fresh := freshOutput{raw: r.raw, startsAt: r.startsAt}
	r.raw, r.startsAt = nil, 0
	return fresh
}

// absorb runs under reading.
func (r *recording) absorb(fresh freshOutput) {
	r.output.write(fresh.raw)
	if fresh.startsAt > 0 {
		r.drawn.drop()
	}
	r.drawn.write(fresh.raw[max(0, fresh.startsAt-1):])
}

func newCommandRun(id string, owner OwnerID, command string) *commandRun {
	return &commandRun{
		id: id, owner: owner, command: command, isCalledOff: func() bool { return false },
		started: make(chan struct{}), ended: make(chan struct{}), seized: make(chan struct{}),
		quieted: make(chan struct{}), filled: make(chan struct{}),
	}
}

func (c *commandRun) hasStarted() bool { return isClosed(c.started) }

// end is called at most once: only a run in progress ends.
func (c *commandRun) end(exitCode int, completed bool) {
	c.exitCode, c.completed = exitCode, completed
	close(c.ended)
}

func (c *commandRun) seize() {
	if !isClosed(c.seized) {
		close(c.seized)
	}
}

// report leaves the secrets of the markers out: a command can print the
// variables of the shell, and whoever knows a secret could forge its marker.
func (t *commandTerminal) report(run *commandRun, before int) CommandReport {
	report := t.readOutput(run)
	report.Output = t.pageOf(&run.recording, before, run.id)
	return report
}

func (t *commandTerminal) pageOf(recorded *recording, before int, secret string) OutputPage {
	recorded.reading.Lock()
	page := recorded.output.page(before)
	recorded.reading.Unlock()
	return t.masked(page, secret)
}

// masked is for everything the agent reads: with the ID of a command, or the key
// of the session, it could print a marker. A password that Pegasus typed may have
// been read by something else than sudo.
func (t *commandTerminal) masked(page OutputPage, commandID string) OutputPage {
	for _, secret := range []string{commandID, t.key} {
		if secret != "" {
			page.Text = strings.ReplaceAll(page.Text, secret, maskedText)
		}
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	page.Text = t.typed.mask(page.Text)
	return page
}

// readOutput turns what a command printed into lines, without holding up the
// keys of the user. It returns the state of the command as of that output, so
// one that completed has all of it.
func (t *commandTerminal) readOutput(run *commandRun) CommandReport {
	report := CommandReport{}
	t.digest(&run.recording, func() {
		report.State, report.ExitCode = t.stateOf(run)
		report.IsFullScreen = t.isFullScreen(run)
	})
	return report
}

// digest turns what was recorded so far into lines. inspect runs under the mutex
// of the terminal, at the moment the lines end at.
func (t *commandTerminal) digest(recorded *recording, inspect func()) {
	recorded.reading.Lock()
	defer recorded.reading.Unlock()
	t.mutex.Lock()
	fresh := recorded.take()
	inspect()
	t.mutex.Unlock()
	recorded.absorb(fresh)
}

func isClosed(channel <-chan struct{}) bool {
	select {
	case <-channel:
		return true
	default:
		return false
	}
}
