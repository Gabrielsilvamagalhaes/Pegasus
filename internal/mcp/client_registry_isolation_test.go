package mcp

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// expectNoAccess tries every tool that takes a session_id.
func expectNoAccess(t *testing.T, agent *mcpsdk.ClientSession, id session.ID, tools map[ToolName]any) {
	t.Helper()
	for tool, input := range tools {
		if text := received(t, call(t, agent, tool, input)); !strings.Contains(text, unknownSessionText) {
			t.Errorf("%s on %q = %s, want %q", tool, id, text, unknownSessionText)
		}
	}
}

func commandTools(id session.ID) map[ToolName]any {
	return map[ToolName]any{
		RunCommandName: RunCommandInput{SessionID: id, Command: "id"}, RunCommandOutputName: ReadCommandInput{SessionID: id},
		ReadScreenName: ReadScreenInput{SessionID: id}, CloseSessionName: CloseSessionInput{SessionID: id},
	}
}

func transferTools(id session.ID) map[ToolName]any {
	return map[ToolName]any{
		UploadFileName:   UploadFileInput{SessionID: id, LocalPath: "/home/u/a", RemotePath: "/srv/c"},
		DownloadFileName: DownloadFileInput{SessionID: id, LocalPath: "/home/u/c", RemotePath: "/srv/b"},
		EditFileName:     EditFileInput{SessionID: id, RemotePath: "/srv/b", OldText: "remote", NewText: "x"},
	}
}

func TestNoToolReachesTheSessionOfAnotherClient(t *testing.T) {
	desk := newCommandDesk(t, repeating).open(t)
	desk.approved(t, "secret of the owner")
	other := desk.connect(t)
	for _, id := range []session.ID{desk.id, "no-such-session", ""} {
		expectNoAccess(t, other, id, commandTools(id))
	}
	if listed := answered[ListSessionsOutput](t, call(t, other, ListSessionsName, ListSessionsInput{})); len(listed.Sessions) != 0 {
		t.Errorf("list_sessions = %+v, want nothing", listed)
	}
	if len(desk.asked) != 0 || len(desk.registry.List()) != 1 || strings.Count(desk.ssh.Shell(0).Typed(), "\x18\x1f") != 1 {
		t.Error("the other client asked the user, closed the session or typed in it")
	}
}

// The answer must be the same while the owner copies a file: "another transfer is
// in progress" would tell that the session is there.
func TestATransferOfTheOwnerDoesNotShowToAnotherClient(t *testing.T) {
	desk := newTransferDesk(t)
	other := desk.connect(t)
	results := desk.startTransfer(t.Context(), UploadFileName, desk.upload("/srv/c"))
	pending := receive(t, desk.asked)
	for _, id := range []session.ID{desk.id, "no-such-session"} {
		expectNoAccess(t, other, id, transferTools(id))
	}
	if err := desk.approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	if answer := answered[TransferOutput](t, receive(t, results)); answer.Status != StatusCompleted || len(desk.asked) != 0 {
		t.Errorf("upload_file of the owner = %+v, want it completed", answer)
	}
	for _, entry := range recorded(t, desk.journal)[1:] {
		if entry.SessionID != audit.InvalidSessionID || entry.HostName != "" {
			t.Errorf("entry of the other client = %+v, want no session of its own", entry)
		}
	}
}

// secondOwner opens a session for another client on the host of the desk, and
// returns a desk that works with that one.
func (d *commandDesk) secondOwner(t *testing.T) *commandDesk {
	t.Helper()
	second := *d
	second.agent = d.connect(t)
	opened := call(t, second.agent, OpenSessionName, OpenSessionInput{HostID: d.hostID})
	second.id = answered[OpenSessionOutput](t, opened).SessionID
	return &second
}

// connectOver also returns the connection. Closing that is how an agent that quits
// leaves: the SDK client would first wait for its calls.
func (r runningServer) connectOver(t *testing.T) (*mcpsdk.ClientSession, net.Conn) {
	t.Helper()
	connection := dial(t, r.socket)
	return handshake(t, &mcpsdk.IOTransport{Reader: connection, Writer: connection}), connection
}

func TestAClientThatLeavesTakesOnlyItsOwnRequestsAlong(t *testing.T) {
	desk := newCommandDesk(t, repeating)
	agent, connection := desk.connectOver(t)
	desk.agent = agent
	desk.open(t)
	second := desk.secondOwner(t)
	desk.start(context.Background(), "of the first")
	first := receive(t, desk.asked)
	results := second.start(t.Context(), "of the second")
	kept := receive(t, desk.asked)
	_ = connection.Close()
	if settled := receive(t, desk.settled); settled != first.ID {
		t.Errorf("settled %q, want the request of the client that left", settled)
	}
	if pending := desk.approvals.Pending(); len(pending) != 1 || pending[0].ID != kept.ID {
		t.Errorf("pending = %+v, want only that of the other client", pending)
	}
	if err := desk.approvals.Answer(kept.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Output != "ran of the second" {
		t.Errorf("run_command = %+v, want the answer to the other client", output)
	}
	desk.expectNothingTyped(t)
}

// awaitReleased returns once a client that left owns nothing anymore.
func (d *commandDesk) awaitReleased(t *testing.T, client ClientID) {
	t.Helper()
	for limit := time.Now().Add(10 * time.Second); d.sessions.OwnedCounts()[session.OwnerID(client)] > 0; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("client %q still owns a session", client)
		}
	}
}

