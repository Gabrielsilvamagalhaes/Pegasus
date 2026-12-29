package chat

import "context"

// New leaves the open chat, which stays among the earlier ones, and begins an empty
// one. The process of the old one has ended when this returns.
//
//	snapshot := chats.New()
func (c *Conversations) New() Snapshot {
	c.serial.Lock()
	defer c.serial.Unlock()
	return c.replace(newTalk())
}

// List returns the chats the user can go on with, the latest first.
//
//	earlier, err := chats.List(ctx)
func (c *Conversations) List(ctx context.Context) ([]Summary, error) { return c.store.List(ctx) }

// Open goes on with an earlier chat. Its process starts with the next message.
//
//	snapshot, err := chats.Open(ctx, earlier[0].ID)
func (c *Conversations) Open(ctx context.Context, id ID) (Snapshot, error) {
	c.serial.Lock()
	defer c.serial.Unlock()
	if c.isOpen(id) {
		return c.Current(), nil
	}
	summary, items, err := c.store.Load(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	loaded := &talk{summary: summary, transcript: newTranscript(items)}
	loaded.isKnown = loaded.transcript.isAnswered()
	return c.replace(loaded), nil
}

// Delete forgets a chat, and returns the open one: an empty chat when that was the
// deleted one. Claude Code keeps its own copy, which is not of Pegasus.
//
//	snapshot, err := chats.Delete(ctx, id)
func (c *Conversations) Delete(ctx context.Context, id ID) (Snapshot, error) {
	c.serial.Lock()
	defer c.serial.Unlock()
	if c.isOpen(id) {
		c.replace(newTalk())
	}
	return c.Current(), c.store.Delete(ctx, id)
}

// Close ends the process of the open chat and waits for it. Nothing can be sent
// after it.
//
//	defer chats.Close()
func (c *Conversations) Close() {
	c.serial.Lock()
	defer c.serial.Unlock()
	c.mu.Lock()
	c.isClosed = true
	open := c.open
	c.mu.Unlock()
	c.endProcess(open)
}

func (c *Conversations) isOpen(id ID) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.open.summary.ID == id
}

// replace gives the next chat a revision of its own, so that a change of the old one
// that is still on its way is told from it.
func (c *Conversations) replace(next *talk) Snapshot {
	c.mu.Lock()
	left := c.open
	c.mu.Unlock()
	c.endProcess(left)
	c.mu.Lock()
	c.open = next
	c.revision++
	c.mu.Unlock()
	return c.Current()
}
