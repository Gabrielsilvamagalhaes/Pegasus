package forward

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"sync"
	"syscall"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// loopback is the only address a forward listens on, so that nobody else on the
// network can use the user's SSH session.
const loopback = "127.0.0.1"

// Network opens the local listener. *net.ListenConfig implements it.
//
//	var network forward.Network = &net.ListenConfig{}
type Network interface {
	Listen(ctx context.Context, network, address string) (net.Listener, error)
}

// Tunnel is the way through one live session. session.Tunnel implements it.
//
//	conn, err := tunnel.DialTCP(ctx, ssh.Endpoint{Address: "127.0.0.1", Port: 5432})
type Tunnel interface {
	DialTCP(ctx context.Context, remote ssh.Endpoint) (net.Conn, error)
	// SessionID is that session, empty for a way through any of several.
	SessionID() session.ID
	// Ended is closed when the session ends.
	Ended() <-chan struct{}
}

// Sessions finds the session that carries the forwards of a host. It fails
// with ErrNoSession when the host has none.
//
//	tunnel, err := sessions.TunnelTo(saved.HostID)
type Sessions interface {
	TunnelTo(hostID host.ID) (Tunnel, error)
}

// Runner starts and stops forwards. It is safe for concurrent use.
//
//	runner := forward.NewRunner(&net.ListenConfig{}, forward.OverSessions(registry), notify)
//	defer runner.Close()
type Runner struct {
	network  Network
	sessions Sessions
	// notify is called under mutex, so that changes arrive in order. It must
	// return quickly and must not call the Runner.
	notify func(Status)

	mutex    sync.Mutex
	active   map[ID]*activeForward
	statuses map[ID]Status
	// interrupted are the forwards whose session ended under them, see Resume.
	interrupted map[ID]interruptedForward
	closed      bool
}

// NewRunner returns a Runner that reports every change of state to notify.
//
//	runner := forward.NewRunner(&net.ListenConfig{}, sessions, func(forward.Status) {})
func NewRunner(network Network, sessions Sessions, notify func(Status)) *Runner {
	return &Runner{
		network: network, sessions: sessions, notify: notify,
		active: map[ID]*activeForward{}, statuses: map[ID]Status{}, interrupted: map[ID]interruptedForward{},
	}
}

// Start listens on the local port and forwards through a session of the host.
// Starting an active forward does nothing, and starting one that is still
// stopping starts it anew. ctx covers only the start.
//
//	err := runner.Start(ctx, saved)
func (r *Runner) Start(ctx context.Context, saved Forward) error {
	return r.start(ctx, saved, func() (Tunnel, error) { return r.sessions.TunnelTo(saved.HostID) })
}

// StartThrough is Start through a tunnel of the caller, whatever host the forward is of. A
// Runner that only gets forwards this way needs no Sessions.
//
//	err := runner.StartThrough(ctx, opened, tunnel)
func (r *Runner) StartThrough(ctx context.Context, opened Forward, tunnel Tunnel) error {
	return r.start(ctx, opened, func() (Tunnel, error) { return tunnel, nil })
}

func (r *Runner) start(ctx context.Context, saved Forward, find func() (Tunnel, error)) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.closed {
		return ErrClosed
	}
	if r.listening(saved.ID) {
		return nil
	}
	delete(r.interrupted, saved.ID)
	started, failure := r.listen(ctx, saved, find)
	if failure != nil {
		r.publish(statusOf(saved, StateFailed, failure))
		return failure
	}
	r.active[saved.ID] = started
	r.publish(statusOf(saved, StateActive, nil))
	slog.Info("forward_started", "forward_id", saved.ID, "local_port", saved.LocalPort)
	go started.run()
	return nil
}

// listening reports whether the forward is active. One that is ending is let
// go, its port freed, so that it can be started again. The caller holds mutex.
func (r *Runner) listening(id ID) bool {
	previous := r.active[id]
	if previous == nil {
		return false
	}
	if previous.ctx.Err() == nil {
		return true
	}
	_ = previous.listener.Close()
	delete(r.active, id)
	return false
}

