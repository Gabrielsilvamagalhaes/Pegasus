package mcp

import (
	"slices"
	"strings"
	"testing"
	"time"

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
			NewUploadFileTool(), NewDownloadFileTool(), NewEditFileTool(), NewSendInputTool(d.sessions),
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

// openTabOfUser is an agent that opens a session on the host of the tab.
func (d *sharingDesk) openTabOfUser(t *testing.T, notice string) {
	t.Helper()
	got := answered[OpenSessionOutput](t, call(t, d.agent, OpenSessionName, OpenSessionInput{HostID: d.hostID}))
	if want := (OpenSessionOutput{SessionID: d.id, Shared: true, Notice: notice}); got != want {
		t.Fatalf("open_session = %+v, want %+v", got, want)
	}
}

func TestOpenSessionGivesTheTabThatTheUserHasOpen(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	desk.expectNoSession(t)
	desk.ssh.Shell(0).Print("token=before\r\n")
	desk.awaitShown(t, "token=before")
	desk.openTabOfUser(t, userTabNotice)
	listed := answered[ListSessionsOutput](t, call(t, desk.agent, ListSessionsName, ListSessionsInput{}))
	if want := (ListedSession{SessionID: desk.id, HostID: desk.hostID, HostName: "web-1", Control: session.ControllerAgent, Shared: true}); !slices.Equal(listed.Sessions, []ListedSession{want}) {
		t.Errorf("list_sessions = %+v, want %+v", listed.Sessions, want)
	}
	if output := desk.run(t, "ls"); output.Status != StatusCompleted || strings.Contains(output.Screen, "before") {
		t.Errorf("run_command = %+v, want it completed and nothing from before", output)
	}
	if len(desk.asked) != 0 {
		t.Error("the user was asked, want none of that under this policy")
	}
}

func TestAPrivateTabIsNotGivenAndTheAgentIsNotTold(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	if err := desk.sessions.SetTabPrivate(desk.id, true); err != nil {
		t.Fatal(err)
	}
	got := answered[OpenSessionOutput](t, call(t, desk.agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID}))
	if got.SessionID == desk.id || got.Shared || got.Notice != "" {
		t.Errorf("open_session = %+v, want a session of its own and no word about the tab", got)
	}
}

// While the user has the terminal no policy lets a command run: their approval does,
// and gives the terminal back for it.
func TestAnApprovalLetsTheAgentBackIn(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	desk.press(t, "mine")
	desk.openTabOfUser(t, userTabNotice+userTabBusyNotice)
	results := desk.start(t.Context(), "ls")
	asked := receive(t, desk.asked)
	if !asked.ReturnsTerminal || asked.Text != "ls" {
		t.Errorf("asked %+v, want the command, and that it returns the terminal", asked)
	}
	desk.press(t, "\x03") // the request stays while they type
	for limit := time.Now().Add(10 * time.Second); desk.sessions.Controls()[0].Blocked != session.NotBlocked; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("Controls() = %+v, want a clean prompt", desk.sessions.Controls())
		}
	}
	desk.decide(t, asked.ID, approval.Decision{Verdict: approval.Approved})
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusCompleted || output.Output != "ran ls" {
		t.Errorf("run_command = %+v, want it completed", output)
	}
	if got := desk.controller(t); got != session.ControllerAgent {
		t.Errorf("%s is in control, want the agent", got)
	}
	expectEntry(t, recorded(t, desk.journal)[0], ApprovedByUser, audit.OutcomeCompleted, 7)
}

// The answer is kept while a line of the user is in the way, and nothing is typed there.
func TestAnApprovalOverALineOfTheUserCountsOnceTheyLeaveIt(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	desk.openTabOfUser(t, userTabNotice)
	desk.press(t, "mine")
	results := desk.start(t.Context(), "ls")
	desk.decide(t, receive(t, desk.asked).ID, approval.Decision{Verdict: approval.Approved})
	desk.expectNothingTyped(t)
	if pending := desk.approvals.Pending(); len(pending) != 1 || !pending[0].IsApproved {
		t.Fatalf("pending %+v, want the approved request", pending)
	}
	desk.press(t, "\x03")
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusCompleted || output.Output != "ran ls" {
		t.Errorf("run_command = %+v, want it completed", output)
	}
}

