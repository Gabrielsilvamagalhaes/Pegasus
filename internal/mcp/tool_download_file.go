package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// DownloadFileName is the name of the download_file tool.
//
//	call.Tool == mcp.DownloadFileName
const DownloadFileName ToolName = "download_file"

// DownloadFileInput says which file or folder comes from where.
//
//	mcp.DownloadFileInput{SessionID: id, RemotePath: "/var/log/app.log", LocalPath: "/home/u/app.log"}
type DownloadFileInput struct {
	SessionID  session.ID `json:"session_id" jsonschema:"a session_id from open_session or list_sessions"`
	RemotePath string     `json:"remote_path" jsonschema:"absolute path of the file or folder on the host"`
	LocalPath  string     `json:"local_path" jsonschema:"absolute path to write on the computer of the user, name of the file or folder included"`
}

func (DownloadFileInput) toolInput() {}

// NewDownloadFileTool returns the tool that copies a file of a host to the
// computer of the user. It runs what the transfer gate prepared and the user
// approved, and nothing else.
//
//	tools := []mcp.Tool{mcp.NewDownloadFileTool()}
func NewDownloadFileTool() Tool {
	text := toolText{
		name: DownloadFileName,
		description: "Copies a file or a folder from the host of one of your sessions to the computer of the user. A file is " +
			"never made executable." + transferLimits,
		needsDecision: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input DownloadFileInput) (TransferOutput, error) {
		return runPlanned(ctx, client, input)
	})
}
