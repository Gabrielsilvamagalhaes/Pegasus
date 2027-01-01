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
	transferLimits = " The path can also be a folder: then the folder at the other path gets everything in it, is created when it " +
		"does not exist in a folder that does, and keeps what else it has. At most 100 MB a file, and 500 MB and 2000 files a " +
		"folder. The user approves each call unless the host is in auto mode. Hidden files, keys, credentials and symbolic " +
		"links on this computer are off limits: in a folder they are left out, and the answer names them."
)

// UploadFileInput says which file or folder goes where.
//
//	mcp.UploadFileInput{SessionID: id, LocalPath: "/home/u/a.txt", RemotePath: "/tmp/a.txt"}
type UploadFileInput struct {
	SessionID  session.ID `json:"session_id" jsonschema:"a session_id from open_session or list_sessions"`
	LocalPath  string     `json:"local_path" jsonschema:"absolute path of the file or folder on the computer of the user"`
	RemotePath string     `json:"remote_path" jsonschema:"absolute path to write on the host, name of the file or folder included"`
}

func (UploadFileInput) toolInput() {}

// TransferOutput is the answer of upload_file, download_file and edit_file.
//
//	mcp.TransferOutput{Status: mcp.StatusCompleted, Bytes: 12}
type TransferOutput struct {
	Status CommandStatus `json:"status" jsonschema:"completed, denied, approval_timed_out, user_in_control, handed_back, rules_changed or rules_unreadable"`
	Bytes  int64         `json:"bytes" jsonschema:"how many bytes were transferred"`
	Notice string        `json:"notice,omitempty" jsonschema:"what to know or do about this result"`
	// AgentsMD is only set by the rules gate.
	AgentsMD *AgentsMD `json:"agents_md,omitempty" jsonschema:"only for rules_changed: the rules of the user for this host, which you follow"`
	// The rest is for folders (issue #36).
	Files     int           `json:"files,omitempty" jsonschema:"of a folder: how many files were copied"`
	Unchanged int           `json:"unchanged,omitempty" jsonschema:"of a folder: how many files were not copied, as the host has the same already"`
	LeftOut   []LeftOutFile `json:"left_out,omitempty" jsonschema:"of a folder: what was not copied"`
}

// LeftOutFile is something in a folder that was not copied.
//
//	mcp.LeftOutFile{Name: ".env", Reason: "off limits"}
type LeftOutFile struct {
	Name   string `json:"name" jsonschema:"path in the folder"`
	Reason string `json:"reason" jsonschema:"why it was left out"`
}

func (TransferOutput) toolOutput() {}

// NewUploadFileTool returns the tool that copies a local file to a host. It
// runs what the transfer gate prepared and the user approved, and nothing else.
//
//	tools := []mcp.Tool{mcp.NewUploadFileTool()}
func NewUploadFileTool() Tool {
	text := toolText{
		name:          UploadFileName,
		description:   "Copies a file or a folder from the computer of the user to the host of one of your sessions." + transferLimits,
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
	// folder takes the place of plan and settle for a folder.
	folder *folderAttempt
}

func runPlanned(ctx context.Context, client ClientID, input ToolInput) (TransferOutput, error) {
	planned, isPlanned := ctx.Value(plannedKey{}).(plannedTransfer)
	if !isPlanned || planned.input != input {
		return TransferOutput{}, fmt.Errorf("invalid transfer %T: expected the one the transfer gate prepared", input)
	}
	if planned.folder != nil {
		return planned.folder.copyAll(ctx, client)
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
