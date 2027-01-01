package chat_test

import (
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func member(number chat.AgentNumber, id chat.ID) chat.SavedAgent {
	return chat.SavedAgent{Number: number, ChatID: id, Title: string(id)}
}

func linked(t *testing.T, chats *chat.Repository, pairs ...[2]chat.SavedAgent) {
	t.Helper()
	for _, pair := range pairs {
		if err := chats.Link(t.Context(), pair[0], pair[1]); err != nil {
			t.Fatal(err)
		}
	}
}

func expectTeam(t *testing.T, chats *chat.Repository, id chat.ID, wanted ...chat.ID) {
	t.Helper()
	team, err := chats.TeamOf(t.Context(), id)
	got := []chat.ID{}
	for _, each := range team {
		got = append(got, each.ChatID)
	}
	if err != nil || !slices.Equal(got, wanted) {
		t.Errorf("TeamOf(%q) = %q, %v; want %q", id, got, err, wanted)
	}
}

func savedChats(t *testing.T, chats *chat.Repository, ids ...chat.ID) {
	t.Helper()
	for at, id := range ids {
		save(t, chats, chat.Summary{ID: id, Title: string(id), UpdatedAt: int64(at)})
	}
}

func TestChatsThatWroteToEachOtherAreATeam(t *testing.T) {
	chats := newRepository(t)
	savedChats(t, chats, "a", "b", "c", "alone")
	own := member(2, "b")
	own.OpenedBy, own.HasOwnEngine, own.Engine = 1, true, chat.Engine{Model: "haiku", Effort: "low"}
	linked(t, chats, [2]chat.SavedAgent{member(1, "a"), own}, [2]chat.SavedAgent{own, member(1, "a")}, [2]chat.SavedAgent{own, member(3, "c")})
	expectTeam(t, chats, "c", "a", "b", "c")
	expectTeam(t, chats, "alone")
	if team, _ := chats.TeamOf(t.Context(), "a"); len(team) != 3 || team[1].Engine != own.Engine || team[1].OpenedBy != 1 {
		t.Errorf("TeamOf() = %+v", team)
	}
	counts := map[chat.ID]int{}
	earlier, err := chats.List(t.Context())
	for _, each := range earlier {
		counts[each.ID] = each.Agents
	}
	if err != nil || counts["a"] != 3 || counts["alone"] != 1 {
		t.Errorf("List() counts %v, %v", counts, err)
	}
	if err := chats.Delete(t.Context(), "b"); err != nil {
		t.Fatal(err)
	}
	expectTeam(t, chats, "a", "a", "c")
}

func TestANewChatOfAnAgentLeavesTheTeamOfTheOldOneAlone(t *testing.T) {
	chats := newRepository(t)
	savedChats(t, chats, "old", "b", "new")
	linked(t, chats, [2]chat.SavedAgent{member(1, "old"), member(2, "b")}, [2]chat.SavedAgent{member(1, "new"), member(2, "b")})
	expectTeam(t, chats, "old", "old", "b")
	expectTeam(t, chats, "new", "new", "b")
	expectTeam(t, chats, "b", "new", "b")
}

// before returns the migrations up to the one that found the teams of earlier chats.
func before(t *testing.T, name string) fs.FS {
	t.Helper()
	files, err := fs.Glob(chat.Migrations(), "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	earlier := fstest.MapFS{}
	for _, file := range files {
		if content, _ := fs.ReadFile(chat.Migrations(), file); filepath.Base(file) < name {
			earlier[file] = &fstest.MapFile{Data: content}
		}
	}
	return earlier
}

func TestTheTeamsOfEarlierChatsAreFoundByTheirMessages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	old := sqlitedb.New(path, before(t, "0140"))
	handle, err := old.Handle(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := handle.Exec(`
		INSERT INTO chats VALUES ('a', 'a', 1), ('b', 'b', 2), ('c', 'c', 3), ('other', 'o', 4);
		INSERT INTO chat_items (chat_id, position, kind, state, body, tool, session_id) VALUES
			('a', 1, 'opened_agent', 'done', 'Compare', '2', ''), ('b', 0, 'from_agent', 'done', 'Compare', '1', ''),
			('a', 2, 'to_agent', 'done', 'Try', '3', ''), ('c', 0, 'from_agent', 'done', 'Try', '1', ''),
			('b', 2, 'to_agent', 'done', 'Which?', '1', ''), ('a', 4, 'from_agent', 'done', 'Which?', '2', ''),
			('a', 5, 'to_agent', 'failed', 'Lost', '4', ''), ('other', 0, 'from_agent', 'done', 'Lost', '1', '')`); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	database := sqlitedb.New(path, chat.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	chats := chat.NewRepository(database)
	expectTeam(t, chats, "a", "a", "b", "c")
	expectTeam(t, chats, "b", "a", "b", "c")
	expectTeam(t, chats, "other")
}
