package files

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

const (
	// copiesAtOnce keeps copies from taking all the channels that a server allows on
	// one connection, 10 with OpenSSH.
	copiesAtOnce = 3
	// silenceLimit is how long a copy goes on without a byte.
	silenceLimit = time.Minute
	// noticePause is how often at most the progress of a copy is told.
	noticePause = 200 * time.Millisecond
)

// CopyID names one copy.
//
//	copies.Cancel(id)
type CopyID string

// Direction is which way the files of a copy go.
//
//	if status.Direction == files.Upload { refresh(status.Folder) }
type Direction string

// The directions.
const (
	Upload   Direction = "upload"
	Download Direction = "download"
)

// CopyState is how far a copy is.
//
//	if status.State == files.CopyFailed { explain(status.Failure) }
type CopyState string

// The states. The last three are final.
const (
	CopyRunning   CopyState = "running"
	CopyDone      CopyState = "done"
	CopyFailed    CopyState = "failed"
	CopyCancelled CopyState = "cancelled"
)

// CopyStatus tells where a copy is. It holds no path of this computer.
//
//	notify := func(status files.CopyStatus) { emit("files:copy-changed", status) }
type CopyStatus struct {
	ID        CopyID     `json:"id"`
	SessionID session.ID `json:"sessionId"`
	Direction Direction  `json:"direction"`
	State     CopyState  `json:"state"`
	// Folder is the one on the server that the files are in or come to.
	Folder string `json:"folder"`
	// Name is the file that is being copied, the last one after the end.
	Name string `json:"name"`
	// Done counts the files that are complete, of Total.
	Done  int `json:"done"`
	Total int `json:"total"`
	// Bytes counts those of the current file, of Size.
	Bytes int64 `json:"bytes"`
	Size  int64 `json:"size"`
	// Failure is set in the state CopyFailed.
	Failure error `json:"-"`
}

// Copies are the uploads and downloads of the user. Each one has an SFTP channel of its
// own, and ends with its session.
//
//	copies := files.NewCopies(sftpchannel.NewSessions(registry), notify)
//	defer copies.Close()
type Copies struct {
	channels Channels
	notify   func(CopyStatus)
	places   chan struct{}
	context  context.Context
	stop     context.CancelFunc

	mutex   sync.Mutex
	cancels map[CopyID]context.CancelFunc
	running sync.WaitGroup
}

// NewCopies returns Copies that tell notify about every change. The calls for one copy
// come one after the other.
//
//	copies := files.NewCopies(channels, notify)
func NewCopies(channels Channels, notify func(CopyStatus)) *Copies {
	life, stop := context.WithCancel(context.Background())
	return &Copies{
		channels: channels, notify: notify, places: make(chan struct{}, copiesAtOnce),
		context: life, stop: stop, cancels: map[CopyID]context.CancelFunc{},
	}
}

// Cancel stops a copy, which removes the file it was writing. Those that are complete
// stay. It does nothing to a copy that is over.
//
//	copies.Cancel(status.ID)
func (c *Copies) Cancel(id CopyID) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if cancel, isRunning := c.cancels[id]; isRunning {
		cancel()
	}
}

// Close cancels all copies and waits for them.
//
//	defer copies.Close()
func (c *Copies) Close() {
	c.stop()
	c.running.Wait()
}

// start runs do in a goroutine that Close waits for.
func (c *Copies) start(status CopyStatus, do func(*copying) error) CopyID {
	status.ID, status.State = CopyID(rand.Text()), CopyRunning
	ctx, cancel := context.WithCancelCause(c.context)
	c.mutex.Lock()
	c.cancels[status.ID] = func() { cancel(context.Canceled) }
	c.mutex.Unlock()
	c.running.Go(func() {
		defer cancel(nil)
		defer c.forget(status.ID)
		copying := newCopying(ctx, cancel, status, c.notify)
		copying.finish(c.run(copying, do))
	})
	return status.ID
}

func (c *Copies) forget(id CopyID) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.cancels, id)
}

// run waits for a place, opens the channel and does the work.
func (c *Copies) run(copying *copying, do func(*copying) error) error {
	copying.tell()
	select {
	case c.places <- struct{}{}:
		defer func() { <-c.places }()
	case <-copying.ctx.Done():
		return context.Cause(copying.ctx)
	}
	copying.watchSilence()
	defer copying.silence.Stop()
	server, err := c.channels.Open(copying.ctx, copying.status.SessionID)
	if err != nil {
		return explainChannel(err)
	}
	copying.server = server
	defer func() { _ = server.Close() }()
	defer server.Guard(copying.ctx)()
	return do(copying)
}

// copying is one copy while it runs. Only its goroutine uses it.
type copying struct {
	ctx     context.Context
	cancel  context.CancelCauseFunc
	server  *sftpchannel.Client
	status  CopyStatus
	notify  func(CopyStatus)
	told    time.Time
	silence *time.Timer
}

func newCopying(
	ctx context.Context, cancel context.CancelCauseFunc, status CopyStatus, notify func(CopyStatus),
) *copying {
	return &copying{ctx: ctx, cancel: cancel, status: status, notify: notify}
}

func (c *copying) tell() {
	c.told = time.Now()
	c.notify(c.status)
}

func (c *copying) watchSilence() {
	c.silence = time.AfterFunc(silenceLimit, func() { c.cancel(errNoAnswer) })
}

// advance counts bytes that were copied.
func (c *copying) advance(count int) {
	c.silence.Reset(silenceLimit)
	c.status.Bytes += int64(count)
	if time.Since(c.told) >= noticePause {
		c.tell()
	}
}

func (c *copying) begin(name string, size int64) {
	c.status.Name, c.status.Size, c.status.Bytes = name, size, 0
	c.tell()
}

func (c *copying) finish(err error) {
	switch {
	case err == nil:
		c.status.State = CopyDone
	case errors.Is(context.Cause(c.ctx), context.Canceled) && !leavesTraces(err):
		c.status.State = CopyCancelled
	default:
		c.status.State, c.status.Failure = CopyFailed, err
	}
	c.tell()
}
