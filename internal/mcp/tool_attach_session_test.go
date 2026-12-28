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
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// sharingDesk is the application with every gate, on a host where the policy asks
// about nothing, and a tab of the user on it. The agent has no session.
type sharingDesk struct {
	*approvalDesk
	observer *FakeClientObserver
	opener   *session.HostSessions
	// transfers is this same desk, with files on both sides.
	transfers *transferDesk
}

// newSharingDesk calls prepare before anything connects to the server.
func newSharingDesk(t *testing.T, run sessiontest.FakeCommand, prepare ...func(*commandDesk)) *sharingDesk {
	t.Helper()
	inner := newCommandDesk(t, run)
	for _, change := range prepare {
		change(inner)
	}
	desk := &sharingDesk{observer: newFakeClientObserver(), approvalDesk: &approvalDesk{
		commandDesk: inner, allowlists: &FakeAllowlists{Repository: inner.hosts}, journal: openAuditJournal(t),
		panic: NewPanicGate(t.Context(), &FakeBlockStore{}, inner.approvals),
	}}
	t.Cleanup(desk.panic.Close)
	desk.approvals.FollowControl(desk.sessions)
	desk.transfers = newSharedTransfers(desk.approvalDesk)
	desk.runningServer = serve(t, desk.setup())
	desk.agent = desk.connect(t)
	saved := saveHost(t, desk.hosts, "web-1")
	setAgentAllowed(t, desk.hosts, saved.ID, true)
	desk.hostID = saved.ID
	if err := desk.hosts.SetAgentPolicy(t.Context(), saved.ID, policy.Policy{Level: policy.Automatic}); err != nil {
		t.Fatal(err)
	}
	sources := session.NewHostPasswords(FakeSavedVault{}, nil)
	desk.opener = session.NewHostSessions(desk.hosts, desk.registry, sources).WithShellIntegration(desk.hosts)
	desk.id = desk.openTab(t)
	return desk
}

func (d *sharingDesk) setup() Setup {
	return Setup{
		Tools: []Tool{
			NewListHostsTool(d.hosts), NewOpenSessionTool(d.sessions), NewCloseSessionTool(d.sessions), NewRunCommandTool(d.sessions),
			NewRunCommandOutputTool(d.sessions), NewListSessionsTool(d.sessions), NewReadScreenTool(d.sessions),
			NewAttachSessionTool(d.sessions, d.approvals), NewUploadFileTool(), NewDownloadFileTool(), NewSendInputTool(d.sessions),
		},
		Gates: []Gate{
			NewAuditGate(d.journal, d.registry, d.sessions), d.panic, NewControlGate(d.sessions),
			NewPolicyGate(d.sessions, d.registry, d.hosts), NewSudoGate(d.sessions, d.registry, d.approvals), d.transfers.gate,
			NewInputGate(d.sessions, d.registry, d.approvals), NewApprovalGate(d.sessions, d.approvals),
		},
		Observers: []ClientObserver{NewSessionReleaser(d.sessions), d.observer},
	}
}

func (d *sharingDesk) openTab(t *testing.T) session.ID {
	t.Helper()
	id, err := d.opener.Open(t.Context(), d.hostID, session.OpenerUser, ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	for limit := time.Now().Add(10 * time.Second); d.sessions.CheckShare(t.Context(), id) != nil; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("CheckShare() error = %v", d.sessions.CheckShare(t.Context(), id))
		}
	}
	return id
}

// attach leaves a call of attach_session in progress.
func (d *sharingDesk) attach(ctx context.Context) <-chan *mcpsdk.CallToolResult {
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(ctx, &mcpsdk.CallToolParams{
			Name: string(AttachSessionName), Arguments: AttachSessionInput{HostID: d.hostID},
		})
		results <- result
	}()
	return results
}

// client is the agent, as the user chooses it.
func (d *sharingDesk) client(t *testing.T) session.OwnerID {
	t.Helper()
	clients := d.Clients()
	if len(clients) == 0 {
		t.Fatal("no agent is connected")
	}
	return session.OwnerID(clients[0].ID)
}

func (d *sharingDesk) shared(t *testing.T) *sharingDesk {
	t.Helper()
	if err := d.sessions.Share(t.Context(), d.client(t), d.id); err != nil {
		t.Fatalf("Share() error = %v", err)
	}
	return d
}

