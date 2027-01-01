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
	// Models are those an agent can be opened with, and none when this one opens no others.
	Models(ctx context.Context) []ListedAgentModel
	// Open adds an agent and gives it its first work. Its errors are as those of Write.
	Open(ctx context.Context, input OpenAgentInput) (OpenAgentOutput, error)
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

// ListedAgentModel is a model that an agent can be opened with.
//
//	mcp.ListedAgentModel{Model: "haiku", Note: "Fastest for quick answers", Efforts: []string{}}
type ListedAgentModel struct {
	Model   string   `json:"model" jsonschema:"what open_agent takes"`
	Name    string   `json:"name"`
	Note    string   `json:"note,omitempty"`
	Efforts []string `json:"efforts,omitempty" jsonschema:"the lowest first; a model without any takes none"`
}

// ListAgentsOutput is the answer of list_agents.
//
//	mcp.ListAgentsOutput{Agents: []mcp.ListedAgent{}}
type ListAgentsOutput struct {
	Agents []ListedAgent      `json:"agents"`
	Models []ListedAgentModel `json:"models,omitempty" jsonschema:"for open_agent, while you can open others"`
}

func (ListAgentsOutput) toolOutput() {}

// NewListAgentsTool returns the tool that tells an agent whom it can share work with.
//
//	door.Tools = []mcp.Tool{mcp.NewListAgentsTool(team)}
func NewListAgentsTool(team AgentTeam) Tool {
	text := toolText{
		name: ListAgentsName,
		description: "Lists the other agents that are open in this chat, with what each works on, " +
			"and the models one can be opened with.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, _ ClientID, _ ListAgentsInput) (ListAgentsOutput, error) {
		return ListAgentsOutput{Agents: team.Others(), Models: team.Models(ctx)}, nil
	})
}
