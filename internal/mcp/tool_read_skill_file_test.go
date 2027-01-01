package mcp

import (
	"encoding/json"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// FakeSkillReader has one file, in the skill "disk-check".
type FakeSkillReader struct{}

func (FakeSkillReader) ReadSkillFile(input ReadSkillFileInput) (ReadSkillFileOutput, error) {
	if input.Skill != "disk-check" || input.Path != "a.md" {
		return ReadSkillFileOutput{}, &AgentError{Message: "no such file"}
	}
	return ReadSkillFileOutput{Text: "first page", NextOffset: input.Offset + 10}, nil
}

func TestReadSkillFile(t *testing.T) {
	agent := serveDoor(t, NewServer(Setup{}), Door{Tools: []Tool{NewReadSkillFileTool(FakeSkillReader{})}})
	for path, want := range map[string]string{"a.md": `{"next_offset":15,"text":"first page"}`, "b.md": "no such file"} {
		result, err := agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
			Name: string(ReadSkillFileName), Arguments: map[string]any{"skill": "disk-check", "path": path, "offset": 5},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := json.Marshal(result); result.IsError != (path == "b.md") || !strings.Contains(string(got), want) {
			t.Errorf("read_skill_file(%q) = %s, want %s", path, got, want)
		}
	}
}