func (d *sharingDesk) stopSharing(t *testing.T) {
	t.Helper()
	if err := d.sessions.StopSharing(d.id); err != nil {
		t.Fatalf("StopSharing() error = %v", err)
	}
}

// expectNoSession also checks that no tool finds the tab by its ID.
func (d *sharingDesk) expectNoSession(t *testing.T) {
	t.Helper()
	if listed := answered[ListSessionsOutput](t, call(t, d.agent, ListSessionsName, ListSessionsInput{})); len(listed.Sessions) != 0 {
		t.Errorf("list_sessions = %+v, want nothing", listed.Sessions)
	}
	for tool, input := range map[ToolName]any{
		RunCommandOutputName: ReadCommandInput{SessionID: d.id}, ReadScreenName: ReadScreenInput{SessionID: d.id},
		CloseSessionName: CloseSessionInput{SessionID: d.id}, RunCommandName: RunCommandInput{SessionID: d.id, Command: "ls"},
	} {
		expectRefusal(t, call(t, d.agent, tool, input), unknownSessionText)
	}
	if live := d.registry.List(); len(live) == 0 || live[0].Shared {
		t.Errorf("registered %+v, want the tab of the user to go on, not shared", live)
	}
}

func TestAttachSessionAsksWhateverThePolicyAndStartsWithTheUser(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	desk.expectNoSession(t)
	desk.ssh.Shell(0).Print("token=before\r\n")
	desk.awaitShown(t, "token=before")
	results := desk.attach(t.Context())
	asked := receive(t, desk.asked)
	want := approval.Request{Kind: approval.AttachKind, SessionID: desk.id, HostID: desk.hostID, Text: "web-1"}
	if asked.Request != want || !errors.Is(asked.NoAlways, approval.ErrAskedEveryTime) {
		t.Errorf("the user was asked %+v, want %+v and nothing for good", asked, want)
	}
	if err := desk.approvals.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, approval.ErrAskedEveryTime) {
		t.Errorf("AnswerAlways() error = %v, want ErrAskedEveryTime", err)
	}
	desk.expectNoSession(t)
	if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved, Tab: desk.id}); err != nil {
		t.Fatal(err)
	}
	got := answered[AttachSessionOutput](t, receive(t, results))
	if got != (AttachSessionOutput{Status: StatusAttached, SessionID: desk.id, Notice: attachedNotice}) {
		t.Errorf("attach_session = %+v, want the tab", got)
	}
	listed := answered[ListSessionsOutput](t, call(t, desk.agent, ListSessionsName, ListSessionsInput{}))
	if want := (ListedSession{SessionID: desk.id, HostID: desk.hostID, HostName: "web-1", Control: session.ControllerUser, Shared: true}); !slices.Equal(listed.Sessions, []ListedSession{want}) {
		t.Errorf("list_sessions = %+v, want %+v", listed.Sessions, want)
	}
	expectUserInControl(t, desk.run(t, "ls"), "", userInControlNotice)
	screen := answered[ReadScreenOutput](t, call(t, desk.agent, ReadScreenName, ReadScreenInput{SessionID: desk.id}))
	if screen.Status != StatusUserInControl || screen.Screen != "" {
		t.Errorf("read_screen = %+v, want nothing before the hand-over", screen)
	}
	desk.expectNothingTyped(t)
}

func TestASharedTabRunsCommandsOnceItIsHandedOverAndTheAuditSaysSo(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	desk.ssh.Shell(0).Print("token=before\r\n")
	desk.awaitShown(t, "token=before")
	desk.shared(t)
	desk.handBack(t)
	output := desk.run(t, "ls")
	if output.Status != StatusCompleted || output.Output != "ran ls" || strings.Contains(output.Screen, "before") {
		t.Errorf("run_command = %+v, want it completed and nothing from before", output)
	}
	screen := answered[ReadScreenOutput](t, call(t, desk.agent, ReadScreenName, ReadScreenInput{SessionID: desk.id}))
	if !strings.Contains(screen.Screen, "ran ls") || strings.Contains(screen.Screen, "before") {
		t.Errorf("read_screen = %+v, want nothing from before", screen)
	}
	desk.id = answered[OpenSessionOutput](t, call(t, desk.agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID})).SessionID
	desk.run(t, "pwd")
	entries := recorded(t, desk.journal)
	expectEntry(t, entries[0], AllowedByPolicy, audit.OutcomeCompleted, 7)
	if !entries[0].Shared || entries[0].HostName != "web-1" || entries[1].Shared {
		t.Errorf("entries = %+v, want only the first in a shared tab", entries)
	}
}