// automaticDesk is the sharing desk with the gates as the application has them in auto mode.
func automaticDesk(t *testing.T) *sharingDesk {
	t.Helper()
	desk := newSharingDesk(t, repeating)
	setup := desk.setup()
	approver := NewAutoModeApprover(desk.approvals, desk.registry, desk.hosts)
	setup.Gates = []Gate{
		NewFreeTabGate(desk.hosts), NewControlGate(desk.sessions), NewPolicyGate(desk.sessions, desk.registry, desk.hosts),
		NewSudoGate(desk.sessions, desk.registry, approver), NewApprovalGate(desk.sessions, approver),
	}
	setup.Observers = []ClientObserver{NewSessionReleaser(desk.sessions)}
	desk.runningServer = serve(t, setup)
	desk.agent = desk.connect(t)
	return desk
}

func TestAutoModeGoesOnByItselfOnceTheTerminalIsFree(t *testing.T) {
	desk := automaticDesk(t)
	desk.openTabOfUser(t, userTabNotice)
	desk.press(t, "mine")
	results := desk.start(t.Context(), "ls")
	if asked := receive(t, desk.asked); !asked.IsApproved {
		t.Errorf("asked %+v, want no approval wanted", asked)
	}
	desk.expectNothingTyped(t)
	desk.press(t, "\x03")
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusCompleted {
		t.Errorf("run_command = %+v, want it completed", output)
	}
	// They have the terminal at a clean prompt: nothing is in the way.
	desk.press(t, "\x03")
	awaitCleanPrompt(t, desk)
	if output := desk.run(t, "pwd"); output.Status != StatusCompleted || len(desk.asked) != 0 {
		t.Errorf("run_command = %+v with %d questions, want it run at once", output, len(desk.asked))
	}
}

func TestAutoModeOpensASessionOfItsOwnBesideABusyTab(t *testing.T) {
	desk := automaticDesk(t)
	desk.press(t, "mine")
	open := func() OpenSessionOutput {
		return answered[OpenSessionOutput](t, call(t, desk.agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID}))
	}
	if got := open(); got.SessionID == desk.id || got.Shared {
		t.Errorf("open_session = %+v, want a session of its own", got)
	}
	if err := desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.ApproveAll}); err != nil {
		t.Fatal(err)
	}
	if got := open(); got.SessionID != desk.id {
		t.Errorf("open_session = %+v outside of auto mode, want the tab of the user", got)
	}
}

func awaitCleanPrompt(t *testing.T, desk *sharingDesk) {
	t.Helper()
	for limit := time.Now().Add(10 * time.Second); desk.sessions.Controls()[0].Blocked != session.NotBlocked; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("Controls() = %+v, want a clean prompt", desk.sessions.Controls())
		}
	}
}

func TestKeepingATabToOneselfEndsItsRequest(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	desk.press(t, "mine")
	desk.openTabOfUser(t, userTabNotice+userTabBusyNotice)
	results := desk.start(t.Context(), "ls")
	receive(t, desk.asked)
	if err := desk.sessions.SetTabPrivate(desk.id, true); err != nil {
		t.Fatal(err)
	}
	expectRefusal(t, receive(t, results), sessionLostText)
	desk.expectNothingTyped(t)
	desk.expectNoSession(t)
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
	// It has the tab already, so this is one of its own.
	desk.id = answered[OpenSessionOutput](t, call(t, desk.agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID})).SessionID
	desk.run(t, "pwd")
	entries := recorded(t, desk.journal)
	expectEntry(t, entries[0], AllowedByPolicy, audit.OutcomeCompleted, 7)
	if !entries[0].Shared || entries[0].HostName != "web-1" || entries[1].Shared {
		t.Errorf("entries = %+v, want only the first in a shared tab", entries)
	}
}

func (d *sharingDesk) decide(t *testing.T, id approval.ID, decision approval.Decision) {
	t.Helper()
	if err := d.approvals.Answer(id, decision); err != nil {
		t.Fatal(err)
	}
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
