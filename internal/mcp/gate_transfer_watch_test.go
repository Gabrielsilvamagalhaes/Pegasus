package mcp

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// duringCopy has act run once the whole source was read and before the copy is
// done, which then waits until the gate stops it.
func (d *transferDesk) duringCopy(act func()) {
	hold := func(number int) {
		if number == 2 {
			act()
			<-d.remotes.Ended()
		}
	}
	d.local.OnRead, d.remote.OnRead = hold, hold
}

// expectCutShort looks at what the agent and the user learn about a copy that
// was stopped after the 13 bytes of the local file, or the 6 of the remote one.
func (d *transferDesk) expectCutShort(t *testing.T, text, reason, bytes string) {
	t.Helper()
	if strings.Contains(text, notTransferred) || !strings.Contains(text, reason) || !strings.Contains(text, bytes+" bytes had left the source") {
		t.Errorf("the agent reads %q, want %q and %s bytes", text, reason, bytes)
	}
	entry := recorded(t, d.journal)[0]
	if entry.Outcome != audit.OutcomeUnknown || !strings.Contains(entry.Command, "left the source: "+bytes+" bytes") {
		t.Errorf("entry = %q %q, want it unknown and %s bytes", entry.Outcome, entry.Command, bytes)
	}
	if _, exists := d.remote.Content("/srv/c"); exists {
		t.Error("the file was put in place on the host")
	}
	if _, exists := d.local.Content("/home/u/c"); exists {
		t.Error("the file was put in place on this computer")
	}
}

func TestACopyStopsWhenTheUserTakesTheSessionAway(t *testing.T) {
	cases := map[string]struct {
		act    func(t *testing.T, desk *transferDesk)
		reason string
	}{
		"host switched off": {
			act:    func(t *testing.T, desk *transferDesk) { setAgentAllowed(t, desk.hosts, desk.hostID, false) },
			reason: "switched off for agents",
		},
		"takeover": {
			act:    func(t *testing.T, desk *transferDesk) { desk.press(t, "x") },
			reason: "the user took control",
		},
		"takeover and hand-back": {
			act:    func(t *testing.T, desk *transferDesk) { desk.press(t, "x"); desk.handBack(t) },
			reason: "the user took control",
		},
		"session closed": {
			act:    func(_ *testing.T, desk *transferDesk) { _ = desk.registry.Sessions().Close(desk.id) },
			reason: "the session ended",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			desk := newTransferDesk(t)
			desk.duringCopy(func() { tc.act(t, desk) })
			_, result := desk.decide(t, UploadFileName, desk.upload("/srv/c"), approval.Approved)
			desk.expectCutShort(t, received(t, result), tc.reason, "13 of 13")
		})
		t.Run(name+" during a download", func(t *testing.T) {
			desk := newTransferDesk(t)
			desk.duringCopy(func() { tc.act(t, desk) })
			input := DownloadFileInput{SessionID: desk.id, RemotePath: "/srv/b", LocalPath: "/home/u/c"}
			_, result := desk.decide(t, DownloadFileName, input, approval.Approved)
			desk.expectCutShort(t, received(t, result), tc.reason, "6 of 6")
		})
	}
}

// The end of the session is known at once, without a look at the switch.
func TestTheEndOfTheSessionStopsACopyBetweenTwoLooks(t *testing.T) {
	desk := newTransferDesk(t)
	desk.gate.limits.watch = time.Hour
	desk.duringCopy(func() { _ = desk.registry.Sessions().Close(desk.id) })
	_, result := desk.decide(t, UploadFileName, desk.upload("/srv/c"), approval.Approved)
	desk.expectCutShort(t, received(t, result), "the session ended", "13 of 13")
}

func TestACopyThatTakesTooLongIsStopped(t *testing.T) {
	desk := newTransferDesk(t)
	desk.gate.limits.copy = 20 * time.Millisecond
	desk.duringCopy(func() {})
	_, result := desk.decide(t, UploadFileName, desk.upload("/srv/c"), approval.Approved)
	if text := received(t, result); !strings.Contains(text, "longer than Pegasus allows") {
		t.Errorf("upload_file = %q, want the time limit", text)
	}
}

func TestAServerThatNeverAnswersIsGivenUp(t *testing.T) {
	desk := newTransferDesk(t)
	desk.gate.limits.open, desk.remotes.Stuck = 20*time.Millisecond, true
	text := received(t, call(t, desk.agent, UploadFileName, desk.upload("/srv/c")))
	if !strings.Contains(text, notTransferred) || !strings.Contains(text, "longer than Pegasus allows") || len(desk.asked) != 0 {
		t.Errorf("upload_file = %q, want the time limit and nobody asked", text)
	}
	if entry := recorded(t, desk.journal)[0]; entry.Outcome != audit.OutcomeNotRun {
		t.Errorf("entry = %+v, want not run", entry)
	}
}

