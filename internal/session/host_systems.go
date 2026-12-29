package session

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// systemQuestionLimit is for a server that takes the command and never answers.
const systemQuestionLimit = 10 * time.Second

// SystemBook keeps what the server of each host runs. *host.Repository implements it.
type SystemBook interface {
	System(ctx context.Context, id host.ID) (host.System, error)
	SetSystem(ctx context.Context, id host.ID, address string, port int, system host.System) error
}

// HostSystems asks the server of a saved host what it runs, once, when a session opens
// on it. The answer picks the automatic icon of the host.
//
//	systems := session.NewHostSystems(registry, hosts, func() { emit("hosticons:changed") })
//	defer systems.Close()
type HostSystems struct {
	registry *Registry
	book     SystemBook
	changed  func()

	ctx  context.Context
	stop context.CancelFunc

	mutex   sync.Mutex
	closed  bool
	asking  map[host.ID]bool
	running sync.WaitGroup
}

// NewHostSystems follows the sessions of registry until Close. It calls changed after it
// kept an answer.
//
//	systems := session.NewHostSystems(registry, hosts, changed)
func NewHostSystems(registry *Registry, book SystemBook, changed func()) *HostSystems {
	ctx, stop := context.WithCancel(context.Background())
	systems := &HostSystems{
		registry: registry, book: book, changed: changed, ctx: ctx, stop: stop, asking: map[host.ID]bool{},
	}
	registry.OnOpened(systems.follow)
	return systems
}

// Close gives up on the questions still open and waits for them to end.
//
//	systems.Close()
func (h *HostSystems) Close() {
	h.mutex.Lock()
	h.closed = true
	h.mutex.Unlock()
	h.stop()
	h.running.Wait()
}

func (h *HostSystems) follow(entry Entry) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.closed || entry.HostID == "" || h.asking[entry.HostID] {
		return
	}
	h.asking[entry.HostID] = true
	h.running.Go(func() { h.askOnce(entry) })
}

func (h *HostSystems) askOnce(entry Entry) {
	err := h.ask(entry)
	h.mutex.Lock()
	delete(h.asking, entry.HostID)
	h.mutex.Unlock()
	// A host that was deleted or changed meanwhile has no use for the answer.
	if err != nil && h.ctx.Err() == nil && !errors.Is(err, host.ErrNotFound) {
		slog.Warn("host_system_unknown", "host_id", entry.HostID, "error", err.Error())
	}
}

func (h *HostSystems) ask(entry Entry) error {
	ctx, cancel := context.WithTimeout(h.ctx, systemQuestionLimit)
	defer cancel()
	known, err := h.book.System(ctx, entry.HostID)
	if err != nil || known != "" {
		return err
	}
	system, err := h.askServer(ctx, entry.SessionID)
	if err != nil || system == "" {
		return err // without an answer, asked again in the next session
	}
	if err := h.book.SetSystem(ctx, entry.HostID, entry.Address, entry.Port, system); err != nil {
		return err
	}
	h.changed()
	return nil
}

func (h *HostSystems) askServer(ctx context.Context, id ID) (host.System, error) {
	tunnel, err := h.registry.Tunnel(id)
	if err != nil {
		return "", err
	}
	answer, err := tunnel.Exec(ctx, host.SystemQuestion)
	return host.ReadSystem(answer), err
}
