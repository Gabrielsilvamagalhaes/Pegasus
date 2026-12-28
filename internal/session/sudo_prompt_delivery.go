package session

import (
	"context"
	"log/slog"
	"strings"
	"time"
)

const (
	// deliveryInterval is between two looks at the sudo that got the password.
	deliveryInterval = 250 * time.Millisecond
	// leftLineGrace is how long a shell at its prompt may take to say that it runs a
	// line that was there already, see noteLeftLine. It is on the same computer as the
	// line.
	leftLineGrace = 300 * time.Millisecond
	// deliveryPatience is for a server that does not answer the question about sudo.
	deliveryPatience = 10 * time.Second
)

// passwordDelivery follows a password that Pegasus typed until it is known who read it.
// Between the last look at sudo and the password lies the network, and sudo can end in
// that time. The shell then takes the password for a line: it shows it, runs it and may
// keep it in its history (issue #21).
//
// What the terminal prints after the password is kept back until then. The mutex of the
// terminal guards it.
type passwordDelivery struct {
	// run is the command whose sudo got the password. It is nil before the first one,
	// and once the shell is past everything that was typed for it.
	run    *commandRun
	reader processID
	typed  time.Time
	// isOpen is set until it is known.
	isOpen bool
	// ofRun, ofShown and ofTurn wait for the recordings of the same names.
	ofRun, ofShown, ofTurn []byte
	// afterRun is what was shown since the command ended.
	afterRun []byte
	// isMisdirected is set when the shell took the password, and handBacks is how often
	// the user had handed the terminal back by then.
	isMisdirected bool
	handBacks     int
}

// openDelivery runs under the mutex, right before the password leaves.
func (t *commandTerminal) openDelivery(reader processID) {
	t.delivery = passwordDelivery{run: t.run, reader: reader, typed: time.Now(), isOpen: true}
}

func (t *commandTerminal) isDelivering() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.delivery.isOpen
}

// followDelivery returns once it is known who read the password. A sudo that is still
// there some time after the password reached its terminal has read it: nothing else
// keeps it. One that is gone may have run its command already. Then the shell tells: a
// line that it takes now, and that the user did not type, is the password.
//
// The answer of the server is also the proof that the password is there, because one
// connection carries both in order.
func (t *commandTerminal) followDelivery(ctx context.Context) {
	defer t.control.announce()
	for ctx.Err() == nil && t.isDelivering() {
		isThere, isAnswered := t.isReaderThere(ctx)
		if isThere {
			t.closeDelivery()
			return
		}
		if !t.awaitShellPrompt(ctx, deliveryInterval) {
			continue
		}
		pause(ctx, leftLineGrace)
		if isAnswered || !t.isWithinPatience() {
			t.closeDelivery()
		}
	}
}

func (t *commandTerminal) isWithinPatience() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return time.Since(t.delivery.typed) < deliveryPatience
}

func (t *commandTerminal) isReaderThere(ctx context.Context) (isThere, isAnswered bool) {
	ctx, cancel := context.WithTimeout(ctx, sudoConfirmLimit)
	defer cancel()
	t.mutex.Lock()
	reader := t.delivery.reader
	t.mutex.Unlock()
	answer, err := t.server.Exec(ctx, readerQuestion)
	return err == nil && isInEveryLook(answer, reader), err == nil
}

// isInEveryLook does not ask for the name: a sudo that needs no process of its own
// anymore becomes the command.
func isInEveryLook(answer string, wanted processID) bool {
	looks := strings.Split(answer, processesMark)[1:]
	for _, look := range looks {
		processes, _, _ := strings.Cut(look, parentsMark)
		if !hasProcess(processes, wanted) {
			return false
		}
	}
	return len(looks) == looksOfQuestion
}

func hasProcess(processes string, wanted processID) bool {
	for process := range strings.Lines(processes) {
		if fields := strings.Fields(process); len(fields) > 0 && processID(fields[0]) == wanted {
			return true
		}
	}
	return false
}

// awaitShellPrompt returns false when the shell shows no prompt within limit.
func (t *commandTerminal) awaitShellPrompt(ctx context.Context, limit time.Duration) bool {
	overdue := time.NewTimer(limit)
	defer overdue.Stop()
	for {
		changed, phase := t.watch()
		if phase == phaseIdle || phase == phaseBusy {
			return true
		}
		select {
		case <-changed:
		case <-overdue.C:
			return false
		case <-ctx.Done():
			return false
		}
	}
}

