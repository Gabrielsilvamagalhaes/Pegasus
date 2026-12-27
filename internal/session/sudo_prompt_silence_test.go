package session_test

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeLockedSudoPasswords is a keyring that answers once the user unlocked it.
type FakeLockedSudoPasswords struct {
	FakeSudoPasswords
	unlocked chan struct{}
}

func (f *FakeLockedSudoPasswords) SudoPassword(ctx context.Context, id host.ID, login ssh.Target) (vault.Secret, error) {
	<-f.unlocked
	return f.FakeSudoPasswords.SudoPassword(ctx, id, login)
}

// silentSudoDesk is a watchedDesk whose commands ask for the password "s3cret"
// with sudo, print "root" and go on until says is closed, or gave up.
type silentSudoDesk struct {
	*watchedDesk
	prompts chan session.SudoPrompt
}

func newSilentSudoDesk(t *testing.T, passwords session.SudoPasswords) *silentSudoDesk {
	t.Helper()
	desk := &silentSudoDesk{prompts: make(chan session.SudoPrompt, 9), watchedDesk: &watchedDesk{
		commandDesk: newCommandDesk(t, shortLimits(), nil), clock: &sessiontest.FakeCommandClock{},
		says: make(chan string), news: make(chan session.CommandWaiting, 99),
	}}
	desk.server.RunsSudo("s3cret")
	asks := desk.server.Run
	desk.server.Run = func(command string, print func(string)) int {
		exitCode := asks(command, print)
		<-desk.says
		return exitCode + 4
	}
	desk.registry.Sessions().WithCommandClock(desk.clock)
	desk.OnCommandWaiting(func(changed session.CommandWaiting) { desk.news <- changed })
	desk.WithSudoPasswords(passwords)
	desk.OnSudoPrompt(func(changed session.SudoPrompt) { desk.prompts <- changed })
	desk.open(t)
	return desk
}

// asks runs "sudo id" with ctx and returns once the prompt is there.
func (d *silentSudoDesk) asks(ctx context.Context, t *testing.T) <-chan runResult {
	t.Helper()
	results, before := make(chan runResult, 1), len(d.observer.Output())
	go func() {
		report, err := d.RunCommand(ctx, commandOwner, d.id, "sudo id")
		results <- runResult{report, err}
	}()
	eventually(t, "the prompt", func() bool { return strings.Contains(d.observer.Output()[before:], "] password: ") })
	return results
}

func (d *silentSudoDesk) expectPrompt(t *testing.T, state session.SudoPromptState, notify bool) {
	t.Helper()
	select {
	case got := <-d.prompts:
		if want := (session.SudoPrompt{SessionID: d.id, State: state, Notify: notify}); got != want {
			t.Errorf("announced %+v, want %+v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("nothing was announced within 5s, want %q", state)
	}
}

// awaitPromptEnding wants the agent to read a question with nothing after it.
func awaitPromptEnding(t *testing.T, results <-chan runResult) {
	t.Helper()
	got := <-results
	if got.err != nil || got.report.State != session.CommandMaybeWaiting || !strings.HasSuffix(got.report.Output.Text, "] password: ") {
		t.Errorf("RunCommand() = %+v; want it maybe waiting, up to the prompt", got)
	}
}

// Issues #18 and #20: the notice of sudo already told the user. The agent hears
// that the command waits, and the tab is marked, as for any other.
func TestASudoThatWaitsForTheUserIsNotifiedOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newSilentSudoDesk(t, &FakeSudoPasswords{Err: vault.ErrNotFound})
		results := desk.asks(session.WithApprovedSudo(t.Context(), "sudo id"), t)
		desk.expectPrompt(t, session.SudoPasswordMissing, true)
		desk.passes(quietPeriod)
		awaitPromptEnding(t, results)
		desk.expectNews(t, true, false)
		desk.passes(time.Hour)
		desk.press(t, "s3cret\r")
		desk.expectPrompt(t, session.SudoNotAsking, false)
		desk.expectNews(t, false, false)
		eventually(t, "the output", func() bool { return strings.HasSuffix(desk.observer.Output(), "\nroot\r\n") })
		screen, err := desk.ReadScreen(t.Context(), commandOwner, desk.id, 0)
		if err != nil || screen.State != session.CommandStillRunning || !strings.HasSuffix(screen.Lines.Text, "] password: \nroot") {
			t.Errorf("ReadScreen() = %+v, %v; want nothing of the password", screen, err)
		}
		// This silence is another one, which nobody told the user of.
		desk.passes(quietPeriod)
		desk.expectNews(t, true, true)
		close(desk.says)
		desk.expectNews(t, false, false)
		if len(desk.news)+len(desk.prompts) != 0 {
			t.Errorf("%d and %d more news, want none", len(desk.news), len(desk.prompts))
		}
	})
}

