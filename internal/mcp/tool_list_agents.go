package mcp

import "context"

// ListAgentsName is the name of the list_agents tool.
//
//	call.Tool == mcp.ListAgentsName
const ListAgentsName ToolName = "list_agents"

// AgentTeam is the other agents that one agent works with, as that one sees them. The
// tools over it belong to the Door of that agent.
//
//	tools := []mcp.Tool{mcp.NewListAgentsTool(team), mcp.NewMessageAgentTool(team)}
type AgentTeam interface {
	Others() []ListedAgent
	// Write sends a message and tells how it goes on. Its errors are of the agent to
	// read when they are an *AgentError.
	Write(agent int, message string) (MessageAgentOutput, error)
}

// ListAgentsInput is empty: the tool takes no arguments.
//
//	call.Input.(mcp.ListAgentsInput)
type ListAgentsInput struct{}

func (ListAgentsInput) toolInput() {}

// ListedAgent is what an agent learns about another one.
//
//	mcp.ListedAgent{Agent: 2, Work: "Compare with web-prod-2", State: "working"}
type ListedAgent struct {
	Agent int    `json:"agent" jsonschema:"the number to write to"`
	Work  string `json:"work,omitempty" jsonschema:"what it was asked first, cut short"`
	State string `json:"state" jsonschema:"ready and done can take work at once, working and waiting read it later, stopped takes none"`
}

// ListAgentsOutput is the answer of list_agents.
//
//	mcp.ListAgentsOutput{Agents: []mcp.ListedAgent{}}
type ListAgentsOutput struct {
	Agents []ListedAgent `json:"agents"`
}

func (ListAgentsOutput) toolOutput() {}

// NewListAgentsTool returns the tool that tells an agent whom it can share work with.
//
//	door.Tools = []mcp.Tool{mcp.NewListAgentsTool(team)}
func NewListAgentsTool(team AgentTeam) Tool {
	text := toolText{
		name: ListAgentsName,
		description: "Lists the other agents that the user has open in this chat, with what each works on. " +
			"Only the user can open or close one.",
		readOnly: true,
	}
	return newTool(text, func(context.Context, ClientID, ListAgentsInput) (ListAgentsOutput, error) {
		return ListAgentsOutput{Agents: team.Others()}, nil
	})
}
