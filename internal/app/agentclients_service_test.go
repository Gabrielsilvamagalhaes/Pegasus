package app

import (
	"bufio"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeConnectedClients lists Connected.
type FakeConnectedClients struct{ Connected []mcp.ConnectedClient }

func (f FakeConnectedClients) Clients() []mcp.ConnectedClient { return f.Connected }

// FakeOwnedCounts has Counts.
type FakeOwnedCounts struct{ Counts map[session.OwnerID]int }

func (f FakeOwnedCounts) OwnedCounts() map[session.OwnerID]int { return f.Counts }

func TestAgentClientsServiceListsWhoIsConnected(t *testing.T) {
	server := FakeConnectedClients{Connected: []mcp.ConnectedClient{
		{ID: "one", Since: time.UnixMilli(1000)}, {ID: "two", Since: time.UnixMilli(2000)},
	}}
	service := NewAgentClientsService(server, FakeOwnedCounts{Counts: map[session.OwnerID]int{"two": 3, "left": 1}})
	want := []AgentClient{{ID: "one", ConnectedAt: 1000}, {ID: "two", ConnectedAt: 2000, Sessions: 3}}
	if got := service.ListAgentClients(); !slices.Equal(got, want) {
		t.Errorf("ListAgentClients() = %+v, want %+v", got, want)
	}
	if got := NewAgentClientsService(FakeConnectedClients{}, FakeOwnedCounts{}).ListAgentClients(); got == nil || len(got) != 0 {
		t.Errorf("ListAgentClients() = %#v, want an empty list", got)
	}
}

// FakeClientScreen asks for the list on every event, as the frontend does.
type FakeClientScreen struct {
	service *AgentClientsService
	mutex   sync.Mutex
	shown   chan []AgentClient
}

func (f *FakeClientScreen) emit(name string, _ ...any) bool {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if name == agentClientsChanged && f.service != nil {
		f.shown <- f.service.ListAgentClients()
	}
	return false
}

func (f *FakeClientScreen) expect(t *testing.T, sessions ...int) {
	t.Helper()
	select {
	case shown := <-f.shown:
		counts := []int{}
		for _, client := range shown {
			counts = append(counts, client.Sessions)
		}
		if !slices.Equal(counts, sessions) {
			t.Errorf("the screen shows agents with %v sessions, want %v", counts, sessions)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("no event, want one for agents with %v sessions", sessions)
	}
}

func connectAgentTo(t *testing.T, socket string) *mcpsdk.ClientSession {
	t.Helper()
	connection, err := agentsocket.Dial(t.Context(), socket)
	if err != nil {
		t.Fatal(err)
	}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-agent", Version: "1"}, nil)
	agent, err := client.Connect(context.Background(), &mcpsdk.IOTransport{Reader: connection, Writer: connection}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return agent
}

// composedClients is the application as it is composed, with every event followed by
// the list, and a socket for agents.
type composedClients struct {
	*FakeClientScreen
	deps   dependencies
	hostID host.ID
	socket string
}

func newComposedClients(t *testing.T) *composedClients {
	t.Helper()
	screen := &FakeClientScreen{shown: make(chan []AgentClient, 9)}
	deps, request := composedBridge(t, screen.emit)
	screen.mutex.Lock()
	screen.service = composeAgentClients(deps)
	screen.mutex.Unlock()
	desk := &composedClients{FakeClientScreen: screen, deps: deps, hostID: request.HostID, socket: filepath.Join(t.TempDir(), "p", "mcp.sock")}
	bridge := NewAgentBridgeService(deps.agentServer, deps.hosts, desk.socket)
	if err := bridge.ServiceStartup(t.Context(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bridge.ServiceShutdown() })
	return desk
}

// client is the agent that connected in that place.
func (d *composedClients) client(number int) session.OwnerID {
	return session.OwnerID(d.deps.agentServer.Clients()[number].ID)
}

func TestTheScreenFollowsTheAgentsThatComeWorkAndGo(t *testing.T) {
	desk := newComposedClients(t)
	first := connectAgentTo(t, desk.socket)
	desk.expect(t, 0)
	second := connectAgentTo(t, desk.socket)
	desk.expect(t, 0, 0)
	owner := desk.client(1)
	id, err := desk.deps.agentSessions.Open(t.Context(), owner, desk.hostID)
	if err != nil {
		t.Fatal(err)
	}
	desk.expect(t, 0, 1)
	if err := desk.deps.agentSessions.Close(t.Context(), owner, id); err != nil {
		t.Fatal(err)
	}
	desk.expect(t, 0, 0)
	_ = first.Close()
	desk.expect(t, 0)
	_ = second.Close()
	desk.expect(t)
}

// By the time the screen hears that a client left, nobody owns what it had.
func TestAnAgentThatLeavesTheApplicationOwnsNothing(t *testing.T) {
	desk := newComposedClients(t)
	agent := connectAgentTo(t, desk.socket)
	desk.expect(t, 0)
	owner := desk.client(0)
	id, err := desk.deps.agentSessions.Open(t.Context(), owner, desk.hostID)
	if err != nil {
		t.Fatal(err)
	}
	desk.expect(t, 1)
	_ = agent.Close()
	desk.expect(t)
	if owned := desk.deps.agentSessions.OwnedCounts(); owned[owner] != 0 {
		t.Errorf("OwnedCounts() = %v, want nothing of %q", owned, owner)
	}
	isTheUsers := func(control session.ControlState) bool { return control.SessionID == id && control.AgentGone }
	if controls := desk.deps.agentSessions.Controls(); !slices.ContainsFunc(controls, isTheUsers) {
		t.Errorf("Controls() = %+v, want %q left to the user", controls, id)
	}
}

// A ping is answered before the handshake, and proves that the connection was served.
func TestAConnectionIsAnnouncedOnceItsHandshakeIsDone(t *testing.T) {
	desk := newComposedClients(t)
	connection, err := agentsocket.Dial(t.Context(), desk.socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	answers := bufio.NewReader(connection)
	exchange := func(message string) {
		t.Helper()
		_, sent := connection.Write([]byte(message + "\n"))
		if _, err := answers.ReadString('\n'); sent != nil || err != nil {
			t.Fatalf("no answer to %s: %v", message, errors.Join(sent, err))
		}
	}
	exchange(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if listed := desk.service.ListAgentClients(); len(listed) != 0 || len(desk.shown) != 0 {
		t.Errorf("listed %+v and told %d times before the handshake, want nothing", listed, len(desk.shown))
	}
	exchange(`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-06-18",` +
		`"capabilities":{},"clientInfo":{"name":"raw","version":"1"}}}`)
	desk.expect(t, 0)
}

// The user chooses among the agents that the window lists, and the list has nothing of
// their tabs but how many each agent got.
func TestTheUserSharesWithTheAgentsThatTheScreenLists(t *testing.T) {
	desk := newComposedClients(t)
	connectAgentTo(t, desk.socket)
	desk.expect(t, 0)
	share := NewShareService(desk.deps.agentSessions, desk.service)
	id, err := desk.deps.hostSessions.Open(t.Context(), desk.hostID, session.OpenerUser, ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	for limit := time.Now().Add(10 * time.Second); desk.deps.agentSessions.CheckShare(t.Context(), id) != nil && time.Now().Before(limit); {
		time.Sleep(time.Millisecond)
	}
	if listed := desk.service.ListAgentClients(); len(desk.shown) != 0 || listed[0].Sessions != 0 {
		t.Errorf("listed %+v and told %d times about a tab of the user, want nothing of it", listed, len(desk.shown))
	}
	agents, err := share.ListShareAgents(t.Context(), id)
	if err != nil || !slices.Equal(agents, desk.service.ListAgentClients()) {
		t.Errorf("ListShareAgents() = %+v, %v; want the list of the screen", agents, err)
	}
	if err := share.ShareTab(t.Context(), id, session.OwnerID(agents[0].ID)); err != nil {
		t.Fatal(err)
	}
	desk.expect(t, 1)
	if err := share.StopSharingTab(id); err != nil {
		t.Fatal(err)
	}
	desk.expect(t, 0)
}
