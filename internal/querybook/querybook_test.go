package querybook_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/querybook"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// FakeClock moves on by a minute each time it is read.
type FakeClock struct{ minutes int }

func (f *FakeClock) now() time.Time {
	f.minutes++
	return time.Unix(0, 0).Add(time.Duration(f.minutes) * time.Minute)
}

type book struct {
	saved       *querybook.Saved
	history     *querybook.History
	connections *database.Repository
	shop        database.ID
	staging     database.ID
}

func openBook(t *testing.T) book {
	t.Helper()
	storage := sqlitedb.New(
		filepath.Join(t.TempDir(), "a.db"), host.Migrations(), database.Migrations(), querybook.Migrations())
	t.Cleanup(func() { _ = storage.Close() })
	connections := database.NewRepository(storage)
	return book{
		saved: querybook.NewSaved(storage), history: querybook.NewHistory(storage, (&FakeClock{}).now),
		connections: connections, shop: connect(t, connections, "shop"), staging: connect(t, connections, "staging"),
	}
}

func connect(t *testing.T, connections *database.Repository, name string) database.ID {
	t.Helper()
	saved, err := connections.Create(t.Context(), database.Details{
		Name: name, Engine: database.MySQL, Reach: database.Directly, Address: "db.example.com", Port: 3306,
		Encryption: database.Verified, User: "app",
	})
	if err != nil {
		t.Fatal(err)
	}
	return saved.ID
}

