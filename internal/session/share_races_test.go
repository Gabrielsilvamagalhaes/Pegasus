package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeWatchedSwitch is the "allow agent" switch of every host. onRead runs with each
// look at it, which is where a call lets go of all locks, and gives the answer.
type FakeWatchedSwitch struct {
	reads  int
	onRead func(read int) (isOn bool)
}

func (f *FakeWatchedSwitch) AgentAllowed(context.Context, host.ID) (bool, error) {
	f.reads++
	return f.onRead(f.reads), nil
}

// watchedDesk has one tab of the user at a clean prompt, "s", and the clients "one"
// and "two". Nothing serves the terminal, so it types only when the test says so.
type watchedDesk struct {
	*AgentSessions
	terminal *commandTerminal
	shell    *sshtest.FakeShell
	access   *FakeWatchedSwitch
}

func newWatchedDesk(t *testing.T) *watchedDesk {
	t.Helper()
	registry := NewRegistry(nil, nil)
	access := &FakeWatchedSwitch{onRead: func(int) bool { return true }}
	desk := &watchedDesk{AgentSessions: NewAgentSessions(access, nil, registry), access: access}
	desk.terminal, desk.shell = agentTerminal(phaseIdle)
	live := &liveSession{id: "s", shell: desk.shell, terminal: desk.terminal}
	live.useControl(registry.sessions.controlOfUser())
	registry.sessions.live["s"], registry.ends["s"] = live, make(chan struct{})
	registry.live["s"], registry.order = &Entry{SessionID: "s", HostID: "h", Opener: OpenerUser}, []ID{"s"}
	desk.Connect("one")
	desk.Connect("two")
	return desk
}

// handedOver shares the tab with the client "one", and starts to count reads there.
func (d *watchedDesk) handedOver(t *testing.T) *watchedDesk {
	t.Helper()
	if err := errors.Join(d.Share(t.Context(), "one", "s"), d.HandBack("s")); err != nil {
		t.Fatal(err)
	}
	d.terminal.sudoForgot()
	d.access.reads = 0
	return d
}

// Whoever switches the host off meanwhile finds the tab in StopSharingHost, or Share
// sees the switch. That takes an owner before the look.
func TestShareLooksAtTheSwitchOnceTheTabHasItsOwner(t *testing.T) {
	desk := newWatchedDesk(t)
	hadOwner := false
	desk.access.onRead = func(int) bool { hadOwner = desk.isOwned("s"); return true }
	if err := desk.Share(t.Context(), "one", "s"); err != nil || !hadOwner {
		t.Errorf("Share() error = %v, owned at the look: %t; want it owned", err, hadOwner)
	}
}

func TestAShareThatFailedLeavesNoOwner(t *testing.T) {
	for name, prepare := range map[string]func(*watchedDesk){
		"the switch is off":    func(d *watchedDesk) { d.access.onRead = func(int) bool { return false } },
		"the shell is loading": func(d *watchedDesk) { d.terminal.phase = phaseLoading },
	} {
		desk := newWatchedDesk(t)
		prepare(desk)
		if err := desk.Share(t.Context(), "one", "s"); !errors.Is(err, ErrNotShared) || desk.isOwned("s") {
			t.Errorf("%s: Share() error = %v, owned: %t; want no owner", name, err, desk.isOwned("s"))
		}
	}
}

// The client asked to close the tab when the user gave it to another one.
func TestAClientGivesBackOnlyWhatItHas(t *testing.T) {
	desk := newWatchedDesk(t).handedOver(t)
	desk.access.onRead = func(read int) bool {
		if read == 1 {
			if err := errors.Join(desk.StopSharing("s"), desk.Share(t.Context(), "two", "s")); err != nil {
				t.Error(err)
			}
		}
		return true
	}
	_ = desk.Close(t.Context(), "one", "s")
	if !desk.IsSharedWith("two", "s") || !desk.terminal.control.hasAgent() {
		t.Error("the tab was taken from another client")
	}
}