func pause(ctx context.Context, period time.Duration) {
	select {
	case <-time.After(period):
	case <-ctx.Done():
	}
}

// closeDelivery lets the agent read what was kept back. It does nothing when the shell
// got the password meanwhile.
func (t *commandTerminal) closeDelivery() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if !t.delivery.isOpen {
		return
	}
	defer t.enter(t.phase) // wakes whoever waits for the end of the command, or for the prompt
	if t.isPasswordAtPrompt() {
		t.misdirectPassword()
		if t.control.take() {
			t.yieldToUser()
		}
		return
	}
	kept := t.delivery
	t.delivery.isOpen, t.delivery.ofRun, t.delivery.ofShown, t.delivery.ofTurn = false, nil, nil, nil
	kept.run.raw = append(kept.run.raw, kept.ofRun...)
	t.shown.raw = append(t.shown.raw, kept.ofShown...)
	t.recordTurn(kept.ofTurn)
}

// isPasswordAtPrompt is for a line that the shell got and does not run: one with a quote
// that nothing closes waits for its other half, and one with a "!" may name nothing in
// the history. The line editor shows it all the same.
func (t *commandTerminal) isPasswordAtPrompt() bool {
	shown := outputBuffer{}
	shown.write(t.delivery.afterRun)
	return t.typed.areIn(shown.page(0).Text)
}

// recordOfRun and recordOfScreen run under the mutex with what the agent may read, as
// far as it is not about a password.
func (t *commandTerminal) recordOfRun(readable []byte) {
	if t.delivery.isOpen {
		t.delivery.ofRun = append(t.delivery.ofRun, readable...)
		return
	}
	t.run.raw = append(t.run.raw, readable...)
}

func (t *commandTerminal) recordOfScreen(readable []byte) {
	switch {
	case t.isWithholding():
	case t.delivery.isOpen:
		t.delivery.ofShown = append(t.delivery.ofShown, readable...)
		if t.turn != nil {
			t.delivery.ofTurn = append(t.delivery.ofTurn, readable...)
		}
	default:
		t.recordTurn(readable)
		t.shown.raw = append(t.shown.raw, readable...)
	}
}

// noteAfterRun runs under the mutex with all that is shown, see isPasswordAtPrompt.
func (t *commandTerminal) noteAfterRun(drawn []byte) {
	if t.delivery.isOpen && isClosed(t.delivery.run.ended) {
		t.delivery.afterRun = append(t.delivery.afterRun, drawn...)
	}
}

// isWithholding holds from the moment the shell got the password until the user hands
// the terminal back: whatever it prints until then can have the password in it, in any
// form. It runs under the mutex.
func (t *commandTerminal) isWithholding() bool {
	return t.delivery.isMisdirected && t.delivery.handBacks == t.control.handBacksSoFar()
}

// misdirectPassword drops what was kept back, for good. The caller gives the terminal to
// the user. It runs under the mutex.
func (t *commandTerminal) misdirectPassword() {
	slog.Warn("sudo_password_misdirected", "session_id", t.session)
	t.delivery.run.isWithheld = true
	t.delivery = passwordDelivery{isMisdirected: true, handBacks: t.control.handBacksSoFar()}
	t.shown.raw = append(t.shown.raw, "\r\n"...) // ends the line of the prompt
}

// isAnswerOpen holds for a command that ended, while nobody knows whether the password
// got to its sudo. It runs under the mutex.
func (t *commandTerminal) isAnswerOpen(run *commandRun) bool {
	return t.delivery.isOpen && t.delivery.run == run
}

// awaitDelivery keeps the result of a command from the agent until limit, as long as it
// may have the password in it.
func (t *commandTerminal) awaitDelivery(ctx context.Context, run *commandRun, limit <-chan time.Time) error {
	for isClosed(run.ended) {
		changed, _ := t.watch()
		if !t.isDelivering() {
			return nil
		}
		select {
		case <-changed:
		case <-limit:
			return nil
		case <-t.closed:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
