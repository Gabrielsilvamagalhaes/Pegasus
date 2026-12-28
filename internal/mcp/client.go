package mcp

// ClientID identifies one connected agent, which is one relay connection, for
// as long as it stays connected. The server creates it and never reuses it.
//
//	owners := map[session.ID]mcp.ClientID{id: call.Client}
type ClientID string

// ClientObserver hears about agents coming and going. Calls about one client
// arrive in order: connected, its tool calls, disconnected. Calls about
// different clients may overlap. Server.ClientCount already includes the
// change when the observer runs. A connection whose agent never completes the
// handshake is no client, and nobody hears of it.
//
//	mcp.NewServer(mcp.Setup{Observers: []mcp.ClientObserver{observer}})
type ClientObserver interface {
	ClientConnected(client ClientID)
	// ClientDisconnected runs after the last tool call of the client returned.
	ClientDisconnected(client ClientID)
}