// The question is shown in the tab opened last, and the approval names the one shared.
func TestTheTabThatTheUserApprovedIsTheOneShared(t *testing.T) {
	for name, tc := range map[string]struct {
		choose func(older, newer session.ID) session.ID
		want   string
	}{
		"not the one with the question": {func(older, _ session.ID) session.ID { return older }, ""},
		"the one with the question":     {func(_, newer session.ID) session.ID { return newer }, ""},
		"none":                          {func(session.ID, session.ID) session.ID { return "" }, attachEndedText},
		"one that was not offered":      {func(session.ID, session.ID) session.ID { return "made up" }, attachEndedText},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSharingDesk(t, repeating)
			older, newer := desk.id, desk.openTab(t)
			results := desk.attach(t.Context())
			asked := receive(t, desk.asked)
			chosen := tc.choose(older, newer)
			desk.decide(t, asked.ID, approval.Decision{Verdict: approval.Approved, Tab: chosen})
			result := receive(t, results)
			if tc.want != "" {
				expectRefusal(t, result, tc.want)
			} else if got := answered[AttachSessionOutput](t, result); got.SessionID != chosen {
				t.Errorf("attach_session = %+v, want %q", got, chosen)
			}
			for _, live := range desk.registry.List() {
				if live.Shared != (live.SessionID == chosen) {
					t.Errorf("registered %+v, want only %q shared", live, chosen)
				}
			}
			if asked.SessionID != newer {
				t.Errorf("asked in %q, want the newest tab", asked.SessionID)
			}
		})
	}
}

func TestAttachSessionReturnsTheRefusal(t *testing.T) {
	for name, tc := range map[string]struct {
		answer func(*testing.T, *sharingDesk, approval.ID)
		want   AttachSessionOutput
		// again is what the next call finds, or empty when the user is asked again.
		again string
	}{
		"denied": {
			func(t *testing.T, desk *sharingDesk, id approval.ID) {
				desk.decide(t, id, approval.Decision{Verdict: approval.Denied})
			},
			AttachSessionOutput{Status: StatusDenied, Notice: attachDeniedNotice}, "a moment ago",
		},
		"denied with a message": {
			func(t *testing.T, desk *sharingDesk, id approval.ID) {
				desk.decide(t, id, approval.Decision{Verdict: approval.Denied, Message: "use db-1"})
			},
			AttachSessionOutput{Status: StatusDenied, Notice: attachDeniedNotice, UserMessage: "use db-1"}, "",
		},
		"not answered": {
			func(_ *testing.T, desk *sharingDesk, _ approval.ID) { desk.alarm <- time.Time{} },
			AttachSessionOutput{Status: StatusApprovalTimedOut, Notice: attachTimedOutNotice}, "a moment ago",
		},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSharingDesk(t, repeating)
			results := desk.attach(t.Context())
			tc.answer(t, desk, receive(t, desk.asked).ID)
			if got := answered[AttachSessionOutput](t, receive(t, results)); got != tc.want {
				t.Errorf("attach_session = %+v, want %+v", got, tc.want)
			}
			desk.expectNoSession(t)
			// Also when the question would be shown in a newer tab.
			desk.openTab(t)
			results = desk.attach(t.Context())
			if tc.again == "" {
				receive(t, desk.asked)
				return
			}
			expectLimit(t, receive(t, results), tc.again)
		})
	}
}

func (d *sharingDesk) decide(t *testing.T, id approval.ID, decision approval.Decision) {
	t.Helper()
	if err := d.approvals.Answer(id, decision); err != nil {
		t.Errorf("Answer() error = %v", err)
	}
}

