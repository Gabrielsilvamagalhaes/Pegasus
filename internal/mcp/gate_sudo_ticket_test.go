package mcp

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

// denies answers the next question, and lets the agent ask again at once.
func (d *approvalDesk) denies(t *testing.T, command string) approval.Pending {
	t.Helper()
	results := d.start(t.Context(), command)
	asked := receive(t, d.asked)
	if err := d.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Denied, Message: "not now"}); err != nil {
		t.Fatal(err)
	}
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusDenied {
		t.Errorf("%q: run_command = %+v, want it denied", command, output)
	}
	receive(t, d.settled) // which holds nine
	return asked
}

func (d *approvalDesk) sets(t *testing.T, chosen policy.Policy) {
	t.Helper()
	if err := d.hosts.SetAgentPolicy(t.Context(), d.hostID, chosen); err != nil {
		t.Fatal(err)
	}
}

// Issue #22: a script of the agent ran as root on the password of the user, on a server
// where "sudo -K" did not run.
func TestEveryCommandIsAskedAboutWhileSudoMayBeUnlocked(t *testing.T) {
	desk := newSudoApprovalDesk(t)
	desk.ssh.KeepSudo(true)
	desk.press(t, "sudo ls")
	desk.handBack(t)
	for _, chosen := range []policy.Policy{
		{Level: policy.Automatic}, {Level: policy.Allowlist, Allowlist: []policy.Entry{"sh script"}}, {Level: policy.ApproveAll},
	} {
		desk.sets(t, chosen)
		for command, kind := range map[string]approval.Kind{"sh script": approval.CommandKind, "$x": approval.CommandKind, "sudo id": approval.SudoKind} {
			if asked := desk.denies(t, command); asked.Kind != kind || asked.Reason != approval.SudoTicketLeft {
				t.Errorf("%s: %q asked %+v, want the reason %q", chosen.Level, command, asked, approval.SudoTicketLeft)
			}
		}
	}
	desk.expectNothingTyped(t)
	desk.sets(t, policy.Policy{Level: policy.Automatic})
	if output := desk.approved(t, "sh script"); output.Status != StatusCompleted {
		t.Errorf("run_command = %+v, want what the user approved to run", output)
	}
	desk.denies(t, "sh script")
	desk.ssh.KeepSudo(false)
	if output := desk.run(t, "sh script"); output.Status != StatusCompleted || len(desk.asked) != 0 {
		t.Errorf("run_command = %+v with %d questions, want it run at once when sudo forgot", output, len(desk.asked))
	}
}

// Issues #21 and #22: neither reason hides the other.
func TestBothReasonsAreToldAboutALineWithMoreThanSudo(t *testing.T) {
	desk := newSudoApprovalDesk(t)
	desk.ssh.KeepSudo(true)
	desk.press(t, "sudo ls")
	desk.handBack(t)
	if asked := desk.denies(t, "sudo id; read x"); asked.Kind != approval.SudoKind || asked.Reason != approval.SudoNotAloneTicketLeft {
		t.Errorf("asked %+v, want the reason %q", asked, approval.SudoNotAloneTicketLeft)
	}
}

func TestEveryCommandIsAskedAboutAfterASudoThatCouldNotBeForgotten(t *testing.T) {
	desk := newSudoApprovalDesk(t)
	if desk.run(t, "ls"); len(desk.asked) != 0 {
		t.Error("asked before any sudo")
	}
	desk.ssh.KeepSudo(true)
	if output := desk.approved(t, "sudo id"); !strings.HasSuffix(output.Output, "\nroot") {
		t.Errorf("run_command = %+v, want it to run as root", output)
	}
	if asked := desk.denies(t, "ls"); asked.Reason != approval.SudoTicketLeft {
		t.Errorf("asked %+v, want the reason %q", asked, approval.SudoTicketLeft)
	}
}

// Without the gate that asks about it, and when a sudo ends right behind that.
func TestACommandThatNobodyAskedAboutIsNotTypedWhileSudoMayBeUnlocked(t *testing.T) {
	desk := newCommandDesk(t, repeating).openReady(t)
	desk.ssh.KeepSudo(true)
	desk.press(t, "sudo ls")
	desk.handBack(t)
	results := desk.start(t.Context(), "sh script")
	desk.answer(t, approval.Approved)
	if got := failureText(t, receive(t, results)); got != sudoTicketLeftText {
		t.Errorf("the agent reads %q, want %q", got, sudoTicketLeftText)
	}
	desk.expectNothingTyped(t)
}
