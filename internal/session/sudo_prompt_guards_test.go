package session

import (
	"context"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// asksWithoutPassword gets the terminal to a prompt that waits for the user.
func asksWithoutPassword(t *testing.T) *sudoDesk {
	t.Helper()
	desk := newSudoDesk(t, func(d *sudoDesk) { d.savedErr = vault.ErrNotFound })
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoPasswordMissing)
	return desk
}

// The keyring may ask the user to unlock it, which is only for a call they still
// wait for.
func TestTheKeyringIsLeftAloneOnceTheCallReturned(t *testing.T) {
	ctx, cancel := context.WithCancel(WithApprovedSudo(t.Context(), sudoLine))
	desk := newSudoDesk(t, asIs)
	desk.run(ctx, t)
	cancel()
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoPasswordWithheld)
	if reads := desk.reads.Load(); reads != 0 {
		t.Errorf("the keyring was read %d times, want none", reads)
	}
}

// What was found out about one prompt is good for no other, of this command or of
// the next.
func TestAnAnswerIsForTheVeryPromptItIsAbout(t *testing.T) {
	desk := asksWithoutPassword(t)
	desk.mutex.Lock()
	defer desk.mutex.Unlock()
	asked := sudoQuestion{run: desk.commandTerminal.run, prompt: desk.sudo.prompts}
	if !desk.isStillAsked(asked) {
		t.Error("the prompt on the screen is not asked anymore")
	}
	other := asked
	other.prompt--
	if desk.isStillAsked(other) {
		t.Error("an earlier prompt is still asked")
	}
	asked.run = newCommandRun("id", "one", sudoLine)
	if desk.isStillAsked(asked) {
		t.Error("the prompt of another command is still asked")
	}
}

// The keys of the user hold the same lock: none can come between the last look and
// the password.
func TestThePasswordWaitsForTheKeysBeingTyped(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.typing.Lock()
	desk.output(desk.sudoPrompt)
	desk.expectNoPassword(t)
	desk.typing.Unlock()
	desk.typesPassword(t)
}

func TestOutputDuringTheLookIsNotTakenForThePassword(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.server.meanwhile = func() { desk.output("x") }
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectNoPassword(t)
	desk.output("yz\r\nmore\r\n")
	// The line of a prompt is never recorded (issue #20), and what follows it is.
	if report := desk.ends(t); report.Output.Text != desk.sudoPrompt+"\nmore" {
		t.Errorf("output = %q, want all but the line of the prompt", report.Output.Text)
	}
}

// Nothing was typed, so no password of the user was refused.
func TestALineAboutAPasswordThatWasNotTypedIsNoRefusal(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output("sudo: 1 incorrect password attempt\r\n")
	time.Sleep(10 * time.Millisecond)
	if _ = desk.ends(t); desk.refusals.Load() != 0 {
		t.Error("the saved password counts as refused")
	}
}

// The line of the password is still open when the user takes the terminal.
func TestTheUserTakesOverOnTheLineOfThePassword(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	_ = desk.typeAsUser([]byte("x"))
	desk.output("x\r\n" + desk.sudoPrompt)
	desk.mutex.Lock()
	prompts := desk.sudo.prompts
	desk.mutex.Unlock()
	if report, err := desk.outcome(t); err != nil || report.State != CommandTakenOver || prompts != 1 {
		t.Errorf("runCommand() = %+v, %v with %d prompts; want it taken over and nothing looked at since", report, err, prompts)
	}
}

// Ctrl+C of another terminal, or a time limit of sudo, ends it at the prompt.
func TestThePromptIsOverWithItsCommand(t *testing.T) {
	desk := asksWithoutPassword(t)
	_ = desk.ends(t)
	desk.expectState(t, SudoNotAsking)
}

func TestAnUnconfirmedPromptDrawsNoPasswordFeedback(t *testing.T) {
	desk := newSudoDesk(t, func(d *sudoDesk) { d.server.says(shellInFront) })
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoUnconfirmed)
	desk.output("*")
	desk.expectState(t, SudoNotAsking)
}

func TestNothingIsTypedAfterTheSessionClosed(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.server.meanwhile = desk.close
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectNoPassword(t)
	time.Sleep(5 * time.Millisecond)
	desk.mutex.Lock()
	defer desk.mutex.Unlock()
	if len(desk.typed.values) != 0 {
		t.Error("the password is kept after the end of the session")
	}
}

// Issue #20: between Enter and the line end that sudo answers with, a command that
// was silent for an hour is none that waits for input.
func TestTheSilenceStartsAgainWithThePassword(t *testing.T) {
	desk := asksWithoutPassword(t)
	desk.mutex.Lock()
	desk.commandTerminal.run.lastOutput = time.Now().Add(-time.Hour)
	desk.mutex.Unlock()
	_ = desk.typeAsUser([]byte("mine\r"))
	if news, wait := desk.lookAtCommand(); news != nil || wait <= 0 {
		t.Errorf("lookAtCommand() = %+v, %s; want nothing for a while", news, wait)
	}
}
