package mcp

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// handshakeLimit is how long a connection may hold a seat before its agent
// completed the handshake. An agent does that as soon as it started the relay.
// Without a limit, 32 connections that say nothing kept every agent out for good
// (issue #23, f3).
//
// Once it did there is no limit: a conversation may well be idle for hours, and an
// agent does not start the relay again when it is hung up on.
const handshakeLimit = 10 * time.Second

// errHandshakeTooLate reaches nobody: the connection is closed already.
var errHandshakeTooLate = errors.New("the handshake came after its time was over")

// arrival is the start of one connection. Either its agent completes the handshake
// and is a client from then on, or it is hung up on. Whatever comes first decides,
// once.
type arrival struct {
	connect    func()
	disconnect func()

	deciding sync.Once
	// decided is closed by the decision.
	decided chan struct{}
	// isClient may only be read after deciding.
	isClient bool
	watching sync.WaitGroup
}

// awaitArrival calls hangUp when the agent takes too long. The caller owns the
// arrival and ends it with leave.
func (s *Server) awaitArrival(client ClientID, door Door, hangUp func()) *arrival {
	arriving := &arrival{
		connect: func() {
			s.clientConnected(client)
			if door.Arrived != nil {
				tellObserver(client, door.Arrived)
			}
		},
		disconnect: func() { s.clientDisconnected(client) },
		decided:    make(chan struct{}),
	}
	limit := s.setup.Clock.After(handshakeLimit)
	arriving.watching.Go(func() {
		select {
		case <-arriving.decided:
		case <-limit:
			arriving.expire(client, hangUp)
		}
	})
	return arriving
}

// noteHandshake is the middleware that sees the handshake succeed. The SDK refuses
// by itself whatever may not come before it, so the first request that gets here
// proves it: initialize, or for an agent of protocol 2026-07-28, which has none, any
// other. A ping may come at any time, and a notification says nothing.
//
// The client is announced before the request is carried out, and requests that come
// at once wait for that, so observers hear of the client before its first call.
func (a *arrival) noteHandshake(next mcpsdk.MethodHandler) mcpsdk.MethodHandler {
	return func(ctx context.Context, method string, request mcpsdk.Request) (mcpsdk.Result, error) {
		if method == "ping" || strings.HasPrefix(method, "notifications/") {
			return next(ctx, method, request)
		}
		if !a.arrive() {
			return nil, errHandshakeTooLate
		}
		return next(ctx, method, request)
	}
}

func (a *arrival) arrive() (isClient bool) {
	a.deciding.Do(func() {
		close(a.decided)
		a.isClient = true
		a.connect()
	})
	return a.isClient
}

func (a *arrival) expire(client ClientID, hangUp func()) {
	a.deciding.Do(func() {
		close(a.decided)
		slog.Warn("agent_handshake_timed_out", "client_id", client, "limit_ms", handshakeLimit.Milliseconds())
		hangUp()
	})
}

// leave runs after the last call of the agent returned.
func (a *arrival) leave() {
	a.deciding.Do(func() { close(a.decided) })
	a.watching.Wait()
	if a.isClient {
		a.disconnect()
	}
}
