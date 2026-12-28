package session

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const savedSudoPassword = "s3cret-sudo"

// What the server says about a terminal that sudo, another sudo, or no sudo reads.
var (
	oneSudo      = sudoAt("100")
	anotherSudo  = sudoAt("200")
	shellInFront = seenTwice(echoOff, "0 1", "90 90 90 1000 bash -bash")
)

// FakeTerminalAsker answers what is asked beside the shell.
type FakeTerminalAsker struct {
	mutex sync.Mutex
	// answer is about the terminal, and ticketAnswer about the ticket of sudo.
	answer, ticketAnswer string
	err, ticketErr       error
	// asked and forgotten count the questions of each kind.
	asked, forgotten int
	// meanwhile runs while a question about the terminal is on its way, and
	// forgetting while sudo forgets.
	meanwhile, forgetting func()
}

func (f *FakeTerminalAsker) Exec(_ context.Context, command string) (string, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if command == forgetTicketCommand {
		f.forgotten++
		f.forgetting()
		return f.ticketAnswer, f.ticketErr
	}
	f.asked++
	f.meanwhile()
	return f.answer, f.err
}

// says changes the answer about the terminal.
func (f *FakeTerminalAsker) says(answer string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.answer = answer
}

func (f *FakeTerminalAsker) timesForgotten() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.forgotten
}

func newFakeTerminalAsker() *FakeTerminalAsker {
	return &FakeTerminalAsker{answer: oneSudo, ticketAnswer: ticketMark + "\n", meanwhile: func() {}, forgetting: func() {}}
}

// sudoDesk is a terminal of an agent whose command runs and whose shell the test
// plays.
type sudoDesk struct {
	*playedTerminal
	server *FakeTerminalAsker
	// saved and savedErr are the saved password, and refusals counts NoteRefused.
	saved    vault.Secret
	savedErr error
	reads    atomic.Int32
	refusals atomic.Int32
	prompts  chan SudoPrompt
}

const sudoLine = "sudo true"

func newSudoDesk(t *testing.T, prepare func(*sudoDesk)) *sudoDesk {
	t.Helper()
	desk := &sudoDesk{
		playedTerminal: newPlayedTerminal(t, CommandLimits{}), prompts: make(chan SudoPrompt, 99),
		server: newFakeTerminalAsker(), saved: savedSudoPassword,
	}
	desk.commandTerminal.server = desk.server
	desk.control = newTerminalControl(func(ControlState) {})
	desk.sudo.source = sudoSource{
		password: func(context.Context) (vault.Secret, error) { desk.reads.Add(1); return desk.saved, desk.savedErr },
		refused:  func() { desk.refusals.Add(1) },
		announce: func(prompt SudoPrompt) { desk.prompts <- prompt },
	}
	prepare(desk)
	ctx, stop := context.WithCancel(context.Background())
	wait, waitTicket := desk.followSudo(ctx), desk.followTicket(ctx)
	t.Cleanup(func() { stop(); wait(); waitTicket() })
	return desk
}

// run gets a command to where its output starts.
func (d *sudoDesk) run(ctx context.Context, t *testing.T) {
	t.Helper()
	d.start(ctx, sudoLine)
	d.awaitTyped(t, triggerKeys)
	d.prints("R", d.key)
	d.awaitTyped(t, "\n.\n")
	d.prints("C", d.runID())
}

func (d *sudoDesk) runApproved(t *testing.T) {
	t.Helper()
	d.run(WithApprovedSudo(t.Context(), sudoLine), t)
}

func (d *sudoDesk) output(text string) { d.receive([]byte(text)) }

func (d *sudoDesk) expectState(t *testing.T, want SudoPromptState) SudoPrompt {
	t.Helper()
	select {
	case got := <-d.prompts:
		if got.State != want || got.SessionID != "s" {
			t.Errorf("announced %+v, want %q", got, want)
		}
		return got
	case <-time.After(5 * time.Second):
		t.Fatalf("nothing was announced, want %q", want)
		panic("unreachable")
	}
}

func (d *sudoDesk) typesPassword(t *testing.T) {
	t.Helper()
	d.awaitTyped(t, savedSudoPassword+"\r")
}

// expectNoPassword gives followSudo time to get it wrong.
func (d *sudoDesk) expectNoPassword(t *testing.T) {
	t.Helper()
	time.Sleep(20 * time.Millisecond)
	if strings.Contains(d.shell.Typed(), savedSudoPassword) {
		t.Error("the saved password was typed")
	}
}

