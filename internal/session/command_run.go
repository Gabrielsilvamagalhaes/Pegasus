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
	CommandCompleted    CommandState = "completed"
)

// CommandReport is what is known about a command.
//
//	report, err := agentSessions.RunCommand(ctx, owner, id, "uptime")
type CommandReport struct {
	State CommandState
	// ExitCode only means something for a completed command.
	ExitCode int
	Output   OutputPage
}

// commandRun is one command of an agent. The mutex of its terminal guards it,
// except for output.
type commandRun struct {
	id      string
	owner   OwnerID
	command string
	// isCalledOff tells whether the call that asked for the command ended.
	isCalledOff func() bool
	// raw is output of the command that is not in output yet.
	raw []byte
	// sent is set once the shell was given the command, and withdrawn when the
	// caller stopped waiting before that. Never both.
	sent      bool
	withdrawn bool
	exitCode  int
	// completed is set when the shell reported the exit code.
	completed bool
	started   chan struct{}
	ended     chan struct{}

	// reading guards output, which takes long to read compared to a key press.
	// It is taken before the mutex of the terminal.
	reading sync.Mutex
	output  outputBuffer
}

func newCommandRun(id string, owner OwnerID, command string) *commandRun {
	return &commandRun{
		id: id, owner: owner, command: command, isCalledOff: func() bool { return false }, started: make(chan struct{}), ended: make(chan struct{}),
	}
}

func (c *commandRun) hasStarted() bool { return isClosed(c.started) }

// end is called at most once: only a run in progress ends.
func (c *commandRun) end(exitCode int, completed bool) {
	c.exitCode, c.completed = exitCode, completed
	close(c.ended)
}

// report leaves the secrets of the markers out: a command can print the
// variables of the shell, and whoever knows a secret could forge its marker.
func (t *commandTerminal) report(run *commandRun, before int) CommandReport {
	report := t.readOutput(run)
	run.reading.Lock()
	report.Output = run.output.page(before)
	run.reading.Unlock()
	for _, secret := range []string{t.key, run.id} {
		report.Output.Text = strings.ReplaceAll(report.Output.Text, secret, "***")
	}
	return report
}

// readOutput turns what a command printed into lines, without holding up the
// keys of the user. It returns the state of the command as of that output, so
// one that completed has all of it.
func (t *commandTerminal) readOutput(run *commandRun) CommandReport {
	run.reading.Lock()
	defer run.reading.Unlock()
	report := CommandReport{State: CommandStillRunning}
	t.mutex.Lock()
	raw := run.raw
	run.raw = nil
	if run.completed {
		report.State, report.ExitCode = CommandCompleted, run.exitCode
	}
	t.mutex.Unlock()
	run.output.write(raw)
	return report
}

func isClosed(channel <-chan struct{}) bool {
	select {
	case <-channel:
		return true
	default:
		return false
	}
}
