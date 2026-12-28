package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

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
	// ErrHostAlreadyOpening means that MaxAgentOpeningsPerHost was reached.
	ErrHostAlreadyOpening = errors.New("an agent is already opening a session on the host")
	// ErrTooManyAgentOpenings means that MaxAgentOpenings was reached.
	ErrTooManyAgentOpenings = errors.New("agents are opening too many sessions")
	// ErrTooManyAgentSessions means that MaxAgentSessions was reached.
	ErrTooManyAgentSessions = errors.New("agents have too many sessions open")
	// ErrHostCoolingDown means that the last opening ended without a login less
	// than AgentHostCooldown ago.
	ErrHostCoolingDown = errors.New("the last login of an agent on the host failed a moment ago")
)

// Limits of what agents open, all clients together: a client that reconnects is
// a new one, so a limit per client would be none. They keep an agent in a loop
// from flooding the user with questions, and the account on the server from
// being locked by refused logins. The share of one client in them is in owner.go.
const (
	// MaxAgentOpeningsPerHost and MaxAgentOpenings count the calls of Open that
	// did not return yet, most of them waiting for the user.
	MaxAgentOpeningsPerHost = 1
	MaxAgentOpenings        = 3
	// MaxAgentSessions counts the live sessions, those no client owns included.
	MaxAgentSessions = 8
	// AgentHostCooldown is how long a host is left alone after a login that the
	// server or the user refused, or that the user did not answer.
	AgentHostCooldown = time.Minute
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

// Who can control an agent session. It starts with the agent, any key of the
// user takes it, and only AgentSessions.HandBack gives it back.
const (
	ControllerAgent Controller = "agent"
	ControllerUser  Controller = "user"
)

// AgentSession is a live session as the agent that owns it may know it: the
// address and the login user of the host stay out.
//
//	found, err := agentSessions.Find(ctx, owner, id)
type AgentSession struct {
	ID       ID
	HostID   host.ID
	HostName string
	Control  Controller
	// HandBacks is how many times the user handed the terminal back, for
	// WithHandBacks.
	HandBacks int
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

// WallClock tells the time. The system clock is the default.
//
//	agentSessions := session.NewAgentSessions(hosts, hostSessions, registry).WithClock(clock)
type WallClock interface {
	Now() time.Time
}

type systemWallClock struct{}

func (systemWallClock) Now() time.Time { return time.Now() }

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
	clock    WallClock
	sudo     sudoFollowers

	mutex     sync.Mutex
	owners    map[ID]OwnerID
	listeners []func(ClosedByAgent)
	// controlListeners hear of terminals that change hands.
	controlListeners []*newsLane[ControlState]
	// waitingListeners hear of commands that may wait for input.
	waitingListeners []*newsLane[waitingNews]
	notices          noticeBudget
	// opening counts the calls of Open in progress on each host.
	opening map[host.ID]int
	// coolUntil holds the hosts that new openings must leave alone.
	coolUntil map[host.ID]time.Time
	ownership ownership
}

// NewAgentSessions returns the AgentSessions that opens through hosts, which
// must register its sessions in registry.
//
//	agentSessions := session.NewAgentSessions(hosts, hostSessions, registry)
func NewAgentSessions(access AgentAccess, hosts *HostSessions, registry *Registry) *AgentSessions {
	return &AgentSessions{
		access: access, hosts: hosts, registry: registry, clock: systemWallClock{},
		owners: map[ID]OwnerID{}, opening: map[host.ID]int{}, coolUntil: map[host.ID]time.Time{},
	}
}

// WithClock changes the clock that AgentHostCooldown runs on. Call it before
// the first Open.
//
//	agentSessions := session.NewAgentSessions(hosts, hostSessions, registry).WithClock(clock)
func (a *AgentSessions) WithClock(clock WallClock) *AgentSessions {
	a.clock = clock
	return a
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
// of the host is read on every call and again after each wait, so that a host
// disabled meanwhile gets no session. It always opens as OpenerAgent, because
// the interface gives the keyboard only to questions the user caused. Beyond
// the limits above it fails at once, without a connection or a question.
//
//	id, err := agentSessions.Open(ctx, owner, hostID)
func (a *AgentSessions) Open(ctx context.Context, owner OwnerID, id host.ID) (ID, error) {
	if err := a.requireEnabled(ctx, id); err != nil {
		return "", err
	}
	if err := a.reserve(owner, id); err != nil {
		return "", err
	}
	opened, source, err := a.openReserved(ctx, owner, id)
	if err != nil {
		return "", err
	}
	// After the reservation ended: a locked keyring can hold this call.
	source.Accepted(ctx)
	return opened, nil
}

// openReserved gives the reservation of the host back.
func (a *AgentSessions) openReserved(ctx context.Context, owner OwnerID, id host.ID) (ID, HostSource, error) {
	defer a.unreserve(owner, id)
	saved, err := a.hosts.find(ctx, id)
	if errors.Is(err, host.ErrNotFound) {
		return "", nil, hostNotEnabled(id)
	}
	if err != nil {
		return "", nil, err
	}
	source := a.hosts.sources.SourceOf(saved, OpenerAgent)
	opened, err := a.connect(ctx, saved, source)
	if err != nil {
		a.noteFailedLogin(ctx, id, err)
		return "", nil, err
	}
	a.show(owner, saved, opened)
	return opened, source, nil
}

// connect does not go through Registry.Open, which announces a session as soon
// as it opens: nobody may hear of one whose host was disabled during the host
// key question.
func (a *AgentSessions) connect(ctx context.Context, saved host.Host, source HostSource) (ID, error) {
	recheck := func(ctx context.Context) error { return a.requireEnabled(ctx, saved.ID) }
	opened, err := a.registry.sessions.Open(ctx, OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: saved.Address, Port: saved.Port}, User: saved.User},
		Credentials: recheckedCredentials{source: source, recheck: recheck},
		Size:        agentWindowSize,

		ShellIntegration: a.hosts.wantsIntegration(ctx, saved.ID),
		control:          a.newControl(),
	})
	if errors.Is(err, ErrHostNotEnabled) {
		return "", err
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrHostNotConnected, err)
	}
	if err := recheck(ctx); err != nil {
		_ = a.registry.sessions.Close(opened)
		return "", err
	}
	return opened, nil
}