func (d *sudoDesk) ends(t *testing.T) CommandReport {
	t.Helper()
	d.prints("D;0", d.runID())
	d.prints("A;1", d.key)
	report, err := d.outcome(t)
	if err != nil {
		t.Errorf("runCommand() error = %v", err)
	}
	return report
}

func asIs(*sudoDesk) {}

func TestTheSavedPasswordIsTypedOnceAtTheRealPrompt(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output("We trust you.\r\n" + desk.sudoPrompt[:7])
	desk.output(desk.sudoPrompt[7:])
	desk.typesPassword(t)
	desk.output("\r\nroot\r\n")
	report := desk.ends(t)
	if want := "We trust you.\n" + desk.sudoPrompt + "\nroot"; report.Output.Text != want {
		t.Errorf("output = %q, want %q", report.Output.Text, want)
	}
	if count := strings.Count(desk.shell.Typed(), savedSudoPassword); count != 1 || len(desk.prompts) != 0 || desk.refusals.Load() != 0 {
		t.Errorf("typed %d times, %d announcements and %d refusals, want only the password", count, len(desk.prompts), desk.refusals.Load())
	}
}

// Whatever comes back on the line of a password is kept from the agent, also when
// something turned the echo on after Pegasus looked.
func TestTheLineOfThePasswordIsNotRecorded(t *testing.T) {
	for _, echoed := range []string{"y0urs-too", "***********\b \b\b \b", "x"} {
		desk := newSudoDesk(t, asIs)
		desk.runApproved(t)
		desk.output(desk.sudoPrompt)
		desk.typesPassword(t)
		for _, char := range echoed {
			desk.output(string(char))
		}
		desk.output("tail\r\ndo")
		desk.output("ne")
		if report := desk.ends(t); report.Output.Text != desk.sudoPrompt+"\ndone" {
			t.Errorf("output = %q, want nothing of %q", report.Output.Text, echoed)
		}
	}
}

func TestThePasswordStaysWhenAnyConditionFails(t *testing.T) {
	for name, tc := range map[string]struct {
		prepare func(*sudoDesk)
		want    SudoPromptState
	}{
		"nothing saved":       {func(d *sudoDesk) { d.savedErr = vault.ErrNotFound }, SudoPasswordMissing},
		"empty":               {func(d *sudoDesk) { d.saved = "" }, SudoPasswordMissing},
		"no source":           {func(d *sudoDesk) { d.sudo.source.password = nil }, SudoPasswordMissing},
		"another login":       {func(d *sudoDesk) { d.savedErr = host.ErrLoginChanged }, SudoPasswordMissing},
		"keyring locked":      {func(d *sudoDesk) { d.savedErr = vault.ErrLocked }, SudoPasswordUnreadable},
		"host switched off":   {func(d *sudoDesk) { d.savedErr = ErrHostNotEnabled }, SudoPasswordWithheld},
		"refused before":      {func(d *sudoDesk) { d.savedErr = ErrSudoPasswordRefused }, SudoPasswordRejected},
		"a program poses":     {func(d *sudoDesk) { d.server.answer = shellInFront }, SudoUnconfirmed},
		"server cannot tell":  {func(d *sudoDesk) { d.server.answer = "" }, SudoUnconfirmed},
		"server does not say": {func(d *sudoDesk) { d.server.err = errors.New("no channel") }, SudoUnconfirmed},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSudoDesk(t, tc.prepare)
			desk.runApproved(t)
			desk.output(desk.sudoPrompt)
			if got := desk.expectState(t, tc.want); !got.Notify {
				t.Error("the user is not notified")
			}
			desk.expectNoPassword(t)
		})
	}
}

func TestNoApprovalNoPassword(t *testing.T) {
	for name, ctx := range map[string]context.Context{
		"none":            t.Context(),
		"another command": WithApprovedSudo(t.Context(), "sudo false"),
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSudoDesk(t, asIs)
			desk.run(ctx, t)
			desk.output(desk.sudoPrompt)
			if got := desk.expectState(t, SudoNotApproved); got.Notify {
				t.Error("an agent can send notifications without an approval")
			}
			desk.expectNoPassword(t)
			if desk.server.asked != 0 {
				t.Error("the server was asked about the terminal")
			}
		})
	}
}

// The prompt is random for each session, but a program can read it.
func TestOnlyThePromptAtTheEndOfTheOutputCounts(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	other := newSudoDesk(t, asIs)
	for _, text := range []string{"[sudo] password for me: ", other.sudoPrompt, desk.sudoPrompt + "x", desk.sudoPrompt + "\r\n", strings.ToUpper(desk.sudoPrompt)} {
		desk.output(text)
	}
	desk.expectNoPassword(t)
}

