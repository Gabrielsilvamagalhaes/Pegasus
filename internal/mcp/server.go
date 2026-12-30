// Package mcp is the server the agent talks to: the tools it can call, the
// gates every call goes through and the agents connected. It is the only
// package that imports the MCP Go SDK.
package mcp

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net"
	"runtime/debug"
	"slices"
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	serverName    = "pegasus"
	serverVersion = "0.1.0"
)

// Setup is what a server is made of.
//
//	setup := mcp.Setup{Tools: []mcp.Tool{mcp.NewListHostsTool(hosts)}}
type Setup struct {
	Tools []Tool
	// Gates guard every tool, the first one outermost.
	Gates     []Gate
	Observers []ClientObserver
	// Clock is the system clock when it is nil.
	Clock ClientClock
}

// Server answers the agents that connect to it.
//
//	server := mcp.NewServer(setup)
//	err := server.Serve(ctx, listener)
type Server struct {
	setup    Setup
	clients  clientRegistry
	seats    slots
	refusals slots
}

// NewServer returns a server that does not listen yet.
//
//	server := mcp.NewServer(mcp.Setup{Tools: tools})
func NewServer(setup Setup) *Server {
	if setup.Clock == nil {
		setup.Clock = systemClientClock{}
	}
	return &Server{setup: setup, seats: make(slots, maxClients), refusals: make(slots, maxRefusals)}
}

// ClientCount returns how many agents are connected now. A connection counts once
// its agent completed the handshake.
//
//	if server.ClientCount() > 0 { showAgentConnected() }
func (s *Server) ClientCount() int { return len(s.clients.list()) }

// Clients returns the agents that ClientCount counts, the longest connected first.
//
//	for _, client := range server.Clients() { show(client.ID, client.Since) }
func (s *Server) Clients() []ConnectedClient { return s.clients.list() }

// Serve answers the agents that connect to listener, up to 32 at a time, until
// ctx ends or the listener is closed. It closes the listener, disconnects the agents and returns
// after the last of their calls did. The end of ctx is not an error.
//
//	err := server.Serve(ctx, listener)
func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
	return s.ServeDoor(ctx, Door{Listener: listener})
}

// Door is a way in for clients that are told from all others by where they connect, and
// not by anything they say. Their calls go through the same gates.
//
//	err := server.ServeDoor(ctx, mcp.Door{Listener: listener, Name: "agent-2", Tools: tools})
type Door struct {
	Listener net.Listener
	// Name begins the ID of each client that comes through it, which the audit log has.
	Name string
	// Tools are for these clients alone, beside those of the Setup.
	Tools []Tool
	// Arrived hears of each client before its first call, and may be nil.
	Arrived func(client ClientID)
}

func (d Door) newClientID() ClientID {
	if d.Name == "" {
		return ClientID(rand.Text())
	}
	return ClientID(d.Name + "-" + rand.Text())
}

// ServeDoor is Serve for the clients of one door.
//
//	err := server.ServeDoor(ctx, door)
func (s *Server) ServeDoor(ctx context.Context, door Door) error {
	listener := door.Listener
	ctx, disconnectAll := context.WithCancel(ctx)
	var serving sync.WaitGroup
	defer serving.Wait()
	defer disconnectAll()
	defer func() { _ = listener.Close() }()
	defer context.AfterFunc(ctx, func() { _ = listener.Close() })()
	for {
		connection, err := acceptPatiently(ctx, listener)
		if err != nil && ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("accept an agent connection: %w", err)
		}
		serving.Go(func() { s.admit(ctx, connection, door) })
	}
}

// serveClient runs one agent from connection to disconnection. Closing the
// connection is what cancels the calls in progress: the SDK does not pass the
// end of ctx on to them.
func (s *Server) serveClient(ctx context.Context, connection net.Conn, door Door) {
	defer context.AfterFunc(ctx, func() { _ = connection.Close() })()
	client := door.newClientID()
	arriving := s.awaitArrival(client, door, func() { _ = connection.Close() })
	defer arriving.leave()
	transport := &mcpsdk.IOTransport{Reader: connection, Writer: connection}
	session, err := s.toolsFor(client, door, arriving).Connect(ctx, transport, nil)
	if err != nil {
		slog.Error("agent_handshake_failed", "client_id", client, "error", err.Error())
		_ = connection.Close()
		return
	}
	// The reason is of no use: an agent that quits may well cut a message short.
	_ = session.Wait()
}

// toolsFor builds one SDK server per agent, so a tool call knows its client
// from the connection it came through and not from anything the agent says.
func (s *Server) toolsFor(client ClientID, door Door, arriving *arrival) *mcpsdk.Server {
	sdk := mcpsdk.NewServer(
		&mcpsdk.Implementation{Name: serverName, Version: serverVersion},
		// Empty instead of nil, which would announce a logging capability.
		&mcpsdk.ServerOptions{Capabilities: &mcpsdk.ServerCapabilities{}},
	)
	for _, tool := range slices.Concat(s.setup.Tools, door.Tools) {
		tool.install(sdk, client, s.dispatch)
	}
	sdk.AddReceivingMiddleware(arriving.noteHandshake, s.passRefusedCalls(client))
	return sdk
}

func (s *Server) clientConnected(client ClientID) {
	s.clients.add(ConnectedClient{ID: client, Since: s.setup.Clock.Now()})
	slog.Info("agent_connected", "client_id", client)
	for _, observer := range s.setup.Observers {
		tellObserver(client, observer.ClientConnected)
	}
}

func (s *Server) clientDisconnected(client ClientID) {
	s.clients.remove(client)
	slog.Info("agent_disconnected", "client_id", client)
	for _, observer := range s.setup.Observers {
		tellObserver(client, observer.ClientDisconnected)
	}
}

// tellObserver contains a panic, which would end the application and every open
// session. The other observers still hear of the client (issue #13).
func tellObserver(client ClientID, tell func(ClientID)) {
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error("agent_observer_panicked", "client_id", client,
				"panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
		}
	}()
	tell(client)
}
