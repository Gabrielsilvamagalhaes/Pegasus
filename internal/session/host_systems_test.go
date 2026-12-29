package session_test

import (
	"context"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeSystemBook keeps one system and says when it was read.
type FakeSystemBook struct {
	mutex sync.Mutex
	known host.System
	saved []host.System
	read  chan struct{}
}

func (f *FakeSystemBook) System(context.Context, host.ID) (host.System, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.read <- struct{}{}
	return f.known, nil
}

func (f *FakeSystemBook) SetSystem(_ context.Context, _ host.ID, _ string, _ int, system host.System) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.known, f.saved = system, append(f.saved, system)
	return nil
}

func openOnServerThatSays(t *testing.T, registry *session.Registry, id host.ID) {
	t.Helper()
	_, err := registry.Open(context.Background(), session.Origin{HostID: id, Opener: session.OpenerUser}, session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "web", Port: 22}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "x"}, Size: ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
}

func registryOfServerThatSays(t *testing.T, answer string) *session.Registry {
	t.Helper()
	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell(), ExecOutput: answer}
	registry := session.NewRegistry(&sshtest.FakeSSHDialer{Connection: connection}, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	return registry
}

func TestHostSystemsKeepsTheAnswerAndTells(t *testing.T) {
	registry := registryOfServerThatSays(t, "ID=ubuntu\n")
	book, changed := &FakeSystemBook{read: make(chan struct{}, 1)}, make(chan struct{})
	systems := session.NewHostSystems(registry, book, func() { close(changed) })
	openOnServerThatSays(t, registry, "h1")
	<-changed
	systems.Close()
	if len(book.saved) != 1 || book.saved[0] != "ubuntu" {
		t.Errorf("saved = %v, want ubuntu once", book.saved)
	}
}

func TestHostSystemsKeepsNothing(t *testing.T) {
	cases := map[string]struct {
		answer string
		known  host.System
	}{
		"known already":         {"ID=ubuntu\n", "debian"},
		"says nothing":          {"hello\n", ""},
		"refuses every command": {"", ""},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			registry := registryOfServerThatSays(t, test.answer)
			book := &FakeSystemBook{known: test.known, read: make(chan struct{}, 1)}
			systems := session.NewHostSystems(registry, book, func() { t.Error("changed() was called") })
			openOnServerThatSays(t, registry, "h1")
			<-book.read
			systems.Close()
			if len(book.saved) != 0 {
				t.Errorf("saved = %v, want nothing", book.saved)
			}
		})
	}
}

func TestHostSystemsLeavesOutUnsavedHostsAndClosedOnes(t *testing.T) {
	registry := registryOfServerThatSays(t, "ID=ubuntu\n")
	book := &FakeSystemBook{read: make(chan struct{}, 1)}
	systems := session.NewHostSystems(registry, book, func() { t.Error("changed() was called") })
	openOnServerThatSays(t, registry, "")
	systems.Close()
	openOnServerThatSays(t, registry, "h1")
	if len(book.read) != 0 {
		t.Error("System() was called, want no question")
	}
}
