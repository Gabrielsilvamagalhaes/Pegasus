package approval

import (
	"context"
	"crypto/rand"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Queue holds the requests that wait for the user. It is safe for concurrent
// use.
//
//	queue := approval.NewQueue()
//	decision, err := queue.Ask(ctx, request)
type Queue struct {
	clock  Clock
	closed chan struct{}
	close  sync.Once
	// standing and terminals are set before the first Ask.
	standing  map[Kind]StandingAnswers
	terminals ControlledTerminals

	mutex   sync.Mutex
	timeout time.Duration
	waiting []waitingRequest
	// refused and paused hold until when a request, and a whole session, has to
	// wait before it asks again.
	refused   map[Request]time.Time
	paused    map[session.ID]time.Time
	onAsked   []func(Pending)
	onSettled []func(ID)
	// onApproved hear of requests that were approved and wait for their terminal.
	onApproved []func(Pending)
}

type waitingRequest struct {
	Pending
	decision chan Decision
	// early is the approval that counts once the terminal is free, or nil.
	early *Decision
}

// NewQueue returns an empty queue whose requests expire after DefaultTimeout.
//
//	queue := approval.NewQueue()
//	defer queue.Close()
func NewQueue() *Queue {
	return &Queue{
		clock: systemClock{}, timeout: DefaultTimeout, closed: make(chan struct{}),
		standing: map[Kind]StandingAnswers{},
		refused:  map[Request]time.Time{}, paused: map[session.ID]time.Time{},
	}
}

// WithClock changes the clock. Call it before the first Ask.
//
//	queue := approval.NewQueue().WithClock(clock)
func (q *Queue) WithClock(clock Clock) *Queue {
	q.clock = clock
	return q
}

// OnAsked calls listener for every request from now on. The listener must not
// block, and may answer.
//
//	queue.OnAsked(func(pending approval.Pending) { show(pending) })
func (q *Queue) OnAsked(listener func(Pending)) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.onAsked = append(q.onAsked, listener)
}

// OnSettled calls listener when a request ends, however it ends. OnAsked told of
// it before, unless it ended before anybody could see it: Pending may have listed
// it all the same.
//
//	queue.OnSettled(func(id approval.ID) { hide(id) })
func (q *Queue) OnSettled(listener func(ID)) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.onSettled = append(q.onSettled, listener)
}

// Ask waits for the user to decide. A request nobody answers comes back with
// Expired. When ctx ends, the request is dropped and leaves the screen. Beyond
// the limits of this package it fails at once and the user sees nothing, nor do
// they see a request for a terminal they control, which is Withdrawn. Without a time
// limit, see NoTimeout, and once approved it waits for as long as it takes.
//
//	decision, err := queue.Ask(ctx, approval.Request{Kind: approval.CommandKind, SessionID: id, Text: command})
func (q *Queue) Ask(ctx context.Context, request Request) (Decision, error) {
	noAlways := q.checkAlways(ctx, request)
	// A call that was blocked or cancelled by now must not show for an instant.
	if ctx.Err() != nil {
		return Decision{}, ctx.Err()
	}
	waiting, err := q.add(request, noAlways)
	if err != nil {
		return Decision{}, err
	}
	defer q.tellSettled(waiting.ID)
	if q.withdrawIfTaken(request) {
		return <-waiting.decision, nil
	}
	if request.IsApproved && q.releaseIfFree(request.SessionID) {
		return <-waiting.decision, nil
	}
	expired := q.expiry()
	q.tellAsked(waiting.Pending)
	return q.await(ctx, waiting, expired)
}

func (q *Queue) await(ctx context.Context, waiting waitingRequest, expired <-chan time.Time) (Decision, error) {
	select {
	case decision := <-waiting.decision:
		return decision, nil
	case <-expired:
		if q.isApproved(waiting.ID) {
			return q.await(ctx, waiting, nil)
		}
		// An answer that came first stands.
		_ = q.settle(waiting.ID, Decision{Verdict: Expired})
		return <-waiting.decision, nil
	case <-ctx.Done():
		q.drop(waiting.Pending)
		discard(ctx, waiting)
		return Decision{}, ctx.Err()
	case <-q.closed:
		q.drop(waiting.Pending)
		discard(ctx, waiting)
		return Decision{}, ErrClosed
	}
}

// discard is for an answer that arrived together with the end of the request,
// which counts. The request was dropped, so none comes after it.
func discard(ctx context.Context, waiting waitingRequest) {
	select {
	case decision := <-waiting.decision:
		decision.Conclude(ctx, false)
	default:
	}
}

// Answer decides a request, this once. Only Approved and Denied are answers, and
// only the first one counts: the others fail with ErrNotPending. AnswerAlways
// approves for good. An approval that needs a terminal which is not free counts as
// soon as it is. One for a full-screen program that is at another place by now fails with
// session.ErrScreenChanged, and the request still waits.
//
//	err := queue.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
func (q *Queue) Answer(id ID, decision Decision) error {
	if decision.Verdict != Approved && decision.Verdict != Denied {
		return fmt.Errorf("invalid verdict %q: expected %q or %q", decision.Verdict, Approved, Denied)
	}
	decision.Message = cleanMessage(decision.Message)
	if decision.Verdict != Approved {
		return q.settle(id, decision)
	}
	if err := q.confirmScreen(id, decision.ScreenVersion); err != nil {
		return err
	}
	return q.approve(id, decision)
}

