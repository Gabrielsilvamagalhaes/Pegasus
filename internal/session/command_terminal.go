package session

import (
	"bytes"
	"crypto/rand"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// terminalPhase is what the shell of a session is doing, as its markers and
// the keys that were typed tell.
type terminalPhase int

const (
	// phaseOpening lasts until the first prompt.
	phaseOpening terminalPhase = iota
	// phaseLoading lasts from the loader being typed to the first marker.
	phaseLoading
	// phaseIdle means that the shell waits at its prompt.
	phaseIdle
	// phaseSending lasts from the trigger being typed to the command starting.
	phaseSending
	phaseRunning
	// phaseSettling lasts from the end of a command to the prompt after it.
	phaseSettling
	// phaseBusy lasts from a line the user entered to the next prompt.
	phaseBusy
	// phaseUnavailable is final: the session has no shell integration.
	phaseUnavailable
)

// maxHidden is far more than the echo of what Pegasus types. Beyond it the
// output is something else, and the user must see it.
const maxHidden = 256 * 1024

// modeSwitch matches the sequences that switch a mode of the terminal, which
// must reach it even when they come among output that is hidden.
var modeSwitch = regexp.MustCompile(`\x1b\[\?[0-9;]*[hl]|\x1b[=>]`)

// commandTerminal runs the commands of agents in the shell of one session. It
// sits between the shell and both of its ends: it reads the markers out of the
// output, hides what Pegasus types for itself, and holds the keys of the user
// back while the shell reads from Pegasus.
//
// The goroutine of serve does all the typing, so no other method blocks on the
// server.
type commandTerminal struct {
	session ID
	shell   ssh.Shell
	server  shellAsker
	limits  CommandLimits
	// key is the ID of the markers that belong to no command.
	key string
	// loadID is the ID of the marker the loader asks for the script with.
	loadID string
	// sudoPrompt is what sudo asks for a password with, for issue #18. Programs
	// can read it from their environment, so it proves nothing by itself.
	sudoPrompt string
	// directory is where the shell starts, empty for where the server puts it.
	directory string
	// sudo follows that prompt, to answer it.
	sudo sudoWatch
	// ticket is what sudo may still allow without a password, and typed holds the
	// passwords that Pegasus typed, to keep them from the agent.
	ticket ticketState
	typed  typedPasswords
	// delivery follows the last of them until it is known who read it.
	delivery passwordDelivery
	// work wakes serve up. closed ends with the session.
	work   chan struct{}
	closed chan struct{}

	// typing keeps what is typed in the order it was decided. It is taken
	// before mutex.
	typing sync.Mutex
	mutex  sync.Mutex
	phase  terminalPhase
	// changed is closed and replaced when the phase changes.
	changed chan struct{}
	parser  osc133.Parser
	screen  firstPrompt
	// hiding collects the output that the user is not shown, in hidden.
	hiding bool
	hidden []byte
	// late is output that turned out not to be for hiding.
	late []byte
	// noted is the mark for the marker that is being obeyed, or nil: one that the shell
	// prints while Pegasus hides what it does marks nothing.
	noted *Mark
	// outbox is what serve types next, held what the user typed meanwhile.
	outbox []outgoingKeys
	held   []byte
	// heldSince is when the first of the held keys was typed.
	heldSince time.Time
	load      loadProgress
	// promptLines is how many line ends the prompt has.
	promptLines int
	run         *commandRun
	lastOutput  time.Time
	// control is nil without agents. turn records the terminal since the user last
	// took it, or shared it, until the next command of the agent.
	control *terminalControl
	turn    *userTurn
	lines   userLines
	// shown is the output of the session as the user saw it, while it has an agent.
	shown recording
	// isUnseen is set while the terminal can still draw something from before the
	// user shared it, see share.
	isUnseen bool
	// passwordLine filters what goes in shown and in turn.
	passwordLine sudoFilter
	watching     commandWatch
	// input follows what an input of the agent depends on.
	input inputWatch
	// enteredInputs hear of the inputs of the last command that ended a line, oldest
	// first, and leftInputs of those the shell took. One may be nil.
	enteredInputs, leftInputs []InputObserver
	// unreported are the commands that ended and whose observer did not hear yet.
	unreported []*commandRun
}

func newCommandTerminal(session ID, shell ssh.Shell, server shellAsker, limits CommandLimits) *commandTerminal {
	sudoPrompt := "[pegasus sudo " + rand.Text()[:10] + "] password: "
	terminal := &commandTerminal{
		session: session, shell: shell, server: server, limits: limits.withDefaults(),
		key: rand.Text(), loadID: rand.Text(), sudoPrompt: sudoPrompt,
		passwordLine: sudoFilter{prompt: []byte(sudoPrompt)},
		watching:     commandWatch{clock: systemCommandClock{}},
		work:         make(chan struct{}, 1), closed: make(chan struct{}), changed: make(chan struct{}),
	}
	terminal.shown.output, terminal.shown.drawn = newShownOutput(), newDrawnScreen()
	return terminal
}

// close tells whoever waits that the session ended, and forgets the passwords that
// were typed in it. Call it once.
func (t *commandTerminal) close() {
	t.shown.reading.Lock()
	t.shown.drawn.turnOff()
	t.shown.reading.Unlock()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.typed.wipe()
	close(t.closed)
}

// enter changes the phase. It runs under the mutex, as every method below that
// does not take it.
func (t *commandTerminal) enter(phase terminalPhase) {
	t.phase = phase
	t.control.noteBlock(t.handBackBlock())
	close(t.changed)
	t.changed = make(chan struct{})
}

func (t *commandTerminal) wake() {
	select {
	case t.work <- struct{}{}:
	default:
	}
}

// outgoingKeys are on their way to the shell. Those for the agent put a command
// or the integration in it, and are taken back when the user takes over.
type outgoingKeys struct {
	keys     string
	forAgent bool
}

func (t *commandTerminal) typeSoon(keys string) {
	t.outbox = append(t.outbox, outgoingKeys{keys: keys})
	t.wake()
}

func (t *commandTerminal) typeForAgent(keys string) {
	t.outbox = append(t.outbox, outgoingKeys{keys: keys, forAgent: true})
	t.wake()
}

// takeBack returns whether something for the agent was not typed yet, and now
// never will be.
func (t *commandTerminal) takeBack() bool {
	before := len(t.outbox)
	t.outbox = slices.DeleteFunc(t.outbox, func(waiting outgoingKeys) bool { return waiting.forAgent })
	return len(t.outbox) < before
}

// typeAsUser passes on what the user typed, or keeps it until the shell is
// done reading from Pegasus. It first takes the terminal from the agent. typing
// makes it wait for what is being typed, so whatever is still in the outbox then
// has not reached the shell.
func (t *commandTerminal) typeAsUser(keys []byte) error {
	t.typing.Lock()
	defer t.typing.Unlock()
	return t.passOn(keys)
}

// passOn runs under typing.
func (t *commandTerminal) passOn(keys []byte) error {
	if !t.takesPassword(keys) && t.holdsBack(keys) {
		return nil
	}
	_, err := t.shell.Write(keys)
	return err
}

func (t *commandTerminal) holdsBack(keys []byte) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	isTyped := t.control.isTyped(keys)
	if isTyped && t.control.take() {
		t.yieldToUser()
	}
	isReading := t.phase == phaseLoading || t.phase == phaseSending
	if !isTyped {
		// While the shell reads from Pegasus no program waits for a reply, and
		// one that came late would end up in what the shell reads.
		return isReading
	}
	if isReading {
		t.hold(keys)
		return true
	}
	t.noteUserKeys(keys)
	if len(t.outbox) == 0 {
		return false
	}
	// Behind what still has to be typed, or the keys would change places.
	t.typeSoon(string(keys))
	return true
}

