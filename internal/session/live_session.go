package session

import (
	"context"
	"sync"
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
	// terminal is nil without shell integration.
	terminal *commandTerminal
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
			l.relayChunk(observer, buffer[:count])
		}
		if err != nil {
			break
		}
	}
	if l.terminal != nil {
		l.terminal.close()
	}
	reason := l.endReason()
	_ = l.connection.Close()
	observer.SessionEnded(l.ctx, l.id, reason)
	return reason
}

func (l *liveSession) relayChunk(observer Observer, chunk []byte) {
	if l.terminal != nil {
		chunk = l.terminal.receive(chunk)
	}
	if len(chunk) > 0 {
		observer.SessionOutput(l.ctx, l.id, chunk)
	}
}

func (l *liveSession) typeIn(keys []byte) error {
	if l.terminal != nil {
		return l.terminal.typeAsUser(keys)
	}
	_, err := l.shell.Write(keys)
	return err
}

// serveTerminal runs the shell integration until the session ends. The returned
// function waits for that, after the context of the session was cancelled.
func (l *liveSession) serveTerminal() (wait func()) {
	var serving sync.WaitGroup
	if l.terminal != nil {
		serving.Go(func() { l.terminal.serve(l.ctx) })
	}
	return serving.Wait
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
