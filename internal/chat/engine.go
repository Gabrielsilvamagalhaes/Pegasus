package chat

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// Engine is the model that answers and how much it thinks before it does. What is empty
// is as Claude Code has it on this computer.
//
//	chat.Engine{Model: "sonnet", Effort: "high"}
type Engine struct {
	Model string
	// Effort is one of the levels Claude Code lists for the model.
	Effort string
}

// ErrInvalidEngine means a model or an effort that Claude Code cannot have listed.
var ErrInvalidEngine = errors.New("invalid model or effort")

// engineValue keeps a value from being read as another option of `claude`. The names of
// models and levels are of Claude Code, which refuses those it does not know.
var engineValue = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._:/@\[\]-]{0,255})?$`)

func (e Engine) check() error {
	for name, value := range map[string]string{"model": e.Model, "effort": e.Effort} {
		if !engineValue.MatchString(value) {
			return fmt.Errorf("%w: %s %q: expected a value that Claude Code lists", ErrInvalidEngine, name, value)
		}
	}
	return nil
}

func (e Engine) arguments() []string {
	var args []string
	if e.Model != "" {
		args = append(args, "--model", e.Model)
	}
	if e.Effort != "" {
		args = append(args, "--effort", e.Effort)
	}
	return args
}

// environment has the effort too: Claude Code takes the variable before the argument, so
// one of the user would win over what they chose in the chat
// (code.claude.com/docs/en/model-config, "Adjust effort level").
func (e Engine) environment() []string {
	if e.Effort == "" {
		return nil
	}
	return []string{"CLAUDE_CODE_EFFORT_LEVEL=" + e.Effort}
}

// choose has the next message answered by the engine, also one of another agent. The
// answer that is given now goes on.
func (c *Conversations) choose(engine Engine) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.engine = engine
}

// choose takes the engine of the last message of the user for every agent: one can be
// woken by another before the user writes to it.
func (t *Team) choose(engine Engine) {
	t.mu.Lock()
	t.engine = engine
	all := slices.Clone(t.seats)
	t.mu.Unlock()
	for _, s := range all {
		s.chats.choose(engine)
	}
}
