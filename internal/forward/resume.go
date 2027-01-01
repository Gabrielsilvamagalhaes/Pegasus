package forward

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// interruptedForward was running when the session that carried it ended.
type interruptedForward struct {
	saved   Forward
	carrier session.ID
}

// Resume starts the forwards that the end of a session interrupted, once another
// session took its place. One that the user started, stopped or changed since is left
// alone. What fails is reported as the status of that forward.
//
//	runner.Resume(ctx, lost)
func (r *Runner) Resume(ctx context.Context, ended session.ID) {
	for _, saved := range r.interruptedBy(ended) {
		if err := r.Start(ctx, saved); err != nil {
			slog.Warn("forward_not_resumed", "forward_id", saved.ID, "error", err.Error())
		}
	}
}

func (r *Runner) interruptedBy(ended session.ID) []Forward {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	found := []Forward(nil)
	for _, interrupted := range r.interrupted {
		if interrupted.carrier == ended {
			found = append(found, interrupted.saved)
		}
	}
	return found
}

// noteInterrupted runs under mutex, as a forward ends.
func (r *Runner) noteInterrupted(running *activeForward, failure *Failure) {
	if failure != nil {
		return
	}
	select {
	case <-running.tunnel.Ended():
		// No session can take the place of a way through any of several.
		if carrier := running.tunnel.SessionID(); carrier != "" {
			r.interrupted[running.saved.ID] = interruptedForward{saved: running.saved, carrier: carrier}
		}
	default:
	}
}

func (r *Runner) forgetInterrupted(id ID) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	delete(r.interrupted, id)
}
