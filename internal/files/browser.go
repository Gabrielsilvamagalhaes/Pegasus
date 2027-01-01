// Package files is what the user does with the files of a server: list a folder, open,
// save, create, rename and delete, and copy files from and to this computer. It works
// on the connection of a live session. No agent reaches it.
//
// What the server says is not trusted. Names that cannot be names are left out, and a
// server that stops answering holds nobody up. Names and paths are returned as they
// are: whoever shows them must replace the characters that do not show.
package files

import (
	"context"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// How long the server has for each thing that is asked of it.
const (
	lookLimit   = 30 * time.Second
	saveLimit   = time.Minute
	deleteLimit = 10 * time.Minute
)

// Channels opens SFTP on the connection of a session. sftpchannel.Sessions
// implements it.
//
//	var channels files.Channels = sftpchannel.NewSessions(registry)
type Channels interface {
	Open(ctx context.Context, id session.ID) (*sftpchannel.Client, error)
}

// Browser reads and changes the files of the servers of live sessions. Each session gets
// one SFTP channel, opened when it is first needed. It ends with the session.
//
//	browser := files.NewBrowser(sftpchannel.NewSessions(registry))
//	listing, err := browser.List(ctx, id, "/etc")
type Browser struct {
	channels Channels
	// life ends with Close, and with it every call under way.
	life context.Context
	end  context.CancelFunc

	// manner is how files are written.
	manner manner

	mutex sync.Mutex
	lanes map[session.ID]*lane
}

// NewBrowser returns a Browser over channels.
//
//	browser := files.NewBrowser(sftpchannel.NewSessions(registry))
func NewBrowser(channels Channels) *Browser {
	life, end := context.WithCancel(context.Background())
	return &Browser{channels: channels, life: life, end: end, lanes: map[session.ID]*lane{}}
}

// lane is the channel of one session.
type lane struct {
	// turn is held by whoever looks at client or opens it.
	turn   chan struct{}
	client *sftpchannel.Client

	accounts knownAccounts
}

func (b *Browser) laneOf(id session.ID) *lane {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.forgetEnded(id)
	found, exists := b.lanes[id]
	if !exists {
		found = &lane{turn: make(chan struct{}, 1)}
		b.lanes[id] = found
	}
	return found
}

// forgetEnded drops the lanes of the other sessions that are over and that nobody uses.
func (b *Browser) forgetEnded(current session.ID) {
	for id, other := range b.lanes {
		if id == current {
			continue
		}
		select {
		case other.turn <- struct{}{}:
			if other.client == nil || other.client.IsOver() {
				delete(b.lanes, id)
			}
			<-other.turn
		default:
		}
	}
}

// connect returns the channel of the session, and opens a new one when there is none or
// the last one ended.
func (b *Browser) connect(ctx context.Context, id session.ID) (*sftpchannel.Client, error) {
	found := b.laneOf(id)
	select {
	case found.turn <- struct{}{}:
		defer func() { <-found.turn }()
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
	if found.client != nil && !found.client.IsOver() {
		return found.client, nil
	}
	client, err := b.channels.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	found.client = client
	return client, nil
}

// work runs do on the channel of the session within limit, and explains its error. path
// is what the error is about.
func (b *Browser) work(
	ctx context.Context, id session.ID, limit time.Duration, path string,
	do func(ctx context.Context, server *sftpchannel.Client) error,
) error {
	ctx, cancel := context.WithTimeoutCause(ctx, limit, errNoAnswer)
	defer cancel()
	defer context.AfterFunc(b.life, cancel)()
	client, err := b.connect(ctx, id)
	if err != nil {
		return explainChannel(err)
	}
	done := client.Guard(ctx)
	defer done()
	if err := do(ctx, client); err != nil {
		return explain(ctx, client, path, err)
	}
	return nil
}

// Close ends the channels of all sessions, and the calls under way. It waits for no
// server: one that does not answer would hold up the end of the application.
//
//	defer browser.Close()
func (b *Browser) Close() {
	b.end()
	b.mutex.Lock()
	defer b.mutex.Unlock()
	for id, open := range b.lanes {
		open.turn <- struct{}{}
		if open.client != nil {
			open.client.Cut()
		}
		<-open.turn
		delete(b.lanes, id)
	}
}
