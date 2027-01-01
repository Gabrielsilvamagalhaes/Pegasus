package mcp

import "context"

// ReadSkillFileName is the name of the read_skill_file tool.
//
//	call.Tool == mcp.ReadSkillFileName
const ReadSkillFileName ToolName = "read_skill_file"

// SkillReader reads the files of the skills that the user chose for one agent. The tool
// over it belongs to the Door of that agent.
//
//	tools := []mcp.Tool{mcp.NewReadSkillFileTool(reader)}
type SkillReader interface {
	// ReadSkillFile fails with an *AgentError for anything else on the computer.
	ReadSkillFile(input ReadSkillFileInput) (ReadSkillFileOutput, error)
}

// ReadSkillFileInput says which file to read.
//
//	mcp.ReadSkillFileInput{Skill: "disk-check", Path: "references/mysql.md"}
type ReadSkillFileInput struct {
	Skill  string `json:"skill" jsonschema:"the name of the skill, as the user wrote it after the slash"`
	Path   string `json:"path,omitempty" jsonschema:"the file, from the base directory of the skill, or an absolute path. Leave it out, or give a folder, to list the files"`
	Offset int    `json:"offset,omitempty" jsonschema:"next_offset of the answer before, to go on with a long file"`
}

func (ReadSkillFileInput) toolInput() {}

// ReadSkillFileOutput has the text of a file or the files of a folder.
//
//	mcp.ReadSkillFileOutput{Text: "# MySQL\n"}
type ReadSkillFileOutput struct {
	Text       string   `json:"text,omitempty" jsonschema:"what is in the file"`
	NextOffset int      `json:"next_offset,omitempty" jsonschema:"only when the file goes on: the offset to read the rest from"`
	Files      []string `json:"files,omitempty" jsonschema:"of a folder: the files in it and below it"`
	Notice     string   `json:"notice,omitempty" jsonschema:"what to know about this result"`
}

func (ReadSkillFileOutput) toolOutput() {}

// NewReadSkillFileTool returns the tool that reads what a SKILL.md refers to. No approval
// is asked: the user chose the skill, and nothing else can be read.
//
//	door.Tools = []mcp.Tool{mcp.NewReadSkillFileTool(reader)}
func NewReadSkillFileTool(reader SkillReader) Tool {
	text := toolText{
		name: ReadSkillFileName,
		description: "Reads a text file that comes with a skill the user chose in this chat, or lists its files. It reads nothing " +
			"else on the computer of the user, and runs nothing.",
		readOnly: true,
	}
	return newTool(text, func(_ context.Context, _ ClientID, input ReadSkillFileInput) (ReadSkillFileOutput, error) {
		return reader.ReadSkillFile(input)
	})
}
