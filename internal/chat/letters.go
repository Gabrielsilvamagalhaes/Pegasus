package chat

import "context"

// receive begins a turn with what other agents wrote. It fails as Send does.
func (c *Conversations) receive(ctx context.Context, letters []letter) error {
	c.serial.Lock()
	defer c.serial.Unlock()
	line, err := lettersLine(letters)
	if err != nil {
		return err
	}
	written := make([]Item, 0, len(letters))
	for _, each := range letters {
		written = append(written, each.item())
	}
	return c.beginTurn(ctx, opening{written: written, line: line})
}

// restartBeforeNext has the next message start the process anew. The answer that is
// given now goes on.
func (c *Conversations) restartBeforeNext() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.open.isStale = true
}

// lastWords returns what the agent said last in its last turn.
func (c *Conversations) lastWords() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.open.transcript.lastWords()
}
