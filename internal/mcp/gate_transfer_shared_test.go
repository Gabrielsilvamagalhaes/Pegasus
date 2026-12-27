package mcp

import (
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer/transfertest"
)

func newSharedTransfers(inner *approvalDesk) *transferDesk {
	desk := &transferDesk{
		commandDesk: inner.commandDesk, journal: inner.journal,
		local:  transfertest.NewFakeFiles(map[string]string{"/home/u/a": "local content"}),
		remote: transfertest.NewFakeFiles(map[string]string{"/srv/b": "remote"}),
	}
	desk.remotes = &transfertest.FakeRemotes{Files: desk.remote}
	desk.gate = NewTransferGate(inner.sessions, desk.remotes, desk.local, inner.approvals).(*transferGate)
	desk.gate.limits.watch = time.Millisecond
	return desk
}

// bothWays are the calls that would create a file on either side.
func (d *transferDesk) bothWays() map[ToolName]any {
	return map[ToolName]any{
		UploadFileName:   d.upload("/srv/c"),
		DownloadFileName: DownloadFileInput{SessionID: d.id, RemotePath: "/srv/b", LocalPath: "/home/u/c"},
	}
}

func (d *transferDesk) expectNothingCopied(t *testing.T) {
	t.Helper()
	_, isOnHost := d.remote.Content("/srv/c")
	if _, isHere := d.local.Content("/home/u/c"); isHere || isOnHost {
		t.Errorf("copied to the host = %t, to this computer = %t, want nothing", isOnHost, isHere)
	}
}

// expectAttempts looks at which session every entry of the audit names.
func (d *sharingDesk) expectAttempts(t *testing.T, count int, id session.ID, isShared bool) {
	t.Helper()
	entries := recorded(t, d.journal)
	if len(entries) != count {
		t.Errorf("%d entries, want %d", len(entries), count)
	}
	for _, entry := range entries {
		if entry.SessionID != id || entry.Shared != isShared || (entry.HostName == "web-1") != isShared {
			t.Errorf("entry = %+v, want the session %q, shared: %t", entry, id, isShared)
		}
	}
}

func TestATransferInASharedTabIsAskedAboutAndRecordedAsShared(t *testing.T) {
	for _, tool := range []ToolName{UploadFileName, DownloadFileName} {
		desk := newSharingDesk(t, repeating).shared(t)
		desk.handBack(t)
		_, result := desk.transfers.decide(t, tool, desk.transfers.bothWays()[tool], approval.Approved)
		if answer := answered[TransferOutput](t, result); answer.Status != StatusCompleted {
			t.Errorf("%s = %+v, want it completed", tool, answer)
		}
		desk.expectAttempts(t, 1, desk.id, true)
		if entry := recorded(t, desk.journal)[0]; !entry.IsTransfer || entry.Outcome != audit.OutcomeCompleted {
			t.Errorf("entry = %+v, want a completed transfer", entry)
		}
	}
}

func TestATransferInASharedTabWaitsForTheHandOverAndAsksNobody(t *testing.T) {
	desk := newSharingDesk(t, repeating).shared(t)
	for tool, input := range desk.transfers.bothWays() {
		if answer := answered[TransferOutput](t, call(t, desk.agent, tool, input)); answer.Status != StatusUserInControl {
			t.Errorf("%s = %+v, want the user in control", tool, answer)
		}
	}
	desk.run(t, "ls")
	if len(desk.asked) != 0 {
		t.Errorf("the user was asked %d times, want never", len(desk.asked))
	}
	desk.transfers.expectNothingCopied(t)
	desk.expectAttempts(t, 3, desk.id, true)
}

// The audit keeps an ID only while it names a session of the client (issue #24).
func TestATabIsNoSessionOfAClientThatTheUserDoesNotShareItWith(t *testing.T) {
	for name, lose := range map[string]func(*testing.T, *sharingDesk){
		"never shared":   func(*testing.T, *sharingDesk) {},
		"not any more":   func(t *testing.T, desk *sharingDesk) { desk.shared(t).handBack(t); desk.stopSharing(t) },
		"with another":   func(t *testing.T, desk *sharingDesk) { desk.shared(t).handBack(t); desk.agent = desk.connect(t) },
		"the tab closed": func(t *testing.T, desk *sharingDesk) { desk.shared(t); _ = desk.registry.Sessions().Close(desk.id) },
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSharingDesk(t, repeating)
			lose(t, desk)
			for tool, input := range desk.transfers.bothWays() {
				expectRefusal(t, call(t, desk.agent, tool, input), unknownSessionText)
			}
			expectRefusal(t, call(t, desk.agent, RunCommandName, RunCommandInput{SessionID: desk.id, Command: "ls"}), unknownSessionText)
			if len(desk.asked) != 0 {
				t.Errorf("the user was asked %d times, want never", len(desk.asked))
			}
			desk.transfers.expectNothingCopied(t)
			desk.expectAttempts(t, 3, audit.InvalidSessionID, false)
		})
	}
}

func TestStoppingToShareWithdrawsTheRequestOfItsTransfer(t *testing.T) {
	desk := newSharingDesk(t, repeating).shared(t)
	desk.handBack(t)
	for tool, input := range desk.transfers.bothWays() {
		results := desk.transfers.startTransfer(t.Context(), tool, input)
		asked := receive(t, desk.asked)
		desk.stopSharing(t)
		expectRefusal(t, receive(t, results), unknownSessionText)
		if settled := receive(t, desk.settled); settled != asked.ID || len(desk.approvals.Pending()) != 0 {
			t.Errorf("settled %q with %d pending, want the request withdrawn", settled, len(desk.approvals.Pending()))
		}
		desk.shared(t).handBack(t)
	}
	desk.transfers.expectNothingCopied(t)
	desk.expectAttempts(t, 2, desk.id, true)
	for _, entry := range recorded(t, desk.journal) {
		expectEntry(t, entry, Undecided, audit.OutcomeNotRun, -1)
	}
}

func TestStoppingToShareStopsACopy(t *testing.T) {
	cases := map[string]struct {
		act    func(t *testing.T, desk *sharingDesk)
		reason string
	}{
		"stopped":               {func(t *testing.T, desk *sharingDesk) { desk.stopSharing(t) }, "the user stopped sharing it"},
		"stopped, shared again": {func(t *testing.T, desk *sharingDesk) { desk.stopSharing(t); desk.shared(t).handBack(t) }, ""},
	}
	for name, tc := range cases {
		for tool, bytes := range map[ToolName]string{UploadFileName: "13 of 13", DownloadFileName: "6 of 6"} {
			t.Run(name+" "+string(tool), func(t *testing.T) {
				desk := newSharingDesk(t, repeating).shared(t)
				desk.handBack(t)
				desk.transfers.duringCopy(func() { tc.act(t, desk) })
				_, result := desk.transfers.decide(t, tool, desk.transfers.bothWays()[tool], approval.Approved)
				desk.transfers.expectCutShort(t, received(t, result), tc.reason, bytes)
				desk.expectAttempts(t, 1, desk.id, true)
			})
		}
	}
}
