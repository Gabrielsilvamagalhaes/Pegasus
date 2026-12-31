package chat

import "time"

// WithPatience shortens what the tests of a deaf program wait for.
func (c *Conversations) WithPatience(interrupt, signal, exit time.Duration) *Conversations {
	c.patience = patience{interrupt: interrupt, signal: signal, exit: exit}
	return c
}

// WithNow sets the time of the chats.
func (c *Conversations) WithNow(now func() time.Time) *Conversations {
	c.now = now
	return c
}

// MessageLine is what Claude Code gets for a message.
var MessageLine = messageLine
