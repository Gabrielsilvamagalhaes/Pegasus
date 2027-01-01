package chat_test

import (
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

func TestAnAgentReadsOnlySkillsThatTheUserChoseInItsChat(t *testing.T) {
	f := severalAgents(t, 2)
	f.ask(t, 1, "/superpowers:brainstorming a name")
	f.waitState(t, 1, chat.AgentDone)
	f.ask(t, 1, "/disk-check /var")
	f.waitState(t, 1, chat.AgentDone)
	f.ask(t, 2, "use /disk-check")
	f.waitState(t, 2, chat.AgentDone)
	first, second := f.doors.Of(1), f.doors.Of(2)
	for _, want := range []chat.ChosenSkill{
		{Name: "disk-check"}, {Name: "superpowers:brainstorming", PluginFolder: "/plugins/superpowers"},
	} {
		if got, err := first.ChosenSkill("/" + want.Name); err != nil || got != want {
			t.Errorf("ChosenSkill(%q) = %+v, %v", want.Name, got, err)
		}
	}
	for _, name := range []string{"apart", "", "/"} {
		if _, err := first.ChosenSkill(name); !errors.Is(err, chat.ErrSkillNotChosen) {
			t.Errorf("ChosenSkill(%q) error = %v", name, err)
		}
	}
	if _, err := second.ChosenSkill("disk-check"); !errors.Is(err, chat.ErrSkillNotChosen) {
		t.Errorf("a skill of another agent: error = %v", err)
	}
	f.chatOf(t, 1)
	f.New()
	if _, err := first.ChosenSkill("disk-check"); !errors.Is(err, chat.ErrSkillNotChosen) {
		t.Errorf("a skill of an earlier chat: error = %v", err)
	}
}
