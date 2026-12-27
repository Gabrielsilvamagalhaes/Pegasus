package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeSudoApprover denies every request and records its kind.
type FakeSudoApprover struct{ Kinds []approval.Kind }

func (f *FakeSudoApprover) Ask(_ context.Context, request approval.Request) (approval.Decision, error) {
	f.Kinds = append(f.Kinds, request.Kind)
	return approval.Decision{Verdict: approval.Denied}, nil
}

// kindsAsked returns the kinds of what the user is asked about a command.
func kindsAsked(t *testing.T, login string, chosen policy.Policy, command string) (kinds []approval.Kind, ran []string) {
	t.Helper()
	sessions, approver := &FakePolicedSessions{Login: login}, &FakeSudoApprover{}
	agent := serve(t, Setup{
		Tools: []Tool{NewRunCommandTool(sessions)},
		Gates: []Gate{
			NewPolicyGate(sessions, sessions, &FakeSessionPolicies{Policy: chosen}),
			NewSudoGate(sessions, sessions, approver), NewApprovalGate(sessions, approver),
		},
	}).connect(t)
	call(t, agent, RunCommandName, RunCommandInput{SessionID: policedSession, Command: command})
	return approver.Kinds, sessions.Ran
}

func TestSudoIsAskedAboutAtEveryLevel(t *testing.T) {
	for _, chosen := range []policy.Policy{
		{Level: policy.ApproveAll}, {Level: policy.Allowlist, Allowlist: []policy.Entry{"sudo id", "nohup sudo id"}}, {Level: policy.Automatic},
	} {
		for _, command := range []string{"sudo id", "nohup sudo id", "ls; sudo id", "sh -c 'sudo id'", "/usr/bin/su"} {
			kinds, ran := kindsAsked(t, "deploy", chosen, command)
			if !slices.Equal(kinds, []approval.Kind{approval.SudoKind}) || len(ran) != 0 {
				t.Errorf("%s: %q asked %q and ran %q, want one question about sudo", chosen.Level, command, kinds, ran)
			}
		}
	}
}

func TestTheSudoGateLeavesOtherCommandsToThePolicy(t *testing.T) {
	automatic := policy.Policy{Level: policy.Automatic}
	if kinds, ran := kindsAsked(t, "deploy", automatic, "rm x"); len(kinds) != 0 || len(ran) != 1 {
		t.Errorf("asked %q and ran %q, want it to run", kinds, ran)
	}
	if kinds, _ := kindsAsked(t, "deploy", policy.Policy{Level: policy.ApproveAll}, "rm x"); !slices.Equal(kinds, []approval.Kind{approval.CommandKind}) {
		t.Errorf("asked %q, want the usual question", kinds)
	}
}

// A root login has nothing to escalate to, and only that exact name is one.
func TestSudoAsRootIsACommandLikeAnyOther(t *testing.T) {
	listed := policy.Policy{Level: policy.Allowlist, Allowlist: []policy.Entry{"sudo id"}}
	if kinds, ran := kindsAsked(t, "root", listed, "sudo id"); len(kinds) != 0 || len(ran) != 1 {
		t.Errorf("asked %q and ran %q, want the policy to decide", kinds, ran)
	}
	for _, login := range []string{"root:x", "Root", " root", ""} {
		if kinds, _ := kindsAsked(t, login, listed, "sudo id"); !slices.Equal(kinds, []approval.Kind{approval.SudoKind}) {
			t.Errorf("%q: asked %q, want the question about sudo", login, kinds)
		}
	}
}

// FakeSudoVault has one sudo password for every host.
type FakeSudoVault struct{ Password vault.Secret }

func (f FakeSudoVault) SudoPassword(context.Context, host.ID, ssh.Target) (vault.Secret, error) {
	return f.Password, nil
}

func (FakeSudoVault) NoteRefused(host.ID) {}

// newSudoApprovalDesk has a host that lets the agent do all but sudo.
func newSudoApprovalDesk(t *testing.T) *approvalDesk {
	t.Helper()
	desk := newApprovalDeskRunning(t, repeating, func(d *approvalDesk) {
		d.ssh.RunsSudo("s3cret")
		d.sessions.WithSudoPasswords(FakeSudoVault{Password: "s3cret"})
	})
	if err := desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.Automatic}); err != nil {
		t.Fatal(err)
	}
	return desk
}

func TestAnApprovedSudoRunsWithoutThePasswordAnywhere(t *testing.T) {
	log := captureLog(t)
	desk := newSudoApprovalDesk(t)
	results := desk.start(t.Context(), "sudo id")
	asked := receive(t, desk.asked)
	if asked.Kind != approval.SudoKind || asked.Text != "sudo id" || !errors.Is(asked.NoAlways, approval.ErrAskedEveryTime) {
		t.Errorf("asked %+v, want sudo without always", asked)
	}
	if err := desk.approvals.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, approval.ErrAskedEveryTime) {
		t.Errorf("AnswerAlways() error = %v, want ErrAskedEveryTime", err)
	}
	if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	result := receive(t, results)
	output := answered[RunCommandOutput](t, result)
	if output.Status != StatusCompleted || !strings.HasSuffix(output.Output, "\nroot") {
		t.Errorf("run_command = %+v, want it to run as root", output)
	}
	everything, _ := json.Marshal([]any{result, recorded(t, desk.journal)})
	if strings.Contains(string(everything)+log.String()+desk.screen.Output(), "s3cret") {
		t.Error("the password is in the result, the audit, the log or on the screen")
	}
}

func TestADeniedSudoTypesNothing(t *testing.T) {
	desk := newSudoApprovalDesk(t)
	results := desk.start(t.Context(), "sudo id")
	desk.answer(t, approval.Denied)
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusDenied {
		t.Errorf("run_command = %+v, want it denied", output)
	}
	desk.expectNothingTyped(t)
}

var _ SudoSessions = (*session.AgentSessions)(nil)
