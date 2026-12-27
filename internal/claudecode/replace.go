package claudecode

import (
	"context"
	"errors"
)

// replacement is what Replace needs to swap one entry for another and to go
// back: the command line the user saw and the arguments that add it again.
type replacement struct {
	cli     string
	relay   Registration
	seen    string
	restore []string
}

// failedSwap is how far a replacement got before cause stopped it.
type failedSwap struct {
	cause error
	// removed: the previous entry is known to be gone.
	removed bool
	// relayMayBeAdded: the registration of the relay passed its deadline.
	relayMayBeAdded bool
}

// Replace puts the current relay in the place of the user's entry that runs
// seen, the Registration.FoundCommand the user agreed to remove. An entry that
// is no longer that one, or that could not be added again exactly as it is, is
// left alone. When registering fails, the previous entry is added back. When
// `claude` stops answering, the error is a StateUnknownError if the removal
// cannot be confirmed, and a RestoreFailedError if it can.
//
//	err := client.Replace(ctx, registration.FoundCommand)
func (c *Client) Replace(ctx context.Context, seen string) error {
	relay := c.locateRelay()
	if relay.RelayPath == "" {
		return &RelayMissingError{Searched: relay.RelaySearched}
	}
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return &CLIMissingError{Err: err}
	}
	swap := replacement{cli: cli, relay: relay, seen: seen}
	// Keep this the last command before the removal: `claude` only removes by
	// name, so an entry written by someone else after this answer is still
	// removed, and lost. That cannot be prevented from here.
	now, output := c.query(ctx, cli, relay)
	if now.State != StateOtherCommand || now.FoundCommand != seen {
		return &ChangedError{State: now.State}
	}
	restore, exact := restoreArguments(output)
	if !exact {
		return notRestorable(relay.RelayPath)
	}
	swap.restore = restore
	// From here on a caller that gives up must not leave the user with nothing.
	// Each command keeps its own deadline.
	return c.swapEntry(context.WithoutCancel(ctx), swap)
}

func (c *Client) swapEntry(ctx context.Context, swap replacement) error {
	if err := c.remove(ctx, swap.cli); err != nil {
		// A removal that fails, by deadline for one, may have removed already.
		now, _ := c.query(ctx, swap.cli, swap.relay)
		if isSeen(now, swap) {
			return err
		}
		return c.putBack(ctx, swap, failedSwap{cause: err, removed: now.State != StateUnknown})
	}
	if _, err := c.run(ctx, swap.cli, addArguments(swap.relay.RelayPath)...); err != nil {
		return c.putBack(ctx, swap, failedSwap{cause: err, removed: true, relayMayBeAdded: timedOut(err)})
	}
	return nil
}

func isSeen(now Registration, swap replacement) bool {
	return now.State == StateOtherCommand && now.FoundCommand == swap.seen
}

func timedOut(err error) bool { return errors.Is(err, context.DeadlineExceeded) }

// putBack adds the previous entry again after a failure. When that fails too,
// it asks what is there: a command past its deadline may have done its work.
func (c *Client) putBack(ctx context.Context, swap replacement, failed failedSwap) error {
	_, restoreErr := c.run(ctx, swap.cli, swap.restore...)
	if restoreErr == nil {
		return &RestoredError{Err: failed.cause}
	}
	switch now, _ := c.query(ctx, swap.cli, swap.relay); {
	case now.State == StateRegistered:
		return nil
	case isSeen(now, swap):
		return &RestoredError{Err: failed.cause}
	case now.State == StateUnknown && !failed.removed:
		return stateUnknown(swap, failed.cause)
	case now.State == StateUnknown && (failed.relayMayBeAdded || timedOut(restoreErr)):
		return &RestoreFailedError{Restore: commandLine(swap.restore), Check: queryLine(), Err: failed.cause}
	}
	return &RestoreFailedError{Restore: commandLine(swap.restore), Err: failed.cause}
}

func stateUnknown(swap replacement, cause error) error {
	return &StateUnknownError{Check: queryLine(), Restore: commandLine(swap.restore), Err: cause}
}

// queryLine is the command that shows the entry from a terminal.
func queryLine() string { return commandLine([]string{mcpCommand, "get", serverName}) }

func notRestorable(relay string) error {
	remove := commandLine(removeArguments())
	return &NotRestorableError{ReplaceBy: remove + " && " + commandLine(addArguments(relay))}
}
