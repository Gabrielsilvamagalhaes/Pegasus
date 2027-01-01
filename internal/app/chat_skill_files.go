package app

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/skillfiles"
)

// skillChooser tells which skills the user chose. *chat.Colleague implements it.
type skillChooser interface {
	ChosenSkill(name string) (chat.ChosenSkill, error)
}

// chatSkillFiles is the mcp.SkillReader of one agent of the chat.
type chatSkillFiles struct {
	chosen  skillChooser
	library skillfiles.Library
}

// What an agent reads when it gets no file.
const (
	skillNotChosenText = "The user did not choose the skill %q in this chat. Only files of a chosen skill can be read"
	skillNoFolderText  = "The skill %q has no folder that Pegasus can find, so there is nothing to read beside what you were given"
	skillNoFileText    = "There is no file %q in the skill. Leave path out to list its files"
	skillSecretText    = "%q looks like a key or a password file, which is not read. Do not ask the user to paste it"
	skillNoTextText    = "%q is no text, and only text can be read"
	skillEmptyText     = "%q is empty"
	skillTooLargeText  = "%q is too large to read: expected at most %d bytes of text"
	skillFilesCutText  = "There are more files: give a folder as path to list what is in it"
)

// ReadSkillFile implements mcp.SkillReader.
func (c chatSkillFiles) ReadSkillFile(input mcp.ReadSkillFileInput) (mcp.ReadSkillFileOutput, error) {
	page, err := c.look(input)
	if err != nil {
		return mcp.ReadSkillFileOutput{}, unreadSkillFile(input, err)
	}
	output := mcp.ReadSkillFileOutput{Text: page.Text, NextOffset: page.Next, Files: page.Files}
	if page.IsCut {
		output.Notice = skillFilesCutText
	}
	return output, nil
}

func (c chatSkillFiles) look(input mcp.ReadSkillFileInput) (skillfiles.Page, error) {
	chosen, err := c.chosen.ChosenSkill(input.Skill)
	if err != nil {
		return skillfiles.Page{}, err
	}
	folder, err := c.library.Find(skillfiles.Skill{Name: chosen.Name, PluginFolder: chosen.PluginFolder})
	if err != nil {
		return skillfiles.Page{}, err
	}
	return folder.Look(input.Path, input.Offset)
}

func unreadSkillFile(input mcp.ReadSkillFileInput, err error) error {
	switch {
	case errors.Is(err, chat.ErrSkillNotChosen):
		return &mcp.AgentError{Message: fmt.Sprintf(skillNotChosenText, input.Skill)}
	case errors.Is(err, skillfiles.ErrNoFolder):
		return &mcp.AgentError{Message: fmt.Sprintf(skillNoFolderText, input.Skill)}
	case errors.Is(err, skillfiles.ErrNoFile):
		return &mcp.AgentError{Message: fmt.Sprintf(skillNoFileText, input.Path)}
	default:
		return unusableSkillFile(input.Path, err)
	}
}

// unusableSkillFile is for a file that is there.
func unusableSkillFile(path string, err error) error {
	switch {
	case errors.Is(err, attachment.ErrSecret):
		return &mcp.AgentError{Message: fmt.Sprintf(skillSecretText, path)}
	case errors.Is(err, attachment.ErrKind), errors.Is(err, attachment.ErrTooLarge):
		return &mcp.AgentError{Message: fmt.Sprintf(skillNoTextText, path)}
	case errors.Is(err, attachment.ErrEmpty):
		return &mcp.AgentError{Message: fmt.Sprintf(skillEmptyText, path)}
	case errors.Is(err, attachment.ErrTextTooLarge):
		return &mcp.AgentError{Message: fmt.Sprintf(skillTooLargeText, path, attachment.MaxTextBytes)}
	default:
		return err
	}
}

// userSkills is where the `claude` that Pegasus starts looks too, as it gets the same
// environment. Without a home there are no skills of the user.
func userSkills() skillfiles.Library {
	home, err := os.UserHomeDir()
	if err != nil {
		slog.Warn("user_skills_not_found", "error", err.Error())
	}
	return skillfiles.NewLibrary(skillfiles.UserFolder(os.Getenv("CLAUDE_CONFIG_DIR"), home))
}
