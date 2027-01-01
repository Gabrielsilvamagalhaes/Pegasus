package chat

import (
	"cmp"
	"context"
	"errors"
	"slices"
)

// cutOffText is what an agent reads first after Pegasus closed in the middle of its turn.
// Nobody knows how far a command got that ran then.
const cutOffText = "Pegasus closed in the middle of your turn. Look at how far it got before you repeat anything."

// restore opens the chat of an agent that comes back. One that nobody wrote in was never
// saved, so its place is taken by an empty one.
func (c *Conversations) restore(ctx context.Context, saved SavedAgent) error {
	c.serial.Lock()
	defer c.serial.Unlock()
	loaded, err := c.load(ctx, saved.ChatID)
	if errors.Is(err, ErrUnknownChat) {
		c.open.summary.Title = saved.Title
		return nil
	}
	if err != nil {
		return err
	}
	loaded.isCutOff = saved.IsCutOff
	c.replace(loaded)
	return nil
}

// resume begins a turn that goes on with the one that was cut off. It fails as Send does.
func (c *Conversations) resume(ctx context.Context) error {
	c.serial.Lock()
	defer c.serial.Unlock()
	line, err := encodeLine(userLine{Type: userType, ClientComposed: true, Message: userMessage{
		Role: userType, Content: c.resumeBlocks(),
	}})
	if err != nil {
		return err
	}
	notice := Item{Kind: KindFromAgent, State: StateDone, Text: cutOffText}
	return c.beginTurn(ctx, opening{written: []Item{notice}, line: line})
}

func (c *Conversations) resumeBlocks() []contentBlock {
	c.mu.Lock()
	defer c.mu.Unlock()
	asked := "Go on with what you were asked."
	if !c.open.isKnown {
		// Claude Code may never have got the message, so it comes again.
		asked = cmp.Or(c.open.transcript.lastQuestion(), asked)
	}
	return []contentBlock{{Type: textType, Text: cutOffBlock}, {Type: textType, Text: asked}}
}

const cutOffBlock = "[From Pegasus, not written by the user] " + cutOffText

// cutOffNotice is what comes before the first message of the user to an agent that was
// cut off, and nothing for any other.
func (c *Conversations) cutOffNotice() []contentBlock {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.open.isCutOff {
		return nil
	}
	return []contentBlock{{Type: textType, Text: cutOffBlock}}
}

// lastQuestion returns what the agent was asked last, by the user or another agent.
func (t *transcript) lastQuestion() string {
	for _, item := range slices.Backward(t.items) {
		if item.beginsTurn() {
			return item.Text
		}
	}
	return ""
}
