package app

import (
	"context"
	"math"
	"sync"
)

// outputCredit counts how many bytes of output the frontend is ready for. It
// starts at zero and one spender may wait on it at a time.
type outputCredit struct {
	mutex     sync.Mutex
	available int
	granted   chan struct{} // holds one token while a grant is unseen
	first     chan struct{} // closed by the first grant
	firstOnce sync.Once
}

func newOutputCredit() *outputCredit {
	return &outputCredit{granted: make(chan struct{}, 1), first: make(chan struct{})}
}

func (c *outputCredit) grant(bytes int) {
	if bytes <= 0 {
		return
	}
	c.mutex.Lock()
	c.available = addSaturated(c.available, bytes)
	c.mutex.Unlock()
	c.firstOnce.Do(func() { close(c.first) })
	select {
	case c.granted <- struct{}{}:
	default:
	}
}

// spend waits for any credit and takes bytes from it, going negative rather
// than splitting a chunk. It returns false if ctx ended first.
func (c *outputCredit) spend(ctx context.Context, bytes int) bool {
	for !c.trySpend(bytes) {
		select {
		case <-c.granted:
		case <-ctx.Done():
			return false
		}
	}
	return true
}

func (c *outputCredit) trySpend(bytes int) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.available <= 0 {
		return false
	}
	c.available -= bytes
	return true
}

func (c *outputCredit) waitFirstGrant(ctx context.Context) {
	select {
	case <-c.first:
	case <-ctx.Done():
	}
}

// addSaturated adds a positive amount without wrapping around: a balance that
// turned negative would hold output back until the session closed.
func addSaturated(balance, amount int) int {
	if balance > math.MaxInt-amount {
		return math.MaxInt
	}
	return balance + amount
}
