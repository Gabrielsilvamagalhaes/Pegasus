package mcp

import (
	"context"
	"maps"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// This file holds what issues #22 and #23 promise together: a tab that the user shares
// with one client is nothing to the others.

// joined connects one more client, and tells which one it is.
func (d *sharingDesk) joined(t *testing.T) (agent *mcpsdk.ClientSession, connection net.Conn, client session.OwnerID) {
	t.Helper()
	agent, connection = d.connectOver(t)
	clients := d.Clients()
	return agent, connection, session.OwnerID(clients[len(clients)-1].ID)
}

// expectOutOfReach tries every tool that a session_id or the host could lead to the tab
// with. The answers are those about a session that nobody has.
func (d *sharingDesk) expectOutOfReach(t *testing.T, stranger *mcpsdk.ClientSession) {
	t.Helper()
	tools := func(id session.ID) map[ToolName]any {
		all := commandTools(id)
		maps.Copy(all, transferTools(id))
		return all
	}
	expectNoAccess(t, stranger, d.id, tools(d.id))
	for tool, input := range tools("no-such-session") {
		made := received(t, call(t, stranger, tool, input))
		if text := received(t, call(t, stranger, tool, tools(d.id)[tool])); text != made {
			t.Errorf("%s = %s for the tab and %s for no session, want no difference", tool, text, made)
		}
	}
	if listed := answered[ListSessionsOutput](t, call(t, stranger, ListSessionsName, ListSessionsInput{})); len(listed.Sessions) != 0 {
		t.Errorf("list_sessions = %+v, want nothing", listed.Sessions)
	}
}

func TestATabSharedWithOneClientIsOutOfReachOfTheOthers(t *testing.T) {
	desk := newSharingDesk(t, repeating).shared(t)
	other, _, _ := desk.joined(t)
	desk.expectOutOfReach(t, other) // while the user has it
	desk.handBack(t)
	desk.run(t, "secret of the owner")
	desk.expectOutOfReach(t, other)
	expectRefusal(t, call(t, other, AttachSessionName, AttachSessionInput{HostID: desk.hostID}), noTabToShareText)
	listed := answered[ListSessionsOutput](t, call(t, desk.agent, ListSessionsName, ListSessionsInput{}))
	if len(listed.Sessions) != 1 || listed.Sessions[0].SessionID != desk.id || listed.Sessions[0].Control != session.ControllerAgent {
		t.Errorf("list_sessions of the owner = %+v, want the tab still theirs", listed.Sessions)
	}
	if len(desk.asked) != 0 || strings.Count(desk.ssh.Shell(0).Typed(), "\x18\x1f") != 1 {
		t.Error("the other client asked the user or typed in the tab")
	}
	desk.transfers.expectNothingCopied(t)
}

// As with a session that the owner opened: "another transfer is in progress" would
// tell that the tab is there.
func TestATransferInASharedTabDoesNotShowToAnotherClient(t *testing.T) {
	desk := newSharingDesk(t, repeating).shared(t)
	desk.handBack(t)
	other, _, _ := desk.joined(t)
	results := desk.transfers.startTransfer(t.Context(), UploadFileName, desk.transfers.upload("/srv/c"))
	pending := receive(t, desk.asked)
	desk.expectOutOfReach(t, other)
	desk.decide(t, pending.ID, approval.Decision{Verdict: approval.Approved})
	if answer := answered[TransferOutput](t, receive(t, results)); answer.Status != StatusCompleted {
		t.Errorf("upload_file of the owner = %+v, want it completed", answer)
	}
}

func TestASharedTabIsInheritedByNobodyWhenItsClientLeaves(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	other := desk.agent
	receive(t, desk.observer.Connected)
	agent, connection, client := desk.joined(t)
	desk.agent = agent
	if err := desk.sessions.Share(t.Context(), client, desk.id); err != nil {
		t.Fatal(err)
	}
	desk.handBack(t)
	desk.run(t, "ls")
	_ = connection.Close()
	receive(t, desk.observer.Disconnected)
	reconnected, _, _ := desk.joined(t) // the same agent, for all it says
	for _, stranger := range []*mcpsdk.ClientSession{other, reconnected} {
		desk.expectOutOfReach(t, stranger)
	}
	if live := desk.registry.List(); len(live) != 1 || live[0].Shared || len(desk.sessions.OwnedCounts()) != 0 {
		t.Errorf("registered %+v and owned %v, want the tab open, not shared and nobody's", live, desk.sessions.OwnedCounts())
	}
	desk.press(t, "mine")
	if typed := desk.ssh.Shell(0).Typed(); !strings.HasSuffix(typed, "mine") {
		t.Errorf("typed %q, want the user to go on", typed)
	}
}

func TestASharedTabCountsInTheShareOfItsClient(t *testing.T) {
	desk := newSharingDesk(t, repeating).shared(t)
	full := desk.agent
	for range session.MaxAgentSessionsPerClient - 1 {
		answered[OpenSessionOutput](t, call(t, full, OpenSessionName, OpenSessionInput{HostID: desk.hostID}))
	}
	expectLimit(t, call(t, full, OpenSessionName, OpenSessionInput{HostID: desk.hostID}), "you have 6 sessions open")
	desk.openTab(t)
	expectLimit(t, receive(t, desk.attach(t.Context())), "you have 6 sessions, which is the limit for one agent")
	desk.agent, _, _ = desk.joined(t)
	results := desk.attach(t.Context())
	pending := receive(t, desk.asked) // for the other client alone
	desk.decide(t, pending.ID, approval.Decision{Verdict: approval.Approved, Tab: pending.SessionID})
	answered[AttachSessionOutput](t, receive(t, results))
	expectLimit(t, call(t, full, CloseSessionName, CloseSessionInput{SessionID: pending.SessionID}), unknownSessionText)
}

// f95: the panic button lets the call go, and with it the client, while Open still
// shows the session. Nobody may come to own it after that.
func TestASessionThatOpensAfterItsClientLeftIsTheUsers(t *testing.T) {
	desk := newSharingDesk(t, repeating)
	receive(t, desk.observer.Connected)
	shown, goOn := make(chan session.ID, 1), make(chan struct{})
	desk.registry.OnOpened(func(entry session.Entry) { shown <- entry.SessionID; <-goOn })
	agent, connection, _ := desk.joined(t)
	results := startOpening(t, agent, desk.hostID)
	desk.id = receive(t, shown)
	if err := desk.panic.Block(t.Context()); err != nil {
		t.Fatal(err)
	}
	expectRefusal(t, receive(t, results), AgentBlockedText)
	_ = connection.Close()
	receive(t, desk.observer.Disconnected)
	close(goOn)
	desk.awaitNoAgent(t)
	if err := desk.panic.Unblock(context.Background()); err != nil {
		t.Fatal(err)
	}
	desk.expectOutOfReach(t, desk.agent)
	if owned := desk.sessions.OwnedCounts(); len(owned) != 0 {
		t.Errorf("OwnedCounts() = %v, want the session to be nobody's", owned)
	}
}

// awaitNoAgent returns once the session is the user's for good.
func (d *sharingDesk) awaitNoAgent(t *testing.T) {
	t.Helper()
	isTheUsers := func(control session.ControlState) bool {
		return control.SessionID == d.id && control.AgentGone && control.Controller == session.ControllerUser
	}
	for limit := time.Now().Add(10 * time.Second); !slices.ContainsFunc(d.sessions.Controls(), isTheUsers); time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("Controls() = %+v, want %q left to the user", d.sessions.Controls(), d.id)
		}
	}
}
