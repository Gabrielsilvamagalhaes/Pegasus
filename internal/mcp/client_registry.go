package mcp

import (
	"slices"
	"sync"
	"time"
)

// ClientClock tells the time to what follows the connections of agents. The system
// clock is the default.
//
//	server := mcp.NewServer(mcp.Setup{Clock: clock})
type ClientClock interface {
	Now() time.Time
	After(wait time.Duration) <-chan time.Time
}

type systemClientClock struct{}

func (systemClientClock) Now() time.Time { return time.Now() }

func (systemClientClock) After(wait time.Duration) <-chan time.Time { return time.After(wait) }

// ConnectedClient is a connected agent as the user may tell it from the others. The
// name an agent gives itself is not in it: any agent can give any name.
//
//	for _, client := range server.Clients() { show(client.ID, client.Since) }
type ConnectedClient struct {
	ID    ClientID
	Since time.Time
}

// clientRegistry knows who is connected. The zero value is ready.
type clientRegistry struct {
	mutex sync.Mutex
	// connected is in the order they came.
	connected []ConnectedClient
}

func (r *clientRegistry) add(client ConnectedClient) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.connected = append(r.connected, client)
}

func (r *clientRegistry) remove(id ClientID) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.connected = slices.DeleteFunc(r.connected, func(client ConnectedClient) bool { return client.ID == id })
}

func (r *clientRegistry) list() []ConnectedClient {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return slices.Clone(r.connected)
}