func (b book) save(t *testing.T, connection database.ID, details querybook.Details) querybook.SavedQuery {
	t.Helper()
	saved, err := b.saved.Save(t.Context(), connection, "", details)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func (b book) names(t *testing.T, connection database.ID) []string {
	t.Helper()
	listed, err := b.saved.List(t.Context(), connection)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, query := range listed {
		names = append(names, query.Name)
	}
	return names
}

func (b book) ran(t *testing.T, connection database.ID) []querybook.RememberedRun {
	t.Helper()
	runs, err := b.history.List(t.Context(), connection)
	if err != nil {
		t.Fatal(err)
	}
	return runs
}

func (b book) remember(t *testing.T, connection database.ID, run querybook.Run) {
	t.Helper()
	if err := b.history.Remember(t.Context(), connection, run); err != nil {
		t.Fatal(err)
	}
}

func TestAQueryIsSavedForOneConnectionOrForAll(t *testing.T) {
	kept := openBook(t)
	sizes := kept.save(t, kept.shop, querybook.Details{Name: " sizes ", Text: "SHOW TABLE STATUS", Database: "shop", InAll: true})
	best := kept.save(t, kept.shop, querybook.Details{Name: "Best", Text: "SELECT 1", Database: "shop"})
	if sizes.Name != "sizes" || sizes.Database != "" || best.Database != "shop" {
		t.Errorf("saved %+v and %+v; want the spaces and the database of the first gone", sizes, best)
	}
	if got := kept.names(t, kept.shop); !reflect.DeepEqual(got, []string{"Best", "sizes"}) {
		t.Errorf("queries of the connection = %v", got)
	}
	if got := kept.names(t, kept.staging); !reflect.DeepEqual(got, []string{"sizes"}) {
		t.Errorf("queries of the other connection = %v", got)
	}
	best.InAll, best.Text = true, "SELECT 2"
	changed, err := kept.saved.Save(t.Context(), kept.shop, best.ID, best.Details)
	if err != nil || changed.ID != best.ID || changed.Text != "SELECT 2" {
		t.Errorf("Save() = %+v, %v", changed, err)
	}
	if got := kept.names(t, kept.staging); !reflect.DeepEqual(got, []string{"Best", "sizes"}) {
		t.Errorf("queries of the other connection after the change = %v", got)
	}
}

func TestAQueryThatCannotBeSavedSaysWhy(t *testing.T) {
	kept := openBook(t)
	kept.save(t, kept.shop, querybook.Details{Name: "Órders", Text: "SELECT 1"})
	tests := map[string]struct {
		id      querybook.SavedID
		details querybook.Details
		want    error
		code    string
	}{
		"no name":      {details: querybook.Details{Name: " ", Text: "SELECT 1"}, want: querybook.ErrInvalid, code: "querybook.invalid_name"},
		"a long name":  {details: querybook.Details{Name: strings.Repeat("é", 101), Text: "SELECT 1"}, want: querybook.ErrInvalid, code: "querybook.invalid_name"},
		"no text":      {details: querybook.Details{Name: "a", Text: "\n"}, want: querybook.ErrInvalid, code: "querybook.invalid_text"},
		"a name taken": {details: querybook.Details{Name: "óRDERS", Text: "SELECT 1"}, want: querybook.ErrNameTaken, code: "querybook.name_taken"},
		"one deleted":  {id: "gone", details: querybook.Details{Name: "a", Text: "SELECT 1"}, want: querybook.ErrNotFound, code: "querybook.not_found"},
	}
	for name, test := range tests {
		_, err := kept.saved.Save(t.Context(), kept.shop, test.id, test.details)
		var failure *querybook.Failure
		if !errors.Is(err, test.want) || !errors.As(err, &failure) || failure.FailureCode() != test.code {
			t.Errorf("%s: Save() error = %v, want %s", name, err, test.code)
		}
	}
	// The name is free in another connection.
	kept.save(t, kept.staging, querybook.Details{Name: "Órders", Text: "SELECT 1"})
}

func TestASavedQueryIsDeleted(t *testing.T) {
	kept := openBook(t)
	saved := kept.save(t, kept.shop, querybook.Details{Name: "a", Text: "SELECT 1"})
	if err := kept.saved.Delete(t.Context(), saved.ID); err != nil || len(kept.names(t, kept.shop)) != 0 {
		t.Errorf("Delete() error = %v", err)
	}
	if err := kept.saved.Delete(t.Context(), saved.ID); !errors.Is(err, querybook.ErrNotFound) {
		t.Errorf("Delete() again: %v, want ErrNotFound", err)
	}
}

func TestAQueryThatRunsAgainIsThereOnceAtTheTop(t *testing.T) {
	kept := openBook(t)
	kept.remember(t, kept.shop, querybook.Run{Text: "SELECT 1", Outcome: querybook.Failed, Message: "No such table"})
	kept.remember(t, kept.shop, querybook.Run{Text: "SELECT 2", Outcome: querybook.Stopped})
	last := querybook.Run{Text: "SELECT 1\n", Outcome: querybook.Read, Amount: 1000, HasMore: true, Milliseconds: 38}
	kept.remember(t, kept.shop, last)
	kept.remember(t, kept.staging, querybook.Run{Text: "SELECT 3", Outcome: querybook.Changed, Amount: 2})
	runs := kept.ran(t, kept.shop)
	last.Text = "SELECT 1"
	if len(runs) != 2 || runs[0].Run != last || runs[0].Times != 2 || runs[0].RanAt != 3*60_000 || runs[1].Text != "SELECT 2" {
		t.Errorf("List() = %+v", runs)
	}
}

func TestTheHistoryLeavesOutPasswordsAndWhatIsTooLong(t *testing.T) {
	kept := openBook(t)
	for _, text := range []string{" ", "CREATE USER a IDENTIFIED BY 'hunter2'", strings.Repeat("a", 100_001)} {
		kept.remember(t, kept.shop, querybook.Run{Text: text, Outcome: querybook.Changed})
	}
	if runs := kept.ran(t, kept.shop); len(runs) != 0 {
		t.Errorf("remembered %d queries, want none", len(runs))
	}
}

func TestTheHistoryKeepsTheLatest(t *testing.T) {
	kept := openBook(t)
	kept.remember(t, kept.staging, querybook.Run{Text: "SELECT 'other'", Outcome: querybook.Read})
	for number := range querybook.MaxRuns + 2 {
		kept.remember(t, kept.shop, querybook.Run{Text: fmt.Sprintf("SELECT %d", number), Outcome: querybook.Read})
	}
	runs := kept.ran(t, kept.shop)
	if len(runs) != querybook.MaxRuns || runs[len(runs)-1].Text != "SELECT 2" || len(kept.ran(t, kept.staging)) != 1 {
		t.Errorf("kept %d queries, the oldest %q", len(runs), runs[len(runs)-1].Text)
	}
}

func TestTheHistoryIsRemovedOneByOneOrWhole(t *testing.T) {
	kept := openBook(t)
	for _, text := range []string{"SELECT 1", "SELECT 2", "SELECT 3"} {
		kept.remember(t, kept.shop, querybook.Run{Text: text, Outcome: querybook.Read})
	}
	// The ID belongs to another connection, so nothing goes.
	first := kept.ran(t, kept.shop)[2].ID
	if err := kept.history.Remove(t.Context(), kept.staging, first); err != nil || len(kept.ran(t, kept.shop)) != 3 {
		t.Errorf("Remove() of another connection: %v", err)
	}
	if err := kept.history.Remove(t.Context(), kept.shop, first); err != nil || len(kept.ran(t, kept.shop)) != 2 {
		t.Errorf("Remove() error = %v", err)
	}
	if err := kept.history.Forget(t.Context(), kept.shop); err != nil || len(kept.ran(t, kept.shop)) != 0 {
		t.Errorf("Forget() error = %v", err)
	}
}

func TestAConnectionTakesItsQueriesWithIt(t *testing.T) {
	kept := openBook(t)
	kept.save(t, kept.shop, querybook.Details{Name: "mine", Text: "SELECT 1"})
	kept.save(t, kept.shop, querybook.Details{Name: "all", Text: "SELECT 1", InAll: true})
	kept.remember(t, kept.shop, querybook.Run{Text: "SELECT 1", Outcome: querybook.Read})
	if err := kept.connections.Delete(t.Context(), kept.shop); err != nil {
		t.Fatal(err)
	}
	if got := kept.names(t, kept.shop); !reflect.DeepEqual(got, []string{"all"}) || len(kept.ran(t, kept.shop)) != 0 {
		t.Errorf("left %v and %d that ran; want only the one of all connections", got, len(kept.ran(t, kept.shop)))
	}
}

func ExampleHistory_Remember() {
	folder, _ := os.MkdirTemp("", "querybook")
	defer func() { _ = os.RemoveAll(folder) }()
	storage := sqlitedb.New(
		filepath.Join(folder, "a.db"), host.Migrations(), database.Migrations(), querybook.Migrations())
	defer func() { _ = storage.Close() }()
	shop, _ := database.NewRepository(storage).Create(context.Background(), database.Details{
		Name: "shop", Engine: database.MySQL, Reach: database.Directly, Address: "localhost", Port: 3306,
		Encryption: database.Unencrypted, User: "app",
	})
	history := querybook.NewHistory(storage, time.Now)
	_ = history.Remember(context.Background(), shop.ID, querybook.Run{Text: "SELECT 1", Outcome: querybook.Read, Amount: 1})
	runs, _ := history.List(context.Background(), shop.ID)
	fmt.Println(runs[0].Text, runs[0].Times)
	// Output: SELECT 1 1
}
