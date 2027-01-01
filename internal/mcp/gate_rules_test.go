package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeRulesReader has the same text for every host, or fails with Err.
type FakeRulesReader struct {
	Text string
	Err  error
}

// Read implements RulesReader.
func (f *FakeRulesReader) Read(_ context.Context, id host.ID) (agentsmd.File, error) {
	if f.Err != nil {
		return agentsmd.File{}, f.Err
	}
	return agentsmd.File{HostID: id, HostName: "web-1", Text: f.Text, Version: agentsmd.Version(f.Text)}, nil
}

// rulesDesk sends calls of the agent c1 through a RulesGate, to a tool that only counts.
type rulesDesk struct {
	files *FakeRulesReader
	gate  *RulesGate
	done  int
}

func newRulesDesk(text string) *rulesDesk {
	files := &FakeRulesReader{Text: text}
	return &rulesDesk{files: files, gate: NewRulesGate(&FakePolicedSessions{}, files)}
}

func (d *rulesDesk) send(t *testing.T, input ToolInput) ToolOutput {
	t.Helper()
	output, err := d.gate.Pass(t.Context(), ToolCall{Client: "c1", Input: input}, func(context.Context, ToolCall) (ToolOutput, error) {
		d.done++
		if _, isOpening := input.(OpenSessionInput); isOpening {
			return OpenSessionOutput{SessionID: policedSession, Notice: "tool notice"}, nil
		}
		return RunCommandOutput{Status: StatusCompleted}, nil
	})
	if err != nil {
		t.Fatalf("Pass(%T) error = %v", input, err)
	}
	return output
}

func (d *rulesDesk) open(t *testing.T) OpenSessionOutput {
	t.Helper()
	return d.send(t, OpenSessionInput{HostID: "h1"}).(OpenSessionOutput)
}

func (d *rulesDesk) run(t *testing.T) RunCommandOutput {
	t.Helper()
	return d.send(t, RunCommandInput{SessionID: policedSession, Command: "ls"}).(RunCommandOutput)
}

func TestAnOpenedSessionBringsTheRules(t *testing.T) {
	desk := newRulesDesk("- No restarts.")
	opened := desk.open(t)
	if want := (AgentsMD{HostID: "h1", HostName: "web-1", Text: "- No restarts."}); opened.AgentsMD == nil || *opened.AgentsMD != want {
		t.Errorf("agents_md = %+v, want %+v", opened.AgentsMD, want)
	}
	if opened.Notice != rulesNotice+" tool notice" {
		t.Errorf("notice = %q, want the one on the rules and the one of the tool", opened.Notice)
	}
	if output := desk.run(t); output.Status != StatusCompleted {
		t.Errorf("run_command = %+v, want it let through", output)
	}
}

func TestAHostWithoutRulesChangesNothing(t *testing.T) {
	for _, text := range []string{"", " \n"} {
		desk := newRulesDesk(text)
		if opened := desk.open(t); opened.AgentsMD != nil || opened.Notice != "tool notice" {
			t.Errorf("open_session with %q = %+v, want it untouched", text, opened)
		}
		if output := desk.run(t); output.Status != StatusCompleted {
			t.Errorf("run_command with %q = %+v, want it let through", text, output)
		}
	}
}

func TestChangedRulesComeInPlaceOfTheNextCall(t *testing.T) {
	desk := newRulesDesk("old")
	desk.open(t)
	for _, change := range []struct{ text, notice string }{
		{"new", rulesChangedNotice}, {"", rulesGoneNotice}, {"back", rulesChangedNotice},
	} {
		desk.files.Text, desk.done = change.text, 0
		output := desk.run(t)
		if output.Status != StatusRulesChanged || output.AgentsMD == nil || output.AgentsMD.Text != change.text || output.Notice != change.notice {
			t.Errorf("run_command after %q = %+v", change.text, output)
		}
		if desk.done != 0 {
			t.Errorf("after %q the command ran", change.text)
		}
		if again := desk.run(t); again.Status != StatusCompleted {
			t.Errorf("second run_command after %q = %+v, want it let through", change.text, again)
		}
	}
}