// recheckedCredentials withholds a credential when recheck fails, since the
// user may have taken minutes to type it.
type recheckedCredentials struct {
	source  CredentialSource
	recheck func(ctx context.Context) error
}

// Credential implements CredentialSource.
func (r recheckedCredentials) Credential(ctx context.Context, request CredentialRequest) (ssh.Credential, error) {
	credential, err := r.source.Credential(ctx, request)
	if err != nil {
		return nil, err
	}
	if err := r.recheck(ctx); err != nil {
		return nil, err
	}
	return credential, nil
}

// show registers the session, which gives it a tab, and makes owner its owner.
// In this order: an owner can close the session from another call, and nobody
// may hear that a session closed before hearing that it opened (issue #13).
func (a *AgentSessions) show(owner OwnerID, saved host.Host, id ID) {
	entry := Entry{
		SessionID: id, HostID: saved.ID, Label: saved.Name, Opener: OpenerAgent,
		Address: saved.Address, Port: saved.Port, User: saved.User,
	}
	for _, listener := range a.registry.register(entry) {
		listener(entry)
	}
	a.claim(owner, id)
	a.tellOwned()
}

// Find returns a live session of owner. It fails with ErrUnknownSession for one
// that never existed, has ended, belongs to another client or is on a host whose
// "allow agent" switch is off by now, without telling which. The switch is read
// on every call: turning it off takes the session from the agent at once and
// leaves it to the user.
//
//	found, err := agentSessions.Find(ctx, owner, id)
func (a *AgentSessions) Find(ctx context.Context, owner OwnerID, id ID) (AgentSession, error) {
	entry, running := a.registry.runningEntry(id)
	if !running || !a.mayUse(owner, id) {
		return AgentSession{}, unknownToClient(id)
	}
	err := a.requireEnabled(ctx, entry.HostID)
	if errors.Is(err, ErrHostNotEnabled) {
		return AgentSession{}, unknownToClient(id)
	}
	if err != nil {
		return AgentSession{}, err
	}
	found := AgentSession{ID: entry.SessionID, HostID: entry.HostID, HostName: entry.Label}
	found.Control, found.HandBacks = a.controlOf(id)
	return found, nil
}

