package app

import (
	"context"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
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

// The application as it is composed, with every event followed by the list.
func TestTheScreenFollowsTheAgentsThatComeWorkAndGo(t *testing.T) {
	screen := &FakeClientScreen{shown: make(chan []AgentClient, 9)}
	deps, request := composedBridge(t, screen.emit)
	screen.mutex.Lock()
	screen.service = NewAgentClientsService(deps.agentServer, deps.agentSessions)
	screen.mutex.Unlock()
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	bridge := NewAgentBridgeService(deps.agentServer, deps.hosts, socket)
	if err := bridge.ServiceStartup(t.Context(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bridge.ServiceShutdown() })
	first := connectAgentTo(t, socket)
	screen.expect(t, 0)
	second := connectAgentTo(t, socket)
	screen.expect(t, 0, 0)
	id, err := deps.agentSessions.Open(t.Context(), session.OwnerID(deps.agentServer.Clients()[1].ID), request.HostID)
	if err != nil {
		t.Fatal(err)
	}
	screen.expect(t, 0, 1)
	if err := deps.agentSessions.Close(t.Context(), session.OwnerID(deps.agentServer.Clients()[1].ID), id); err != nil {
		t.Fatal(err)
	}
	screen.expect(t, 0, 0)
	_ = first.Close()
	screen.expect(t, 0)
	_ = second.Close()
	screen.expect(t)
}
