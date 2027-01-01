package audit

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// FakeWallClock gives each entry the next of Times, then the last one.
type FakeWallClock struct{ Times []time.Time }

func (f *FakeWallClock) Now() time.Time {
	now := f.Times[0]
	if len(f.Times) > 1 {
		f.Times = f.Times[1:]
	}
	return now
}

func openJournal(t *testing.T, path string) *Repository {
	t.Helper()
	database := sqlitedb.New(path, Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return NewRepository(database)
}

func newJournal(t *testing.T) *Repository {
	t.Helper()
	return openJournal(t, filepath.Join(t.TempDir(), "pegasus.db"))
}

func begin(t *testing.T, journal *Repository, attempt Attempt) EntryID {
	t.Helper()
	id, err := journal.Begin(context.Background(), attempt)
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	return id
}

func listed(t *testing.T, journal *Repository, query Query) Page {
	t.Helper()
	page, err := journal.List(context.Background(), query)
	if err != nil {
		t.Fatalf("List(%+v) error = %v", query, err)
	}
	return page
}

func TestEntriesSurviveReopeningWithTheirExactBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	at := time.Date(2026, 12, 27, 1, 2, 3, 0, time.UTC)
	journal := openJournal(t, path).WithClock(&FakeWallClock{Times: []time.Time{at}})
	command := "printf 'a\x00'\n\x1b[2J\u202e\xff"
	id := begin(t, journal, Attempt{ClientID: "c", SessionID: "s", HostID: "h", HostName: "web-1", Command: command, Shared: true})
	empty := begin(t, journal, Attempt{InvalidInput: true})
	code := 0
	if err := journal.Finish(context.Background(), id, Result{"approved", OutcomeCompleted, &code}); err != nil {
		t.Fatalf("Finish() error = %v", err)
	}
	entries := listed(t, openJournal(t, path), Query{}).Entries
	if len(entries) != 2 || entries[0].ID != empty || entries[0].Outcome != OutcomePending || entries[0].ExitCode != nil {
		t.Fatalf("entries = %+v, want the pending one first, without an exit code", entries)
	}
	got := entries[1]
	if got.Command != command || got.ExitCode == nil || *got.ExitCode != 0 || !got.At.Equal(at) ||
		got.Decision != "approved" || got.HostName != "web-1" || !got.Shared || entries[0].Shared || got.SessionID != "s" || got.ClientID != "c" {
		t.Errorf("entry = %+v, want it as recorded", got)
	}
}

func TestBeginBoundsWhatTheAgentChose(t *testing.T) {
	journal := newJournal(t)
	begin(t, journal, Attempt{SessionID: session.ID(strings.Repeat("x", 500)), Command: strings.Repeat("a", MaxCommandBytes+1)})
	got := listed(t, journal, Query{}).Entries[0]
	if len(got.Command) != MaxCommandBytes || !got.Cut || len(got.SessionID) != maxSessionBytes {
		t.Errorf("command of %d bytes, cut %v, session of %d bytes", len(got.Command), got.Cut, len(got.SessionID))
	}
}

func TestListPagesNewestFirstAndFiltersByHost(t *testing.T) {
	journal := newJournal(t).WithClock(&FakeWallClock{Times: []time.Time{time.UnixMilli(5)}})
	for range PageSize + 2 {
		begin(t, journal, Attempt{HostID: "a", HostName: "old"})
	}
	other := begin(t, journal, Attempt{HostID: "b", HostName: "beta"})
	first := listed(t, journal, Query{HostID: "a"})
	if len(first.Entries) != PageSize || !first.More || first.Entries[0].ID != other-1 {
		t.Fatalf("first page = %d entries, more %v", len(first.Entries), first.More)
	}
	rest := listed(t, journal, Query{HostID: "a", Before: first.Entries[PageSize-1].ID})
	if len(rest.Entries) != 2 || rest.More {
		t.Errorf("second page = %d entries, more %v, want the 2 oldest", len(rest.Entries), rest.More)
	}
	if every := listed(t, journal, Query{}); every.Entries[0].ID != other {
		t.Errorf("newest = %d, want %d", every.Entries[0].ID, other)
	}
}

func TestHostsNamesEachByItsLatestEntry(t *testing.T) {
	journal := newJournal(t)
	for _, attempt := range []Attempt{{HostID: "a", HostName: "zeta"}, {HostID: "a", HostName: "alpha"}, {}} {
		begin(t, journal, attempt)
	}
	hosts, err := journal.Hosts(context.Background())
	if err != nil || len(hosts) != 1 || hosts[0] != (RecordedHost{ID: "a", Name: "alpha"}) {
		t.Errorf("Hosts() = %+v, %v", hosts, err)
	}
}

func TestFinishFailsForAnEntryThatIsNotThere(t *testing.T) {
	if err := newJournal(t).Finish(context.Background(), 9, Result{Outcome: OutcomeNotRun}); err == nil {
		t.Error("Finish() error = nil, want one")
	}
}

func TestEntriesOfConcurrentClientsAreAllKept(t *testing.T) {
	journal := newJournal(t)
	var writing sync.WaitGroup
	for range 20 {
		writing.Go(func() {
			id, err := journal.Begin(context.Background(), Attempt{Command: "ls"})
			if err == nil {
				err = journal.Finish(context.Background(), id, Result{Outcome: OutcomeNotRun})
			}
			if err != nil {
				t.Error(err)
			}
		})
	}
	writing.Wait()
	if got := len(listed(t, journal, Query{}).Entries); got != 20 {
		t.Errorf("%d entries, want 20", got)
	}
}

func TestCommandsOfAnEarlierRunAreNotRunningForever(t *testing.T) {
	path, code := filepath.Join(t.TempDir(), "pegasus.db"), 0
	results := []Result{{"approved", OutcomeRunning, nil}, {"approved", OutcomeCompleted, &code}, {"denied", OutcomeNotRun, nil}}
	journal := openJournal(t, path)
	for _, result := range results {
		if err := journal.Finish(context.Background(), begin(t, journal, Attempt{}), result); err != nil {
			t.Fatal(err)
		}
	}
	begin(t, journal, Attempt{})
	reopened := openJournal(t, path)
	if closed, err := reopened.CloseInterrupted(context.Background()); closed != 2 || err != nil {
		t.Errorf("CloseInterrupted() = %d, %v; want two", closed, err)
	}
	got, decisions := []Outcome{}, []Decision{}
	for _, entry := range listed(t, reopened, Query{}).Entries {
		got, decisions = append(got, entry.Outcome), append(decisions, entry.Decision)
	}
	if want := []Outcome{OutcomeUnknown, OutcomeNotRun, OutcomeCompleted, OutcomeUnknown}; !slices.Equal(got, want) {
		t.Errorf("outcomes = %q, want %q", got, want)
	}
	if want := []Decision{"", "denied", "approved", "approved"}; !slices.Equal(decisions, want) {
		t.Errorf("decisions = %q, want them kept: %q", decisions, want)
	}
}

func TestAQueryIsRecordedWithItsConnection(t *testing.T) {
	journal := newJournal(t)
	attempt := Attempt{ClientID: "a", Command: "SELECT 1", IsQuery: true, DatabaseName: "storefront", HostID: "h", HostName: "db-primary"}
	begin(t, journal, attempt)
	begin(t, journal, Attempt{ClientID: "a", Command: "uptime"})
	entries := listed(t, journal, Query{}).Entries
	if len(entries) != 2 || entries[1].Attempt != attempt || entries[0].IsQuery || entries[0].DatabaseName != "" {
		t.Errorf("List() = %+v, want the query with its connection", entries)
	}
}