// What the shell shows between two commands belongs to none of them.
func TestThePromptOutsideOfACommandIsNotAnswered(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.ends(t)
	desk.output(desk.sudoPrompt)
	desk.prints("A;1", desk.key)
	desk.output(desk.sudoPrompt)
	desk.expectNoPassword(t)
}

func TestWhatHappensMeanwhileKeepsThePasswordBack(t *testing.T) {
	for name, tc := range map[string]struct {
		meanwhile func(*sudoDesk, context.CancelFunc)
		want      []SudoPromptState
	}{
		"the user takes over": {func(d *sudoDesk, _ context.CancelFunc) { _ = d.typeAsUser([]byte("x")) }, nil},
		"the agent is stopped": {
			func(_ *sudoDesk, cancel context.CancelFunc) { cancel() }, []SudoPromptState{SudoPasswordWithheld},
		},
		"something is printed": {func(d *sudoDesk, _ context.CancelFunc) { d.output("x") }, nil},
		"the command ends":     {func(d *sudoDesk, _ context.CancelFunc) { d.prints("D;1", d.runID()) }, nil},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(WithApprovedSudo(t.Context(), sudoLine))
			defer cancel()
			desk := newSudoDesk(t, func(d *sudoDesk) { d.server.meanwhile = func() { tc.meanwhile(d, cancel) } })
			desk.run(ctx, t)
			desk.output(desk.sudoPrompt)
			for _, state := range tc.want {
				desk.expectState(t, state)
			}
			desk.expectNoPassword(t)
			if len(desk.prompts) != 0 {
				t.Errorf("announced %+v, want nothing more", <-desk.prompts)
			}
		})
	}
}

// A call that returned while the command still runs cannot be stopped anymore.
func TestAPromptAfterTheCallReturnedIsForTheUser(t *testing.T) {
	ctx, cancel := context.WithCancel(WithApprovedSudo(t.Context(), sudoLine))
	desk := newSudoDesk(t, asIs)
	desk.run(ctx, t)
	cancel()
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoPasswordWithheld)
	desk.expectNoPassword(t)
}

func TestARefusedPasswordIsLeftToTheUser(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.output("\r\nTente de novo.\r\n" + desk.sudoPrompt)
	desk.expectState(t, SudoPasswordRejected)
	if err := desk.typeAsUser([]byte("right\r")); err != nil {
		t.Fatal(err)
	}
	desk.expectState(t, SudoNotAsking)
	desk.awaitTyped(t, savedSudoPassword+"\rright\r")
	desk.output("\r\nroot\r\n")
	if report := desk.ends(t); report.State != CommandCompleted || desk.refusals.Load() != 1 {
		t.Errorf("report = %+v and %d refusals, want it completed and one", report, desk.refusals.Load())
	}
}

func TestARefusalWithoutAnotherTryIsNoticed(t *testing.T) {
	for text, want := range map[string]int32{
		"\r\nsudo: 1 incorrect password attempt\r\n":                            1,
		"\r\nsudo: 1 tentativa de senha incorreta\r\n":                          1,
		"\r\nsudo: Maximum 1 incorrect authentication attempts reached\r\n":     1,
		"\r\nsudo: nosuch: command not found\r\n":                               0,
		"\r\nmy sudo: 1 incorrect password attempt\r\n":                         0,
		"\r\n" + strings.Repeat("x", 600) + "\r\nsudo: 1 incorrect attempt\r\n": 0,
	} {
		desk := newSudoDesk(t, asIs)
		desk.runApproved(t)
		desk.output(desk.sudoPrompt)
		desk.typesPassword(t)
		desk.output(text[:20])
		desk.output(text[20:])
		time.Sleep(10 * time.Millisecond)
		if desk.ends(t); desk.refusals.Load() != want {
			t.Errorf("%d refusals after %q, want %d", desk.refusals.Load(), text, want)
		}
	}
}

// One approval is good for one password, also when the line runs sudo twice.
func TestASecondSudoOfTheSameLineIsForTheUser(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.awaitDelivered(t)
	desk.server.says(anotherSudo)
	desk.output("\r\nroot\r\n" + desk.sudoPrompt)
	desk.expectState(t, SudoPasswordSpent)
	desk.expectNoPasswordAgain(t)
	// What this one says is about what the user typed.
	_ = desk.typeAsUser([]byte("wrong\r"))
	desk.output("\r\nsudo: 1 incorrect password attempt\r\n")
	time.Sleep(10 * time.Millisecond)
	if desk.ends(t); desk.refusals.Load() != 0 {
		t.Error("a second sudo counts as a refusal of the saved password")
	}
}