// The notice of sudo is for approved commands alone, so this one is left.
func TestASudoThatNobodyApprovedIsASilentCommand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newSilentSudoDesk(t, &FakeSudoPasswords{Password: "s3cret"})
		results := desk.asks(t.Context(), t)
		desk.expectPrompt(t, session.SudoNotApproved, false)
		desk.passes(quietPeriod)
		awaitPromptEnding(t, results)
		desk.expectNews(t, true, true)
		close(desk.says)
	})
}

// The end of the call would take the approval back while the user unlocks the
// keyring.
func TestTheCallWaitsWhileTheKeyringIsUnlocked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		passwords := &FakeLockedSudoPasswords{unlocked: make(chan struct{})}
		passwords.Password = "s3cret"
		desk := newSilentSudoDesk(t, passwords)
		results := desk.asks(session.WithApprovedSudo(t.Context(), "sudo id"), t)
		desk.passes(3 * quietPeriod)
		if len(results)+len(desk.news)+len(desk.prompts) != 0 {
			t.Fatalf("%d results, %d and %d news; want the call to wait", len(results), len(desk.news), len(desk.prompts))
		}
		close(passwords.unlocked)
		close(desk.says)
		if got := <-results; got.err != nil || got.report.State != session.CommandCompleted || !strings.HasSuffix(got.report.Output.Text, "\nroot") {
			t.Errorf("RunCommand() = %+v; want it to run as root", got)
		}
	})
}

// However long the keyring took, the call returns once it is the user's turn.
func TestTheSilenceCountsOnceThePasswordIsLeftToTheUser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		passwords := &FakeLockedSudoPasswords{unlocked: make(chan struct{})}
		passwords.Err = vault.ErrLocked
		desk := newSilentSudoDesk(t, passwords)
		results := desk.asks(session.WithApprovedSudo(t.Context(), "sudo id"), t)
		desk.passes(3 * quietPeriod)
		close(passwords.unlocked)
		desk.expectPrompt(t, session.SudoPasswordUnreadable, true)
		awaitPromptEnding(t, results)
		desk.expectNews(t, true, false)
		close(desk.says)
	})
}

// A command that outlives its call still ends the ticket and is told to the audit.
func TestAnApprovedSudoThatOutlivesItsCallIsFollowedToItsEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk, observer := newSilentSudoDesk(t, &FakeSudoPasswords{Password: "s3cret"}), newFakeCommandObserver()
		forgotten := func() int { return strings.Count(strings.Join(desk.server.Questions(), "\n"), "command -p sudo -K") }
		ctx, returned := context.WithCancel(session.WithCommandObserver(session.WithApprovedSudo(t.Context(), "sudo id"), observer))
		results := desk.asks(ctx, t)
		eventually(t, "the output", func() bool { return strings.HasSuffix(desk.observer.Output(), "\nroot\r\n") })
		desk.passes(quietPeriod)
		if got := <-results; got.err != nil || got.report.State != session.CommandMaybeWaiting || !strings.HasSuffix(got.report.Output.Text, "\nroot") {
			t.Errorf("RunCommand() = %+v; want it to go on", got)
		}
		returned()
		synctest.Wait()
		if times := forgotten(); times != 1 {
			t.Errorf("sudo forgot %d times while the command runs, want once before it", times)
		}
		close(desk.says)
		observer.expectEnding(t, session.CommandEnding{State: session.CommandCompleted, ExitCode: 4})
		eventually(t, "the end of the ticket", func() bool { return forgotten() == 2 })
	})
}

// Issue #20: no terminal waits for the interface.
func TestAHungInterfaceHoldsNoSudoUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newSilentSudoDesk(t, &FakeSudoPasswords{Err: vault.ErrNotFound})
		release := make(chan struct{})
		defer close(release)
		desk.OnSudoPrompt(func(session.SudoPrompt) { <-release })
		close(desk.says)
		for range 2 {
			results := desk.asks(session.WithApprovedSudo(t.Context(), "sudo id"), t)
			desk.expectPrompt(t, session.SudoPasswordMissing, true)
			desk.press(t, "s3cret\r")
			within5s(t, "the call", func() {
				if got := <-results; got.err != nil || got.report.State != session.CommandCompleted {
					t.Errorf("RunCommand() = %+v; want it completed", got)
				}
			})
			desk.expectPrompt(t, session.SudoNotAsking, false)
		}
		within5s(t, "CloseAll()", desk.registry.Sessions().CloseAll)
	})
}
