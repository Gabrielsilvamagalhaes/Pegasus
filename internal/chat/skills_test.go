package chat_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
)

func TestSkillsListsThoseOfTheUserAndOfPluginsAlone(t *testing.T) {
	f := newFixture(t)
	skills, err := f.chats.Skills(t.Context())
	if err != nil || !slices.Equal(skills, chattest.Skills) {
		t.Errorf("Skills() = %+v, %v, want %+v", skills, err, chattest.Skills)
	}
	args := strings.Join(f.programs.Started(t)[0], " ")
	for _, want := range []string{"--tools  --strict-mcp-config", `"disableSkillShellExecution":true`, "--no-session-persistence"} {
		if !strings.Contains(args, want) {
			t.Errorf("arguments = %q, want %q among them", args, want)
		}
	}
}

func TestSkillsTellsWhyItFailed(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := f.chats.Skills(ctx); !errors.Is(err, chat.ErrSkillsUnread) {
		t.Errorf("without an answer: error = %v", err)
	}
	f.programs.Err = errors.New("no claude")
	if _, err := f.chats.Skills(t.Context()); !errors.Is(err, f.programs.Err) {
		t.Errorf("without claude: error = %v", err)
	}
}

func TestSendUsesTheSkillTheMessageBeginsWith(t *testing.T) {
	for text, want := range map[string]struct{ skill, answer string }{
		chattest.AskSkill:            {"disk-check", "You used: |/disk-check /var"},
		"  /disk-check\n/var\nnow":   {"disk-check", "You used: |/disk-check /var\nnow"},
		"/disk-check":                {"disk-check", "You used: |/disk-check"},
		"/var is full":               {"", "You said: |/var is full"},
		"/var/log is full":           {"", "You said: |/var/log is full"},
		"/clear":                     {"", "You said: |/clear"},
		"/":                          {"", "You said: |/"},
		"use /disk-check on @backup": {"", "You said: |use /disk-check on @backup"},
	} {
		t.Run(text, func(t *testing.T) {
			got := newFixture(t).ask(t, text)
			answer := got.Items[1].Text
			verb, said := answer[:len("You used: ")], answer[strings.Index(answer, "|"):]
			if verb+said != want.answer || got.Items[0].Tool != want.skill || got.Items[0].Text != text {
				t.Errorf("answer = %q, asked = %+v, want %+v", answer, got.Items[0], want)
			}
		})
	}
}

func TestTheListOfSkillsIsReadOnceForMessages(t *testing.T) {
	f := newFixture(t)
	f.ask(t, "/var is full")
	f.ask(t, "/srv is full")
	if started := f.programs.Started(t); len(started) != 2 {
		t.Errorf("%d processes started, want the chat and one list: %q", len(started), started)
	}
}

func TestASkillThatRunsApartShowsWhatItCalls(t *testing.T) {
	got := newFixture(t).ask(t, chattest.AskForkedSkill)
	if got.Failure != nil || len(got.Items) != 3 {
		t.Fatalf("chat = %+v", got)
	}
	command := got.Items[1]
	if command.Kind != chat.KindCommand || command.Text != "hostname" || command.State != chat.StateDone {
		t.Errorf("command = %+v", command)
	}
	if got.Items[2].Text != "It is web-prod-1." {
		t.Errorf("answer = %+v", got.Items[2])
	}
}
