package chat_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
)

func isRunning(now chat.Snapshot) bool {
	return len(now.Items) > 0 && now.Items[len(now.Items)-1].State == chat.StateRunning
}

// textsOf has what was written to the agent and what it said, without its commands.
func textsOf(items []chat.Item) []string {
	var texts []string
	for _, item := range items {
		if item.Kind != chat.KindCommand {
			texts = append(texts, item.Text)
		}
	}
	return texts
}

// busy returns a chat whose agent runs a command, with messages that wait.
func busy(t *testing.T, texts ...string) *fixture {
	t.Helper()
	f := newFixture(t)
	f.send(t, chattest.AskInSteps)
	f.waitFor(t, "command", isRunning)
	for _, text := range texts {
		f.send(t, text)
	}
	return f
}

func waitingTexts(now chat.Snapshot) []string {
	texts := []string{}
	for _, waiting := range now.Waiting {
		texts = append(texts, waiting.Text)
	}
	return texts
}

func TestMessagesWaitForTheNextStepAndAreReadInTheirOrder(t *testing.T) {
	f := busy(t, "first", "second")
	now := f.chats.Current()
	if got := waitingTexts(now); !slices.Equal(got, []string{"first", "second"}) || len(now.Items) != 2 {
		t.Fatalf("waiting = %v beside %d items, want both and nothing in the chat", got, len(now.Items))
	}
	f.send(t, chattest.EndStep)
	got := f.waitFor(t, "end of the answer", isIdle)
	want := []string{chattest.AskInSteps, "first", "second", chattest.EndStep, "I read: first, second, " + chattest.EndStep}
	if texts := textsOf(got.Items); !slices.Equal(texts, want) || len(got.Waiting) != 0 {
		t.Errorf("chat = %q, waiting %v, want %q", texts, got.Waiting, want)
	}
	if got.Items[1].State != chat.StateDone || got.Items[2].Kind != chat.KindUser {
		t.Errorf("items = %+v, want the messages after the command", got.Items)
	}
	if _, saved, _ := f.store.Load(context.Background(), got.ID); len(saved) != len(got.Items) {
		t.Errorf("saved %d items, want %d", len(saved), len(got.Items))
	}
}

func TestASkillWaitsForTheEndOfTheAnswerWithoutAnIdleMoment(t *testing.T) {
	f := busy(t, chattest.AskSkill)
	if waiting := f.chats.Current().Waiting; waiting[0].Skill != "disk-check" {
		t.Errorf("waiting = %+v, want the skill", waiting)
	}
	f.send(t, chattest.EndStep)
	got := f.waitFor(t, "end of both answers", isIdle)
	if last := got.Items[len(got.Items)-1].Text; !strings.HasPrefix(last, "You used: ") || len(got.Waiting) != 0 {
		t.Errorf("chat = %q", textsOf(got.Items))
	}
	f.heard.mu.Lock()
	defer f.heard.mu.Unlock()
	idle := slices.IndexFunc(f.heard.changes, func(change chat.Change) bool { return change.Turn == chat.TurnIdle })
	if before := f.heard.changes[idle]; len(before.Waiting) != 0 {
		t.Errorf("idle with %v waiting, want one turn until all is read", before.Waiting)
	}
}

func TestAMessageTakenBackIsNeverRead(t *testing.T) {
	f := busy(t, "never mind", "keep this")
	id := f.chats.Current().Waiting[0].ID
	message, err := f.chats.TakeBack(t.Context(), id)
	if err != nil || message.Text != "never mind" {
		t.Fatalf("TakeBack() = %+v, %v", message, err)
	}
	if _, err := f.chats.TakeBack(t.Context(), id); !errors.Is(err, chat.ErrAlreadyRead) {
		t.Errorf("TakeBack() again: error = %v", err)
	}
	f.send(t, chattest.EndStep)
	got := f.waitFor(t, "end of the answer", isIdle)
	if last := got.Items[len(got.Items)-1].Text; last != "I read: keep this, "+chattest.EndStep {
		t.Errorf("the agent says %q", last)
	}
}

