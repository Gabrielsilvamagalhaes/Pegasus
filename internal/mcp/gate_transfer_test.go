package mcp

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer/transfertest"
)

type transferDesk struct {
	*commandDesk
	journal       *audit.Repository
	local, remote *transfertest.FakeFiles
	remotes       *transfertest.FakeRemotes
	gate          *transferGate
	history       *FakeChangeHistory
	copies        *transfer.FolderCopies
}

func newTransferDesk(t *testing.T, outer ...Gate) *transferDesk {
	t.Helper()
	journal := openAuditJournal(t)
	desk := newTransferDeskWith(t, journal, outer...)
	desk.journal = journal
	return desk
}

func newTransferDeskWith(t *testing.T, journal AuditJournal, outer ...Gate) *transferDesk {
	t.Helper()
	desk := &transferDesk{
		commandDesk: &commandDesk{
			hosts: openHosts(t), ssh: &sessiontest.FakeIntegratedServer{Run: repeating},
			screen: sessiontest.NewFakeObserver(), asked: make(chan approval.Pending, 9),
		},
		local:  transfertest.NewFakeFiles(map[string]string{"/home/u/a": "local content"}),
		remote: transfertest.NewFakeFiles(map[string]string{"/srv/b": "remote"}),
	}
	desk.remotes = &transfertest.FakeRemotes{Files: desk.remote}
	desk.registry = session.NewRegistry(desk.ssh, desk.screen)
	t.Cleanup(desk.registry.Sessions().CloseAll)
	hostSessions := session.NewHostSessions(desk.hosts, desk.registry, session.NewHostPasswords(FakeSavedVault{}, nil))
	sessions := session.NewAgentSessions(desk.hosts, hostSessions, desk.registry)
	desk.sessions = sessions
	desk.approvals = approval.NewQueue()
	desk.approvals.OnAsked(func(pending approval.Pending) { desk.asked <- pending })
	desk.history, desk.copies = &FakeChangeHistory{}, transfer.NewFolderCopies()
	kept := TransferHistory{Changes: desk.history, Logins: desk.registry}
	desk.gate = NewTransferGate(sessions, desk.remotes, desk.local, desk.approvals, kept, desk.copies).(*transferGate)
	desk.gate.limits.watch = time.Millisecond
	desk.runningServer = serve(t, Setup{
		Tools: []Tool{NewOpenSessionTool(sessions), NewUploadFileTool(), NewDownloadFileTool(), NewEditFileTool()},
		Gates: append(append([]Gate{NewAuditGate(journal, desk.registry, sessions)}, outer...),
			desk.gate,
			NewApprovalGate(sessions, desk.approvals)),
		Observers: []ClientObserver{NewSessionReleaser(sessions)},
	})
	desk.agent = desk.connect(t)
	desk.open(t)
	return desk
}

// startTransfer leaves a call of a transfer tool in progress.
func (d *transferDesk) startTransfer(ctx context.Context, tool ToolName, input any) <-chan *mcpsdk.CallToolResult {
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(ctx, &mcpsdk.CallToolParams{Name: string(tool), Arguments: input})
		results <- result
	}()
	return results
}

func (d *transferDesk) upload(remote string) UploadFileInput {
	return UploadFileInput{SessionID: d.id, LocalPath: "/home/u/a", RemotePath: remote}
}

// decide calls a tool that asks, and answers with verdict.
func (d *transferDesk) decide(
	t *testing.T, tool ToolName, input any, verdict approval.Verdict,
) (approval.Pending, *mcpsdk.CallToolResult) {
	t.Helper()
	results := d.startTransfer(t.Context(), tool, input)
	pending := receive(t, d.asked)
	if err := d.approvals.Answer(pending.ID, approval.Decision{Verdict: verdict}); err != nil {
		t.Fatal(err)
	}
	return pending, receive(t, results)
}

func TestAnApprovedUploadCopiesAndIsRecorded(t *testing.T) {
	desk := newTransferDesk(t)
	pending, result := desk.decide(t, UploadFileName, desk.upload("/srv/b"), approval.Approved)
	if want := "upload\n/home/u/a\n/srv/b\n13\noverwrite\n\nweb-1"; pending.Text != want || pending.Kind != approval.TransferKind {
		t.Errorf("asked %s %q, want %q", pending.Kind, pending.Text, want)
	}
	if answer := answered[TransferOutput](t, result); answer.Status != StatusCompleted || answer.Bytes != 13 {
		t.Errorf("upload_file = %+v, want 13 bytes", answer)
	}
	if got, _ := desk.remote.Content("/srv/b"); got != "local content" {
		t.Errorf("remote file = %q", got)
	}
	entry := recorded(t, desk.journal)[0]
	for _, want := range []string{"upload_file", "from: /home/u/a", "to: /srv/b", "size: 13 bytes"} {
		if !strings.Contains(entry.Command, want) {
			t.Errorf("entry %q lacks %q", entry.Command, want)
		}
	}
	if entry.Decision != "approved" || entry.Outcome != audit.OutcomeCompleted || entry.SessionID != desk.id {
		t.Errorf("entry = %+v", entry)
	}
}

