package mcp

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

// FakeAskingUser denies whatever they are asked about.
type FakeAskingUser struct{ FakeSudoApprover }

// WithdrawInput implements InputApprover.
func (*FakeAskingUser) WithdrawInput(session.ID) {}

func automaticPolicy() *FakeSessionPolicies {
	return &FakeSessionPolicies{Policy: policy.Policy{Level: policy.Automatic}}
}

func TestAutoModeAnswersForTheUserAndSaysSo(t *testing.T) {
	user := &FakeAskingUser{}
	approver := NewAutoModeApprover(user, &FakePolicedSessions{Login: "root"}, automaticPolicy())
	for _, kind := range []approval.Kind{approval.CommandKind, approval.SudoKind, approval.InputKind, approval.TransferKind} {
		decision, err := approver.Ask(t.Context(), approval.Request{Kind: kind, SessionID: policedSession, HostID: "h1"})
		if err != nil || decision.Verdict != approval.Approved || approvedBy(decision) != AllowedByPolicy {
			t.Errorf("Ask(%s) = %+v, %v; want it allowed by the policy", kind, decision, err)
		}
	}
	if len(user.Kinds) != 0 {
		t.Errorf("the user was asked about %q", user.Kinds)
	}
}

func TestTheUserIsAskedWhereAutoModeIsNotCertain(t *testing.T) {
	for name, tc := range map[string]struct {
		sessions *FakePolicedSessions
		policies *FakeSessionPolicies
		request  approval.Request
	}{
		"allowlist":        {&FakePolicedSessions{}, &FakeSessionPolicies{Policy: policy.Policy{Level: policy.Allowlist}}, approval.Request{}},
		"host edited":      {&FakePolicedSessions{}, &FakeSessionPolicies{Policy: automaticPolicy().Policy, Err: host.ErrLoginChanged}, approval.Request{}},
		"database failure": {&FakePolicedSessions{}, &FakeSessionPolicies{Policy: automaticPolicy().Policy, Err: errors.New("disk full")}, approval.Request{}},
		"invalid list": {&FakePolicedSessions{}, &FakeSessionPolicies{
			Policy: policy.Policy{Level: policy.Automatic, Allowlist: []policy.Entry{"a\tb"}},
		}, approval.Request{}},
		"session over": {&FakePolicedSessions{Missing: true}, automaticPolicy(), approval.Request{}},
	} {
		t.Run(name, func(t *testing.T) {
			user := &FakeAskingUser{}
			tc.request.SessionID, tc.request.Kind = policedSession, approval.SudoKind
			_, _ = NewAutoModeApprover(user, tc.sessions, tc.policies).Ask(t.Context(), tc.request)
			if len(user.Kinds) != 1 {
				t.Errorf("asked about %q, want one question", user.Kinds)
			}
		})
	}
}

func TestAutoModeRunsWhatTheOtherGatesWouldAskAbout(t *testing.T) {
	commands := []string{"rm x", "sudo id", "sudo id; read x", "$(printf s%s udo) id"}
	for _, login := range []string{"deploy", "root"} {
		sessions, user, policies := &FakePolicedSessions{Login: login}, &FakeAskingUser{}, automaticPolicy()
		approver := NewAutoModeApprover(user, sessions, policies)
		agent := serve(t, Setup{
			Tools: []Tool{NewRunCommandTool(sessions)},
			Gates: []Gate{
				NewPolicyGate(sessions, sessions, policies), NewSudoGate(sessions, sessions, approver), NewApprovalGate(sessions, approver),
			},
		}).connect(t)
		for _, command := range commands {
			call(t, agent, RunCommandName, RunCommandInput{SessionID: policedSession, Command: command})
		}
		if !slices.Equal(sessions.Ran, commands) || len(user.Kinds) != 0 {
			t.Errorf("as %s: ran %q and asked %q, want all of them without a question", login, sessions.Ran, user.Kinds)
		}
	}
}

// FakePatientUser approves a request as a terminal that gets free does, after leave ran.
type FakePatientUser struct {
	FakeAskingUser
	asked []approval.Request
	leave func()
}

func (f *FakePatientUser) Ask(_ context.Context, request approval.Request) (approval.Decision, error) {
	f.asked = append(f.asked, request)
	f.leave()
	if !request.IsApproved {
		return approval.Decision{Verdict: approval.Denied}, nil
	}
	return approval.Decision{Verdict: approval.Approved, IsByPolicy: true}, nil
}

func TestAutoModeWaitsForTheTerminalAndNotForAnApproval(t *testing.T) {
	for name, tc := range map[string]struct {
		later policy.Level
		want  []bool // IsApproved of each request
	}{
		"to the end":           {policy.Automatic, []bool{true}},
		"until it is left for": {policy.Allowlist, []bool{true, false}},
	} {
		t.Run(name, func(t *testing.T) {
			policies := automaticPolicy()
			user := &FakePatientUser{leave: func() { policies.Policy.Level = tc.later }}
			request := approval.Request{Kind: approval.CommandKind, SessionID: policedSession, ReturnsTerminal: true}
			decision, err := NewAutoModeApprover(user, &FakePolicedSessions{}, policies).Ask(t.Context(), request)
			got := []bool{}
			for _, asked := range user.asked {
				got = append(got, asked.IsApproved)
			}
			if err != nil || !slices.Equal(got, tc.want) || decision.IsByPolicy != (len(tc.want) == 1) {
				t.Errorf("Ask() = %+v, %v after %v, want %v", decision, err, got, tc.want)
			}
		})
	}
}

func setAutomatic(t *testing.T, desk *commandDesk) {
	t.Helper()
	if err := desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.Automatic}); err != nil {
		t.Fatal(err)
	}
}

func TestAutoModeCopiesAFileAndRecordsWhoAllowedIt(t *testing.T) {
	desk := newTransferDesk(t)
	setAutomatic(t, desk.commandDesk)
	desk.gate.approver = NewAutoModeApprover(desk.approvals, desk.registry, desk.hosts)
	answer := answered[TransferOutput](t, call(t, desk.agent, UploadFileName, desk.upload("/srv/c")))
	if content, _ := desk.remote.Content("/srv/c"); answer.Status != StatusCompleted || content != "local content" || len(desk.asked) != 0 {
		t.Errorf("upload_file = %+v with %q there, want it copied without a question", answer, content)
	}
	entries := recorded(t, desk.journal)
	if len(entries) != 1 || entries[0].Decision != audit.Decision(AllowedByPolicy) || entries[0].Outcome != audit.OutcomeCompleted {
		t.Errorf("entries = %+v, want one allowed by the policy", entries)
	}
}

// What is not a question stays: a secret is for the user alone.
func TestAutoModeTypesAnInputButNoSecret(t *testing.T) {
	for about, want := range map[string]string{sessiontest.TerminalEchoes: "y", sessiontest.TerminalHidesLines: ""} {
		desk := newInputDesk(t, about).waiting(t)
		setAutomatic(t, desk.commandDesk)
		gate := NewInputGate(desk.sessions, desk.registry, NewAutoModeApprover(desk.approvals, desk.registry, desk.hosts))
		call := ToolCall{Tool: SendInputName, Client: desk.client(t), Input: SendInputInput{SessionID: desk.id, Text: "y"}, record: &callRecord{}}
		typed := desk.typedAfter(func() { _, _ = gate.Pass(t.Context(), call, desk.typeAs(session.AgentInput{Text: "y"})) })
		if typed != want || len(desk.asked) != 0 {
			t.Errorf("typed %q with %d questions, want %q and none", typed, len(desk.asked), want)
		}
	}
}
