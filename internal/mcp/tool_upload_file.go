package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// UploadFileName is the name of the upload_file tool.
//
//	call.Tool == mcp.UploadFileName
const UploadFileName ToolName = "upload_file"

// What the agent reads about a transfer. Texts about one that did not happen
// start with notTransferred.
const (
	notTransferred     = "No file was transferred"
	transferFailedText = notTransferred + ": the copy failed or was cancelled, and the destination is as it was."
	transferMovedText  = notTransferred + ": the source or the destination changed after the user was asked. " +
		"The destination was not written."
	transferUnknownText = "The transfer failed while the file was put in place: check the destination before you repeat it."
	transferLimits      = " Single regular files of at most 100 MB only, the user approves each one, and hidden " +
		"files, keys and credentials of this computer are off limits."
)

// UploadFileInput says which file goes where.
//
//	mcp.UploadFileInput{SessionID: id, LocalPath: "/home/u/a.txt", RemotePath: "/tmp/a.txt"}
type UploadFileInput struct {
	SessionID  session.ID `json:"session_id" jsonschema:"a session_id from open_session or list_sessions"`
	LocalPath  string     `json:"local_path" jsonschema:"absolute path of the file on the computer of the user"`
	RemotePath string     `json:"remote_path" jsonschema:"absolute path to write on the host, file name included"`
}

func (UploadFileInput) toolInput() {}

// TransferOutput is the answer of upload_file and download_file.
//
//	mcp.TransferOutput{Status: mcp.StatusCompleted, Bytes: 12}
type TransferOutput struct {
	Status CommandStatus `json:"status" jsonschema:"completed, denied, approval_timed_out, user_in_control or handed_back"`
	Bytes  int64         `json:"bytes" jsonschema:"how many bytes were transferred"`
	Notice string        `json:"notice,omitempty" jsonschema:"what to know or do about this result"`
}

func (TransferOutput) toolOutput() {}

// NewUploadFileTool returns the tool that copies a local file to a host. It
// runs what the transfer gate prepared and the user approved, and nothing else.
//
//	tools := []mcp.Tool{mcp.NewUploadFileTool()}
func NewUploadFileTool() Tool {
	text := toolText{
		name:          UploadFileName,
		description:   "Copies a file from the computer of the user to the host of one of your sessions." + transferLimits,
		needsDecision: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input UploadFileInput) (TransferOutput, error) {
		return runPlanned(ctx, client, input)
	})
}

type plannedKey struct{}

// plannedTransfer is how the gate hands the open files to the tool.
type plannedTransfer struct {
	input ToolInput
	plan  *transfer.Plan
}

func runPlanned(ctx context.Context, client ClientID, input ToolInput) (TransferOutput, error) {
	planned, isPlanned := ctx.Value(plannedKey{}).(plannedTransfer)
	if !isPlanned || planned.input != input {
		return TransferOutput{}, fmt.Errorf("invalid transfer %T: expected the one the transfer gate prepared", input)
	}
	written, err := planned.plan.Run(ctx)
	if err != nil {
		slog.Warn("agent_transfer_failed", "client_id", client, "direction", planned.plan.Direction, "error", err.Error())
		return TransferOutput{}, runFailure(err)
	}
	return TransferOutput{Status: StatusCompleted, Bytes: written}, nil
}

func runFailure(err error) error {
	switch {
	case errors.Is(err, transfer.ErrCommit):
		return &AgentError{Message: transferUnknownText}
	case errors.Is(err, transfer.ErrChanged):
		return &AgentError{Message: transferMovedText}
	default:
		return &AgentError{Message: transferFailedText}
	}
}
