package mcp

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// FakeAgentTeam has one other agent, who takes every message but an empty one.
type FakeAgentTeam struct{ Written []string }

func (f *FakeAgentTeam) Others() []ListedAgent {
	return []ListedAgent{{Agent: 2, Work: "Compare", State: "ready"}}
}

func (f *FakeAgentTeam) Write(_ int, message string) (MessageAgentOutput, error) {
	if message == "" {
		return MessageAgentOutput{}, &AgentError{Message: "nothing to send"}
	}
	f.Written = append(f.Written, message)
	return MessageAgentOutput{Status: "sent", Notice: "go on"}, nil
}

// serveDoor returns the session of an agent that came through the door.
func serveDoor(t *testing.T, server *Server, door Door) *mcpsdk.ClientSession {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "p", "door.sock")
	listener, err := agentsocket.Listen(t.Context(), socket)
	if err != nil {
		t.Fatal(err)
	}
	door.Listener = listener
	ctx, stop := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- server.ServeDoor(ctx, door) }()
	t.Cleanup(func() {
		stop()
		if err := <-served; err != nil {
			t.Errorf("ServeDoor() error = %v", err)
		}
	})
	return runningServer{Server: server, socket: socket}.connect(t)
}

func TestADoorGivesItsAgentAToolAndANameOfItsOwn(t *testing.T) {
	journal, team := []string{}, &FakeAgentTeam{}
	gate := &FakeGate{Name: "gate", Journal: &journal}
	server := NewServer(Setup{Gates: []Gate{gate}})
	arrived := make(chan ClientID, 1)
	agent := serveDoor(t, server, Door{
		Name: "agent-1", Tools: []Tool{NewListAgentsTool(team), NewMessageAgentTool(team)},
		Arrived: func(client ClientID) { arrived <- client },
	})
	if got := <-arrived; !strings.HasPrefix(string(got), "agent-1-") || len(got) < len("agent-1-")+20 {
		t.Errorf("client ID = %q, want the name of the door and a random part", got)
	}
	call := func(name ToolName, arguments map[string]any) *mcpsdk.CallToolResult {
		result, err := agent.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: string(name), Arguments: arguments})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	listed, _ := json.Marshal(call(ListAgentsName, nil).StructuredContent)
	if !strings.Contains(string(listed), `"agent":2`) {
		t.Errorf("list_agents = %s", listed)
	}
	if call(MessageAgentName, map[string]any{"agent": 2, "message": "hi"}).IsError || len(team.Written) != 1 {
		t.Errorf("written = %q", team.Written)
	}
	if !call(MessageAgentName, map[string]any{"agent": 2, "message": ""}).IsError {
		t.Error("a refused message is no error")
	}
	if len(gate.Calls) != 3 {
		t.Errorf("the gates saw %d calls, want all 3", len(gate.Calls))
	}
}

func TestOtherAgentsDoNotSeeTheToolsOfADoor(t *testing.T) {
	server := serve(t, Setup{})
	serveDoor(t, server.Server, Door{Tools: []Tool{NewMessageAgentTool(&FakeAgentTeam{})}})
	listed, err := server.connect(t).ListTools(t.Context(), nil)
	if err != nil || len(listed.Tools) != 0 {
		t.Errorf("tools = %+v, %v; want none", listed, err)
	}
}
