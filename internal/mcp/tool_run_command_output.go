package mcp

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// RunCommandOutputName is the name of the run_command_output tool.
//
//	call.Tool == mcp.RunCommandOutputName
const RunCommandOutputName ToolName = "run_command_output"

// AgentCommandReader reads the output of the last command of an agent client.
// *session.AgentSessions implements it.
//
//	var sessions mcp.AgentCommandReader = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentCommandReader interface {
	CommandOutput(ctx context.Context, owner session.OwnerID, id session.ID, before int) (session.CommandReport, error)
}

// ReadCommandInput says which lines to read.
//
//	mcp.ReadCommandInput{SessionID: id, BeforeLine: output.FirstLine}
type ReadCommandInput struct {
	SessionID  session.ID `json:"session_id" jsonschema:"the session the command ran in"`
	BeforeLine int        `json:"before_line,omitempty" jsonschema:"read the lines before this one; leave it out for the last lines"`
}

func (ReadCommandInput) toolInput() {}

// NewRunCommandOutputTool returns the tool that reads more of the output of the
// last command, and tells whether it still runs. It answers as run_command does.
//
//	tools := []mcp.Tool{mcp.NewRunCommandOutputTool(agentSessions)}
func NewRunCommandOutputTool(sessions AgentCommandReader) Tool {
	text := toolText{
		name: RunCommandOutputName,
		description: "Reads the output of the last command you ran in a session: the last lines, or the ones before a " +
			"line when run_command returned only part of it. It also tells whether the command ended and its exit code. " +
			"After the user took control of the terminal and handed it back, it returns what the terminal showed since then, " +
			"even if you ran no command.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input ReadCommandInput) (RunCommandOutput, error) {
		if input.BeforeLine < 0 {
			return RunCommandOutput{}, &AgentError{Message: fmt.Sprintf(invalidBeforeFormat, input.BeforeLine)}
		}
		report, err := sessions.CommandOutput(ctx, session.OwnerID(client), input.SessionID, input.BeforeLine)
		if err != nil {
			return RunCommandOutput{}, commandFailure(err)
		}
		return withControl(commandOutput(report), report, screenNotice), nil
	})
}