func unknownToClient(id ID) error {
	return fmt.Errorf("%w: %q: expected the ID of an open session of this client", ErrUnknownSession, id)
}

// List returns the sessions Find would return to owner, oldest first.
//
//	sessions, err := agentSessions.List(ctx, owner)
func (a *AgentSessions) List(ctx context.Context, owner OwnerID) ([]AgentSession, error) {
	owned := []AgentSession{}
	for _, entry := range a.registry.List() {
		found, err := a.Find(ctx, owner, entry.SessionID)
		if errors.Is(err, ErrUnknownSession) {
			continue
		}
		if err != nil {
			return nil, err
		}
		owned = append(owned, found)
	}
	return owned, nil
}

// Close ends a session of owner and has its tab closed. It fails as Find does, and
// with ErrUserInControl while the user has the terminal.
//
//	err := agentSessions.Close(ctx, owner, id)
func (a *AgentSessions) Close(ctx context.Context, owner OwnerID, id ID) error {
	if _, err := a.Find(ctx, owner, id); err != nil {
		return err
	}
	live, err := a.registry.sessions.find(id)
	if err != nil {
		return err
	}
	if err := live.closeForAgent(); err != nil {
		return err
	}
	for _, listener := range a.forgetClosed(id) {
		listener(ClosedByAgent{SessionID: id})
	}
	return nil
}

// Release forgets what a disconnected client owned. Its sessions stay open for
// the user, who controls them from then on, and no client owns them anymore.
//
//	agentSessions.Release(owner)
func (a *AgentSessions) Release(owner OwnerID) {
	a.leaveToUser(a.disown(owner))
}

func (a *AgentSessions) disown(owner OwnerID) []ID {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	owned := []ID{}
	for id, other := range a.owners {
		if other == owner {
			owned = append(owned, id)
			delete(a.owners, id)
		}
	}
	return owned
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

// reserve counts a new opening, unless it would go past a limit.
func (a *AgentSessions) reserve(owner OwnerID, id host.ID) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	maps.DeleteFunc(a.coolUntil, func(_ host.ID, until time.Time) bool { return !a.clock.Now().Before(until) })
	pending := 0
	for _, count := range a.opening {
		pending += count
	}
	if err := cmp.Or(a.limitReached(id, pending), a.clientLimitReached(owner)); err != nil {
		return fmt.Errorf("open a session on host %q: %w", id, err)
	}
	a.opening[id]++
	a.ownership.startOpening(owner)
	return nil
}

// limitReached runs under the mutex.
func (a *AgentSessions) limitReached(id host.ID, pending int) error {
	_, cooling := a.coolUntil[id]
	switch {
	case a.opening[id] >= MaxAgentOpeningsPerHost:
		return ErrHostAlreadyOpening
	case cooling:
		return ErrHostCoolingDown
	case pending >= MaxAgentOpenings:
		return ErrTooManyAgentOpenings
	case pending+a.registry.runningOf(OpenerAgent) >= MaxAgentSessions:
		return ErrTooManyAgentSessions
	default:
		return nil
	}
}

func (a *AgentSessions) unreserve(owner OwnerID, id host.ID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.ownership.endOpening(owner)
	a.opening[id]--
	if a.opening[id] == 0 {
		delete(a.opening, id)
	}
}

// noteFailedLogin starts the cooldown of a host. A call the agent abandoned
// counts as unanswered: otherwise cancelling and calling again would reopen the
// question on the screen of the user without end.
func (a *AgentSessions) noteFailedLogin(ctx context.Context, id host.ID, reason error) {
	refused := errors.Is(reason, ErrCredentialNotGiven) ||
		errors.Is(reason, ssh.ErrAuthRejected) || errors.Is(reason, ssh.ErrHostKeyRejected)
	if !refused && ctx.Err() == nil {
		return
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.coolUntil[id] = a.clock.Now().Add(AgentHostCooldown)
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
