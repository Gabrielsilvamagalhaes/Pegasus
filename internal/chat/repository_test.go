package chat_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func newRepository(t *testing.T) *chat.Repository {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "pegasus.db"), chat.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return chat.NewRepository(database)
}

func save(t *testing.T, chats *chat.Repository, summary chat.Summary, items ...chat.Item) {
	t.Helper()
	if err := chats.Save(context.Background(), summary, items); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
}

func TestSaveAddsAndReplacesItems(t *testing.T) {
	chats, code := newRepository(t), 2
	summary := chat.Summary{ID: "c1", Title: "The disk", UpdatedAt: 1}
	question := chat.Item{Kind: chat.KindUser, State: chat.StateDone, Text: "Is it full?"}
	command := chat.Item{Position: 1, Kind: chat.KindCommand, State: chat.StateRunning, Text: "df", Tool: "run_command", SessionID: "s1"}
	opened := chat.Item{
		Position: 2, Kind: chat.KindOpenedAgent, State: chat.StateDone, Text: "Compare", Tool: "2",
		Engine: chat.Engine{Model: "haiku", Effort: "low"},
	}
	save(t, chats, summary, question, command, opened)
	command.State, command.ExitCode, summary.UpdatedAt = chat.StateDone, &code, 2
	save(t, chats, summary, command)
	got, items, err := chats.Load(context.Background(), "c1")
	if err != nil || got != summary || !reflect.DeepEqual(items, []chat.Item{question, command, opened}) {
		t.Errorf("Load() = %+v, %+v, %v", got, items, err)
	}
}

func TestSaveKeepsTheDatabaseOfAQueryAndHowManyRowsItReturned(t *testing.T) {
	chats, rows := newRepository(t), 3
	query := chat.Item{
		Kind: chat.KindQuery, State: chat.StateDone, Text: "SELECT 1", Tool: "query_database",
		ConnectionID: "d1", Database: "shop", RowCount: &rows,
	}
	save(t, chats, chat.Summary{ID: "c1"}, query)
	if _, items, err := chats.Load(context.Background(), "c1"); err != nil || !reflect.DeepEqual(items, []chat.Item{query}) {
		t.Errorf("Load() = %+v, %v", items, err)
	}
}

func TestListHasTheLatestFirstAndDeleteForgetsAll(t *testing.T) {
	ctx, chats := context.Background(), newRepository(t)
	save(t, chats, chat.Summary{ID: "old", Title: "a", UpdatedAt: 1}, chat.Item{Text: "x"})
	save(t, chats, chat.Summary{ID: "new", Title: "b", UpdatedAt: 2})
	if got, err := chats.List(ctx); err != nil || len(got) != 2 || got[0].ID != "new" {
		t.Errorf("List() = %+v, %v", got, err)
	}
	if err := chats.Delete(ctx, "old"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, _, err := chats.Load(ctx, "old"); !errors.Is(err, chat.ErrUnknownChat) {
		t.Errorf("Load() error = %v, want an unknown chat", err)
	}
	save(t, chats, chat.Summary{ID: "old"})
	if _, items, err := chats.Load(ctx, "old"); err != nil || len(items) != 0 {
		t.Errorf("items = %+v, %v: the deleted ones are still there", items, err)
	}
}
