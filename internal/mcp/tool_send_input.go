package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// SendInputName is the name of the send_input tool.
//
//	call.Tool == mcp.SendInputName
const SendInputName ToolName = "send_input"

const sendInputDescription = "Types text or keys into the command you started with run_command, while it runs and waits for " +
	"input, such as the question of a package manager. It cannot start anything: at a prompt use run_command. Unless the host is " +
	"in auto mode, the user approves every input, so the call can take minutes, and sees it beside the last lines of the screen, or " +
	"the whole screen of a full-screen program such as vim. If the screen changes meanwhile, nothing is typed. A program that " +
	"redraws itself, such as htop, only has to stay at the same marked line. Read the screen with read_screen before and after. Only ctrl+c alone needs no approval, to stop the command, but nothing is typed while " +
	"sudo asks for its password. Text with sudo is refused: that is for run_command. Never send a password " +
	"or another secret: only the user answers those. The result is that of run_command, for the same command."

// AgentInputTyper types into the running commands of an agent client.
// *session.AgentSessions implements it.
//
//	var sessions mcp.AgentInputTyper = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentInputTyper interface {
	TypeInput(
		ctx context.Context, owner session.OwnerID, id session.ID, input session.AgentInput, approved session.InputView,
	) (session.TypedInput, error)
}

// SendInputInput says what to type and where. A gate can compare two of them with ==.
//
//	mcp.SendInputInput{SessionID: id, Text: "y", Keys: "enter"}
type SendInputInput struct {
	SessionID session.ID `json:"session_id" jsonschema:"the session whose command waits for input"`
	Text      string     `json:"text,omitempty" jsonschema:"text to type, one line without control characters; it does not press Enter"`
	Keys      string     `json:"keys,omitempty" jsonschema:"keys to press after the text, as names with spaces in between, such as \"enter\" or \"down down enter\": enter, tab, escape, backspace, delete, up, down, left, right, home, end, page_up, page_down, f1 to f10, ctrl+c, ctrl+d. For a letter that is a key, such as q in htop, send it alone as text"`
}

func (SendInputInput) toolInput() {}

func (i SendInputInput) typed() session.AgentInput {
	return session.AgentInput{Text: i.Text, Keys: i.Keys}
}

type inputViewKey struct{}

// withInputView hands the tool what the user decided about.
func withInputView(ctx context.Context, view session.InputView) context.Context {
	return context.WithValue(ctx, inputViewKey{}, view)
}

// inputViewOf returns an empty view when nobody was asked, which only fits Ctrl+C: the
// session layer types nothing else for it.
func inputViewOf(ctx context.Context) session.InputView {
	view, _ := ctx.Value(inputViewKey{}).(session.InputView)
	return view
}

// NewSendInputTool returns the tool that answers a program an agent started. It only
// types what the input gate let through, and that gate explains its failures.
//
//	tools := []mcp.Tool{mcp.NewSendInputTool(agentSessions)}
func NewSendInputTool(sessions AgentInputTyper) Tool {
	text := toolText{name: SendInputName, description: sendInputDescription, needsDecision: true}
	return newTool(text, func(ctx context.Context, client ClientID, input SendInputInput) (RunCommandOutput, error) {
		typed, err := sessions.TypeInput(ctx, session.OwnerID(client), input.SessionID, input.typed(), inputViewOf(ctx))
		noteInputTyped(ctx, err)
		if err != nil {
			return RunCommandOutput{}, err
		}
		report, err := typed.Await(ctx)
		if err != nil {
			slog.Warn("agent_input_not_followed", "client_id", client, "session_id", input.SessionID, "error", err.Error())
			return RunCommandOutput{}, fmt.Errorf("%w: %w", errInputTyped, err)
		}
		return withControl(commandOutput(report), report, screenBeforeNotice), nil
	})
}

// inputOutcome is what the audit says about an input: completed means typed.
func inputOutcome(err error) audit.Outcome {
	first := (*session.FirstKeyError)(nil)
	switch {
	case err == nil:
		return audit.OutcomeCompleted
	case errors.As(err, &first):
		return audit.OutcomeFirstKeyTyped
	case errors.Is(err, session.ErrCommandOutcomeUnknown):
		return audit.OutcomeUnknown
	default:
		return audit.OutcomeNotRun
	}
}
