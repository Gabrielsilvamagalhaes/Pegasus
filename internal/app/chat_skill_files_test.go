package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/skillfiles"
)

// FakeSkillChooser says that the user chose every skill but "other".
type FakeSkillChooser struct{}

func (FakeSkillChooser) ChosenSkill(name string) (chat.ChosenSkill, error) {
	if name == "other" {
		return chat.ChosenSkill{}, chat.ErrSkillNotChosen
	}
	return chat.ChosenSkill{Name: name}, nil
}

func TestAnAgentReadsTheFilesOfASkillAndWhyItCannot(t *testing.T) {
	own := t.TempDir()
	if err := os.Mkdir(filepath.Join(own, "disk"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"SKILL.md": "Read a.md", "a.md": "how to", "empty.md": "", "raw.bin": "\x00", ".env": "K=1", "large.txt": strings.Repeat("a", 300<<10),
	} {
		if err := os.WriteFile(filepath.Join(own, "disk", name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files := chatSkillFiles{chosen: FakeSkillChooser{}, library: skillfiles.NewLibrary(own)}
	if got, err := files.ReadSkillFile(mcp.ReadSkillFileInput{Skill: "disk", Path: "a.md"}); err != nil || got.Text != "how to" {
		t.Errorf("ReadSkillFile() = %+v, %v", got, err)
	}
	if got, err := files.ReadSkillFile(mcp.ReadSkillFileInput{Skill: "disk"}); err != nil || len(got.Files) != 6 {
		t.Errorf("ReadSkillFile() of the folder = %+v, %v", got, err)
	}
	for want, input := range map[string]mcp.ReadSkillFileInput{
		"did not choose": {Skill: "other"}, "no folder": {Skill: "gone"}, "no file": {Skill: "disk", Path: "../b.md"},
		"password file": {Skill: "disk", Path: ".env"}, "no text": {Skill: "disk", Path: "raw.bin"},
		"is empty": {Skill: "disk", Path: "empty.md"}, "too large": {Skill: "disk", Path: "large.txt"},
	} {
		var readable *mcp.AgentError
		_, err := files.ReadSkillFile(input)
		if !errors.As(err, &readable) || !strings.Contains(readable.Message, want) || strings.Contains(readable.Message, own) {
			t.Errorf("ReadSkillFile(%+v) error = %v, want %q", input, err, want)
		}
	}
}
