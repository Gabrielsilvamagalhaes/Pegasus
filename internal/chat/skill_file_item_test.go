package chat

import "testing"

func TestTheChatNamesTheFileOfASkillThatIsRead(t *testing.T) {
	for want, input := range map[string]ToolInput{
		"disk-check/references/a.md": {Skill: "/disk-check", Path: "references/a.md"},
		"p:plan/../../SHARED.md":     {Skill: "p:plan", Path: "../../SHARED.md"},
		"disk-check":                 {Skill: "disk-check"},
		"/home/me/x.md":              {Skill: "disk-check", Path: "/home/me/x.md"},
	} {
		item := itemOf(ToolCall{Tool: toolPrefix + readSkillFile, Input: input})
		if item.Kind != KindTool || item.Tool != readSkillFile || item.Text != want {
			t.Errorf("itemOf(%+v) = %+v, want %q", input, item, want)
		}
	}
}
