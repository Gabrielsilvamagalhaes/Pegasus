package app

import (
	"context"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
)

// agentLinkIdle is how long a connection that only agents use stays open after the last
// call, for the next one.
const agentLinkIdle = 5 * time.Minute

// agentLinks are the connections that agents use. They take the one the user has open, and
// open one of their own only where there is none. What the user opens and closes is never
// touched.
type agentLinks struct {
	ofUser *openDatabases
	own    *openDatabases
	idle   time.Duration

	mutex sync.Mutex
	uses  map[database.ID]*linkUse
}

// linkUse counts the calls on a connection of the agents.
type linkUse struct {
	// opening is held while the connection is opened, so that two calls share it.
	opening sync.Mutex
	calls   int
	closing *time.Timer
}

func newAgentLinks(ofUser *openDatabases, idle time.Duration) *agentLinks {
	return &agentLinks{
		ofUser: ofUser, own: newOpenDatabases(func(database.ID) {}), idle: idle, uses: map[database.ID]*linkUse{},
	}
}

// client returns a client that stays open until release, unless the user ends it.
func (a *agentLinks) client(
	ctx context.Context, id database.ID, open func(context.Context) (databaseLink, error),
) (client databaseClient, release func(), err error) {
	if client, err := a.ofUser.client(id); err == nil {
		return client, func() {}, nil
	}
	use := a.begin(id)
	release = func() { a.finish(id, use) }
	client, err = a.openOwn(ctx, id, use, open)
	if err != nil {
		release()
		return nil, nil, err
	}
	return client, release, nil
}

func (a *agentLinks) openOwn(
	ctx context.Context, id database.ID, use *linkUse, open func(context.Context) (databaseLink, error),
) (databaseClient, error) {
	use.opening.Lock()
	defer use.opening.Unlock()
	if client, err := a.own.client(id); err == nil {
		return client, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	link, err := a.own.connect(ctx, id, open)
	return link.client, err
}

func (a *agentLinks) begin(id database.ID) *linkUse {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	use := a.uses[id]
	if use == nil {
		use = &linkUse{}
		a.uses[id] = use
	}
	use.calls++
	if use.closing != nil {
		use.closing.Stop()
	}
	return use
}

func (a *agentLinks) finish(id database.ID, use *linkUse) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	use.calls--
	if use.calls == 0 {
		use.closing = time.AfterFunc(a.idle, func() { a.endIdle(id, use) })
	}
}

func (a *agentLinks) endIdle(id database.ID, use *linkUse) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if use.calls == 0 {
		a.own.end(id)
	}
}

// endAll ends the connections that only agents use.
func (a *agentLinks) endAll() {
	a.mutex.Lock()
	for _, use := range a.uses {
		if use.closing != nil {
			use.closing.Stop()
		}
	}
	a.mutex.Unlock()
	a.own.endAll()
}
