package session

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// ConnectionBook keeps when the user last connected to each host. *host.Repository
// implements it.
type ConnectionBook interface {
	NoteConnection(ctx context.Context, id host.ID, address string, port int, at time.Time) error
}

// ConnectionDiary notes each connection that the user opens to a saved host. Those of the
// agent are left out, and so are the programs that run over an open connection.
//
//	diary := session.NewConnectionDiary(registry, hosts, func() { emit("lastconnections:changed") })
//	defer diary.Close()
type ConnectionDiary struct {
	book    ConnectionBook
	changed func()

	mutex   sync.Mutex
	closed  bool
	running sync.WaitGroup
}

// NewConnectionDiary follows the sessions of registry until Close. It calls changed after
// each connection it kept.
//
//	diary := session.NewConnectionDiary(registry, hosts, changed)
func NewConnectionDiary(registry *Registry, book ConnectionBook, changed func()) *ConnectionDiary {
	diary := &ConnectionDiary{book: book, changed: changed}
	registry.OnOpened(diary.follow)
	return diary
}

// Close stops following the sessions and waits for what is being written, so that quitting
// right after connecting loses nothing.
//
//	diary.Close()
func (d *ConnectionDiary) Close() {
	d.mutex.Lock()
	d.closed = true
	d.mutex.Unlock()
	d.running.Wait()
}

// follow writes on its own: the registry waits for its listeners to open the session.
func (d *ConnectionDiary) follow(entry Entry) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.closed || entry.HostID == "" || entry.Opener != OpenerUser || entry.Program.Kind != "" {
		return
	}
	at := time.Now()
	d.running.Go(func() { d.note(entry, at) })
}

func (d *ConnectionDiary) note(entry Entry, at time.Time) {
	err := d.book.NoteConnection(context.Background(), entry.HostID, entry.Address, entry.Port, at)
	if err == nil {
		d.changed()
		return
	}
	// A host that was deleted or changed meanwhile has no use for it.
	if !errors.Is(err, host.ErrNotFound) {
		slog.Warn("last_connection_not_kept", "host_id", entry.HostID, "error", err.Error())
	}
}
