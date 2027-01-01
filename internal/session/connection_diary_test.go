package session_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// notedConnection is one call to FakeConnectionBook.
type notedConnection struct {
	id      host.ID
	address string
	port    int
}

// FakeConnectionBook keeps what it was told. Err fails every call.
type FakeConnectionBook struct {
	Err   error
	mutex sync.Mutex
	noted []notedConnection
}

func (f *FakeConnectionBook) NoteConnection(_ context.Context, id host.ID, address string, port int, at time.Time) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if at.IsZero() {
		return errors.New("invalid time: expected when the session opened")
	}
	f.noted = append(f.noted, notedConnection{id, address, port})
	return f.Err
}

func openFrom(t *testing.T, registry *session.Registry, origin session.Origin) {
	t.Helper()
	_, err := registry.Open(context.Background(), origin, session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "web", Port: 22}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "x"}, Size: ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
}

func TestConnectionDiaryNotesWhatTheUserOpens(t *testing.T) {
	registry, book, told := registryOfServerThatSays(t, ""), &FakeConnectionBook{}, 0
	diary := session.NewConnectionDiary(registry, book, func() { told++ })
	openFrom(t, registry, session.Origin{HostID: "h1", Opener: session.OpenerUser})
	diary.Close()
	want := notedConnection{"h1", "web", 22}
	if len(book.noted) != 1 || book.noted[0] != want || told != 1 {
		t.Errorf("noted = %+v, told %d times; want %+v, told once", book.noted, told, want)
	}
}

func TestConnectionDiaryLeavesOutTheRest(t *testing.T) {
	registry, book := registryOfServerThatSays(t, ""), &FakeConnectionBook{}
	diary := session.NewConnectionDiary(registry, book, func() { t.Error("changed() was called") })
	openFrom(t, registry, session.Origin{HostID: "h1", Opener: session.OpenerAgent})
	openFrom(t, registry, session.Origin{Opener: session.OpenerUser})
	diary.Close()
	openFrom(t, registry, session.Origin{HostID: "h1", Opener: session.OpenerUser})
	if len(book.noted) != 0 {
		t.Errorf("noted = %+v, want nothing of the agent, of a server not saved or after Close", book.noted)
	}
}

func TestConnectionDiaryDoesNotTellWhatItCouldNotKeep(t *testing.T) {
	registry, book := registryOfServerThatSays(t, ""), &FakeConnectionBook{Err: errors.New("disk full")}
	diary := session.NewConnectionDiary(registry, book, func() { t.Error("changed() was called") })
	openFrom(t, registry, session.Origin{HostID: "h1", Opener: session.OpenerUser})
	diary.Close()
}

func TestConnectionDiaryLeavesOutProgramsOfAnOpenConnection(t *testing.T) {
	desk, book := newProgramDesk(t), &FakeConnectionBook{}
	diary := session.NewConnectionDiary(desk.registry, book, func() { t.Error("changed() was called") })
	desk.open(t)
	diary.Close()
}
