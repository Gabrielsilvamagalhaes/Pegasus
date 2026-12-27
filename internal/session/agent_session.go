package session

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Reasons AgentSessions.Open fails that callers branch on with errors.Is. When
// the user is the reason, the error also wraps what they did, for example
// ErrCredentialNotGiven or ssh.ErrHostKeyDeclined.
var (
	// ErrHostNotEnabled means that the host does not exist or that its "allow
	// agent" switch is off. An agent must not learn which.
	ErrHostNotEnabled = errors.New("host not enabled for the agent")
	// ErrHostNotConnected means that the host is enabled and no session opened.
	ErrHostNotConnected = errors.New("no session could be opened on the host")
)

// agentWindowSize is what a shell starts with until its tab, which knows the
// real size, is on screen.
var agentWindowSize = ssh.WindowSize{Columns: 80, Rows: 24}

// OwnerID identifies the agent client a session belongs to. Package mcp, which
// this one cannot import, converts its ClientID.
//
//	id, err := agentSessions.Open(ctx, session.OwnerID(client), hostID)
type OwnerID string

// Controller is who types in the terminal of an agent session.
//
//	if found.Control == session.ControllerUser { return errUserInControl }
type Controller string

// Who can control an agent session. Until the takeover of issue #19 it is
// always the agent.
const (
	ControllerAgent Controller = "agent"
	ControllerUser  Controller = "user"
)

// AgentSession is a live session as the agent that owns it may know it: the
// address and the login user of the host stay out.
//
//	found, err := agentSessions.Find(owner, id)
type AgentSession struct {
	ID       ID
	HostID   host.ID
	HostName string
	Control  Controller
}

// ClosedByAgent tells that an agent closed its session, whose tab closes too.
// It is the payload of the event "session:closed-by-agent".
//
//	agentSessions.OnClosed(func(closed session.ClosedByAgent) { emit("session:closed-by-agent", closed) })
type ClosedByAgent struct {
	SessionID ID `json:"sessionId"`
}

// AgentAccess reads the "allow agent" switch of a host, failing with
// host.ErrNotFound when the host is gone. *host.Repository implements it.
//
//	var access session.AgentAccess = host.NewRepository(database)
type AgentAccess interface {
	AgentAllowed(ctx context.Context, id host.ID) (bool, error)
}

// AgentSessions opens sessions for agents and knows which client owns each. A
// tool reaches a session only through it, so ownership is checked in one place.
// It is safe for concurrent use.
//
//	agentSessions := session.NewAgentSessions(hosts, hostSessions, registry)
//	id, err := agentSessions.Open(ctx, owner, hostID)
type AgentSessions struct {
	access   AgentAccess
	hosts    *HostSessions
	registry *Registry

	mutex     sync.Mutex
	owners    map[ID]OwnerID
	listeners []func(ClosedByAgent)
}

// NewAgentSessions returns the AgentSessions that opens through hosts, which
// must register its sessions in registry.
//
//	agentSessions := session.NewAgentSessions(hosts, hostSessions, registry)
func NewAgentSessions(access AgentAccess, hosts *HostSessions, registry *Registry) *AgentSessions {
	return &AgentSessions{access: access, hosts: hosts, registry: registry, owners: map[ID]OwnerID{}}
}

// OnClosed calls listener for every session an agent closes from now on, after
// it ended.
//
//	agentSessions.OnClosed(func(closed session.ClosedByAgent) { closeTabOf(closed.SessionID) })
func (a *AgentSessions) OnClosed(listener func(ClosedByAgent)) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.listeners = append(a.listeners, listener)
}

// Open opens a session that belongs to owner on an enabled host. It waits for
// what the user is asked: a missing credential, an unknown host key. The switch
// of the host is read on every call. It always opens as OpenerAgent, because
// the interface gives the keyboard only to questions the user caused.
//
//	id, err := agentSessions.Open(ctx, owner, hostID)
func (a *AgentSessions) Open(ctx context.Context, owner OwnerID, id host.ID) (ID, error) {
	if err := a.requireEnabled(ctx, id); err != nil {
		return "", err
	}
	opened, err := a.hosts.Open(ctx, id, OpenerAgent, agentWindowSize)
	if errors.Is(err, host.ErrNotFound) {
		return "", hostNotEnabled(id)
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrHostNotConnected, err)
	}
	a.claim(owner, opened)
	return opened, nil
}

// Find returns a live session of owner. It fails with ErrUnknownSession for one
// that never existed, has ended or belongs to another client, without telling
// which.
//
//	found, err := agentSessions.Find(owner, id)
func (a *AgentSessions) Find(owner OwnerID, id ID) (AgentSession, error) {
	entry, running := a.registry.runningEntry(id)
	if !running || !a.owns(owner, id) {
		return AgentSession{}, fmt.Errorf("%w: %q: expected the ID of an open session of this client", ErrUnknownSession, id)
	}
	return agentSessionOf(entry), nil
}

// List returns the live sessions of owner, oldest first.
//
//	for _, owned := range agentSessions.List(owner) { show(owned.HostName) }
func (a *AgentSessions) List(owner OwnerID) []AgentSession {
	owned := []AgentSession{}
	for _, entry := range a.registry.List() {
		if found, err := a.Find(owner, entry.SessionID); err == nil {
			owned = append(owned, found)
		}
	}
	return owned
}

// Close ends a session of owner and has its tab closed. It fails as Find does.
//
//	err := agentSessions.Close(owner, id)
func (a *AgentSessions) Close(owner OwnerID, id ID) error {
	if _, err := a.Find(owner, id); err != nil {
		return err
	}
	if err := a.registry.Sessions().Close(id); err != nil {
		return err
	}
	for _, listener := range a.forgetClosed(id) {
		listener(ClosedByAgent{SessionID: id})
	}
	return nil
}

// Release forgets what a disconnected client owned. Its sessions stay open for
// the user, and no client owns them anymore.
//
//	agentSessions.Release(owner)
func (a *AgentSessions) Release(owner OwnerID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	maps.DeleteFunc(a.owners, func(_ ID, other OwnerID) bool { return other == owner })
}

func (a *AgentSessions) requireEnabled(ctx context.Context, id host.ID) error {
	allowed, err := a.access.AgentAllowed(ctx, id)
	if errors.Is(err, host.ErrNotFound) {
		return hostNotEnabled(id)
	}
	if err != nil {
		return fmt.Errorf("check the agent access of host %q: %w", id, err)
	}
	if !allowed {
		return hostNotEnabled(id)
	}
	return nil
}

func hostNotEnabled(id host.ID) error {
	return fmt.Errorf("%w: %q: expected the ID of a host with agent access", ErrHostNotEnabled, id)
}

// claim also drops the sessions that ended by themselves, so a client that
// stays connected does not pile them up.
func (a *AgentSessions) claim(owner OwnerID, id ID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	maps.DeleteFunc(a.owners, func(other ID, _ OwnerID) bool {
		_, running := a.registry.runningEntry(other)
		return !running
	})
	a.owners[id] = owner
}

func (a *AgentSessions) owns(owner OwnerID, id ID) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	found, owned := a.owners[id]
	return owned && found == owner
}

// forgetClosed returns who to tell.
func (a *AgentSessions) forgetClosed(id ID) []func(ClosedByAgent) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	delete(a.owners, id)
	return slices.Clone(a.listeners)
}

func agentSessionOf(entry Entry) AgentSession {
	return AgentSession{
		ID: entry.SessionID, HostID: entry.HostID, HostName: entry.Label, Control: ControllerAgent,
	}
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
