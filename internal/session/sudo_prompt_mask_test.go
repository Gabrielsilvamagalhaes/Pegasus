package session

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// typesAndRuns gets the saved password typed and the command past it.
func (d *sudoDesk) typesAndRuns(t *testing.T) {
	t.Helper()
	d.runApproved(t)
	d.output(d.sudoPrompt)
	d.typesPassword(t)
	d.output("\r\n")
}

// Issue #18: something else than sudo read the password and printed it.
func TestATypedPasswordIsMaskedInAllTheAgentReads(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.typesAndRuns(t)
	desk.output("got " + savedSudoPassword[:4])
	desk.output("\x1b[1m" + savedSudoPassword[4:] + "\r\n")
	if got := desk.ends(t).Output.Text; !strings.HasSuffix(got, "\ngot "+maskedText) {
		t.Errorf("output = %q, want the password masked", got)
	}
	earlier, err := desk.lastReport(t.Context(), "one", 0)
	if err != nil || strings.Contains(earlier.Output.Text, savedSudoPassword) {
		t.Errorf("lastReport() = %+v, %v; want the password masked", earlier, err)
	}
	desk.prints("A;1", desk.key)
	_ = desk.typeAsUser([]byte("x"))
	desk.output("x " + savedSudoPassword + "\r\n")
	if err := desk.control.giveBack(); err != nil {
		t.Fatal(err)
	}
	if screen := desk.readTurn(t.Context()).Text; !strings.Contains(screen, "x "+maskedText) || strings.Contains(screen, savedSudoPassword) {
		t.Errorf("screen = %q, want the password masked", screen)
	}
}

// Issues #18 and #20: read_screen goes through both, the line of the prompt first
// and the mask over what is left.
func TestTheScreenHasNothingOfATypedPassword(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	for _, char := range savedSudoPassword[:4] + "***" {
		desk.output(string(char))
	}
	desk.awaitDelivered(t)
	desk.expectScreen(t, CommandStillRunning, sudoLine+"\n"+desk.sudoPrompt)
	desk.output("\r\ngot " + savedSudoPassword + "\r\n")
	want := desk.sudoPrompt + "\ngot " + maskedText
	desk.expectScreen(t, CommandStillRunning, sudoLine+"\n"+want)
	if got := desk.ends(t).Output.Text; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestOnlyWhatPegasusTypedIsMasked(t *testing.T) {
	passwords := typedPasswords{}
	if got := passwords.mask("one two"); got != "one two" {
		t.Errorf("mask() = %q, want the text", got)
	}
	for _, password := range []vault.Secret{"one", "two", "one"} {
		passwords.add(password)
	}
	if got := passwords.mask("one two oneone three"); got != "*** *** ****** three" || len(passwords.values) != 2 {
		t.Errorf("mask() = %q with %d passwords, want two masked", got, len(passwords.values))
	}
}

func TestTheTypedPasswordsEndWithTheSession(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.typesAndRuns(t)
	desk.output(savedSudoPassword)
	kept := desk.typed.values[0]
	_ = desk.ends(t)
	desk.close()
	if len(desk.typed.values) != 0 || strings.Trim(string(kept), "\x00") != "" {
		t.Errorf("%d passwords are kept, want none", len(desk.typed.values))
	}
	// A report that was on its way when the session closed.
	if report, err := desk.lastReport(t.Context(), "one", 0); err != nil || report.Output.Text != "" {
		t.Errorf("lastReport() = %+v, %v; want nothing that cannot be masked", report, err)
	}
	untouched := newPlayedTerminal(t, CommandLimits{})
	if untouched.close(); untouched.typed.isWiped {
		t.Error("a session without a password withholds its output")
	}
}

// FakeKeepingShell keeps the bytes it was given, and not only a copy.
type FakeKeepingShell struct {
	*sshtest.FakeShell
	kept []byte
}

func (f *FakeKeepingShell) Write(keys []byte) (int, error) {
	if bytes.Contains(keys, []byte(savedSudoPassword)) {
		f.kept = keys
	}
	return f.FakeShell.Write(keys)
}

func TestTheKeysOfThePasswordAreCleared(t *testing.T) {
	shell := &FakeKeepingShell{}
	desk := newSudoDesk(t, func(d *sudoDesk) {
		shell.FakeShell = d.shell
		d.commandTerminal.shell = shell
	})
	desk.typesAndRuns(t)
	_ = desk.ends(t)
	desk.typing.Lock()
	defer desk.typing.Unlock()
	if len(shell.kept) == 0 || strings.Trim(string(shell.kept), "\x00") != "" {
		t.Errorf("%d bytes of the write are left as they were", len(shell.kept))
	}
}
