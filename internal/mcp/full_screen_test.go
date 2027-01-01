package mcp

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

// processList is a program such as htop: it hides the cursor and marks a line.
func processList(marked, share string) string {
	return "\x1b[?25l\x1b[H1 root 0.0 init\x1b[K\r\n\x1b[7m" + marked + " www " + share + " nginx\x1b[K\x1b[0m\r\n"
}

// showingProcesses has the command of the agent take the whole screen.
func showingProcesses(t *testing.T) *inputDesk {
	t.Helper()
	desk := newInputDesk(t, sessiontest.TerminalRunsMenu).waiting(t)
	desk.show(t, "\x1b[?1049h\x1b[2J"+processList("812", "1.0"))
	return desk
}

func (d *inputDesk) show(t *testing.T, drawn string) {
	t.Helper()
	d.ssh.Shell(0).Print(drawn)
	d.awaitShown(t, drawn)
}

func TestReadScreenReturnsAFullScreen(t *testing.T) {
	desk := newCommandDesk(t, func(_ string, print func(string)) int {
		print("\x1b[?1049h\x1b[2J\x1b[Hone\r\n\x1b[7mtwo\x1b[0m\x1b[5;3H")
		time.Sleep(time.Hour)
		return 0
	}, FakePolicyGate{Decision: AllowedByPolicy}).openReady(t)
	running := answered[RunCommandOutput](t, receive(t, desk.start(t.Context(), "vim")))
	if running.Status != StatusRunning || running.Output != "" || running.Notice != fullScreenNotice {
		t.Errorf("run_command = %+v, want it running and no output", running)
	}
	want := ReadScreenOutput{
		Status: StatusRunning, Screen: "one\ntwo", FullScreen: true, Columns: 80, Rows: 24, CursorRow: 5, CursorColumn: 3,
		Marked: "two", Notice: pressKeysNotice,
	}
	if got := desk.readScreen(t, 0); got != want {
		t.Errorf("read_screen = %+v, want %+v", got, want)
	}
}

func TestTheScreenGoesOnBesideTheQuestion(t *testing.T) {
	desk := showingProcesses(t)
	typed := desk.typedAfter(func() {
		results := desk.send(t.Context(), SendInputInput{Keys: "f9"})
		for share := 2; len(desk.asked) == 0 || share < 5; share++ {
			desk.show(t, processList("812", strings.Repeat("9", share)+".0"))
			time.Sleep(1100 * time.Millisecond)
		}
		asked := receive(t, desk.asked)
		for len(desk.asked) > 0 {
			asked = receive(t, desk.asked) // it was asked before the program drew twice
		}
		if strings.Contains(asked.Text, "nginx") || asked.Screen == nil {
			t.Fatalf("asked %q, want the screen beside the text", asked.Text)
		}
		desk.show(t, processList("813", "3.0"))
		awaitVersion(t, asked.Screen, 2)
		approve := func(version int) error {
			return desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved, ScreenVersion: version})
		}
		if err := approve(1); !errors.Is(err, session.ErrScreenChanged) {
			t.Errorf("Answer() error = %v for the line before, want ErrScreenChanged", err)
		}
		if err := approve(2); err != nil {
			t.Errorf("Answer() error = %v", err)
		}
		if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusRunning || output.Notice != fullScreenNotice {
			t.Errorf("send_input = %+v, want the program running", output)
		}
	})
	if typed != "\x1b[20~" {
		t.Errorf("typed %q, want F9", typed)
	}
}

func awaitVersion(t *testing.T, screen *session.AskedScreen, want int) {
	t.Helper()
	for limit := time.Now().Add(10 * time.Second); screen.Look().Version != want; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("the screen is at version %d, want %d", screen.Look().Version, want)
		}
	}
}

func TestAutoModePressesAKeyOnAFullScreen(t *testing.T) {
	desk := showingProcesses(t)
	setAutomatic(t, desk.commandDesk)
	gate := NewInputGate(desk.sessions, desk.registry, NewAutoModeApprover(desk.approvals, desk.registry, desk.hosts))
	quit := session.AgentInput{Text: "q"}
	call := ToolCall{Tool: SendInputName, Client: desk.client(t), Input: SendInputInput{SessionID: desk.id, Text: "q"}, record: &callRecord{}}
	typed := desk.typedAfter(func() {
		if _, err := gate.Pass(t.Context(), call, desk.typeAs(quit)); err != nil {
			t.Errorf("Pass() error = %v", err)
		}
	})
	if desk.expectNoQuestion(t); typed != "q" {
		t.Errorf("typed %q, want the key", typed)
	}
}