func TestACommandOutlivesTheClientThatLeft(t *testing.T) {
	journal, release := openAuditJournal(t), make(chan struct{})
	desk := newLongDesk(t, journal, release)
	other := desk.agent
	agent, connection := desk.connectOver(t)
	desk.agent, desk.id = agent, answered[OpenSessionOutput](t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID})).SessionID
	client := desk.Clients()[1].ID
	desk.start(context.Background(), "sleep 300")
	desk.awaitShown(t, "started\r\n")
	_ = connection.Close()
	desk.awaitReleased(t, client)
	awaitOutcome(t, journal, audit.OutcomeRunning)
	reconnected := desk.connect(t) // the same agent, for all it says
	for _, stranger := range []*mcpsdk.ClientSession{other, reconnected} {
		expectNoAccess(t, stranger, desk.id, commandTools(desk.id))
	}
	close(release)
	awaitOutcome(t, journal, audit.OutcomeCompleted)
	entry := recorded(t, journal)[0]
	expectEntry(t, entry, AllowedByPolicy, audit.OutcomeCompleted, 3)
	if entry.ClientID != audit.ClientID(client) || len(desk.registry.List()) != 2 {
		t.Errorf("entry of client %q and %d tabs, want %q and both", entry.ClientID, len(desk.registry.List()), client)
	}
}

// Run with -race.
func TestAClientLeavesWhileAnotherOpensAndLists(t *testing.T) {
	desk := newCommandDesk(t, repeating).open(t)
	working := sync.WaitGroup{}
	for range 5 {
		leaving, connection := desk.connectOver(t)
		working.Go(func() {
			_, _ = leaving.CallTool(context.Background(), &mcpsdk.CallToolParams{
				Name: string(OpenSessionName), Arguments: OpenSessionInput{HostID: desk.hostID},
			})
		})
		working.Go(func() { _ = connection.Close() })
		listed := answered[ListSessionsOutput](t, call(t, desk.agent, ListSessionsName, ListSessionsInput{}))
		if len(listed.Sessions) != 1 || listed.Sessions[0].SessionID != desk.id {
			t.Errorf("list_sessions = %+v, want only %q", listed.Sessions, desk.id)
		}
	}
	working.Wait()
	for limit := time.Now().Add(10 * time.Second); desk.ClientCount() > 1 || len(desk.sessions.OwnedCounts()) > 1; time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("%d clients own %v, want one", desk.ClientCount(), desk.sessions.OwnedCounts())
		}
	}
}

func TestTheShareOfAClientIsExplained(t *testing.T) {
	desk := newAgentDesk(t)
	agent := desk.connect(t)
	pending := []<-chan *mcpsdk.CallToolResult{}
	for number := range session.MaxAgentOpeningsPerClient {
		pending = append(pending, startOpening(t, agent, desk.enabledHost(t, fmt.Sprint("web-", number)).ID))
		receive(t, desk.user.Asked)
	}
	last := desk.enabledHost(t, "last")
	expectLimit(t, receive(t, startOpening(t, agent, last.ID)), "you are opening 2 sessions already")
	for _, results := range pending {
		desk.user.Outcomes <- nil
		answered[OpenSessionOutput](t, receive(t, results))
	}
	for range session.MaxAgentSessionsPerClient - len(pending) {
		desk.open(t, agent, last.ID)
	}
	expectLimit(t, receive(t, startOpening(t, agent, last.ID)), "you have 6 sessions open")
	desk.open(t, desk.connect(t), last.ID)
}

func TestOpeningsInProgressCountInTheShareOfAClient(t *testing.T) {
	desk := newAgentDesk(t)
	agent := desk.connect(t)
	for number := range session.MaxAgentSessionsPerClient - 1 {
		desk.open(t, agent, desk.enabledHost(t, fmt.Sprint("live-", number)).ID)
	}
	last := startOpening(t, agent, desk.enabledHost(t, "last").ID)
	receive(t, desk.user.Asked)
	free := desk.enabledHost(t, "one-too-many")
	expectLimit(t, receive(t, startOpening(t, agent, free.ID)), "you have 6 sessions open")
	desk.user.Outcomes <- session.ErrCredentialNotGiven
	expectRefusal(t, receive(t, last), credentialNotGivenText)
	desk.open(t, agent, free.ID) // the one that failed does not count anymore
}

func TestTheBlockOfTheUserHoldsForEveryClient(t *testing.T) {
	desk := newApprovalDesk(t)
	block(t, desk.panic)
	for _, agent := range []*mcpsdk.ClientSession{desk.agent, desk.connect(t), desk.connect(t)} {
		expectRefusal(t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: desk.hostID}), AgentBlockedText)
	}
}
