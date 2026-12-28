package session

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// followSudo answers the prompts of sudo until ctx ends. The returned function
// waits for that. It has a goroutine of its own because the keyring can wait for
// the user, and serve must keep typing.
func (t *commandTerminal) followSudo(ctx context.Context) (wait func()) {
	var following sync.WaitGroup
	following.Go(func() {
		for {
			changed, _ := t.watch()
			t.announceSudo()
			t.answerSudo(ctx)
			t.announceSudo()
			t.reportRefusal()
			select {
			case <-changed:
			case <-ctx.Done():
				return
			}
		}
	})
	return following.Wait
}

// sudoQuestion is one prompt that somebody has to answer.
type sudoQuestion struct {
	run    *commandRun
	prompt int
	source sudoSource
	// typedTo is the sudo that got the saved password for this command already.
	typedTo processID
	// state is set when the saved password is out of the question.
	state SudoPromptState
}

// answerSudo types the saved password, or says why the user has to. It looks at
// who reads the terminal last, because the keyring may take its time.
func (t *commandTerminal) answerSudo(ctx context.Context) {
	asked, isOpen := t.takeSudoQuestion()
	if !isOpen {
		return
	}
	password, state := asked.savedPassword(ctx, t.session)
	reader, isFound := t.findSudoReading(ctx)
	switch {
	case !isFound:
		t.settleSudo(asked, SudoUnconfirmed)
	case reader == asked.typedTo:
		// It asks again, so it did not take the password. Another sudo of the same
		// command is a question of its own.
		t.settleSudo(asked, SudoPasswordRejected)
	case state != SudoNotAsking || !t.typeSudoPassword(asked, password, reader):
		t.settleSudo(asked, cmp.Or(state, SudoPasswordWithheld))
	default:
		t.followDelivery(ctx)
	}
}

func (t *commandTerminal) takeSudoQuestion() (asked sudoQuestion, isOpen bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if !t.isSudoAsking() || !t.sudo.isOpen {
		return sudoQuestion{}, false
	}
	t.sudo.isOpen = false
	if !t.sudo.isApproved {
		t.sudo.state = SudoNotApproved
		return sudoQuestion{}, false
	}
	t.sudo.isAnswering = true
	asked = sudoQuestion{run: t.run, prompt: t.sudo.prompts, source: t.sudo.source, typedTo: t.sudo.typedTo}
	asked.state = t.withheldState()
	return asked, true
}

// withheldState returns why the saved password is out of the question for this
// command, if it is. It runs under the mutex.
func (t *commandTerminal) withheldState() SudoPromptState {
	switch {
	case t.run.isCalledOff():
		return SudoPasswordWithheld
	case !t.sudo.isSole:
		return SudoNotAlone
	case t.sudo.isRefused:
		return SudoPasswordRejected
	case t.sudo.typedTo != "":
		return SudoPasswordSpent
	default:
		return SudoNotAsking
	}
}

// savedPassword returns the password, or why there is none to type.
func (q sudoQuestion) savedPassword(ctx context.Context, id ID) (vault.Secret, SudoPromptState) {
	if q.state != SudoNotAsking {
		return "", q.state
	}
	if q.source.password == nil {
		return "", SudoPasswordMissing
	}
	password, err := q.source.password(ctx)
	switch {
	case err == nil && password != "":
		return password, SudoNotAsking
	case err == nil, errors.Is(err, vault.ErrNotFound), errors.Is(err, host.ErrNotFound), errors.Is(err, host.ErrLoginChanged):
		return "", SudoPasswordMissing
	case errors.Is(err, ErrHostNotEnabled):
		return "", SudoPasswordWithheld
	case errors.Is(err, ErrSudoPasswordRefused):
		return "", SudoPasswordRejected
	default:
		slog.Warn("sudo_password_unreadable", "session_id", id, "error", err.Error())
		return "", SudoPasswordUnreadable
	}
}

// typeSudoPassword holds the typing lock, as the keys of the user do: whatever
// they type comes before the last look, and stops it, or after the password.
func (t *commandTerminal) typeSudoPassword(asked sudoQuestion, password vault.Secret, reader processID) (isTyped bool) {
	t.typing.Lock()
	defer t.typing.Unlock()
	if !t.spendSudoApproval(asked, password, reader) {
		return false
	}
	keys := append([]byte(password), '\r')
	defer clear(keys)
	// A failure is the end of the session, which follows.
	_, _ = t.shell.Write(keys)
	slog.Info("sudo_password_typed", "session_id", t.session)
	return true
}

// spendSudoApproval is the last look before the password leaves. The user may
// have taken the terminal, or stopped the agent, which ends the call. An input of the
// agent takes the approval back, and could have ended sudo (issue #21). From here on
// the agent reads the password nowhere in the session.
func (t *commandTerminal) spendSudoApproval(asked sudoQuestion, password vault.Secret, reader processID) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if !t.isStillAsked(asked) || !t.sudo.isApproved || asked.run.isCalledOff() || isClosed(t.closed) {
		return false
	}
	t.sudo.typedTo, t.sudo.isAnswering = reader, false
	t.typed.add(password)
	t.openDelivery(reader)
	t.restartSilence()
	return true
}

// isStillAsked fails when anything was printed since. It runs under the mutex.
func (t *commandTerminal) isStillAsked(asked sudoQuestion) bool {
	return t.run == asked.run && t.isSudoAsking() && t.sudo.prompts == asked.prompt
}

// settleSudo leaves the prompt to the user.
func (t *commandTerminal) settleSudo(asked sudoQuestion, state SudoPromptState) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if !t.isStillAsked(asked) {
		return
	}
	isConfirmed := state != SudoUnconfirmed
	t.sudo.state, t.sudo.isConfirmed, t.sudo.isAnswering = state, isConfirmed, false
	t.wake() // the silence counts from now on, see isLookingIntoSudo
	if isConfirmed && asked.typedTo != "" {
		t.sudo.isSettled = true
		t.sudo.isRefused = state == SudoPasswordRejected
	}
}

func (t *commandTerminal) reportRefusal() {
	t.mutex.Lock()
	refused := t.sudo.source.refused
	isNews := t.sudo.isRefused && !t.sudo.isReported
	t.sudo.isReported = t.sudo.isRefused
	t.mutex.Unlock()
	if isNews && refused != nil {
		refused()
	}
}

func (t *commandTerminal) announceSudo() {
	changed, announce := t.sudoNews()
	if announce != nil {
		announce(changed)
	}
}

// sudoNews returns nobody to tell when nothing changed. A command is worth one
// notification. One without an approval is worth none, or an agent could send as
// many as it likes.
func (t *commandTerminal) sudoNews() (changed SudoPrompt, announce func(SudoPrompt)) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	state := t.shownSudoState()
	if state == t.sudo.told {
		return SudoPrompt{}, nil
	}
	t.sudo.told = state
	isForLater := state == SudoNotAsking || state == SudoNotApproved || state == SudoTicketLeft
	isNotice := !isForLater && !t.sudo.isNoticed
	t.sudo.isNoticed = t.sudo.isNoticed || isNotice
	return SudoPrompt{SessionID: t.session, State: state, Notify: isNotice}, t.sudo.source.announce
}
