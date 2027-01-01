package session

import "context"

// userTurn records the terminal while the user has it, and after they handed it
// back until the next command of the agent starts. It is only dropped once the
// agent got all of it: otherwise the agent would go on in a terminal that the
// user changed, without knowing. The mutex of the terminal guards it, but for
// what recording says.
type userTurn struct {
	recording
	// isOver is set when a command of the agent started after the turn.
	isOver bool
	// shown and read count the bytes recorded, and those the agent got.
	shown, read int
	// commandID is of the command that was the last when the user took over. It
	// could be printed since.
	commandID string
}

// openTurn goes on with a turn the agent did not read to its end.
func (t *commandTerminal) openTurn() {
	if t.turn == nil || t.turn.read == t.turn.shown {
		t.turn = &userTurn{}
	}
	t.turn.isOver = false
	if t.run != nil {
		t.turn.commandID = t.run.id
	}
}

// closeTurn is for the start of a command.
func (t *commandTerminal) closeTurn() {
	switch {
	case t.turn == nil:
	case t.turn.read == t.turn.shown:
		t.turn = nil
	default:
		t.turn.isOver = true
	}
}

func (t *commandTerminal) recordTurn(readable []byte) {
	if t.turn != nil && !t.turn.isOver {
		t.turn.raw = append(t.turn.raw, readable...)
		t.turn.shown += len(readable)
	}
}

// readTurn returns the end of what the terminal showed in the turn of the user,
// and nothing while they are in control. A call that was cancelled does not
// count as having read it.
func (t *commandTerminal) readTurn(ctx context.Context) OutputPage {
	t.mutex.Lock()
	turn := t.turn
	t.mutex.Unlock()
	if turn == nil {
		return OutputPage{}
	}
	turn.reading.Lock()
	defer turn.reading.Unlock()
	fresh, secret, isReadable := t.takeTurn(ctx, turn)
	if !isReadable {
		return OutputPage{}
	}
	turn.absorb(fresh)
	return t.masked(turn.output.page(0), secret)
}

// takeTurn looks at who is in control and takes what was recorded in one step.
// What comes after it waits for reading, so the page has nothing of a later turn.
func (t *commandTerminal) takeTurn(ctx context.Context, turn *userTurn) (fresh freshOutput, secret string, isReadable bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.control.isUser() {
		return freshOutput{}, "", false
	}
	fresh = turn.take()
	if ctx.Err() == nil {
		turn.read = turn.shown
		if turn.isOver && t.turn == turn {
			t.turn = nil
		}
	}
	return fresh, turn.commandID, true
}

type handBacksKey struct{}

// WithHandBacks marks ctx as the one of a call made when the user had handed
// the terminal back that many times, see AgentSession.HandBacks. If they do it
// again before the command of the call is typed, it fails with ErrHandedBack.
//
//	found, err := agentSessions.Find(ctx, owner, id)
//	report, err := agentSessions.RunCommand(session.WithHandBacks(ctx, found.HandBacks), owner, id, "uptime")
func WithHandBacks(ctx context.Context, handBacks int) context.Context {
	return context.WithValue(ctx, handBacksKey{}, handBacks)
}

// withFirstHandBacks keeps what an earlier WithHandBacks noted.
func withFirstHandBacks(ctx context.Context, handBacks int) context.Context {
	if ctx.Value(handBacksKey{}) != nil {
		return ctx
	}
	return WithHandBacks(ctx, handBacks)
}

// isOutdated tells whether the user had the terminal since the call was made.
func (c *terminalControl) isOutdated(ctx context.Context) bool {
	before, isKnown := ctx.Value(handBacksKey{}).(int)
	return isKnown && before != c.handBacksSoFar()
}

// ReadScreenOfUser returns the end of what the terminal showed since the user
// took it, once they handed it back. The page is empty when there is nothing the
// agent did not get yet.
//
//	page, err := agentSessions.ReadScreenOfUser(ctx, owner, id)
func (a *AgentSessions) ReadScreenOfUser(ctx context.Context, owner OwnerID, id ID) (OutputPage, error) {
	_, terminal, err := a.findTerminal(ctx, owner, id)
	if err != nil {
		return OutputPage{}, err
	}
	page := terminal.readTurn(ctx)
	if _, err := a.Find(ctx, owner, id); err != nil {
		return OutputPage{}, err
	}
	return page, nil
}