func TestEveryToolThatWorksOnTheHostWaitsForTheRules(t *testing.T) {
	for _, input := range []ToolInput{
		RunCommandInput{SessionID: policedSession}, SendInputInput{SessionID: policedSession}, UploadFileInput{SessionID: policedSession},
		DownloadFileInput{SessionID: policedSession}, EditFileInput{SessionID: policedSession},
	} {
		desk := newRulesDesk("never read")
		encoded, err := json.Marshal(desk.send(t, input))
		if err != nil {
			t.Fatal(err)
		}
		if desk.done != 0 || !strings.Contains(string(encoded), `"status":"rules_changed"`) || !strings.Contains(string(encoded), "never read") {
			t.Errorf("%T = %s, want the rules and nothing done", input, encoded)
		}
	}
	desk := newRulesDesk("never read")
	if desk.send(t, ReadScreenInput{SessionID: policedSession}); desk.done != 1 {
		t.Error("read_screen was held up, want it let through")
	}
}

func TestUnreadableRulesStopTheWorkOnTheHost(t *testing.T) {
	desk := newRulesDesk("")
	desk.files.Err = agentsmd.ErrTooLong
	if opened := desk.open(t); opened.SessionID != policedSession || !strings.HasPrefix(opened.Notice, rulesUnreadableNotice) {
		t.Errorf("open_session = %+v, want the session and the reason", opened)
	}
	for range 2 {
		if output := desk.run(t); output.Status != StatusRulesUnreadable || output.AgentsMD != nil {
			t.Errorf("run_command = %+v, want it refused", output)
		}
	}
	desk.files.Err, desk.files.Text = nil, "short"
	if output := desk.run(t); output.Status != StatusRulesChanged || output.AgentsMD.Text != "short" {
		t.Errorf("run_command after the repair = %+v, want the rules", output)
	}
}

func TestTheRulesComeAgainAfterTheyWereForgotten(t *testing.T) {
	for name, forget := range map[string]func(*RulesGate){
		"summed up":    (*RulesGate).Repeat,
		"disconnected": func(gate *RulesGate) { gate.ClientDisconnected("c1") },
	} {
		desk := newRulesDesk("rules")
		desk.open(t)
		forget(desk.gate)
		if output := desk.run(t); output.Status != StatusRulesChanged {
			t.Errorf("%s: run_command = %+v, want the rules again", name, output)
		}
	}
}

func TestACallInALostSessionIsLeftToTheTool(t *testing.T) {
	desk := newRulesDesk("rules")
	desk.gate.sessions = &FakePolicedSessions{Err: errors.New("gone")}
	if desk.run(t); desk.done != 1 {
		t.Error("the call did not reach the tool")
	}
	desk = newRulesDesk("rules")
	desk.files.Err = host.ErrNotFound
	if desk.run(t); desk.done != 1 {
		t.Error("the call on a deleted host did not reach the tool")
	}
}

func TestAnAgentGetsTheRulesOverTheProtocol(t *testing.T) {
	desk, files := newCommandDesk(t, repeating).openReady(t), &FakeRulesReader{Text: "- No restarts."}
	rules := NewRulesGate(desk.sessions, files)
	agent := serve(t, Setup{
		Tools: []Tool{NewOpenSessionTool(desk.sessions), NewRunCommandTool(desk.sessions)},
		Gates: []Gate{rules}, Observers: []ClientObserver{NewSessionReleaser(desk.sessions), rules},
	}).connect(t)
	opened := answered[OpenSessionOutput](t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID}))
	want := AgentsMD{HostID: desk.hostID, HostName: "web-1", Text: "- No restarts."}
	if opened.AgentsMD == nil || !reflect.DeepEqual(*opened.AgentsMD, want) {
		t.Errorf("open_session = %+v, want the rules", opened)
	}
	files.Text = "- Ask first."
	output := answered[RunCommandOutput](t, call(t, agent, RunCommandName, RunCommandInput{SessionID: opened.SessionID, Command: "ls"}))
	if output.Status != StatusRulesChanged || output.AgentsMD.Text != "- Ask first." {
		t.Errorf("run_command = %+v, want the changed rules", output)
	}
	if typed := desk.ssh.Shell(1).Typed(); strings.Contains(typed, "\x18\x1f") {
		t.Errorf("typed %q, want no command", typed)
	}
}

var _ OwnedSessions = (*session.AgentSessions)(nil)
