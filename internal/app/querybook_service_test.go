package app

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/querybook"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// FakeQueryHistory keeps what it is told, and fails with Err.
type FakeQueryHistory struct {
	Runs []querybook.Run
	Err  error
}

func (f *FakeQueryHistory) Remember(_ context.Context, _ database.ID, run querybook.Run) error {
	f.Runs = append(f.Runs, run)
	return f.Err
}

func TestWhatRunsIsRemembered(t *testing.T) {
	row := [][]mysql.Cell{{{Text: "1"}}}
	read := mysql.Result{Columns: []mysql.ResultColumn{{Name: "n"}}, Rows: row, HasMore: true, Milliseconds: 4}
	refused := &mysql.Failure{Kind: mysql.Refused, Params: map[string]string{"message": "No such table"}}
	tests := map[string]struct {
		result mysql.Result
		err    error
		query  mysql.Query
		want   []querybook.Run
	}{
		"rows":            {result: read, want: []querybook.Run{{Outcome: querybook.Read, Amount: 1, HasMore: true, Milliseconds: 4}}},
		"a change":        {result: mysql.Result{Changed: 3}, want: []querybook.Run{{Outcome: querybook.Changed, Amount: 3}}},
		"an error":        {err: refused, want: []querybook.Run{{Outcome: querybook.Failed, Message: "No such table"}}},
		"one stopped":     {err: &mysql.Failure{Kind: mysql.Stopped}, want: []querybook.Run{{Outcome: querybook.Stopped}}},
		"one not sent":    {err: &mysql.Failure{Kind: mysql.ReadOnly}},
		"one not allowed": {err: &mysql.Failure{Kind: mysql.EveryRow}},
		"more rows":       {result: read, query: mysql.Query{OnlyLast: true}},
	}
	for name, test := range tests {
		desk, history := newDatabaseDesk(t), &FakeQueryHistory{Err: errors.New("disk full")}
		desk.withHistory(history).connect(t)
		desk.opener.Client.Result, desk.opener.Client.Err = test.result, test.err
		test.query.Text, test.query.Database = "SELECT 1", "shop"
		_, err := desk.RunDatabaseQuery(t.Context(), desk.saved.ID, "query-1", test.query)
		if (err != nil) != (test.err != nil) {
			t.Errorf("%s: RunDatabaseQuery() error = %v; a history that fails is no reason to", name, err)
		}
		for index := range test.want {
			test.want[index].Text, test.want[index].Database = "SELECT 1", "shop"
		}
		if !reflect.DeepEqual(history.Runs, test.want) {
			t.Errorf("%s: remembered %+v, want %+v", name, history.Runs, test.want)
		}
	}
}

func TestQueryBookServiceSavesAndForgets(t *testing.T) {
	storage := sqlitedb.New(
		filepath.Join(t.TempDir(), "a.db"), host.Migrations(), database.Migrations(), querybook.Migrations())
	t.Cleanup(func() { _ = storage.Close() })
	connection, err := database.NewRepository(storage).Create(t.Context(), reportsDatabase())
	if err != nil {
		t.Fatal(err)
	}
	history := querybook.NewHistory(storage, time.Now)
	service := NewQueryBookService(querybook.NewSaved(storage), history)

	saved, err := service.SaveQuery(t.Context(), connection.ID, "", querybook.Details{Name: "a", Text: "SELECT 1"})
	if err != nil {
		t.Fatal(err)
	}
	if listed, err := service.SavedQueries(t.Context(), connection.ID); err != nil || listed[0] != saved {
		t.Errorf("SavedQueries() = %+v, %v", listed, err)
	}
	if err := service.DeleteSavedQuery(t.Context(), saved.ID); err != nil {
		t.Errorf("DeleteSavedQuery() error = %v", err)
	}
	if err := service.DeleteSavedQuery(t.Context(), saved.ID); databaseCode(err) != "querybook.not_found" {
		t.Errorf("DeleteSavedQuery() again: %v", err)
	}
	for _, text := range []string{"SELECT 1", "SELECT 2"} {
		if err := history.Remember(t.Context(), connection.ID, querybook.Run{Text: text, Outcome: querybook.Read}); err != nil {
			t.Fatal(err)
		}
	}
	runs, err := service.QueryHistory(t.Context(), connection.ID)
	if err != nil || len(runs) != 2 {
		t.Fatalf("QueryHistory() = %+v, %v", runs, err)
	}
	if err := service.RemoveQueryRun(t.Context(), connection.ID, runs[0].ID); err != nil {
		t.Errorf("RemoveQueryRun() error = %v", err)
	}
	if err := service.ForgetQueryHistory(t.Context(), connection.ID); err != nil {
		t.Errorf("ForgetQueryHistory() error = %v", err)
	}
	_ = storage.Close()
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := service.QueryHistory(ended, connection.ID); databaseCode(err) != codeQueryBookStorage {
		t.Errorf("QueryHistory() without a database: %v", err)
	}
}
