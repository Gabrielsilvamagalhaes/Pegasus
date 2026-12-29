package mcp

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// UploadFileName is the name of the upload_file tool.
//
//	call.Tool == mcp.UploadFileName
const UploadFileName ToolName = "upload_file"

const (
	// notTransferred starts every text about a transfer of which nothing left
	// its source.
	notTransferred = "No file was transferred"
	transferLimits = " Single regular files of at most 100 MB only, the user approves each one unless the host is in auto mode, and hidden " +
		"files, keys, credentials and paths with symbolic links on this computer are off limits."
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

// TransferOutput is the answer of upload_file, download_file and edit_file.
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
	input   ToolInput
	session session.ID
	plan    *transfer.Plan
	// settle hears how Run ended.
	settle func(failure error)
}

func runPlanned(ctx context.Context, client ClientID, input ToolInput) (TransferOutput, error) {
	planned, isPlanned := ctx.Value(plannedKey{}).(plannedTransfer)
	if !isPlanned || planned.input != input {
		return TransferOutput{}, fmt.Errorf("invalid transfer %T: expected the one the transfer gate prepared", input)
	}
	read, err := planned.plan.Run(ctx)
	planned.settle(err)
	if err != nil {
		slog.Warn("agent_transfer_failed", transferLogFields(client, planned.session, planned.plan.Request, err)...)
		noteTransferred(ctx, planned.plan, read)
		return TransferOutput{}, transferFailure(ctx, planned.plan, read, err)
	}
	return TransferOutput{Status: StatusCompleted, Bytes: read}, nil
}
