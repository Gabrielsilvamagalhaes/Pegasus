package app

import (
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// chatTeam is the mcp.AgentTeam of one agent of the chat. The two packages do not know
// each other.
type chatTeam struct {
	colleague *chat.Colleague
	models    *chatModelList
}

// Others implements mcp.AgentTeam.
func (c chatTeam) Others() []mcp.ListedAgent {
	listed := []mcp.ListedAgent{}
	for _, other := range c.colleague.Others() {
		listed = append(listed, mcp.ListedAgent{Agent: int(other.Number), Work: other.Title, State: string(other.State)})
	}
	return listed
}

// What an agent reads after it wrote to another one.
const (
	messageSentText = "The answer begins a later turn of yours. Go on with your own part, or end your turn now."
	messageHeldText = "This waits until the user lets the agents go on, as they wrote to each other for long or Pegasus was opened again. " +
		"Tell the user in short how far you are and end your turn."
	agentUnknownText = "No agent %d is open. Call list_agents to see who is"
	agentClosedText  = "The user closed agent %d, and only they can bring it back. This message reached nobody"
	agentStoppedText = "The user stopped agent %d, which takes no work until they write to it. Do not work around that"
	agentItselfText  = "That is your own number: write to another agent"
	messageBlankText = "The message is empty: write what the agent has to do"
	messageLongText  = "The message has more than %d bytes: shorten it, or put the text in a file on the server"
)

// Write implements mcp.AgentTeam.
func (c chatTeam) Write(agent int, message string) (mcp.MessageAgentOutput, error) {
	delivery, err := c.colleague.Write(chat.AgentNumber(agent), message)
	switch {
	case err != nil:
		return mcp.MessageAgentOutput{}, refusedMessage(agent, err)
	case delivery == chat.DeliveryHeld:
		return mcp.MessageAgentOutput{Status: string(delivery), Notice: messageHeldText}, nil
	default:
		return mcp.MessageAgentOutput{Status: string(delivery), Notice: messageSentText}, nil
	}
}

func refusedMessage(agent int, err error) error {
	switch {
	case errors.Is(err, chat.ErrUnknownAgent):
		return &mcp.AgentError{Message: fmt.Sprintf(agentUnknownText, agent)}
	case errors.Is(err, chat.ErrAgentClosed):
		return &mcp.AgentError{Message: fmt.Sprintf(agentClosedText, agent)}
	case errors.Is(err, chat.ErrAgentStopped):
		return &mcp.AgentError{Message: fmt.Sprintf(agentStoppedText, agent)}
	case errors.Is(err, chat.ErrOwnMessage):
		return &mcp.AgentError{Message: agentItselfText}
	default:
		return refusedText(err)
	}
}

// refusedText is for a text that no agent gets, opened or not.
func refusedText(err error) error {
	switch {
	case errors.Is(err, chat.ErrEmptyMessage):
		return &mcp.AgentError{Message: messageBlankText}
	case errors.Is(err, chat.ErrMessageTooLong):
		return &mcp.AgentError{Message: fmt.Sprintf(messageLongText, chat.MaxAgentMessageBytes)}
	default:
		return err
	}
}