func TestTheTimeToOpenDoesNotRunWhileTheUserIsAsked(t *testing.T) {
	desk := newTransferDesk(t)
	desk.gate.limits.open = 200 * time.Millisecond
	results := desk.startTransfer(t.Context(), UploadFileName, desk.upload("/srv/c"))
	pending := receive(t, desk.asked)
	time.Sleep(2 * desk.gate.limits.open)
	_ = desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
	if answer := answered[TransferOutput](t, receive(t, results)); answer.Status != StatusCompleted {
		t.Errorf("upload_file = %+v, want it completed", answer)
	}
}

func TestThePanicButtonStopsACopyAndTheAuditSaysHowFarItGot(t *testing.T) {
	gate, _ := newPanicGate(t, &FakeBlockStore{})
	desk := newTransferDesk(t, gate)
	desk.duringCopy(func() { block(t, gate) })
	_, result := desk.decide(t, UploadFileName, desk.upload("/srv/c"), approval.Approved)
	expectRefusal(t, result, AgentBlockedText)
	gate.Close() // waits for the copy, which the agent did not
	entry := recorded(t, desk.journal)[0]
	if entry.Outcome != audit.OutcomeUnknown || !strings.Contains(entry.Command, "left the source: 13 of 13 bytes") {
		t.Errorf("entry = %+v, want it unknown and 13 bytes", entry)
	}
	if _, exists := desk.remote.Content("/srv/c"); exists {
		t.Error("the file was put in place")
	}
}

func TestACancelledCallStopsItsCopy(t *testing.T) {
	desk := newTransferDesk(t)
	ctx, cancel := context.WithCancel(t.Context())
	desk.duringCopy(cancel)
	results := desk.startTransfer(ctx, UploadFileName, desk.upload("/srv/c"))
	pending := receive(t, desk.asked)
	_ = desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
	receive(t, results)
	for limit := time.Now().Add(10 * time.Second); recorded(t, desk.journal)[0].Outcome == audit.OutcomePending; {
		if time.Now().After(limit) {
			t.Fatal("the entry stays without a result")
		}
		time.Sleep(time.Millisecond)
	}
	entry := recorded(t, desk.journal)[0]
	if entry.Outcome != audit.OutcomeUnknown || !strings.Contains(entry.Command, "left the source: 13 of 13 bytes") {
		t.Errorf("entry = %+v, want it unknown and 13 bytes", entry)
	}
}

func TestAUserInControlIsNotAskedAboutATransfer(t *testing.T) {
	desk := newTransferDesk(t)
	desk.press(t, "x")
	answer := answered[TransferOutput](t, call(t, desk.agent, UploadFileName, desk.upload("/srv/c")))
	if answer.Status != StatusUserInControl || len(desk.asked) != 0 {
		t.Errorf("upload_file = %+v, want the user in control and nobody asked", answer)
	}
}

func TestATerminalThatChangedHandsWhileAskedCopiesNothing(t *testing.T) {
	cases := map[CommandStatus]func(t *testing.T, desk *transferDesk){
		StatusUserInControl: func(t *testing.T, desk *transferDesk) { desk.press(t, "x") },
		StatusHandedBack:    func(t *testing.T, desk *transferDesk) { desk.press(t, "x"); desk.handBack(t) },
	}
	for want, act := range cases {
		desk := newTransferDesk(t)
		results := desk.startTransfer(t.Context(), UploadFileName, desk.upload("/srv/c"))
		pending := receive(t, desk.asked)
		act(t, desk)
		_ = desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
		answer := answered[TransferOutput](t, receive(t, results))
		if _, exists := desk.remote.Content("/srv/c"); answer.Status != want || exists {
			t.Errorf("upload_file = %+v, copied = %t; want %q and nothing", answer, exists, want)
		}
	}
}

func TestTheLogHoldsOnlyThePathsTheAgentSent(t *testing.T) {
	logged := &FakeLogFile{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	desk := newTransferDesk(t)
	desk.local.SourceErr = errors.New("open /secret/real: no")
	call(t, desk.agent, UploadFileName, desk.upload("/srv/c"))
	desk.local.SourceErr, desk.local.VerifyErr = nil, errors.Join(transfer.ErrChanged, errors.New("/secret/real"))
	desk.decide(t, UploadFileName, desk.upload("/srv/c"), approval.Approved)
	for _, want := range []string{"agent_transfer_refused", "agent_transfer_failed", "/home/u/a", "/srv/c", string(desk.id)} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("the log lacks %q", want)
		}
	}
	if strings.Contains(logged.String(), "/secret/real") {
		t.Error("the log names where a path leads")
	}
}