func TestAttachSessionAsksNobodyWhereNothingCanBeShared(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	refuses := func(want string) {
		t.Helper()
		expectRefusal(t, receive(t, desk.attach(t.Context())), want)
	}
	setAgentAllowed(t, desk.hosts, desk.hostID, false)
	refuses(hostNotEnabledText)
	setAgentAllowed(t, desk.hosts, desk.hostID, true)
	mine := desk.hostID
	desk.hostID = "no-such-host"
	refuses(hostNotEnabledText)
	desk.hostID = mine
	desk.shared(t)
	refuses(noTabToShareText)
	desk.stopSharing(t)
	if err := desk.registry.Sessions().Close(desk.id); err != nil {
		t.Fatal(err)
	}
	refuses(noTabToShareText)
	if len(desk.asked) != 0 {
		t.Errorf("the user was asked %d times, want never", len(desk.asked))
	}
}

func TestOneRequestForATabWaitsAtATime(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	first := desk.attach(t.Context())
	asked := receive(t, desk.asked)
	other := *desk
	other.agent = desk.connect(t)
	for _, agent := range []*sharingDesk{desk, &other} {
		expectRefusal(t, receive(t, agent.attach(t.Context())), attachPendingText)
	}
	desk.decide(t, asked.ID, approval.Decision{Verdict: approval.Approved, Tab: desk.id})
	answered[AttachSessionOutput](t, receive(t, first))
	other.expectNoSessionOf(t)
}

// expectNoSessionOf is for a client while another one has the tab.
func (d *sharingDesk) expectNoSessionOf(t *testing.T) {
	t.Helper()
	listed := answered[ListSessionsOutput](t, call(t, d.agent, ListSessionsName, ListSessionsInput{}))
	if len(listed.Sessions) != 0 {
		t.Errorf("list_sessions of another client = %+v, want nothing", listed.Sessions)
	}
	expectRefusal(t, call(t, d.agent, CloseSessionName, CloseSessionInput{SessionID: d.id}), unknownSessionText)
}

// Or an agent could show the question over and over by dropping its calls.
func TestADroppedRequestForATabCountsAsRefused(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	ctx, cancel := context.WithCancel(t.Context())
	results := desk.attach(ctx)
	receive(t, desk.asked)
	cancel()
	receive(t, results)
	receive(t, desk.settled)
	desk.openTab(t) // the next question would be shown there
	for limit := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		text := received(t, receive(t, desk.attach(t.Context())))
		if strings.Contains(text, "a moment ago") {
			return
		}
		// The offer ends right after its request.
		if !strings.Contains(text, attachPendingText) || time.Now().After(limit) {
			t.Fatalf("attach_session = %q, want it refused for a while", text)
		}
	}
}

func TestARequestForATabEndsWithTheCallTheTabAndThePanicButton(t *testing.T) {
	for name, tc := range map[string]struct {
		end  func(*testing.T, *sharingDesk, context.CancelFunc)
		want string
	}{
		"the agent gives up": {func(_ *testing.T, _ *sharingDesk, cancel context.CancelFunc) { cancel() }, ""},
		"the tab is closed": {func(t *testing.T, desk *sharingDesk, _ context.CancelFunc) {
			if err := desk.registry.Sessions().Close(desk.id); err != nil {
				t.Error(err)
			}
		}, attachEndedText},
		"panic": {func(t *testing.T, desk *sharingDesk, _ context.CancelFunc) {
			if err := desk.panic.Block(t.Context()); err != nil {
				t.Error(err)
			}
		}, AgentBlockedText},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSharingDesk(t, repeating)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			results := desk.attach(ctx)
			asked := receive(t, desk.asked)
			tc.end(t, desk, cancel)
			if result := receive(t, results); tc.want != "" {
				expectRefusal(t, result, tc.want)
			}
			receive(t, desk.settled)
			if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved, Tab: desk.id}); !errors.Is(err, approval.ErrNotPending) {
				t.Errorf("Answer() error = %v, want ErrNotPending", err)
			}
			if slices.ContainsFunc(desk.registry.List(), func(live session.Entry) bool { return live.Shared }) {
				t.Error("a tab is shared, want none")
			}
		})
	}
}

