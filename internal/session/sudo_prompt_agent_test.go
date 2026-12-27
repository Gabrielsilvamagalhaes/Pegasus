package session_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeSudoPasswords has one password for every host and records who asked.
type FakeSudoPasswords struct {
	Password vault.Secret
	Err      error

	mutex   sync.Mutex
	Logins  []ssh.Target
	Refused []host.ID
}

func (f *FakeSudoPasswords) SudoPassword(_ context.Context, _ host.ID, login ssh.Target) (vault.Secret, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Logins = append(f.Logins, login)
	return f.Password, f.Err
}

func (f *FakeSudoPasswords) NoteRefused(id host.ID) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Refused = append(f.Refused, id)
}

// newSudoSession is a commandDesk whose sudo wants the password "s3cret".
func newSudoSession(t *testing.T, passwords *FakeSudoPasswords) (*commandDesk, <-chan session.SudoPrompt) {
	t.Helper()
	desk := newCommandDesk(t, shortLimits(), nil)
	desk.server.RunsSudo("s3cret")
	desk.WithSudoPasswords(passwords)
	prompts := make(chan session.SudoPrompt, 9)
	desk.OnSudoPrompt(func(changed session.SudoPrompt) { prompts <- changed })
	return desk.open(t), prompts
}

func TestAnApprovedSudoGetsTheSavedPassword(t *testing.T) {
	passwords := &FakeSudoPasswords{Password: "s3cret"}
	desk, prompts := newSudoSession(t, passwords)
	ctx := session.WithApprovedSudo(t.Context(), "sudo id")
	report, err := desk.RunCommand(ctx, commandOwner, desk.id, "sudo id")
	if err != nil || report.ExitCode != 0 || !strings.HasSuffix(report.Output.Text, "] password: \nroot") {
		t.Errorf("RunCommand() = %+v, %v; want it to run as root", report, err)
	}
	entry := desk.registry.List()[0]
	want := ssh.Target{Endpoint: ssh.Endpoint{Address: entry.Address, Port: entry.Port}, User: entry.User}
	if len(passwords.Logins) != 1 || passwords.Logins[0] != want || len(prompts) != 0 {
		t.Errorf("asked for %+v with %d announcements, want the login of the session and none", passwords.Logins, len(prompts))
	}
	if strings.Contains(desk.observer.Output()+report.Output.Text, "s3cret") {
		t.Error("the password is on the screen")
	}
}

func TestASudoThatNobodyApprovedGetsNothing(t *testing.T) {
	passwords := &FakeSudoPasswords{Password: "s3cret"}
	desk, prompts := newSudoSession(t, passwords)
	go func() { _, _ = desk.RunCommand(t.Context(), commandOwner, desk.id, "sudo id") }()
	want := session.SudoPrompt{SessionID: desk.id, State: session.SudoNotApproved}
	if got := <-prompts; got != want {
		t.Errorf("announced %+v, want %+v", got, want)
	}
	if listed := desk.SudoPrompts(); len(listed) != 1 || listed[0] != want || len(passwords.Logins) != 0 {
		t.Errorf("SudoPrompts() = %+v after %d reads of the password, want the prompt and none", listed, len(passwords.Logins))
	}
	desk.press(t, "\x03")
}

func TestARefusedPasswordIsReportedOnceForItsHost(t *testing.T) {
	passwords := &FakeSudoPasswords{Password: "wrong"}
	desk, _ := newSudoSession(t, passwords)
	report, err := desk.RunCommand(session.WithApprovedSudo(t.Context(), "sudo id"), commandOwner, desk.id, "sudo id")
	if err != nil || report.ExitCode != 1 {
		t.Errorf("RunCommand() = %+v, %v; want sudo to give up", report, err)
	}
	eventually(t, "the refusal", func() bool {
		passwords.mutex.Lock()
		defer passwords.mutex.Unlock()
		return len(passwords.Refused) == 1 && passwords.Refused[0] == savedHostID
	})
}
