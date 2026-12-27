//go:build integration

package integration

import (
	"context"
	"io"
	"net"
	"testing"
	"time"
)

// behindSlowNetwork returns server as seen over a network that takes delay in each
// direction. The proxy ends with the test.
//
//	far := server.behindSlowNetwork(t, 60*time.Millisecond) // a round trip of 120 ms
func (s *Server) behindSlowNetwork(t *testing.T, delay time.Duration) *Server {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	check(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			near, err := listener.Accept()
			if err != nil {
				return
			}
			go s.relaySlowly(t.Context(), near, delay)
		}
	}()
	far := &Server{Endpoint: s.Endpoint, HostKey: s.HostKey, ClientKey: s.ClientKey, container: s.container}
	far.Endpoint.Port = listener.Addr().(*net.TCPAddr).Port
	return far
}

func (s *Server) relaySlowly(ctx context.Context, near net.Conn, delay time.Duration) {
	var network net.Dialer
	far, err := network.DialContext(ctx, "tcp", s.Endpoint.String())
	if err != nil {
		_ = near.Close()
		return
	}
	go copyLate(far, near, delay)
	copyLate(near, far, delay)
}

type lateChunk struct {
	due  time.Time
	data []byte
}

// copyLate keeps the order and the pace, so only the latency grows.
func copyLate(to io.WriteCloser, from io.Reader, delay time.Duration) {
	chunks := make(chan lateChunk, 4096)
	go func() {
		defer close(chunks)
		for {
			buffer := make([]byte, 32*1024)
			count, err := from.Read(buffer)
			if err != nil {
				return
			}
			chunks <- lateChunk{due: time.Now().Add(delay), data: buffer[:count]}
		}
	}()
	defer func() { _ = to.Close() }()
	for chunk := range chunks {
		time.Sleep(time.Until(chunk.due))
		_, _ = to.Write(chunk.data)
	}
}
