package mcp

import "context"

// MessageAgentName is the name of the message_agent tool.
//
//	call.Tool == mcp.MessageAgentName
const MessageAgentName ToolName = "message_agent"

// MessageAgentInput is a message to another agent.
//
//	mcp.MessageAgentInput{Agent: 2, Message: "Which release has web-prod-2?"}
type MessageAgentInput struct {
	Agent   int    `json:"agent" jsonschema:"the number of the agent, from list_agents"`
	Message string `json:"message" jsonschema:"all it has to know: it sees nothing of your conversation"`
}

func (MessageAgentInput) toolInput() {}

// MessageAgentOutput tells what became of a message.
//
//	mcp.MessageAgentOutput{Status: "sent", Notice: "End your turn when your own part is done."}
type MessageAgentOutput struct {
	Status string `json:"status" jsonschema:"sent, or held until the user lets the agents go on"`
	Notice string `json:"notice" jsonschema:"what to do next"`
}

func (MessageAgentOutput) toolOutput() {}

// NewMessageAgentTool returns the tool by which agents of the chat share work. It
// answers at once, and what the other agent says comes in a later turn. It touches no
// server, so no approval is asked: each thing the other agent does goes through the gates.
//
//	door.Tools = []mcp.Tool{mcp.NewMessageAgentTool(team)}
func NewMessageAgentTool(team AgentTeam) Tool {
	text := toolText{
		name: MessageAgentName,
		description: "Sends a message to another agent of this chat: a part of the work, a question, or an answer. " +
			"It returns at once, and the answer begins a later turn of yours.",
	}
	return newTool(text, func(_ context.Context, _ ClientID, input MessageAgentInput) (MessageAgentOutput, error) {
		return team.Write(input.Agent, input.Message)
	})
}
