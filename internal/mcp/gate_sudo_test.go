package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeSudoApprover denies every request and records its kind.
type FakeSudoApprover struct {
	Kinds   []approval.Kind
	Reasons []approval.Reason
}

func (f *FakeSudoApprover) Ask(_ context.Context, request approval.Request) (approval.Decision, error) {
	f.Kinds, f.Reasons = append(f.Kinds, request.Kind), append(f.Reasons, request.Reason)
	return approval.Decision{Verdict: approval.Denied}, nil
}

// kindsAsked returns the kinds of what the user is asked about a command.
func kindsAsked(t *testing.T, login string, chosen policy.Policy, command string) (kinds []approval.Kind, ran []string) {
	t.Helper()
	asked, ran := whatIsAsked(t, login, chosen, command)
	return asked.Kinds, ran
}

func whatIsAsked(t *testing.T, login string, chosen policy.Policy, command string) (asked *FakeSudoApprover, ran []string) {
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
	return approver, sessions.Ran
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

// Issue #24: the transfer gate behind it asks about these by itself.
func TestTheSudoGateLetsEveryOtherToolPass(t *testing.T) {
	for _, input := range []ToolInput{
		UploadFileInput{LocalPath: "/sudo", RemotePath: "/usr/bin/sudo"}, DownloadFileInput{RemotePath: "/etc/sudoers"},
		EditFileInput{RemotePath: "/etc/sudoers", NewText: "sudo"},
		ReadScreenInput{}, ReadCommandInput{}, RefusedInput{},
	} {
		approver, sessions := &FakeSudoApprover{}, &FakePolicedSessions{Login: "deploy"}
		call, passed := ToolCall{Input: input, record: &callRecord{}}, 0
		_, err := NewSudoGate(sessions, sessions, approver).Pass(t.Context(), call, func(context.Context, ToolCall) (ToolOutput, error) {
			passed++
			return nil, nil
		})
		if err != nil || passed != 1 || len(approver.Kinds) != 0 {
			t.Errorf("%T passed %d times and asked %q, %v; want it left alone", input, passed, approver.Kinds, err)
		}
	}
}

// Issue #18: each of these ran as root on an automatic host, and nobody was asked.
func TestAnAutomaticHostAsksAboutACommandItCannotSee(t *testing.T) {
	automatic := policy.Policy{Level: policy.Automatic}
	for _, command := range []string{"/usr/bin/s[[:lower:]]do id", "x=s;x+=udo;$x id", "x=xsudo;${x#x} id", "$(printf s%s udo) id"} {
		asked, ran := whatIsAsked(t, "deploy", automatic, command)
		if len(asked.Kinds) != 1 || len(ran) != 0 {
			t.Errorf("%q: asked %q and ran %q, want one question", command, asked.Kinds, ran)
		}
		if asked.Kinds[0] == approval.CommandKind && asked.Reasons[0] != approval.HiddenCommand {
			t.Errorf("%q: the reason is %q, want %q", command, asked.Reasons[0], approval.HiddenCommand)
		}
	}
	for _, chosen := range []policy.Policy{{Level: policy.ApproveAll}, {Level: policy.Allowlist}} {
		if asked, _ := whatIsAsked(t, "deploy", chosen, "$x id"); !slices.Equal(asked.Reasons, []approval.Reason{""}) {
			t.Errorf("%s: the reasons are %q, want none where all is asked about", chosen.Level, asked.Reasons)
		}
	}
	// The kind says why already.
	if asked, _ := whatIsAsked(t, "deploy", automatic, "$x; sudo id"); slices.Contains(asked.Reasons, approval.HiddenCommand) {
		t.Errorf("the reasons are %q, want none about a hidden command for sudo", asked.Reasons)
	}
}

// Issue #21: they read beforehand that the saved password is not for such a line.
func TestTheUserIsToldWhenTheyWillTypeTheSudoPassword(t *testing.T) {
	automatic := policy.Policy{Level: policy.Automatic}
	for command, want := range map[string]approval.Reason{
		"sudo id": "", "sudo -u www-data ls": "", "sudo -k; sudo id": approval.SudoNotAlone, "sudo id | cat": approval.SudoNotAlone, "su -c id": approval.SudoNotAlone,
	} {
		if asked, _ := whatIsAsked(t, "deploy", automatic, command); !slices.Equal(asked.Reasons, []approval.Reason{want}) {
			t.Errorf("%q: the reasons are %q, want %q", command, asked.Reasons, want)
		}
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

// FakeLostSession is found by the approval gate, and not by the sudo gate before it.
type FakeLostSession struct {
	FakePolicedSessions
	found int
}

func (f *FakeLostSession) Find(_ context.Context, _ session.OwnerID, id session.ID) (session.AgentSession, error) {
	if f.found++; f.found == 1 {
		return session.AgentSession{ID: id}, session.ErrUnknownSession
	}
	return session.AgentSession{ID: id, HostID: "h1"}, nil
}

func (f *FakeLostSession) CheckCommand(ctx context.Context, owner session.OwnerID, id session.ID, _ string) (session.AgentSession, error) {
	return f.Find(ctx, owner, id)
}

// When the login is not known it may be one that can escalate.
func TestSudoIsAskedAboutWhenTheLoginIsNotKnown(t *testing.T) {
	unregistered := &FakePolicedSessions{Login: "root", Missing: true}
	lost := &FakeLostSession{FakePolicedSessions: FakePolicedSessions{Login: "root"}}
	for name, tc := range map[string]struct {
		sessions SudoSessions
		logins   SessionLogins
	}{"not registered": {unregistered, unregistered}, "not found": {lost, lost}} {
		t.Run(name, func(t *testing.T) {
			approver := &FakeSudoApprover{}
			gate := NewSudoGate(tc.sessions, tc.logins, approver)
			call := ToolCall{Tool: RunCommandName, Input: RunCommandInput{SessionID: policedSession, Command: "sudo id"}, record: &callRecord{}}
			_, err := gate.Pass(t.Context(), call, func(context.Context, ToolCall) (ToolOutput, error) {
				t.Error("the command went on without a question")
				return RunCommandOutput{}, nil
			})
			if err != nil || !slices.Equal(approver.Kinds, []approval.Kind{approval.SudoKind}) {
				t.Errorf("asked %q, %v; want the question about sudo", approver.Kinds, err)
			}
		})
	}
}

// FakeSudoVault has one sudo password for every host.
type FakeSudoVault struct{ Password vault.Secret }

func (f FakeSudoVault) SudoPassword(context.Context, host.ID, ssh.Target) (vault.Secret, error) {
	return f.Password, nil
}

func (FakeSudoVault) NoteRefused(host.ID) {}

// newSudoApprovalDesk has a host that lets the agent do all but sudo.
func newSudoApprovalDesk(t *testing.T, prepare ...func(*approvalDesk)) *approvalDesk {
	t.Helper()
	runsSudo := func(d *approvalDesk) {
		d.ssh.RunsSudo("s3cret")
		d.sessions.WithSudoPasswords(FakeSudoVault{Password: "s3cret"})
	}
	desk := newApprovalDeskRunning(t, repeating, append([]func(*approvalDesk){runsSudo}, prepare...)...)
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

// Issue #16: the entry is closed by the command, also when nobody waits for it.
func TestTheEndOfASudoIsRecordedWithoutItsCall(t *testing.T) {
	release := make(chan struct{})
	desk := newSudoApprovalDesk(t, func(d *approvalDesk) {
		asks := d.ssh.Run
		d.ssh.Run = func(command string, print func(string)) int {
			defer func() { <-release }()
			return asks(command, print)
		}
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	desk.start(ctx, "sudo id")
	desk.answer(t, approval.Approved)
	desk.awaitShown(t, "root\r\n")
	cancel()
	awaitOutcome(t, desk.journal, audit.OutcomeRunning)
	close(release)
	awaitOutcome(t, desk.journal, audit.OutcomeCompleted)
	expectEntry(t, recorded(t, desk.journal)[0], ApprovedByUser, audit.OutcomeCompleted, 0)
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