func (q *Queue) confirmScreen(id ID, version int) error {
	pending, err := q.find(id)
	if err != nil || pending.Screen == nil {
		return err
	}
	return pending.Screen.Approve(version)
}

// DenyAll denies every request that waits and returns how many. It does not
// stop new ones: whoever blocks the agent does that first.
//
//	denied := queue.DenyAll()
func (q *Queue) DenyAll() int {
	denied := 0
	for _, pending := range q.Pending() {
		if q.settle(pending.ID, Decision{Verdict: Denied}) == nil {
			denied++
		}
	}
	return denied
}

// Pending returns the requests that wait, oldest first.
//
//	open := len(queue.Pending())
func (q *Queue) Pending() []Pending {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	listed := make([]Pending, 0, len(q.waiting))
	for _, waiting := range q.waiting {
		listed = append(listed, waiting.Pending)
	}
	return listed
}

// Close releases whoever waits with ErrClosed and refuses new requests. Call it
// when the application quits.
//
//	defer queue.Close()
func (q *Queue) Close() { q.close.Do(func() { close(q.closed) }) }

// expiry never fires without a time limit.
func (q *Queue) expiry() <-chan time.Time {
	if timeout := q.currentTimeout(); timeout != NoTimeout {
		return q.clock.After(timeout)
	}
	return nil
}

func (q *Queue) currentTimeout() time.Duration {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	return q.timeout
}

// setTimeout counts from the next request on.
func (q *Queue) setTimeout(timeout time.Duration) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.timeout = timeout
}

func (q *Queue) add(request Request, noAlways error) (waitingRequest, error) {
	select {
	case <-q.closed:
		return waitingRequest{}, ErrClosed
	default:
	}
	q.mutex.Lock()
	defer q.mutex.Unlock()
	if err := q.limitReached(request); err != nil {
		return waitingRequest{}, fmt.Errorf("ask about a %s in session %q: %w", request.Kind, request.SessionID, err)
	}
	waiting := waitingRequest{
		Pending:  Pending{ID: ID(rand.Text()), Request: request, NoAlways: noAlways},
		decision: make(chan Decision, 1),
	}
	if request.IsApproved {
		waiting.early = &Decision{Verdict: Approved, IsByPolicy: true}
	}
	q.waiting = append(q.waiting, waiting)
	return waiting, nil
}

// limitReached runs under the mutex.
func (q *Queue) limitReached(request Request) error {
	now := q.clock.Now()
	maps.DeleteFunc(q.refused, func(_ Request, until time.Time) bool { return !now.Before(until) })
	maps.DeleteFunc(q.paused, func(_ session.ID, until time.Time) bool { return !now.Before(until) })
	_, isRefused := q.refused[request.identity()]
	_, isPaused := q.paused[request.SessionID]
	if isRefused || isPaused {
		return ErrAskedAgain
	}
	inSession := 0
	for _, waiting := range q.waiting {
		if waiting.SessionID == request.SessionID {
			inSession++
		}
	}
	if inSession >= MaxPendingPerSession || len(q.waiting) >= MaxPending {
		return ErrTooManyPending
	}
	return nil
}

// settle hands the decision over, so that a request is decided once.
func (q *Queue) settle(id ID, decision Decision) error {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	taken, ok := q.take(id)
	if !ok {
		return notPending(id)
	}
	if decision.Verdict != Approved {
		taken.forgetEarly()
	}
	switch decision.Verdict {
	case Denied:
		if decision.Message == "" {
			q.paused[taken.SessionID] = q.clock.Now().Add(RepeatCooldown)
		}
	case Expired:
		q.refused[taken.identity()] = q.clock.Now().Add(RepeatCooldown)
	}
	taken.decision <- decision
	return nil
}

func notPending(id ID) error {
	return fmt.Errorf("%w: %q: expected the ID of one that waits", ErrNotPending, id)
}

func (q *Queue) drop(pending Pending) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	if taken, ok := q.take(pending.ID); ok {
		taken.forgetEarly()
	}
	q.refused[pending.identity()] = q.clock.Now().Add(RepeatCooldown)
	q.paused[pending.SessionID] = q.clock.Now().Add(AbandonCooldown)
}

// take runs under the mutex.
func (q *Queue) take(id ID) (waitingRequest, bool) {
	index := slices.IndexFunc(q.waiting, func(waiting waitingRequest) bool { return waiting.ID == id })
	if index < 0 {
		return waitingRequest{}, false
	}
	taken := q.waiting[index]
	q.waiting = slices.Delete(q.waiting, index, index+1)
	return taken, true
}

func (q *Queue) tellAsked(pending Pending) {
	q.mutex.Lock()
	listeners := slices.Clone(q.onAsked)
	q.mutex.Unlock()
	for _, listener := range listeners {
		listener(pending)
	}
}

func (q *Queue) tellSettled(id ID) {
	q.mutex.Lock()
	q.take(id)
	listeners := slices.Clone(q.onSettled)
	q.mutex.Unlock()
	for _, listener := range listeners {
		listener(id)
	}
}
