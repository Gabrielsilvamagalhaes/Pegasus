package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
)

// ErrSkillsUnread means that `claude` did not tell which skills the user has.
var ErrSkillsUnread = errors.New("the skills could not be read")

// skillsLimit is how long `claude` may take to list the skills. It starts for it.
const skillsLimit = 15 * time.Second

// Skill is something the user taught Claude Code, on their computer or with a plugin.
// It is instructions for the agent and gives it no tool.
//
//	chat.Skill{Name: "disk-check", Description: "Find what fills a disk", ArgumentHint: "[path]"}
type Skill struct {
	// Name is what the user writes after the slash. That of a plugin begins with the
	// name of the plugin and a colon.
	Name string `json:"name"`
	// Plugin is empty for a skill of the user.
	Plugin       string `json:"plugin"`
	Description  string `json:"description"`
	ArgumentHint string `json:"argumentHint"`
}

// skillShelf asks `claude` for the skills and keeps its last answer.
type skillShelf struct {
	mu     sync.Mutex
	isRead bool
	names  map[string]bool
}

func (s *skillShelf) keep(skills []Skill) {
	names := make(map[string]bool, len(skills))
	for _, skill := range skills {
		names[skill.Name] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.isRead, s.names = true, names
}

func (s *skillShelf) has(name string) (isSkill, isRead bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.names[name], s.isRead
}

// Skills asks Claude Code for the skills the user can choose, the user's own first. It
// starts a `claude` of its own that asks no model and is gone when this returns.
//
//	skills, err := chats.Skills(ctx)
func (c *Conversations) Skills(ctx context.Context) ([]Skill, error) {
	programs, err := c.programs.Programs()
	if err != nil {
		return nil, err
	}
	spec, err := skillsSpec(programs, c.directory)
	if err != nil {
		return nil, err
	}
	spec.patience = c.patience
	ctx, cancel := context.WithTimeout(ctx, skillsLimit)
	defer cancel()
	skills, err := askForSkills(ctx, spec)
	if err != nil {
		return nil, err
	}
	c.shelf.keep(skills)
	return skills, nil
}

func askForSkills(ctx context.Context, spec processSpec) ([]Skill, error) {
	// One slot each, and nothing waits to fill it: the first answer counts.
	answers, ends := make(chan []Skill, 1), make(chan string, 1)
	spec.onLine = func(line []byte) { answerSkills(line, answers) }
	spec.onEnd = func(printed string) { ends <- printed }
	running, err := startProcess(spec)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotStarted, err)
	}
	defer running.stop()
	running.send(listLine())
	select {
	case skills := <-answers:
		return skills, nil
	case printed := <-ends:
		return nil, fmt.Errorf("%w: claude ended: %s", ErrSkillsUnread, strings.TrimSpace(printed))
	case <-ctx.Done():
		return nil, fmt.Errorf("%w: %w", ErrSkillsUnread, ctx.Err())
	}
}

func answerSkills(line []byte, answers chan<- []Skill) {
	skills, isAnswer := readSkills(line)
	if !isAnswer {
		return
	}
	select {
	case answers <- skills:
	default:
	}
}

// chosenSkill returns the skill a message begins with, or an empty name: "/var is full"
// is a message like any other. The list is read when nobody asked for it yet, as after a
// restart. Without an answer the message goes as it is.
func (c *Conversations) chosenSkill(ctx context.Context, text string) string {
	name := commandName(text)
	if name == "" {
		return ""
	}
	isSkill, isRead := c.shelf.has(name)
	if !isRead {
		_, _ = c.Skills(ctx)
		isSkill, _ = c.shelf.has(name)
	}
	if !isSkill {
		return ""
	}
	return name
}

// commandName returns the first word of the text without its slash. A path has another
// slash, which no skill has in its name.
func commandName(text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return ""
	}
	name, isCommand := strings.CutPrefix(fields[0], "/")
	if !isCommand || strings.Contains(name, "/") {
		return ""
	}
	return name
}

// skillText is the text as Claude Code reads it: the command first and alone in front of
// what it takes.
func skillText(text, skill string) string {
	rest := strings.TrimPrefix(strings.TrimSpace(text), "/"+skill)
	return strings.TrimSpace("/" + skill + " " + strings.TrimSpace(rest))
}

// listedCommand is a command as `claude` lists it (recorded from 2.1.358).
type listedCommand struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ArgumentHint string `json:"argumentHint"`
	IsBuiltin    bool   `json:"builtin"`
	// Source is empty for a command of a plugin.
	Source string `json:"source"`
	// DescriptionEnding is what Claude Code added to the description.
	DescriptionEnding string `json:"descriptionEnding"`
}

// readSkills reads the answer to listLine, and reports false for any other line.
func readSkills(line []byte) ([]Skill, bool) {
	var read struct {
		Type     string `json:"type"`
		Response struct {
			RequestID string `json:"request_id"`
			Response  struct {
				Commands []listedCommand `json:"commands"`
			} `json:"response"`
		} `json:"response"`
	}
	if json.Unmarshal(line, &read) != nil || read.Type != "control_response" || read.Response.RequestID != listRequest {
		return nil, false
	}
	return skillsAmong(read.Response.Response.Commands), true
}

// skillsAmong leaves out what is built into Claude Code: that is about its own terminal
// and the code on this computer. A version that does not tell which those are lists
// nothing, rather than commands that change the chat.
func skillsAmong(commands []listedCommand) []Skill {
	own, ofPlugins, canTell := []Skill{}, []Skill{}, false
	for _, command := range commands {
		switch skill := command.skill(); {
		case command.IsBuiltin:
			canTell = true
		case skill.Plugin == "":
			own = append(own, skill)
		default:
			ofPlugins = append(ofPlugins, skill)
		}
	}
	if !canTell {
		return []Skill{}
	}
	return append(own, ofPlugins...)
}

func (l listedCommand) skill() Skill {
	skill := Skill{Name: l.Name, ArgumentHint: l.ArgumentHint}
	skill.Description = strings.TrimSuffix(l.Description, l.DescriptionEnding)
	plugin, _, isNamespaced := strings.Cut(l.Name, ":")
	if isNamespaced && l.Source == "" {
		skill.Plugin = plugin
		skill.Description = strings.TrimPrefix(skill.Description, "("+plugin+") ")
	}
	return skill
}

// skillsSpec describes the process that lists the skills. It gets no server and keeps
// nothing. It ends with its input too, so it does not outlive Pegasus.
func skillsSpec(programs claudecode.Programs, directory string) (processSpec, error) {
	return processIn(directory, programs.CLI, append(bareArguments(), "--no-session-persistence"))
}