// The user answers by sharing the tab from the tab itself.
func TestSharingTheTabMeanwhileAnswersTheRequest(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	results := desk.attach(t.Context())
	receive(t, desk.asked)
	desk.shared(t)
	if got := answered[AttachSessionOutput](t, receive(t, results)); got.Status != StatusAttached || got.SessionID != desk.id {
		t.Errorf("attach_session = %+v, want the tab", got)
	}
	desk.stopSharing(t)
	results = desk.attach(t.Context())
	receive(t, desk.asked)
	desk.connect(t)
	if err := desk.sessions.Share(t.Context(), session.OwnerID(desk.Clients()[1].ID), desk.id); err != nil {
		t.Fatal(err)
	}
	expectRefusal(t, receive(t, results), attachEndedText)
	desk.expectNoSessionOf(t)
}

func TestStoppingToShareWithdrawsTheRequestOfItsCommand(t *testing.T) {
	desk := newSharingDesk(t, repeating).shared(t)
	if err := desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.ApproveAll}); err != nil {
		t.Fatal(err)
	}
	desk.handBack(t)
	results := desk.start(t.Context(), "rm x")
	asked := receive(t, desk.asked)
	desk.stopSharing(t)
	expectRefusal(t, receive(t, results), sessionLostText)
	if settled := receive(t, desk.settled); settled != asked.ID || len(desk.approvals.Pending()) != 0 {
		t.Errorf("settled %q with %d pending, want the request withdrawn", settled, len(desk.approvals.Pending()))
	}
	desk.expectNothingTyped(t)
	desk.expectNoSession(t)
	expectEntry(t, recorded(t, desk.journal)[0], Undecided, audit.OutcomeNotRun, -1)
}

func TestStoppingToShareDuringACommandTellsTheAgentAndTheAudit(t *testing.T) {
	finish := make(chan struct{})
	desk := newSharingDesk(t, func(_ string, print func(string)) int {
		print("so far\r\n")
		<-finish
		return 5
	})
	desk.registry.Sessions().WithCommandLimits(session.CommandLimits{})
	desk.id = desk.openTab(t) // with those limits
	desk.shared(t).handBack(t)
	results := desk.start(t.Context(), "make")
	desk.awaitShown(t, "so far")
	desk.stopSharing(t)
	expectRefusal(t, receive(t, results), commandTakenAwayText)
	expectEntry(t, recorded(t, desk.journal)[0], AllowedByPolicy, audit.OutcomeRunning, -1)
	close(finish)
	for limit := time.Now().Add(10 * time.Second); recorded(t, desk.journal)[0].Outcome != audit.OutcomeCompleted; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatal("the audit never heard how the command ended")
		}
	}
	if entry := recorded(t, desk.journal)[0]; !entry.Shared || *entry.ExitCode != 5 {
		t.Errorf("entry = %+v, want the exit code in a shared tab", entry)
	}
}

func TestTheOtherWaysToLoseASharedTabKeepItOpenForTheUser(t *testing.T) {
	for name, lose := range map[string]func(*testing.T, *sharingDesk){
		"close_session": func(t *testing.T, desk *sharingDesk) {
			got := answered[CloseSessionOutput](t, call(t, desk.agent, CloseSessionName, CloseSessionInput{SessionID: desk.id}))
			if got != (CloseSessionOutput{Notice: sharedTabStaysNotice}) {
				t.Errorf("close_session = %+v, want the tab left open", got)
			}
		},
		"the switch of the host": func(t *testing.T, desk *sharingDesk) {
			setAgentAllowed(t, desk.hosts, desk.hostID, false)
			expectRefusal(t, call(t, desk.agent, RunCommandName, RunCommandInput{SessionID: desk.id, Command: "ls"}), unknownSessionText)
			desk.sessions.StopSharingHost(desk.hostID)
			setAgentAllowed(t, desk.hosts, desk.hostID, true)
		},
		"another connection": func(t *testing.T, desk *sharingDesk) {
			receive(t, desk.observer.Connected)
			_ = desk.agent.Close()
			receive(t, desk.observer.Disconnected)
			desk.agent = desk.connect(t)
		},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSharingDesk(t, repeating).shared(t)
			lose(t, desk)
			desk.expectNoSession(t)
			desk.expectNothingTyped(t)
			desk.press(t, "mine")
			if typed := desk.ssh.Shell(0).Typed(); !strings.HasSuffix(typed, "mine") {
				t.Errorf("typed %q, want the user to go on", typed)
			}
		})
	}
}
