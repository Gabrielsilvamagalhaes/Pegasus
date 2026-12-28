package mcp

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

// Issue #21: Ctrl+C needs no approval, and ended the sudo that a password was on its way
// to. The agent is told to wait.
func TestNothingIsTypedAtThePromptOfSudo(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes)
	desk.asksSudo.Store(true)
	results := desk.start(t.Context(), "sudo id")
	if asked := desk.answer(t, approval.Approved); asked.Kind != approval.SudoKind {
		t.Fatalf("asked %+v, want sudo", asked)
	}
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusRunning {
		t.Fatalf("run_command = %+v, want it waiting", output)
	}
	typed := desk.typedAfter(func() {
		for _, input := range []SendInputInput{{Keys: "ctrl+c"}, {Text: "hunter2", Keys: "enter"}} {
			output := answered[RunCommandOutput](t, receive(t, desk.send(t.Context(), input)))
			if output.Status != StatusAnsweringSudo || output.Notice != answeringSudoNotice || output.Output != "" {
				t.Errorf("%+v: send_input = %+v, want it to wait for sudo", input, output)
			}
		}
	})
	everything, _ := json.Marshal(recorded(t, desk.journal))
	if desk.expectNoQuestion(t); typed != "" || strings.Contains(string(everything), "hunter2") {
		t.Errorf("typed %q and recorded %s, want nothing", typed, everything)
	}
}

func TestACommandWithAMisdirectedPasswordTellsNothingElse(t *testing.T) {
	report := session.CommandReport{State: session.CommandWithheld}
	output := withControl(commandOutput(report), report, screenNotice)
	want := RunCommandOutput{Status: StatusPasswordMisdirected, Notice: misdirectedNotice, isTakenOver: true}
	if output != want {
		t.Errorf("withControl() = %+v, want %+v", output, want)
	}
}
