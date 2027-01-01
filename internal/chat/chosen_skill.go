package chat

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// ErrSkillNotChosen means that no message of the chat begins with the skill.
var ErrSkillNotChosen = errors.New("the user did not choose the skill in this chat")

// ChosenSkill is a skill the user began a message with, and where to look for it.
//
//	chat.ChosenSkill{Name: "disk-check"}
type ChosenSkill struct {
	Name string
	// PluginFolder is empty for a skill of the user.
	PluginFolder string
}

// skillChosen goes by what the user wrote and not by what the agent says: a server could
// talk the agent into reading another skill.
func (c *Conversations) skillChosen(name string) (ChosenSkill, error) {
	name = strings.TrimPrefix(name, "/")
	c.mu.Lock()
	defer c.mu.Unlock()
	isChosen := slices.ContainsFunc(c.open.transcript.items, func(item Item) bool {
		return name != "" && item.Kind == KindUser && item.Tool == name
	})
	if !isChosen {
		return ChosenSkill{}, fmt.Errorf("%w: %q", ErrSkillNotChosen, name)
	}
	plugin, _, _ := strings.Cut(name, ":")
	if plugin == name {
		plugin = ""
	}
	return ChosenSkill{Name: name, PluginFolder: c.open.plugins[plugin]}, nil
}

// skillFileName is what the chat shows of a file of a skill: the path as the agent gave it.
func skillFileName(skill, file string) string {
	if path.IsAbs(file) {
		return file
	}
	return strings.TrimSuffix(strings.TrimPrefix(skill, "/")+"/"+file, "/")
}
