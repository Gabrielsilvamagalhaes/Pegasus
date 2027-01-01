package mcp

import "context"

// OpenAgentName is the name of the open_agent tool.
//
//	call.Tool == mcp.OpenAgentName
const OpenAgentName ToolName = "open_agent"

// OpenAgentInput is an agent to open and its first work.
//
//	mcp.OpenAgentInput{Work: "Compare with web-prod-2", Message: "Which release runs there?", Model: "haiku"}
type OpenAgentInput struct {
	Work    string `json:"work" jsonschema:"what it does, in two to six words, for the user to read"`
	Message string `json:"message" jsonschema:"all it has to know: it sees nothing of your conversation"`
	Model   string `json:"model,omitempty" jsonschema:"a model from list_agents; leave it out for the one of the user"`
	Effort  string `json:"effort,omitempty" jsonschema:"one of the efforts of the model; leave it out for the usual one"`
}

func (OpenAgentInput) toolInput() {}

// OpenAgentOutput tells which agent was opened.
//
//	mcp.OpenAgentOutput{Agent: 2, Status: "sent", Model: "haiku"}
type OpenAgentOutput struct {
	Agent  int    `json:"agent" jsonschema:"its number, for message_agent"`
	Status string `json:"status" jsonschema:"sent, or held until the user lets the agents go on"`
	Notice string `json:"notice" jsonschema:"what to do next"`
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
}

func (OpenAgentOutput) toolOutput() {}

// NewOpenAgentTool returns the tool by which an agent of the chat opens another one, in
// the sight of the user. Like message_agent it touches no server, so no approval is asked.
//
//	door.Tools = append(door.Tools, mcp.NewOpenAgentTool(team))
func NewOpenAgentTool(team AgentTeam) Tool {
	text := toolText{
		name: OpenAgentName,
		description: "Opens one more agent in this chat, where the user sees it, and gives it its first work. " +
			"It returns at once, and the answer begins a later turn of yours.",
	}
	return newTool(text, func(ctx context.Context, _ ClientID, input OpenAgentInput) (OpenAgentOutput, error) {
		return team.Open(ctx, input)
	})
}
