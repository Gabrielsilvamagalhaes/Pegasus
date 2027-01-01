package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeAuditLog returns what it holds, or fails with Err.
type FakeAuditLog struct {
	Page     audit.Page
	Recorded []audit.RecordedHost
	Err      error
	Asked    audit.Query
}

func (f *FakeAuditLog) List(_ context.Context, query audit.Query) (audit.Page, error) {
	f.Asked = query
	return f.Page, f.Err
}

func (f *FakeAuditLog) Hosts(context.Context) ([]audit.RecordedHost, error) {
	return f.Recorded, f.Err
}

func TestAuditServiceShowsCommandsWithNothingHidden(t *testing.T) {
	code := 2
	log := &FakeAuditLog{Page: audit.Page{More: true, Entries: []audit.Entry{{
		ID: 3, At: time.UnixMilli(1000), Attempt: audit.Attempt{HostName: "web-1", Command: "ls\u202e"},
		Result: audit.Result{Outcome: audit.OutcomeCompleted, ExitCode: &code},
	}}}}
	page, err := NewAuditService(log).ListAuditEntries(t.Context(), "h", 9)
	if err != nil || !page.More || log.Asked != (audit.Query{HostID: host.ID("h"), Before: 9}) {
		t.Fatalf("ListAuditEntries() = %+v, %v after asking %+v", page, err, log.Asked)
	}
	got := page.Entries[0]
	if got.At != 1000 || *got.ExitCode != 2 || len(got.Parts) != 2 || got.Parts[1].Text != `\u202e` || !got.Parts[1].Escaped {
		t.Errorf("entry = %+v", got)
	}
}

func TestAuditServiceListsTheRecordedHosts(t *testing.T) {
	log := &FakeAuditLog{Recorded: []audit.RecordedHost{{ID: "h", Name: "web-1"}}}
	recorded, err := NewAuditService(log).ListAuditHosts(t.Context())
	if err != nil || len(recorded) != 1 || recorded[0].Name != "web-1" {
		t.Errorf("ListAuditHosts() = %+v, %v", recorded, err)
	}
}

// FakeInterruptedLog counts the calls, which fail with Err.
type FakeInterruptedLog struct {
	Calls int
	Err   error
}

func (f *FakeInterruptedLog) CloseInterrupted(context.Context) (int64, error) {
	f.Calls++
	return 0, f.Err
}

func TestStartupClosesTheEntriesOfAnEarlierRun(t *testing.T) {
	for _, err := range []error{nil, errors.New("disk full")} {
		log := &FakeInterruptedLog{Err: err}
		if closeInterruptedEntries(t.Context(), log); log.Calls != 1 {
			t.Errorf("%d calls, want one", log.Calls)
		}
	}
}

// f87: the commands of the first application still run, and it hears how they end.
func TestASecondApplicationLeavesTheEntriesOfTheFirstAlone(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	for number, want := range []int{1, 0} {
		log := &FakeInterruptedLog{}
		service := NewAgentBridgeService(journaledServer{mcp.NewServer(mcp.Setup{}), log}, &FakeAgentAccess{}, socket)
		if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
			t.Fatalf("ServiceStartup() error = %v", err)
		}
		defer func() {
			_ = service.ServiceShutdown()
			if log.Calls != want {
				t.Errorf("application %d closed the entries %d times, want %d", number+1, log.Calls, want)
			}
		}()
	}
}

func TestAuditServiceFailuresCarryACode(t *testing.T) {
	service := NewAuditService(&FakeAuditLog{Err: errors.New("disk full")})
	_, listError := service.ListAuditEntries(t.Context(), "", 0)
	_, hostError := service.ListAuditHosts(t.Context())
	for _, err := range []error{listError, hostError} {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != codeAuditStorage {
			t.Errorf("error = %v, want the code %q", err, codeAuditStorage)
		}
	}
}

func TestAnAuditEntryShowsWhatHidesInASessionID(t *testing.T) {
	shown := shownEntry(audit.Entry{Attempt: audit.Attempt{SessionID: "a\u202eb"}})
	if len(shown.Session) != 3 || !shown.Session[1].Escaped {
		t.Errorf("Session = %+v, want the mark escaped", shown.Session)
	}
}

func TestAnAuditEntrySaysThatItIsAnInput(t *testing.T) {
	for _, isInput := range []bool{false, true} {
		for _, isShared := range []bool{false, true} {
			shown := shownEntry(audit.Entry{Attempt: audit.Attempt{IsInput: isInput, Shared: isShared}})
			if shown.IsInput != isInput || shown.Shared != isShared {
				t.Errorf("IsInput = %t and Shared = %t, want %t and %t", shown.IsInput, shown.Shared, isInput, isShared)
			}
		}
	}
}

func TestTheAuditLogShowsTheLinesOfAQuery(t *testing.T) {
	shown := shownEntry(audit.Entry{Command: "SELECT 1\nFROM a", IsQuery: true, DatabaseName: "storefront"})
	want := []session.CommandPart{{Text: "SELECT 1\nFROM a"}}
	if !shown.IsQuery || shown.DatabaseName != "storefront" || !slices.Equal(shown.Parts, want) {
		t.Errorf("shownEntry() = %+v, want the query of storefront as it is", shown)
	}
}
