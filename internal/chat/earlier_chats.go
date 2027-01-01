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
	loaded, err := c.load(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	return c.replace(loaded), nil
}

func (c *Conversations) load(ctx context.Context, id ID) (*talk, error) {
	summary, items, err := c.store.Load(ctx, id)
	if err != nil {
		return nil, err
	}
	loaded := &talk{summary: summary, transcript: newTranscript(items)}
	loaded.isKnown = loaded.transcript.isAnswered()
	return loaded, nil
}

// Delete forgets a chat, and returns the open one: an empty chat when that was the
// deleted one. Claude Code keeps its own copy, which is not of Pegasus.
//
//	snapshot, err := chats.Delete(ctx, id)
func (c *Conversations) Delete(ctx context.Context, id ID) (Snapshot, error) {
	c.serial.Lock()
	defer c.serial.Unlock()
	isOpen := c.isOpen(id)
	if isOpen {
		// First: its last words would be saved again after the deletion.
		c.endOpenProcess()
	}
	if err := c.store.Delete(ctx, id); err != nil {
		return Snapshot{}, err
	}
	if isOpen {
		return c.replace(newTalk()), nil
	}
	return c.Current(), nil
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
	c.mu.Unlock()
	c.endOpenProcess()
}

// endOpenProcess leaves the chat open. The next message starts another process.
func (c *Conversations) endOpenProcess() {
	c.mu.Lock()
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
	c.endOpenProcess()
	c.mu.Lock()
	// What the old chat never read is still the user's to send.
	next.waiting = c.open.waiting
	c.open = next
	c.revision++
	c.mu.Unlock()
	return c.Current()
}
