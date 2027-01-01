package session

import (
	"context"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// Opener is who asked for a session.
//
//	origin := session.Origin{Opener: session.OpenerAgent}
type Opener string

// Who can open a session.
const (
	OpenerUser  Opener = "user"
	OpenerAgent Opener = "agent"
)

// Origin is what the caller of Registry.Open says about a session.
//
//	origin := session.Origin{HostID: saved.ID, Label: saved.Name, Opener: session.OpenerUser}
type Origin struct {
	// HostID is empty for a connection to no saved host.
	HostID host.ID
	// Label is the name shown for the session, and may be empty.
	Label  string
	Opener Opener
	// Private keeps a session of the user from every agent from its first moment.
	Private bool
	// Replaces is the lost session whose tab this one goes to, or empty.
	Replaces ID
}

// Entry is one registered session. It holds no secret, so it can cross to the
// frontend.
//
//	for _, entry := range registry.List() { show(entry.Label, entry.Address) }
type Entry struct {
	SessionID ID      `json:"sessionId"`
	HostID    host.ID `json:"hostId"`
	Label     string  `json:"label"`
	Address   string  `json:"address"`
	Port      int     `json:"port"`
	User      string  `json:"user"`
	Opener    Opener  `json:"opener"`
	// Program is what runs in place of the login shell, empty for that shell.
	Program Program `json:"program"`
	// Replaces is Origin.Replaces. That tab is waiting, so no other is to be made.
	Replaces ID `json:"replaces,omitempty"`
	// Shared is set by List for a session of the user that an agent has. The
	// interface hears of it as a ControlState.
	Shared bool `json:"-"`
	// startsPrivate is Origin.Private. What the user chose since is in shareBook.
	startsPrivate bool
}

// Registry knows which host every live session belongs to and who opened it.
// It owns the Service, which it observes to forget ended sessions, so sessions
// meant to be seen are opened through Registry.Open. It is safe for concurrent
// use.
//
//	registry := session.NewRegistry(dialer, observer)
//	id, err := registry.Open(ctx, session.Origin{Opener: session.OpenerUser}, request)
type Registry struct {
	sessions *Service
	next     Observer

	mutex sync.Mutex
	// live holds nil between the start of a session and the end of Open.
	live      map[ID]*Entry
	order     []ID
	listeners []func(Entry)
	onEnded   []func()
	// ends holds one channel per running session, closed when it ends.
	ends map[ID]chan struct{}
}

// NewRegistry returns a Registry whose sessions connect through dialer and
// report to observer.
//
//	registry := session.NewRegistry(ssh.NewDialer(network, verifier), observer)
func NewRegistry(dialer SSHDialer, observer Observer) *Registry {
	registry := &Registry{next: observer, live: map[ID]*Entry{}, ends: map[ID]chan struct{}{}}
	registry.sessions = NewService(dialer, registry)
	return registry
}

// Sessions returns the service that carries the input and output of the
// registered sessions and ends them.
//
//	defer registry.Sessions().CloseAll()
func (r *Registry) Sessions() *Service { return r.sessions }

// OnOpened calls listener for every session opened from now on, before Open
// returns it.
//
//	registry.OnOpened(func(entry session.Entry) { emit("session:opened", entry) })
func (r *Registry) OnOpened(listener func(Entry)) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.listeners = append(r.listeners, listener)
}

// OnEnded calls listener whenever a session left List, from now on. It must not block.
//
//	registry.OnEnded(func() { showCount(len(registry.List())) })
func (r *Registry) OnEnded(listener func()) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.onEnded = append(r.onEnded, listener)
}

// Open opens a session as Service.Open does and registers where it came from.
//
//	id, err := registry.Open(ctx, session.Origin{Opener: session.OpenerAgent}, request)
func (r *Registry) Open(ctx context.Context, origin Origin, request OpenRequest) (ID, error) {
	id, err := r.sessions.Open(ctx, request)
	if err != nil {
		return "", err
	}
	entry := Entry{
		SessionID: id, HostID: origin.HostID, Label: origin.Label, Opener: origin.Opener,
		Address: request.Target.Endpoint.Address, Port: request.Target.Endpoint.Port,
		User: request.Target.User, startsPrivate: origin.Private,
		Replaces: origin.Replaces,
	}
	for _, listener := range r.register(entry) {
		listener(entry)
	}
	return id, nil
}

// List returns the live sessions, oldest first.
//
//	open := len(registry.List())
func (r *Registry) List() []Entry {
	entries := r.listed()
	for index, entry := range entries {
		// Without the mutex: a session that starts holds the one of sessions first.
		live, err := r.sessions.find(entry.SessionID)
		entries[index].Shared = err == nil && entry.Opener == OpenerUser && live.control.hasAgent()
	}
	return entries
}

func (r *Registry) listed() []Entry {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	entries := make([]Entry, 0, len(r.order))
	for _, id := range r.order {
		if entry := r.live[id]; entry != nil {
			entries = append(entries, *entry)
		}
	}
	return entries
}

// register returns who to tell, and nobody when the session already ended.
func (r *Registry) register(entry Entry) []func(Entry) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if _, ok := r.live[entry.SessionID]; !ok {
		return nil
	}
	r.live[entry.SessionID] = &entry
	r.order = append(r.order, entry.SessionID)
	return slices.Clone(r.listeners)
}

// SessionOpened implements Observer.
//
//	registry.SessionOpened(id)
func (r *Registry) SessionOpened(id ID) {
	r.mutex.Lock()
	r.live[id] = nil
	r.ends[id] = make(chan struct{})
	r.mutex.Unlock()
	r.next.SessionOpened(id)
}

// SessionOutput implements Observer.
//
//	registry.SessionOutput(ctx, id, chunk)
func (r *Registry) SessionOutput(ctx context.Context, id ID, chunk []byte) {
	r.next.SessionOutput(ctx, id, chunk)
}

// SessionMarkedOutput implements MarkObserver.
//
//	registry.SessionMarkedOutput(ctx, id, chunk, marks)
func (r *Registry) SessionMarkedOutput(ctx context.Context, id ID, chunk []byte, marks []Mark) {
	showOutput(ctx, r.next, id, chunk, marks)
}

// SessionEnded implements Observer. The session stays registered while the
// next observer holds its end back, so that one which exited at once is still
// shown and its end can be delivered.
//
//	registry.SessionEnded(ctx, id, EndExited)
func (r *Registry) SessionEnded(ctx context.Context, id ID, reason EndReason) {
	// First: the next observer may hold the end back, and tunnels must not wait.
	r.announceEnd(id)
	r.next.SessionEnded(ctx, id, reason)
	for _, listener := range r.forget(id) {
		listener()
	}
}

// forget returns who to tell.
func (r *Registry) forget(id ID) []func() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	delete(r.live, id)
	r.order = slices.DeleteFunc(r.order, func(other ID) bool { return other == id })
	return slices.Clone(r.onEnded)
}

// runningEntry leaves out a session whose shell ended while the next observer
// still holds its end back: List shows that one, but nobody can type in it.
func (r *Registry) runningEntry(id ID) (Entry, bool) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	entry := r.live[id]
	if _, running := r.ends[id]; !running || entry == nil {
		return Entry{}, false
	}
	return *entry, true
}

// runningOf counts the running sessions of an opener.
func (r *Registry) runningOf(opener Opener) int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	count := 0
	for id, entry := range r.live {
		if _, running := r.ends[id]; running && entry != nil && entry.Opener == opener {
			count++
		}
	}
	return count
}
