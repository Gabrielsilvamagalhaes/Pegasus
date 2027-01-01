package chat

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// maxLineBytes bounds a line of the stream. The output of a tool is the longest
	// there is, and Pegasus bounds that far below.
	maxLineBytes = 8 * 1024 * 1024
	// maxPrinted bounds what is kept of stderr.
	maxPrinted = 4096
	// pipeWait is how long a child of the ended process may keep its output open.
	pipeWait = 2 * time.Second
	// outboxSize is more than a turn needs: its message, the requests of Pegasus, and each
	// of MaxWaiting messages sent, taken back and sent again.
	outboxSize = 64
)

// patience is how long each way to end something may take before the next, harder
// one.
type patience struct {
	// interrupt is for the request to stop an answer, signal for the SIGINT after it.
	interrupt, signal time.Duration
	// exit is for a process that was told to end.
	exit time.Duration
}

var defaultPatience = patience{interrupt: 5 * time.Second, signal: 3 * time.Second, exit: 2 * time.Second}

// processSpec is what to run and who hears of it.
type processSpec struct {
	path      string
	args, env []string
	directory string
	patience  patience
	engine    Engine
	// onLine gets each line of stdout, one at a time.
	onLine func(line []byte)
	// onEnd is called once, after the last line, with what is kept of stderr.
	onEnd func(printed string)
}

// process is a running `claude`. A goroutine of its own waits for it and for the two
// that write to it and watch over its stops; stop waits for that one.
type process struct {
	command  *exec.Cmd
	patience patience
	outbox   chan []byte
	// interrupted asks to see that a turn ends, settled says that it did.
	interrupted, settled chan struct{}
	kill                 context.CancelFunc
	ended                chan struct{}
}

func startProcess(spec processSpec) (*process, error) {
	ctx, kill := context.WithCancel(context.Background())
	command := exec.CommandContext(ctx, spec.path, spec.args...)
	command.Dir, command.Env, command.WaitDelay = spec.directory, spec.env, pipeWait
	printed := &firstBytes{limit: maxPrinted}
	command.Stdout, command.Stderr = &lineSplitter{limit: maxLineBytes, onLine: spec.onLine}, printed
	p := &process{
		command: command, patience: spec.patience, outbox: make(chan []byte, outboxSize), kill: kill,
		interrupted: make(chan struct{}, 1), settled: make(chan struct{}, 1), ended: make(chan struct{}),
	}
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return p.signalGroup(syscall.SIGKILL) }
	if err := p.start(ctx, func() { spec.onEnd(printed.String()) }); err != nil {
		kill()
		return nil, err
	}
	return p, nil
}

func (p *process) start(ctx context.Context, onEnd func()) error {
	stdin, err := p.command.StdinPipe()
	if err == nil {
		err = p.command.Start()
	}
	if err != nil {
		return fmt.Errorf("start %s: %w", p.command.Path, err)
	}
	go func() {
		defer close(p.ended)
		var helpers sync.WaitGroup
		helpers.Go(func() { p.deliver(ctx, stdin.Write) })
		helpers.Go(func() { p.enforceStops(ctx) })
		// How it ended says nothing that the stream and stderr did not.
		_ = p.command.Wait()
		p.kill()
		helpers.Wait()
		onEnd()
	}()
	return nil
}

// deliver writes to the process, which may not be reading.
func (p *process) deliver(ctx context.Context, write func([]byte) (int, error)) {
	for {
		select {
		case <-ctx.Done():
			return
		case line := <-p.outbox:
			if _, err := write(line); err != nil {
				return
			}
		}
	}
}

// send never blocks. A process that reads nothing for that long is no use.
func (p *process) send(line []byte) {
	select {
	case p.outbox <- line:
	default:
		p.kill()
	}
}

// interrupt asks for the end of the turn, and gets it with a signal when nothing
// comes of that: the request is not documented.
func (p *process) interrupt() {
	take(p.settled)
	p.send(interruptLine())
	offer(p.interrupted)
}

// settle tells that the turn ended.
func (p *process) settle() { offer(p.settled) }

func (p *process) enforceStops(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.interrupted:
			p.enforceStop(ctx)
		}
	}
}

func (p *process) enforceStop(ctx context.Context) {
	if p.isSettledWithin(ctx, p.patience.interrupt) {
		return
	}
	_ = p.signalGroup(syscall.SIGINT)
	if !p.isSettledWithin(ctx, p.patience.signal) {
		p.kill()
	}
}

func (p *process) isSettledWithin(ctx context.Context, limit time.Duration) bool {
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-p.settled:
		return true
	case <-ctx.Done():
		return true
	case <-timer.C:
		return false
	}
}

// stop ends the process and everything it started, and waits for it.
func (p *process) stop() {
	_ = p.signalGroup(syscall.SIGTERM)
	timer := time.NewTimer(p.patience.exit)
	defer timer.Stop()
	select {
	case <-p.ended:
	case <-timer.C:
		p.kill()
		<-p.ended
	}
}

// signalGroup reaches the relay too, which is a child of the process.
func (p *process) signalGroup(signal syscall.Signal) error {
	select {
	case <-p.ended:
		return os.ErrProcessDone
	default:
	}
	err := syscall.Kill(-p.command.Process.Pid, signal)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

func offer(signal chan struct{}) {
	select {
	case signal <- struct{}{}:
	default:
	}
}

func take(signal chan struct{}) {
	select {
	case <-signal:
	default:
	}
}

// lineSplitter hands on whole lines and drops those over the limit.
type lineSplitter struct {
	limit   int
	onLine  func(line []byte)
	pending []byte
	isLong  bool
}

func (s *lineSplitter) Write(chunk []byte) (int, error) {
	size := len(chunk)
	for len(chunk) > 0 {
		end := bytes.IndexByte(chunk, '\n')
		if end < 0 {
			s.keep(chunk)
			break
		}
		s.keep(chunk[:end])
		s.finish()
		chunk = chunk[end+1:]
	}
	return size, nil
}

func (s *lineSplitter) keep(piece []byte) {
	s.isLong = s.isLong || len(s.pending)+len(piece) > s.limit
	if s.isLong {
		s.pending = nil
		return
	}
	s.pending = append(s.pending, piece...)
}

func (s *lineSplitter) finish() {
	if !s.isLong && len(s.pending) > 0 {
		s.onLine(s.pending)
	}
	s.pending, s.isLong = s.pending[:0], false
}

// firstBytes keeps the first limit bytes and drops the rest.
type firstBytes struct {
	kept  []byte
	limit int
}

func (f *firstBytes) Write(chunk []byte) (int, error) {
	f.kept = append(f.kept, chunk[:min(len(chunk), f.limit-len(f.kept))]...)
	return len(chunk), nil
}

func (f *firstBytes) String() string { return strings.ToValidUTF8(string(f.kept), "") }