func (r *Runner) listen(ctx context.Context, saved Forward, find func() (Tunnel, error)) (*activeForward, *Failure) {
	tunnel, err := find()
	if err != nil {
		return nil, &Failure{code: "forward.no_session", cause: fmt.Errorf("%w: %w", ErrNoSession, err)}
	}
	address := net.JoinHostPort(loopback, strconv.Itoa(saved.LocalPort))
	listener, err := r.network.Listen(ctx, "tcp4", address)
	if err != nil {
		return nil, listenFailure(saved.LocalPort, err)
	}
	return newActiveForward(r, saved, tunnel, listener), nil
}

func listenFailure(port int, err error) *Failure {
	params := map[string]string{"port": strconv.Itoa(port)}
	if errors.Is(err, syscall.EADDRINUSE) {
		return &Failure{code: "forward.port_in_use", params: params, cause: fmt.Errorf("%w: %w", ErrPortInUse, err)}
	}
	return &Failure{code: "forward.listen_failed", params: params, cause: err}
}

// Stop closes the listener and the local connections of a forward. It waits at
// most 2 seconds for the SSH side, which a silent server can hold until its
// session ends. It also clears the failure of one that is not running.
//
//	runner.Stop(saved.ID)
func (r *Runner) Stop(id ID) {
	r.mutex.Lock()
	running := r.active[id]
	if previous, known := r.statuses[id]; running == nil && known {
		r.publish(Status{ForwardID: id, HostID: previous.HostID, State: StateStopped})
	}
	r.mutex.Unlock()
	if running != nil {
		running.stop()
	}
	// Last: the session may have ended while the forward was stopping.
	r.forgetInterrupted(id)
}

// Statuses returns every forward that is not stopped, in no particular order.
//
//	for _, status := range runner.Statuses() { show(status) }
func (r *Runner) Statuses() []Status {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	statuses := make([]Status, 0, len(r.statuses))
	for _, status := range r.statuses {
		statuses = append(statuses, status)
	}
	return statuses
}

// Close stops every forward and refuses new ones. Like Stop, it waits at most 2
// seconds, for all of them together.
//
//	defer runner.Close()
func (r *Runner) Close() {
	running := r.beginClose()
	limit, release := context.WithTimeout(context.Background(), stopGrace)
	defer release()
	for _, next := range running {
		next.cancel()
	}
	for _, next := range running {
		next.awaitEnd(limit)
	}
}

func (r *Runner) beginClose() []*activeForward {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.closed = true
	running := make([]*activeForward, 0, len(r.active))
	for _, next := range r.active {
		running = append(running, next)
	}
	return running
}

// publish records and announces a status. The caller holds mutex.
func (r *Runner) publish(status Status) {
	if status.State == StateStopped {
		delete(r.statuses, status.ForwardID)
	} else {
		r.statuses[status.ForwardID] = status
	}
	r.notify(status)
}

// reached records whether the last connection of a running forward got to the
// remote service.
func (r *Runner) reached(running *activeForward, failure *Failure) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	saved := running.saved
	if r.active[saved.ID] != running {
		return
	}
	next := statusOf(saved, StateActive, failure)
	if r.statuses[saved.ID].Code != next.Code {
		r.publish(next)
	}
}

// ended forgets a forward whose goroutines are finishing. A nil failure means
// it was asked to stop or its session ended.
func (r *Runner) ended(running *activeForward, failure *Failure) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	// A newer Start replaced it, and the status is now that one's.
	if r.active[running.saved.ID] != running {
		return
	}
	delete(r.active, running.saved.ID)
	r.noteInterrupted(running, failure)
	state := StateStopped
	if failure != nil {
		state = StateFailed
	}
	r.publish(statusOf(running.saved, state, failure))
	slog.Info("forward_ended", "forward_id", running.saved.ID, "state", state)
}
