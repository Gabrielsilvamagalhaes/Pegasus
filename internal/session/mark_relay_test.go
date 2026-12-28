package session_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func openIntegrated(t *testing.T, observer session.Observer) (*session.Registry, session.ID) {
	t.Helper()
	server := &sessiontest.FakeIntegratedServer{Run: func(string, func(string)) int { return 0 }}
	registry := session.NewRegistry(server, observer)
	t.Cleanup(registry.Sessions().CloseAll)
	id, err := registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Credentials: session.TypedPassword{Password: "x"}, Size: ssh.WindowSize{Columns: 80, Rows: 24}, ShellIntegration: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return registry, id
}

func await(t *testing.T, awaited string, isThere func() bool) {
	t.Helper()
	for limit := time.Now().Add(5 * time.Second); !isThere(); time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("no %s within 5s", awaited)
		}
	}
}

func TestTheRegistryPassesMarksOn(t *testing.T) {
	observer := sessiontest.NewFakeObserver()
	registry, id := openIntegrated(t, observer)
	await(t, "first prompt", func() bool { return len(observer.Marks()) == 1 })
	if err := registry.Sessions().Write(id, []byte("ls\r")); err != nil {
		t.Fatal(err)
	}
	await(t, "second prompt", func() bool { return len(observer.Marks()) == 3 })
	kinds := []session.MarkKind{}
	for _, mark := range observer.Marks() {
		kinds = append(kinds, mark.Kind)
	}
	if want := []session.MarkKind{session.MarkPrompt, session.MarkLineStarted, session.MarkPrompt}; !slices.Equal(kinds, want) {
		t.Errorf("marks = %v, want %v", kinds, want)
	}
	last := observer.Marks()[2]
	if last.Directory != sessiontest.FakeDirectory || !strings.HasSuffix(observer.Output()[:last.Offset], "ls\r\n") {
		t.Errorf("last mark = %+v in %q, want it after the line", last, observer.Output())
	}
}

// plainObserver hides that FakeObserver knows marks.
type plainObserver struct{ session.Observer }

func TestAnObserverWithoutMarksGetsTheOutputAlone(t *testing.T) {
	observer := sessiontest.NewFakeObserver()
	openIntegrated(t, plainObserver{observer})
	await(t, "prompt", func() bool { return strings.Contains(observer.Output(), "\x1b[J\x1b[?2004h$ ") })
	if marks := observer.Marks(); len(marks) != 0 {
		t.Errorf("marks = %+v, want none", marks)
	}
}

func ExampleMarkObserver() {
	var observer session.MarkObserver = sessiontest.NewFakeObserver()
	marks := []session.Mark{{Offset: 2, Kind: session.MarkLineStarted}}
	observer.SessionMarkedOutput(context.Background(), "id", []byte("\r\nup 3 days"), marks)
	fmt.Println(observer.(*sessiontest.FakeObserver).Marks()[0].Kind)
	// Output: line_started
}