func (t *commandTerminal) hold(keys []byte) {
	if len(t.held) == 0 {
		t.heldSince = time.Now()
		t.wake() // load has to wait less from now on
	}
	t.held = append(t.held, keys...)
}

func (t *commandTerminal) noteUserKeys(keys []byte) {
	t.lines.send(keys)
	t.passwordLine.noteKeys(keys)
	switch {
	case t.phase == phaseUnavailable:
		t.noteUnreadKeys(keys)
	case t.phase == phaseOpening:
		// The integration would be typed in the middle of what the user types.
		t.giveUp("the user typed first")
	case t.phase == phaseIdle && bytes.ContainsAny(keys, entersLine):
		t.enter(phaseBusy)
	default:
		t.control.noteBlock(t.handBackBlock())
	}
}

// releaseHeld types what the user typed while the shell was reading.
func (t *commandTerminal) releaseHeld() {
	if len(t.held) == 0 {
		return
	}
	keys := t.held
	t.held = nil
	t.noteUserKeys(keys)
	t.typeSoon(string(keys))
}

func (t *commandTerminal) hide() { t.hiding, t.hidden = true, nil }

// stopHiding shows with the next output what was hidden and is not the echo of
// Pegasus.
func (t *commandTerminal) stopHiding() {
	t.late = append(t.late, withoutTraces(t.hidden)...)
	t.hiding, t.hidden = false, nil
	t.wake()
}

// replaceHidden drops what was hidden except the modes it switched, and returns
// what the user sees instead.
func (t *commandTerminal) replaceHidden(shown string) []byte {
	drawn := bytes.Join(modeSwitch.FindAll(t.hidden, -1), nil)
	t.hiding, t.hidden = false, nil
	return append(drawn, shown...)
}
