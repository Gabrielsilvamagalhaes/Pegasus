package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat/chattest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func TestMain(m *testing.M) { chattest.Main(m) }

// FakeChatHosts lets the agent use the hosts it lists, and fails with Err.
type FakeChatHosts struct {
	Allowed []host.Host
	Err     error
}

func (f *FakeChatHosts) ListAgentAllowed(context.Context) ([]host.Host, error) {
	return f.Allowed, f.Err
}

// FakeChatAccount answers with its fields, and has no models when Err is set.
type FakeChatAccount struct {
	Signed claudecode.SignIn
	Listed []claudecode.Model
	Err    error
}

func (f *FakeChatAccount) SignIn(context.Context) claudecode.SignIn { return f.Signed }

func (f *FakeChatAccount) Models(context.Context) ([]claudecode.Model, error) { return f.Listed, f.Err }

type chatFixture struct {
	service  *ChatService
	block    *FakeAgentBlock
	hosts    *FakeChatHosts
	store    *chattest.FakeStore
	programs *chattest.FakePrograms
	account  *FakeChatAccount
	files    *attachment.Shelf
	changes  chan struct{}
}

func newChatFixture(t *testing.T) *chatFixture {
	t.Helper()
	f := &chatFixture{
		block: &FakeAgentBlock{}, hosts: &FakeChatHosts{Allowed: []host.Host{{ID: "h1", Details: host.Details{Name: "web-1"}}}},
		store: &chattest.FakeStore{}, programs: chattest.NewPrograms(t), changes: make(chan struct{}, 1),
		account: &FakeChatAccount{Signed: claudecode.SignedOut}, files: &attachment.Shelf{},
	}
	folder := t.TempDir()
	chats := chat.NewTeam(func() *chat.Conversations { return chat.NewConversations(f.programs, f.store, folder) }, chattest.NewDoors())
	chats.OnChanged(func(chat.Change) {
		select {
		case f.changes <- struct{}{}:
		default:
		}
	})
	f.service = NewChatService(chats, f.hosts, f.block, f.account, f.files)
	t.Cleanup(func() { _ = f.service.ServiceShutdown() })
	return f
}

func (f *chatFixture) waitFor(t *testing.T, isWanted func(chat.Snapshot) bool) chat.Snapshot {
	t.Helper()
	timeout := time.After(20 * time.Second)
	for {
		if now := f.service.CurrentChat(); isWanted(now) {
			return now
		}
		select {
		case <-f.changes:
		case <-timeout:
			t.Fatalf("the chat stays at %+v", f.service.CurrentChat())
		}
	}
}

func isChatIdle(now chat.Snapshot) bool { return now.Turn == chat.TurnIdle }

func TestChatServiceNamesTheHostOfTheChosenTab(t *testing.T) {
	f := newChatFixture(t)
	message := ChatMessage{Text: "Is it full?", HostID: "h1", Directory: "/srv"}
	if err := f.service.SendChatMessage(t.Context(), message); err != nil {
		t.Fatalf("SendChatMessage() error = %v", err)
	}
	got := f.waitFor(t, isChatIdle)
	if want := `{"host_id":"h1","host_name":"web-1","directory":"/srv"}|Is it full?`; !strings.HasSuffix(got.Items[1].Text, want) {
		t.Errorf("the agent got %q, want %q at the end", got.Items[1].Text, want)
	}
	if got := f.service.ChatSignIn(t.Context()); got != claudecode.SignedOut {
		t.Errorf("ChatSignIn() = %q", got)
	}
}

func TestChatServiceGoesOnWithAndDeletesEarlierChats(t *testing.T) {
	f, ctx := newChatFixture(t), context.Background()
	if err := f.service.SendChatMessage(ctx, ChatMessage{Text: "hello"}); err != nil {
		t.Fatal(err)
	}
	first := f.waitFor(t, isChatIdle)
	if empty := f.service.StartNewChat(); len(empty.Items) != 0 {
		t.Errorf("StartNewChat() = %+v", empty)
	}
	earlier, err := f.service.EarlierChats(ctx)
	if err != nil || len(earlier) != 1 || earlier[0].Title != "hello" {
		t.Fatalf("EarlierChats() = %+v, %v", earlier, err)
	}
	if opened, err := f.service.OpenEarlierChat(ctx, first.ID); err != nil || len(opened.Items) != 2 {
		t.Errorf("OpenEarlierChat() = %+v, %v", opened, err)
	}
	if left, err := f.service.DeleteChat(ctx, first.ID); err != nil || left.ID == first.ID {
		t.Errorf("DeleteChat() = %+v, %v", left, err)
	}
}

func TestChatServiceListsTheModelsAndSendsTheChosenOne(t *testing.T) {
	f := newChatFixture(t)
	f.account.Listed = []claudecode.Model{{Name: "Opus 5.6"}, {Value: "sonnet", Name: "Sonnet 5.6"}}
	models, err := f.service.ChatModels(t.Context())
	if err != nil || len(models) != 2 {
		t.Fatalf("ChatModels() = %+v, %v", models, err)
	}
	if err := f.service.SendChatMessage(t.Context(), ChatMessage{Text: "hi", Model: "sonnet", Effort: "low"}); err != nil {
		t.Fatal(err)
	}
	f.waitFor(t, isChatIdle)
	if args := strings.Join(f.programs.Started(t)[0], " "); !strings.HasSuffix(args, "--model sonnet --effort low") {
		t.Errorf("claude was started with %q", args)
	}
	f.account.Err = claudecode.ErrModelsUnread
	if _, err := f.service.ChatModels(t.Context()); codeOf(err) != codeChatModels {
		t.Errorf("without models: error %v", err)
	}
	f.account.Err = &claudecode.CLIMissingError{Err: errors.New("not found")}
	if _, err := f.service.ChatModels(t.Context()); codeOf(err) != "claudecode.cli_missing" {
		t.Errorf("without claude: error %v", err)
	}
}