func TestAMessageSentNowInterruptsTheStepAndTheOthersWait(t *testing.T) {
	f := busy(t, "later", chattest.AskInSteps)
	if err := f.chats.SendNow(f.chats.Current().Waiting[1].ID); err != nil {
		t.Fatal(err)
	}
	got := f.waitFor(t, "answer to the urgent message", func(now chat.Snapshot) bool {
		return len(now.Waiting) == 1 && isRunning(now)
	})
	if got.Items[1].State != chat.StateInterrupted || got.Items[2].Text != chattest.AskInSteps {
		t.Errorf("items = %+v, want the command cut off and then the message", got.Items)
	}
	if waiting := waitingTexts(got); waiting[0] != "later" || got.Failure != nil {
		t.Errorf("waiting = %v, failure %+v", waiting, got.Failure)
	}
	f.send(t, chattest.EndStep)
	f.waitFor(t, "end of the answer", isIdle)
	if err := f.chats.SendNow("gone"); !errors.Is(err, chat.ErrAlreadyRead) {
		t.Errorf("SendNow() of an unknown message: error = %v", err)
	}
}

func TestStopReturnsWhatWasNotReadAndBeginsNothing(t *testing.T) {
	f := busy(t, "one", "two")
	f.chats.Stop()
	got := f.waitFor(t, "stop", isIdle)
	if got.Failure == nil || got.Failure.Kind != chat.FailureStopped || len(got.Items) != 2 {
		t.Errorf("chat = %+v, want it stopped with nothing new in it", got)
	}
	if len(got.Waiting) != 2 || !got.Waiting[0].IsReturned || !got.Waiting[1].IsReturned {
		t.Fatalf("waiting = %+v, want both returned", got.Waiting)
	}
	if message, err := f.chats.TakeBack(t.Context(), got.Waiting[0].ID); err != nil || message.Text != "one" {
		t.Errorf("TakeBack() = %+v, %v", message, err)
	}
	if answer := f.ask(t, "again"); answer.Failure != nil || len(f.programs.Started(t)) != 1 {
		t.Errorf("chat = %+v, want it to go on in the same process", answer)
	}
}

func TestANewChatKeepsWhatTheOldOneNeverRead(t *testing.T) {
	f := busy(t, "still mine")
	got := f.chats.New()
	if len(got.Items) != 0 || len(got.Waiting) != 1 || !got.Waiting[0].IsReturned {
		t.Errorf("New() = %+v, want the message returned", got)
	}
}

func TestTheFilesOfAMessageComeBackWithIt(t *testing.T) {
	f := busy(t)
	files := diskFiles()
	if err := f.chats.Send(t.Context(), chat.Message{Attachments: files}); err != nil {
		t.Fatal(err)
	}
	waiting := f.chats.Current().Waiting[0]
	if len(waiting.Attachments) != len(files) {
		t.Errorf("waiting = %+v, want the names of the files", waiting)
	}
	message, err := f.chats.TakeBack(t.Context(), waiting.ID)
	isSame := func(a, b attachment.Content) bool { return a.ID == b.ID && string(a.Data) == string(b.Data) }
	if err != nil || !slices.EqualFunc(message.Attachments, files, isSame) {
		t.Errorf("TakeBack() = %+v, %v", message, err)
	}
}

func TestSendRefusesWhatCannotWait(t *testing.T) {
	f := busy(t)
	for range chat.MaxWaiting {
		f.send(t, "more")
	}
	if err := f.chats.Send(t.Context(), chat.Message{Text: "too many"}); !errors.Is(err, chat.ErrTooManyWaiting) {
		t.Errorf("error = %v, want ErrTooManyWaiting", err)
	}
}

func TestAnEarlierClaudeThatTellsNothingOfItsQueueGetsTheMessages(t *testing.T) {
	f := newFixture(t)
	f.programs.WithoutQueueNews(t)
	f.send(t, chattest.AskInSteps)
	f.waitFor(t, "command", isRunning)
	f.send(t, chattest.EndStep)
	got := f.waitFor(t, "end of the answer", isIdle)
	if len(got.Waiting) != 0 || !slices.Contains(textsOf(got.Items), chattest.EndStep) {
		t.Errorf("chat = %+v, want the message in it", got)
	}
}
