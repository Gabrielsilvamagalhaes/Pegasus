package chat

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestReadSkillsTakesTheAnswerToItsRequestAlone(t *testing.T) {
	for _, line := range []string{
		`{"type":"system","subtype":"init"}`, `no JSON`,
		`{"type":"control_response","response":{"request_id":"pegasus-stop"}}`,
	} {
		if skills, isAnswer := readSkills([]byte(line)); isAnswer {
			t.Errorf("readSkills(%s) = %+v, want no answer", line, skills)
		}
	}
	failed := `{"type":"control_response","response":{"subtype":"error","request_id":"pegasus-skills"}}`
	if skills, isAnswer := readSkills([]byte(failed)); !isAnswer || len(skills) != 0 {
		t.Errorf("readSkills(%s) = %+v, %v", failed, skills, isAnswer)
	}
}

func TestSkillsAmong(t *testing.T) {
	builtin := listedCommand{Name: "clear", IsBuiltin: true}
	grouped := listedCommand{Name: "ops:check", Description: "Check", Source: "user"}
	plugin := listedCommand{Name: "p:plan", Description: "(p) Plan"}
	tests := map[string]struct {
		commands []listedCommand
		want     []Skill
	}{
		"own first": {[]listedCommand{plugin, builtin, grouped}, []Skill{
			{Name: "ops:check", Description: "Check"}, {Name: "p:plan", Plugin: "p", Description: "Plan"},
		}},
		"a version that does not tell what is built in": {[]listedCommand{{Name: "clear"}, grouped}, []Skill{}},
		"no skills": {[]listedCommand{builtin}, []Skill{}},
	}
	for name, test := range tests {
		if got := skillsAmong(test.commands); !slices.Equal(got, test.want) || got == nil {
			t.Errorf("%s: skillsAmong() = %+v, want %+v", name, got, test.want)
		}
	}
}

// Without it "@" in a skill or in a directory of a server sends a file of this computer.
func TestTheChatReadsNoFileOfThisComputer(t *testing.T) {
	if !slices.Contains(chatEnvironment, "CLAUDE_CODE_DISABLE_ATTACHMENTS=1") {
		t.Errorf("environment = %q", chatEnvironment)
	}
	var settings map[string]bool
	if err := json.Unmarshal([]byte(chatSettings), &settings); err != nil || !settings["disableSkillShellExecution"] {
		t.Errorf("settings = %s, %v", chatSettings, err)
	}
}