func TestChatServiceListsTheSkills(t *testing.T) {
	f := newChatFixture(t)
	if skills, err := f.service.ChatSkills(t.Context()); err != nil || len(skills) != len(chattest.Skills) {
		t.Errorf("ChatSkills() = %+v, %v", skills, err)
	}
	ended, end := context.WithCancel(t.Context())
	end()
	if _, err := f.service.ChatSkills(ended); codeOf(err) != codeChatSkillsUnread {
		t.Errorf("without an answer: error %v", err)
	}
}

func TestChatServiceCodesEveryRefusal(t *testing.T) {
	f, ctx := newChatFixture(t), context.Background()
	send := func(message ChatMessage) ErrorCode { return codeOf(f.service.SendChatMessage(ctx, message)) }
	if got := send(ChatMessage{Text: " "}); got != codeChatEmpty {
		t.Errorf("empty: code %q", got)
	}
	if got := send(ChatMessage{Text: strings.Repeat("a", chat.MaxMessageBytes+1)}); got != codeChatTooLong {
		t.Errorf("too long: code %q", got)
	}
	if got := send(ChatMessage{Text: "hi", HostID: "h2"}); got != codeChatHostNotAllowed {
		t.Errorf("host without access: code %q", got)
	}
	if _, err := f.service.OpenEarlierChat(ctx, "nowhere"); codeOf(err) != codeChatUnknown {
		t.Errorf("unknown chat: error %v", err)
	}
	if got := send(ChatMessage{Text: "hi", Model: "--help"}); got != codeChatEngine {
		t.Errorf("model that is an option: code %q", got)
	}
	f.programs.Err = &claudecode.CLIMissingError{Err: errors.New("not found")}
	if got := send(ChatMessage{Text: "hi"}); got != "claudecode.cli_missing" {
		t.Errorf("without claude: code %q", got)
	}
	f.programs.Err = nil
	f.store.FailWith(errors.New("disk full"))
	if got := send(ChatMessage{Text: "hi"}); got != codeChatStorage {
		t.Errorf("broken database: code %q", got)
	}
	if _, err := f.service.EarlierChats(ctx); codeOf(err) != codeChatStorage {
		t.Errorf("broken database: error %v", err)
	}
	f.block.Blocked = true
	if got := send(ChatMessage{Text: "hi"}); got != codeChatBlocked {
		t.Errorf("blocked agent: code %q", got)
	}
}

func TestThePanicButtonStopsTheAnswer(t *testing.T) {
	for name, saving := range map[string]error{"saved": nil, "not saved": errors.New("disk full")} {
		t.Run(name, func(t *testing.T) {
			f := newChatFixture(t)
			if err := f.service.SendChatMessage(t.Context(), ChatMessage{Text: chattest.AskSlow}); err != nil {
				t.Fatal(err)
			}
			f.waitFor(t, func(now chat.Snapshot) bool { return len(now.Items) == 2 })
			f.block.Err = saving
			panics := NewPanicService(f.block, FakeAgentInterrupter{}).withAnswers(f.service.StopChatAnswer)
			if err := panics.BlockAgent(t.Context()); (err == nil) != (saving == nil) {
				t.Errorf("BlockAgent() error = %v", err)
			}
			got := f.waitFor(t, isChatIdle)
			if got.Failure == nil || got.Failure.Kind != chat.FailureStopped {
				t.Errorf("failure = %+v, want stopped", got.Failure)
			}
		})
	}
}

func TestChatServiceTakesAWaitingMessageBackWithItsFiles(t *testing.T) {
	f := newChatFixture(t)
	if err := f.service.SendChatMessage(t.Context(), ChatMessage{Text: chattest.AskSlow}); err != nil {
		t.Fatal(err)
	}
	file, err := attachment.FromBytes("app.log", []byte("full"))
	if err != nil || f.files.Add(file, nil) != nil {
		t.Fatal(err)
	}
	with := ChatMessage{Text: "look", Attachments: []attachment.ID{file.ID}}
	if err := errors.Join(f.service.SendChatMessage(t.Context(), with), f.service.SendChatMessage(t.Context(), ChatMessage{Text: "last"})); err != nil {
		t.Fatal(err)
	}
	id := f.service.CurrentChat().Waiting[0].ID
	if err := f.service.TakeBackChatMessage(t.Context(), id); err != nil {
		t.Fatalf("TakeBackChatMessage() error = %v", err)
	}
	if _, err := f.files.Get(with.Attachments); err != nil {
		t.Errorf("the file is gone: %v", err)
	}
	if err := f.service.TakeBackChatMessage(t.Context(), id); codeOf(err) != codeChatAlreadyRead {
		t.Errorf("TakeBackChatMessage() again: error = %v", err)
	}
	if err := f.service.SendChatMessageNow(id); codeOf(err) != codeChatAlreadyRead {
		t.Errorf("SendChatMessageNow() of what was taken back: error = %v", err)
	}
}