func (d *sudoDesk) expectNoPasswordAgain(t *testing.T) {
	t.Helper()
	time.Sleep(20 * time.Millisecond)
	if count := strings.Count(d.shell.Typed(), savedSudoPassword); count != 1 {
		t.Errorf("the password was typed %d times, want once", count)
	}
}

// The call goes on while the user types the password, and gets the rest.
func TestThePasswordOfTheUserDoesNotTakeTheTerminal(t *testing.T) {
	desk := newSudoDesk(t, func(d *sudoDesk) { d.savedErr = vault.ErrNotFound })
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoPasswordMissing)
	for _, key := range []string{"m", "x", "\x7f", "\x15", "mine", "é"} {
		if err := desk.typeAsUser([]byte(key)); err != nil {
			t.Fatal(err)
		}
		desk.output("*")
	}
	if len(desk.prompts) != 0 {
		t.Errorf("announced %+v while the user types", <-desk.prompts)
	}
	_ = desk.typeAsUser([]byte("\r"))
	desk.expectState(t, SudoNotAsking)
	desk.output("\b \b\r\nroot\r\n")
	report := desk.ends(t)
	if report.State != CommandCompleted || report.Output.Text != desk.sudoPrompt+"\nroot" || desk.control.isUser() {
		t.Errorf("report = %+v, want a completed command and nothing of the password", report)
	}
}

func TestOtherKeysAtThePromptTakeTheTerminal(t *testing.T) {
	missing := func(d *sudoDesk) { d.savedErr = vault.ErrNotFound }
	posing := func(d *sudoDesk) { d.server.answer = shellInFront }
	for name, tc := range map[string]struct {
		prepare func(*sudoDesk)
		state   SudoPromptState
		keys    string
	}{
		"Ctrl+C":                   {missing, SudoPasswordMissing, "\x03"},
		"an arrow":                 {missing, SudoPasswordMissing, "\x1b[A"},
		"more than one line":       {missing, SudoPasswordMissing, "pw\rls\r"},
		"at an unconfirmed prompt": {posing, SudoUnconfirmed, "p"},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSudoDesk(t, tc.prepare)
			desk.runApproved(t)
			desk.output(desk.sudoPrompt)
			desk.expectState(t, tc.state)
			_ = desk.typeAsUser([]byte(tc.keys))
			if !desk.control.isUser() {
				t.Error("the agent still has the terminal")
			}
			desk.expectState(t, SudoNotAsking)
			if report, err := desk.outcome(t); err != nil || report.State != CommandTakenOver {
				t.Errorf("runCommand() = %+v, %v; want it taken over", report, err)
			}
		})
	}
}

// After Enter the next key is not part of the password anymore.
func TestTheKeyAfterThePasswordTakesTheTerminal(t *testing.T) {
	desk := newSudoDesk(t, func(d *sudoDesk) { d.savedErr = vault.ErrNotFound })
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoPasswordMissing)
	_ = desk.typeAsUser([]byte("mine\r"))
	if _ = desk.typeAsUser([]byte("l")); !desk.control.isUser() {
		t.Error("a key after the password left the terminal with the agent")
	}
}

func TestOneNotificationForEachCommand(t *testing.T) {
	desk := newSudoDesk(t, func(d *sudoDesk) { d.savedErr = vault.ErrNotFound })
	desk.runApproved(t)
	notices := 0
	for range 3 {
		desk.output(desk.sudoPrompt)
		if desk.expectState(t, SudoPasswordMissing).Notify {
			notices++
		}
		desk.output("\r\nSorry, try again.\r\n")
		desk.expectState(t, SudoNotAsking)
	}
	if notices != 1 {
		t.Errorf("%d notifications, want 1", notices)
	}
}

// A session of the user has no command of an agent, and nobody answers there.
func TestASessionOfTheUserIsLeftAlone(t *testing.T) {
	desk := newSudoDesk(t, func(d *sudoDesk) { d.control = nil })
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectNoPassword(t)
	if len(desk.prompts) != 0 {
		t.Errorf("announced %+v, want nothing", <-desk.prompts)
	}
}

func TestNothingAnnouncedHoldsThePassword(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.output("\r\nno\r\n" + desk.sudoPrompt)
	seen := []string{fmt.Sprintf("%+v", desk.expectState(t, SudoPasswordRejected)), fmt.Sprintf("%+v", desk.sudoState())}
	if slices.ContainsFunc(seen, func(text string) bool { return strings.Contains(text, savedSudoPassword) }) {
		t.Errorf("announced %q", seen)
	}
}
