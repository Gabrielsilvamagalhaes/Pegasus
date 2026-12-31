package transfer

import (
	"crypto/rand"
	"slices"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FolderCopyID names one copy of a folder. It is random.
//
//	copies.Stop(shown.ID)
type FolderCopyID string

// FolderCopyState is how a copy goes, or how it ended.
//
//	if copied.State != transfer.FolderCopying { offerToClose() }
type FolderCopyState string

// The states. The interface has a text for each.
const (
	FolderCopying FolderCopyState = "copying"
	FolderCopied  FolderCopyState = "copied"
	// FolderStopped means that the user stopped it, here or by taking the terminal.
	FolderStopped FolderCopyState = "stopped"
	// FolderCutOff means that the connection or the access of the agent ended.
	FolderCutOff FolderCopyState = "cut_off"
	// FolderChanged means that Current is not what the user saw, so it was not replaced.
	FolderChanged FolderCopyState = "changed"
	FolderFailed  FolderCopyState = "failed"
)

// FolderCopy is how far a copy got.
//
//	for _, copied := range copies.List() { show(copied.DoneFiles, copied.Files) }
type FolderCopy struct {
	ID        FolderCopyID
	SessionID session.ID
	Direction Direction
	HostName  string
	// Folder is where it goes.
	Folder           string
	Files, DoneFiles int
	Bytes, DoneBytes int64
	LeftOut          int
	State            FolderCopyState
	// Current is the file that is copied, or that the copy ended at.
	Current string
	// IsUnsure is set when nobody knows whether Current is in place.
	IsUnsure bool
}

// newsInterval is how often the listener hears of a copy that goes on.
const newsInterval = 100 * time.Millisecond

// maxEndedCopies bounds the copies that ended and that nobody dismissed.
const maxEndedCopies = 32

// FolderCopies are the folders that agents copy right now, and those that ended until the
// user dismisses them. It is safe for concurrent use.
//
//	copies := transfer.NewFolderCopies()
//	copies.OnChanged(func() { emit("foldercopy:changed") })
type FolderCopies struct {
	mutex   sync.Mutex
	entries []*FolderProgress
	// changed is set before anything else is called.
	changed func()
}

// NewFolderCopies returns an empty list.
//
//	copies := transfer.NewFolderCopies()
func NewFolderCopies() *FolderCopies { return &FolderCopies{changed: func() {}} }

// OnChanged has listener called when a copy starts, ends or is dismissed, and some times a
// second in between. Call it before anything else.
//
//	copies.OnChanged(func() { emit("foldercopy:changed") })
func (c *FolderCopies) OnChanged(listener func()) { c.changed = listener }

// FolderProgress is one copy for whoever runs it. Its methods are for one goroutine.
//
//	progress := copies.Begin(started, func() { cancel(errStopped) })
//	defer func() { progress.End(state, false) }()
type FolderProgress struct {
	copies *FolderCopies
	copy   FolderCopy
	stop   func()
	toldAt time.Time
}

// Begin lists a copy. What an earlier one of the session ended with is dismissed. stop is
// called when the user stops it, and must not block.
//
//	progress := copies.Begin(transfer.FolderCopy{SessionID: id, Files: 35, Bytes: 4_600_000}, stop)
func (c *FolderCopies) Begin(started FolderCopy, stop func()) *FolderProgress {
	started.ID, started.State = FolderCopyID(rand.Text()), FolderCopying
	progress := &FolderProgress{copies: c, copy: started, stop: stop, toldAt: time.Now()}
	c.mutex.Lock()
	c.entries = slices.DeleteFunc(c.entries, func(entry *FolderProgress) bool {
		return entry.copy.SessionID == started.SessionID && entry.copy.State != FolderCopying
	})
	c.entries = append(c.entries, progress)
	c.mutex.Unlock()
	c.changed()
	return progress
}

// At tells which file is next.
//
//	progress.At("assets/app.css")
func (p *FolderProgress) At(name string) { p.note(func(copied *FolderCopy) { copied.Current = name }) }

// Read counts bytes that left the source.
//
//	plan.OnRead = progress.Read
func (p *FolderProgress) Read(bytes int) {
	p.note(func(copied *FolderCopy) { copied.DoneBytes += int64(bytes) })
}

// FileDone counts a file that is in place.
//
//	progress.FileDone()
func (p *FolderProgress) FileDone() { p.note(func(copied *FolderCopy) { copied.DoneFiles++ }) }

func (p *FolderProgress) note(change func(copied *FolderCopy)) {
	p.copies.mutex.Lock()
	change(&p.copy)
	isNews := time.Since(p.toldAt) >= newsInterval
	if isNews {
		p.toldAt = time.Now()
	}
	p.copies.mutex.Unlock()
	if isNews {
		p.copies.changed()
	}
}

// End keeps how the copy ended until it is dismissed. isUnsure is for a last file that may
// or may not be in place.
//
//	progress.End(transfer.FolderCopied, false)
func (p *FolderProgress) End(state FolderCopyState, isUnsure bool) {
	p.copies.mutex.Lock()
	p.copy.State, p.copy.IsUnsure = state, isUnsure
	p.copies.dropOldest()
	p.copies.mutex.Unlock()
	p.copies.changed()
}

func (c *FolderCopies) dropOldest() {
	ended := 0
	for _, entry := range c.entries {
		if entry.copy.State != FolderCopying {
			ended++
		}
	}
	c.entries = slices.DeleteFunc(c.entries, func(entry *FolderProgress) bool {
		isOver := ended > maxEndedCopies && entry.copy.State != FolderCopying
		if isOver {
			ended--
		}
		return isOver
	})
}

// List returns the copies, the oldest first.
//
//	shown := copies.List()
func (c *FolderCopies) List() []FolderCopy {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	listed := make([]FolderCopy, 0, len(c.entries))
	for _, entry := range c.entries {
		listed = append(listed, entry.copy)
	}
	return listed
}

// Stop ends a copy for the user. What is in place stays. It does nothing to one that ended.
//
//	copies.Stop(shown.ID)
func (c *FolderCopies) Stop(id FolderCopyID) {
	if entry := c.find(id, true); entry != nil {
		entry.stop()
	}
}

func (c *FolderCopies) find(id FolderCopyID, isRunning bool) *FolderProgress {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	index := slices.IndexFunc(c.entries, func(entry *FolderProgress) bool {
		return entry.copy.ID == id && (entry.copy.State == FolderCopying) == isRunning
	})
	if index < 0 {
		return nil
	}
	return c.entries[index]
}

// Dismiss forgets a copy that ended.
//
//	copies.Dismiss(shown.ID)
func (c *FolderCopies) Dismiss(id FolderCopyID) {
	ended := c.find(id, false)
	if ended == nil {
		return
	}
	c.mutex.Lock()
	c.entries = slices.DeleteFunc(c.entries, func(entry *FolderProgress) bool { return entry == ended })
	c.mutex.Unlock()
	c.changed()
}
