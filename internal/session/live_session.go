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
	// control is nil when no agent can ever have the session.
	control *terminalControl
	// sharing makes one of Share and leaving the session to the user wait for the
	// other. It is taken before every other lock.
	sharing sync.Mutex
	// relaying keeps the calls to the observer in order: the shell integration
	// shows output it had held back from a goroutine of its own.
	relaying sync.Mutex
	isOver   bool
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
	l.endRelay()
	observer.SessionEnded(l.ctx, l.id, reason)
	return reason
}

func (l *liveSession) relayChunk(observer Observer, chunk []byte) {
	// The prompt may have changed whether the user can hand the terminal back.
	defer l.control.announce()
	l.relaying.Lock()
	defer l.relaying.Unlock()
	output := markedOutput{shown: chunk}
	if l.terminal != nil {
		output = l.terminal.receiveMarked(chunk)
	}
	l.show(observer, output)
}

// show runs under relaying.
func (l *liveSession) show(observer Observer, output markedOutput) {
	if !output.isEmpty() {
		l.control.noteShown(output.shown)
		showOutput(l.ctx, observer, l.id, output.shown, output.marks)
	}
}

// endRelay makes sure that nothing is shown after the end.
func (l *liveSession) endRelay() {
	l.relaying.Lock()
	defer l.relaying.Unlock()
	l.isOver = true
}

// relayLate shows what the shell integration held back, without waiting for the
// shell to print something else.
func (l *liveSession) relayLate(observer Observer) {
	l.relaying.Lock()
	defer l.relaying.Unlock()
	if late := l.terminal.takeLate(); !l.isOver {
		l.show(observer, markedOutput{shown: late})
	}
}

// serveTerminal runs the shell integration until the session ends. The returned
// function waits for that, after the context of the session was cancelled, and
// then settles the command that was still running.
func (l *liveSession) serveTerminal(observer Observer) (wait func()) {
	if l.terminal == nil {
		return func() {}
	}
	var serving sync.WaitGroup
	serving.Go(func() { l.terminal.serve(l.ctx, func() { l.relayLate(observer) }) })
	return func() {
		serving.Wait()
		l.terminal.settle()
	}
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