func TestADeniedDownloadCopiesNothingAndIsRecorded(t *testing.T) {
	desk := newTransferDesk(t)
	input := DownloadFileInput{SessionID: desk.id, RemotePath: "/srv/b", LocalPath: "/home/u/b"}
	_, result := desk.decide(t, DownloadFileName, input, approval.Denied)
	if answer := answered[TransferOutput](t, result); answer.Status != StatusDenied || answer.Bytes != 0 {
		t.Errorf("download_file = %+v, want denied", answer)
	}
	if _, exists := desk.local.Content("/home/u/b"); exists {
		t.Error("the file was written")
	}
	entries := recorded(t, desk.journal)
	if len(entries) != 1 || entries[0].Decision != "denied" || entries[0].Outcome != audit.OutcomeNotRun {
		t.Errorf("entries = %+v, want one denied", entries)
	}
}

func TestARefusedTransferAsksNobodyAndTellsOnlyWhatTheAgentSent(t *testing.T) {
	cases := map[string]error{
		"off limits": transfer.ErrProtected, "symbolic link": transfer.ErrSymlink, "send the path of a folder": transfer.ErrDirectory,
		"too large": transfer.ErrTooLarge, "cannot be used": errors.New("open /secret/real: no"),
		"expected an absolute path": transfer.ErrInvalidPath,
	}
	for want, reason := range cases {
		desk := newTransferDesk(t)
		desk.local.SourceErr = reason
		text := received(t, call(t, desk.agent, UploadFileName, desk.upload("/srv/c")))
		if !strings.Contains(text, want) || strings.Contains(text, "/secret/real") || len(desk.asked) != 0 {
			t.Errorf("upload_file = %s, want %q and nobody asked", text, want)
		}
		if entries := recorded(t, desk.journal); len(entries) != 1 || entries[0].Outcome != audit.OutcomeNotRun {
			t.Errorf("entries = %+v, want one that did not run", entries)
		}
	}
}

// The policy of the host decides about commands only.
func TestATransferIsAskedAboutWhateverAnotherGateDecided(t *testing.T) {
	desk := newTransferDesk(t, FakePolicyGate{Decision: AllowedByPolicy})
	_, result := desk.decide(t, UploadFileName, desk.upload("/srv/c"), approval.Denied)
	if answer := answered[TransferOutput](t, result); answer.Status != StatusDenied {
		t.Errorf("upload_file = %+v, want it asked about and denied", answer)
	}
}

func TestAHostSwitchedOffWhileAskedCopiesNothing(t *testing.T) {
	desk := newTransferDesk(t)
	results := desk.startTransfer(t.Context(), UploadFileName, desk.upload("/srv/c"))
	pending := receive(t, desk.asked)
	setAgentAllowed(t, desk.hosts, desk.hostID, false)
	_ = desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
	result := receive(t, results)
	if _, exists := desk.remote.Content("/srv/c"); exists || !result.IsError {
		t.Errorf("upload_file = %s, want it refused and nothing copied", received(t, result))
	}
	if entry := recorded(t, desk.journal)[0]; entry.Outcome != audit.OutcomeNotRun {
		t.Errorf("entry = %+v, want not run", entry)
	}
}

func TestATransferToolRunsOnlyWhatItsGatePrepared(t *testing.T) {
	if _, err := runPlanned(t.Context(), "c", UploadFileInput{}); err == nil {
		t.Error("runPlanned() succeeded without a plan")
	}
	other := plannedTransfer{input: UploadFileInput{RemotePath: "/srv/other"}}
	if _, err := runPlanned(context.WithValue(t.Context(), plannedKey{}, other), "c", UploadFileInput{}); err == nil {
		t.Error("runPlanned() succeeded with the plan of another call")
	}
}

func TestOnlyOneTransferOfASessionAtATime(t *testing.T) {
	desk := newTransferDesk(t)
	input := desk.upload("/srv/c")
	desk.startTransfer(t.Context(), UploadFileName, input)
	pending := receive(t, desk.asked)
	if text := received(t, call(t, desk.agent, UploadFileName, input)); !strings.Contains(text, "in progress") {
		t.Errorf("second upload_file = %s, want it refused", text)
	}
	_ = desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Denied})
}

func TestTheAuditKeepsOnlyASessionOfTheClient(t *testing.T) {
	desk := newTransferDesk(t)
	other := desk.connect(t)
	forged := desk.upload("/srv/c")
	forged.SessionID = "\u202e\x1b[2J\u2028forged"
	call(t, desk.agent, UploadFileName, forged)
	call(t, other, UploadFileName, desk.upload("/srv/c"))
	entries := recorded(t, desk.journal)
	ids := []session.ID{entries[0].SessionID, entries[1].SessionID}
	if !slices.Equal(ids, []session.ID{audit.InvalidSessionID, audit.InvalidSessionID}) {
		t.Errorf("recorded session IDs = %q, want both marked invalid", ids)
	}
}