// The user stops sharing right after the look at the session, and hands the tab over
// to the same client once more. Nobody noted a hand-over for this call.
func TestACommandDecidedBeforeAHandOverIsNotTypedAfterIt(t *testing.T) {
	desk := newWatchedDesk(t).handedOver(t)
	desk.access.onRead = func(read int) bool {
		if read == 2 {
			err := errors.Join(desk.StopSharing("s"), desk.Share(t.Context(), "one", "s"), desk.HandBack("s"))
			if err != nil {
				t.Error(err)
			}
			desk.terminal.sudoForgot()
		}
		return true
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if _, err := desk.RunCommand(ctx, "one", "s", "rm x"); !errors.Is(err, ErrHandedBack) {
		t.Errorf("RunCommand() error = %v, want ErrHandedBack", err)
	}
	if desk.terminal.typeOutbox(); desk.shell.Typed() != "" {
		t.Errorf("typed %q, want nothing", desk.shell.Typed())
	}
}

// Each call looks at the session once before it reads the terminal and once after.
func TestNothingThatWasReadIsReturnedOnceTheSessionIsLost(t *testing.T) {
	for name, read := range map[string]func(*watchedDesk) (string, error){
		"ReadScreen": func(d *watchedDesk) (string, error) {
			report, err := d.ReadScreen(t.Context(), "one", "s", 0)
			return report.Lines.Text, err
		},
		"ReadScreenOfUser": func(d *watchedDesk) (string, error) {
			page, err := d.ReadScreenOfUser(t.Context(), "one", "s")
			return page.Text, err
		},
		"CommandOutput": func(d *watchedDesk) (string, error) {
			report, err := d.CommandOutput(t.Context(), "one", "s", 0)
			return report.Output.Text + report.Screen.Text, err
		},
	} {
		desk := newWatchedDesk(t).handedOver(t)
		desk.terminal.receive([]byte("theirs\r\n"))
		desk.access.onRead = func(read int) bool { return read == 1 }
		if text, err := read(desk); text != "" || !errors.Is(err, ErrUnknownSession) {
			t.Errorf("%s() = %q, %v; want nothing and ErrUnknownSession", name, text, err)
		}
	}
}

// What an agent left behind is not kept for anybody.
func TestATerminalForgetsTheAgentThatLeft(t *testing.T) {
	desk := newWatchedDesk(t).handedOver(t)
	run := desk.terminal.runTo(t)
	desk.terminal.receive([]byte("of the agent\r\n"))
	desk.terminal.prints("D;0", run.id)
	desk.terminal.prints("A;1", desk.terminal.key)
	press(t, desk.terminal, "k")
	desk.terminal.receive([]byte("theirs\r\n"))
	if err := desk.StopSharing("s"); err != nil {
		t.Fatal(err)
	}
	if report, _ := desk.terminal.reportOfLast("one", 0); report.Output.Text != "" || desk.terminal.turn != nil {
		t.Errorf("kept %q and the turn %+v, want nothing", report.Output.Text, desk.terminal.turn)
	}
}

// The tab has no owner anymore while its client leaves, and is the user's all the same
// when StopSharing returns.
func TestStopSharingFreesATabWhoseClientIsLeaving(t *testing.T) {
	desk := newWatchedDesk(t).handedOver(t)
	desk.disown("one")
	if err := desk.StopSharing("s"); err != nil || desk.terminal.control.hasAgent() || !desk.terminal.control.isUser() {
		t.Errorf("StopSharing() error = %v with %+v, want the user alone with it", err, desk.terminal.control.current())
	}
}

// A key of the user is on its way when the panic button is pressed. It takes the
// terminal, so what runs there next is theirs.
func TestTheCtrlCOfThePanicButtonComesAfterAKeyOnItsWay(t *testing.T) {
	desk := newWatchedDesk(t).handedOver(t)
	desk.terminal.typing.Lock()
	sent := make(chan bool)
	go func() {
		isSent, _ := desk.terminal.interruptAgent()
		sent <- isSent
	}()
	select {
	case <-sent:
		t.Error("interruptAgent() did not wait for the key")
	case <-time.After(20 * time.Millisecond):
	}
	desk.terminal.holdsBack([]byte("k"))
	desk.terminal.typing.Unlock()
	if isSent := <-sent; isSent || desk.shell.Typed() != "" {
		t.Errorf("sent = %t with %q typed, want nothing for the user", isSent, desk.shell.Typed())
	}
}
