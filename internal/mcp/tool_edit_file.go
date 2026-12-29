package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// EditFileName is the name of the edit_file tool.
//
//	call.Tool == mcp.EditFileName
const EditFileName ToolName = "edit_file"

// Why an edit is refused before the user is asked. None quotes the file.
const (
	editMissingText = notTransferred + ": there is no file at remote_path. Leave old_text empty to create it."
	editExistsText  = notTransferred + ": the file at remote_path exists and is not empty. Send the lines to replace in old_text."
	editNoMatchText = notTransferred + ": old_text is not in the file. Send whole lines exactly as they are in it, " +
		"with their spaces and tabs."
	editManyText     = notTransferred + ": old_text is in the file %d times. Send more lines around it, so that it is there once."
	editBinaryText   = notTransferred + ": edit_file works on UTF-8 text without NUL characters only."
	editSameText     = notTransferred + ": the edit would change nothing."
	editUnreadText   = notTransferred + ": the login of this session may not read the file at remote_path."
	editTooLargeText = notTransferred + ": edit_file works on files of at most %d bytes. Use upload_file for a larger one."
)

// EditFileInput says which lines of a file to replace.
//
//	mcp.EditFileInput{SessionID: id, RemotePath: "/srv/app.conf", OldText: "port = 80", NewText: "port = 8080"}
type EditFileInput struct {
	SessionID  session.ID `json:"session_id" jsonschema:"a session_id from open_session or list_sessions"`
	RemotePath string     `json:"remote_path" jsonschema:"absolute path of the text file on the host"`
	OldText    string     `json:"old_text" jsonschema:"one or more whole lines to replace, exactly as in the file, that are there once. Empty to create a new file"`
	NewText    string     `json:"new_text" jsonschema:"the lines to put in their place, or the whole text of a new file. Empty to delete the old lines"`
}

func (EditFileInput) toolInput() {}

// NewEditFileTool returns the tool that changes a text file of a host. The user sees the
// changed lines before they approve, and can undo the edit later. It runs what the
// transfer gate prepared, and nothing else.
//
//	tools := []mcp.Tool{mcp.NewEditFileTool()}
func NewEditFileTool() Tool {
	text := toolText{
		name: EditFileName,
		description: "Replaces whole lines of a text file on the host of one of your sessions, or creates a text file. Prefer it to " +
			"commands such as sed or a redirection: the user sees the changed lines and can undo the edit later. It writes with the " +
			"login of the session and has no sudo. Files of at most 2 MB. The user approves each edit unless the host is in auto mode.",
		needsDecision: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input EditFileInput) (TransferOutput, error) {
		return runPlanned(ctx, client, input)
	})
}

// rewrite returns the content after the edit, or an *AgentError that says why there is
// none.
func (i EditFileInput) rewrite(before transfer.Snapshot) ([]byte, error) {
	if refusal := i.refusal(before); refusal != "" {
		return nil, &AgentError{Message: refusal}
	}
	text, count := i.NewText, 1
	if i.OldText != "" {
		text, count = replaceLines(string(before.Content), i.OldText, i.NewText)
	}
	switch {
	case count == 0:
		return nil, &AgentError{Message: editNoMatchText}
	case count > 1:
		return nil, &AgentError{Message: fmt.Sprintf(editManyText, count)}
	case len(text) > agentchange.MaxContentBytes:
		return nil, &AgentError{Message: fmt.Sprintf(editTooLargeText, agentchange.MaxContentBytes)}
	case before.Exists && text == string(before.Content):
		return nil, &AgentError{Message: editSameText}
	}
	return []byte(text), nil
}

func (i EditFileInput) refusal(before transfer.Snapshot) string {
	switch {
	case !before.Exists && i.OldText != "":
		return editMissingText
	case before.IsUnreadable:
		return editUnreadText
	case before.Exists && before.Content == nil:
		return fmt.Sprintf(editTooLargeText, agentchange.MaxContentBytes)
	case before.Size > 0 && i.OldText == "":
		return editExistsText
	case !linediff.IsText(before.Content) || !linediff.IsText([]byte(i.NewText)):
		return editBinaryText
	default:
		return ""
	}
}

// replaceLines replaces the lines old, and tells how often they are in text. Only whole
// lines count: with parts of one, an agent could guess a secret of the file letter by
// letter from the answers, without the user being asked (issue #91). In a file with
// Windows line ends, the line ends of the agent stand for those.
func replaceLines(text, old, replacement string) (string, int) {
	if strings.Contains(text, "\r\n") && !strings.Contains(old, "\r") {
		old, replacement = withCarriageReturns(old), withCarriageReturns(replacement)
	}
	search := lineSearch{text: text, old: trimLineBreak(old)}
	start, count := search.run()
	if count != 1 {
		return "", count
	}
	end := start + len(search.old)
	if replacement == "" {
		return text[:start] + strings.TrimPrefix(strings.TrimPrefix(text[end:], "\r"), "\n"), 1
	}
	return text[:start] + trimLineBreak(replacement) + text[end:], 1
}

func withCarriageReturns(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
}

func trimLineBreak(text string) string {
	return strings.TrimSuffix(strings.TrimSuffix(text, "\n"), "\r")
}

type lineSearch struct{ text, old string }

// run returns where the last match starts and how many there are.
func (s lineSearch) run() (start, count int) {
	for at := 0; at < len(s.text); {
		if s.matches(at) {
			start, count = at, count+1
		}
		next := strings.IndexByte(s.text[at:], '\n')
		if next < 0 {
			break
		}
		at += next + 1
	}
	return start, count
}

// matches is only asked about the start of a line.
func (s lineSearch) matches(at int) bool {
	rest, isThere := strings.CutPrefix(s.text[at:], s.old)
	return isThere && (rest == "" || rest[0] == '\n' || strings.HasPrefix(rest, "\r\n"))
}
