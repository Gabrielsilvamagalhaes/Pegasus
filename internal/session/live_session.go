package session

import (
	"context"
	"sync/atomic"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// outputChunkSize matches the largest SSH data packet, so one read never
// splits what the server sent at once.
const outputChunkSize = 32 * 1024

// liveSession is one open shell. The goroutine that runs relayOutput belongs
// to it: close stops that goroutine and waits for done.
type liveSession struct {
	id         ID
	connection ssh.Connection
	shell      ssh.Shell
	ctx        context.Context
	cancel     context.CancelFunc
	done       chan struct{}
	// unanswered is set when the keepalive gave up on the server.
	unanswered atomic.Bool
}

func newLiveSession(id ID, connection ssh.Connection, shell ssh.Shell) *liveSession {
	ctx, cancel := context.WithCancel(context.Background())
	return &liveSession{
		id: id, connection: connection, shell: shell, ctx: ctx, cancel: cancel, done: make(chan struct{}),
	}
}

// relayOutput copies output to observer until the shell ends.
func (l *liveSession) relayOutput(observer Observer) EndReason {
	defer l.cancel()
	buffer := make([]byte, outputChunkSize)
	for {
		count, err := l.shell.Read(buffer)
		if count > 0 {
			observer.SessionOutput(l.ctx, l.id, buffer[:count])
		}
		if err != nil {
			break
		}
	}
	reason := l.endReason()
	_ = l.connection.Close()
	observer.SessionEnded(l.ctx, l.id, reason)
	return reason
}

func (l *liveSession) endReason() EndReason {
	err := l.shell.Wait()
	if l.ctx.Err() != nil {
		return EndClosed
	}
	if l.unanswered.Load() {
		return EndNoReply
	}
	if err != nil {
		return EndConnectionLost
	}
	return EndExited
}

func (l *liveSession) close() {
	l.cancel()
	_ = l.connection.Close()
	<-l.done
}
