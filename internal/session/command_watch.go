package session

import (
	"slices"
	"sync"
	"time"
)

// These keep an agent that runs one silent command after another from flooding the
// user with notifications. A notice beyond them comes late, if the command still
// waits then.
const (
	// noticeSpacing is between two of one session.
	noticeSpacing = time.Minute
	// maxNotices is how many come within noticeWindow, all sessions together: an
	// agent can open one for each command.
	maxNotices   = 3
	noticeWindow = 5 * time.Minute

	// noticeLife is when a notification that could not be shown is no news anymore.
	noticeLife = 30 * time.Second
)

// CommandClock tells how long a command has been silent. The system clock is the
// default.
//
//	sessions := session.NewService(dialer, observer).WithCommandClock(clock)
type CommandClock interface {
	Now() time.Time
	After(wait time.Duration) <-chan time.Time
}

type systemCommandClock struct{}

func (systemCommandClock) Now() time.Time { return time.Now() }

func (systemCommandClock) After(wait time.Duration) <-chan time.Time { return time.After(wait) }

// WithCommandClock changes the clock that CommandLimits.Quiet runs on. Call it
// before the first Open.
//
//	sessions := session.NewService(dialer, observer).WithCommandClock(clock)
func (s *Service) WithCommandClock(clock CommandClock) *Service {
	s.commandClock = clock
	return s
}

// CommandWaiting tells that a command of an agent may wait for input, or that it
// does not anymore. It holds nothing of the command. It is the payload of the
// event "session:command-waiting".
//
//	agentSessions.OnCommandWaiting(func(changed session.CommandWaiting) { emit("session:command-waiting", changed) })
type CommandWaiting struct {
	SessionID ID `json:"sessionId"`
	// HostName is the name the user gave the host.
	HostName string `json:"hostName"`
	Waiting  bool   `json:"waiting"`
	// Notify is set when the user should hear of it wherever they look.
	Notify bool `json:"-"`
}

// OnCommandWaiting calls listener from now on whenever a command that did not end
// has printed nothing for CommandLimits.Quiet, and when it goes on, ends or is
// taken over by the user after that. No terminal waits for listener. When it hangs
// for a while, what it missed has no Notify anymore.
//
//	agentSessions.OnCommandWaiting(func(changed session.CommandWaiting) { showMark(changed) })
func (a *AgentSessions) OnCommandWaiting(listener func(CommandWaiting)) {
	clock := a.registry.sessions.commandClock
	lane := &newsLane[waitingNews]{
		sessionOf: func(news waitingNews) ID { return news.changed.SessionID },
		tell: func(news waitingNews) {
			news.changed.Notify = news.changed.Notify && clock.Now().Sub(news.at) < noticeLife
			listener(news.changed)
		},
	}
	a.registry.sessions.addLane(lane)
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.waitingListeners = append(a.waitingListeners, lane)
}

type waitingNews struct {
	changed CommandWaiting
	at      time.Time
}

// WaitingCommands returns the sessions whose command may wait for input, oldest
// first.
//
//	for _, waiting := range agentSessions.WaitingCommands() { showMark(waiting) }
func (a *AgentSessions) WaitingCommands() []CommandWaiting {
	waiting := []CommandWaiting{}
	for _, entry := range a.registry.List() {
		live, err := a.registry.sessions.find(entry.SessionID)
		if err == nil && live.terminal != nil && live.terminal.isToldWaiting() {
			waiting = append(waiting, CommandWaiting{SessionID: entry.SessionID, HostName: entry.Label, Waiting: true})
		}
	}
	return waiting
}

func (a *AgentSessions) announceWaiting(changed CommandWaiting) {
	entry, _ := a.registry.runningEntry(changed.SessionID)
	changed.HostName = entry.Label
	news := waitingNews{changed: changed, at: a.registry.sessions.commandClock.Now()}
	a.mutex.Lock()
	lanes := slices.Clone(a.waitingListeners)
	a.mutex.Unlock()
	for _, lane := range lanes {
		lane.post(news)
	}
}

// noticeBudget counts the notifications of all sessions. The zero value is ready.
type noticeBudget struct {
	mutex sync.Mutex
	shown []time.Time
}

// take spends one, or returns how long to wait for it.
func (n *noticeBudget) take(now time.Time) (wait time.Duration) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.shown = slices.DeleteFunc(n.shown, func(at time.Time) bool { return now.Sub(at) >= noticeWindow })
	if len(n.shown) >= maxNotices {
		return n.shown[0].Add(noticeWindow).Sub(now)
	}
	n.shown = append(n.shown, now)
	return 0
}

// commandWatch notices when a command of the agent goes silent. serve runs it, so
// it ends with the session. The mutex of the terminal guards it.
type commandWatch struct {
	clock CommandClock
	// announce is nil in a session of the user.
	announce func(CommandWaiting)
	// notices is shared by all sessions of agents, and nil without announce.
	notices *noticeBudget
	// told is whether a command waits, as announced last.
	told bool
	// noticed is when the user was notified last.
	noticed time.Time
}

func (t *commandTerminal) isToldWaiting() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.watching.told
}

// watchCommand tells the news about the command and returns when to look again,
// or nil when there is nothing to look for until something else happens.
func (t *commandTerminal) watchCommand() <-chan time.Time {
	news, wait := t.lookAtCommand()
	if news != nil && t.watching.announce != nil {
		t.watching.announce(*news)
	}
	if wait <= 0 {
		return nil
	}
	return t.watching.clock.After(wait)
}

func (t *commandTerminal) lookAtCommand() (news *CommandWaiting, wait time.Duration) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	now := t.watching.clock.Now()
	changed := CommandWaiting{SessionID: t.session}
	if t.isWatched() {
		wait = t.run.lastOutput.Add(t.limits.Quiet).Sub(now)
		changed.Waiting = wait <= 0
	}
	if changed.Waiting {
		t.run.fallQuiet()
		changed.Notify, wait = t.noticeAt(now)
	}
	if changed.Waiting == t.watching.told && !changed.Notify {
		return nil, wait
	}
	t.watching.told = changed.Waiting
	return &changed, wait
}

// isWatched is false once the user took over: they see for themselves. It also is
// while Pegasus is about to answer sudo.
func (t *commandTerminal) isWatched() bool {
	return t.phase == phaseRunning && !isClosed(t.run.ended) && !t.control.isUser() && !t.isLookingIntoSudo()
}

// noticeAt returns whether the user is to be notified now, or how long to wait
// before that. Each silence of a command is worth one notice, and none when the user
// was told that sudo waits for them.
func (t *commandTerminal) noticeAt(now time.Time) (isDue bool, wait time.Duration) {
	if t.run.isNoticed || t.isToldOfSudo() {
		return false, 0
	}
	if remaining := t.watching.noticed.Add(noticeSpacing).Sub(now); remaining > 0 {
		return false, remaining
	}
	if t.watching.notices == nil {
		return false, 0
	}
	if remaining := t.watching.notices.take(now); remaining > 0 {
		return false, remaining
	}
	t.run.isNoticed, t.watching.noticed = true, now
	return true, 0
}

// noteCommandOutput runs with all output of the command.
func (t *commandTerminal) noteCommandOutput() {
	t.run.lastOutput = t.watching.clock.Now()
	if t.run.isQuiet {
		t.run.isQuiet, t.run.isNoticed = false, false
		t.wake()
	}
}

// fallQuiet ends the call that waits for the command.
func (c *commandRun) fallQuiet() {
	c.isQuiet = true
	if !isClosed(c.quieted) {
		close(c.quieted)
	}
}
