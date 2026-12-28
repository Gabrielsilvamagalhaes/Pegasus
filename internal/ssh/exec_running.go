package ssh

import (
	"context"
	"sync"

	gossh "golang.org/x/crypto/ssh"
)

// runningCommands are the goroutines that read what commands print. One outlives its
// call when the server does not confirm that the channel closed, and the connection,
// which owns them, ends it then. The zero value is ready.
type runningCommands struct {
	mutex    sync.Mutex
	isClosed bool
	running  sync.WaitGroup
}

// start returns false once close was called.
func (r *runningCommands) start(read func()) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.isClosed {
		return false
	}
	r.running.Go(read)
	return true
}

func (r *runningCommands) close() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.isClosed = true
}

// killWith kills the command when ctx ends. The returned function ends the watch, and
// waits for a kill in progress. x/crypto has no way to give up a read, and sshd closes
// a channel only once its command ended (issue #22). A server that knows no signals
// leaves the read to the end of the command, or of the connection.
func killWith(ctx context.Context, channel *gossh.Session) (stop func()) {
	killed := make(chan struct{})
	stopWatching := context.AfterFunc(ctx, func() {
		defer close(killed)
		_ = channel.Signal(gossh.SIGKILL)
		_ = channel.Close()
	})
	return func() {
		if !stopWatching() {
			<-killed
		}
	}
}
