package session_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// controlDesk is a commandDesk with a session, whose changes of control are in
// changes.
func controlDesk(t *testing.T, prepare func(*commandDesk)) (*commandDesk, <-chan session.ControlState) {
	t.Helper()
	desk := newCommandDesk(t, shortLimits(), echoing)
	prepare(desk)
	changes := make(chan session.ControlState, 9)
	desk.OnControlChanged(func(changed session.ControlState) { changes <- changed })
	return desk.open(t), changes
}

func (d *commandDesk) press(t *testing.T, keys string) {
	t.Helper()
	if err := d.registry.Sessions().Write(d.id, []byte(keys)); err != nil {
		t.Fatal(err)
	}
}

func (d *commandDesk) expectController(t *testing.T, want session.Controller) {
	t.Helper()
	found, err := d.Find(t.Context(), commandOwner, d.id)
	if err != nil || found.Control != want {
		t.Errorf("Find() = %+v, %v; want %s in control", found, err, want)
	}
	listed, err := d.List(t.Context(), commandOwner)
	if err != nil || len(listed) != 1 || listed[0].Control != want {
		t.Errorf("List() = %+v, %v; want %s in control", listed, err, want)
	}
}

// A session without shell integration changes hands all the same.
func TestTheFirstKeyTakesTheTerminalAndOnlyHandBackReturnsIt(t *testing.T) {
	for name, isOff := range map[string]bool{"with integration": false, "without integration": true} {
		t.Run(name, func(t *testing.T) {
			desk, changes := controlDesk(t, func(d *commandDesk) { d.switches.IntegrationOff.Store(isOff) })
			if !isOff {
				desk.atPrompt(t)
			}
			desk.expectController(t, session.ControllerAgent)
			desk.press(t, "\x1b[I")
			desk.expectController(t, session.ControllerAgent)
			desk.press(t, "l")
			desk.press(t, "s")
			desk.expectController(t, session.ControllerUser)
			desk.handBack(t)
			if err := desk.HandBack(desk.id); err != nil {
				t.Errorf("HandBack() of a terminal of the agent error = %v, want nothing to happen", err)
			}
			desk.expectController(t, session.ControllerAgent)
			blocks := []session.HandBackBlock{session.BlockPromptOutdated, session.NotBlocked}
			if isOff {
				blocks = blocks[1:]
			}
			want := []session.ControlState{}
			for _, block := range blocks {
				want = append(want, session.ControlState{SessionID: desk.id, Controller: session.ControllerUser, Blocked: block})
			}
			want = append(want, session.ControlState{SessionID: desk.id, Controller: session.ControllerAgent})
			for step, state := range want {
				if got := <-changes; got != state {
					t.Errorf("change %d = %+v, want %+v", step, got, state)
				}
			}
			if controls := desk.Controls(); len(changes) != 0 || !slices.Equal(controls, want[len(want)-1:]) {
				t.Errorf("Controls() = %+v and %d more changes, want the agent alone", controls, len(changes))
			}
		})
	}
}

func TestAnAgentThatDisconnectsLeavesItsTerminals(t *testing.T) {
	desk, changes := controlDesk(t, func(*commandDesk) {})
	desk.atPrompt(t)
	desk.Release("two")
	if len(changes) != 0 {
		t.Error("another client took the terminal along")
	}
	desk.Release(commandOwner)
	want := session.ControlState{SessionID: desk.id, Controller: session.ControllerUser, AgentGone: true}
	if got := <-changes; got != want || !slices.Equal(desk.Controls(), []session.ControlState{want}) {
		t.Errorf("changed %+v, controls %+v; want %+v", got, desk.Controls(), want)
	}
	if err := desk.HandBack(desk.id); !errors.Is(err, session.ErrNoAgentInSession) {
		t.Errorf("HandBack() error = %v, want ErrNoAgentInSession", err)
	}
}

func TestControlEndsWithItsSession(t *testing.T) {
	desk, _ := controlDesk(t, func(*commandDesk) {})
	desk.press(t, "k")
	if err := desk.registry.Sessions().Close(desk.id); err != nil {
		t.Fatal(err)
	}
	if err := desk.HandBack(desk.id); !errors.Is(err, session.ErrUnknownSession) || len(desk.Controls()) != 0 {
		t.Errorf("HandBack() error = %v with %+v, want ErrUnknownSession and nothing left", err, desk.Controls())
	}
	desk.open(t).expectController(t, session.ControllerAgent)
}

func TestASessionOfTheUserIsNobodysToHandBack(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing)
	request := openRequest(session.TypedPassword{Password: "x"})
	request.ShellIntegration = true
	id, err := desk.registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, request)
	if err != nil {
		t.Fatal(err)
	}
	if err := desk.HandBack(id); !errors.Is(err, session.ErrNoAgentInSession) || len(desk.Controls()) != 0 {
		t.Errorf("HandBack() error = %v with %+v, want ErrNoAgentInSession", err, desk.Controls())
	}
}

// Where the cursor is can look like Shift+F3. The program asked for it here.
func TestTheAnswerAProgramAskedForTakesNothing(t *testing.T) {
	desk, _ := controlDesk(t, func(*commandDesk) {})
	desk.atPrompt(t)
	desk.server.Shell(0).Print("where? \x1b[6n")
	eventually(t, "the question", func() bool { return strings.Contains(desk.observer.Output(), "where?") })
	desk.press(t, "\x1b[1;3R")
	desk.expectController(t, session.ControllerAgent)
	desk.press(t, "\x1b[1;3R")
	desk.expectController(t, session.ControllerUser)
}

// The panic control offers a Ctrl+C for the tabs of the agent. It is a gesture of
// the user like any other key.
func TestTheCtrlCOfThePanicControlGivesNothingToTheAgent(t *testing.T) {
	for name, typed := range map[string]string{"the agent had the tab": "", "the user had the tab": "k"} {
		t.Run(name, func(t *testing.T) {
			desk, _ := controlDesk(t, func(*commandDesk) {})
			desk.runs(t, "ls", "got ls", 2)
			if typed != "" {
				desk.press(t, typed)
			}
			if sent, err := desk.registry.InterruptAgentSessions(); sent != 1 || err != nil {
				t.Fatalf("InterruptAgentSessions() = %d, %v; want the tab of the agent", sent, err)
			}
			if got := desk.server.Shell(0).Typed(); !strings.HasSuffix(got, typed+"\x03") {
				t.Errorf("typed %q, want it to end in %q", got, typed+"\x03")
			}
			desk.expectController(t, session.ControllerUser)
			desk.refuses(t, session.ErrUserInControl)
			desk.server.Shell(0).Print("mine\r\n")
			eventually(t, "the output", func() bool { return strings.Contains(desk.observer.Output(), "mine") })
			if report, err := desk.CommandOutput(t.Context(), commandOwner, desk.id, 0); err != nil || report.Screen.TotalLines != 0 {
				t.Errorf("CommandOutput() = %+v, %v; want nothing of the screen", report, err)
			}
		})
	}
}
