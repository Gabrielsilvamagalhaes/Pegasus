package sshtest

import (
	"net"
	"sync/atomic"
)

// heldConn is the server end of a connection that StallExit can hold.
type heldConn struct {
	net.Conn
	server *LoopbackServer
	isHeld atomic.Bool
}

// Read withholds what comes while a command is held.
func (h *heldConn) Read(buffer []byte) (int, error) {
	count, err := h.Conn.Read(buffer)
	if h.isHeld.Load() {
		select {
		case <-h.server.ended:
		case <-h.server.closing:
		}
	}
	return count, err
}

// holdCommand comes before the reply to the request, which the client waits for.
func (s *LoopbackServer) holdCommand(conn *heldConn) {
	if s.Stall == StallExit {
		conn.isHeld.Store(true)
		s.Held <- struct{}{}
	}
}

// EndCommands ends every command that StallExit held, and has the server read what
// came meanwhile. Call it once.
//
//	server.EndCommands()
func (s *LoopbackServer) EndCommands() { close(s.ended) }

// Signals returns the signals that clients sent to their commands.
//
//	if got := server.Signals(); !slices.Equal(got, []string{"KILL"}) { t.Errorf("signals = %q", got) }
func (s *LoopbackServer) Signals() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return append([]string(nil), s.signals...)
}

func (s *LoopbackServer) noteSignal(name string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.signals = append(s.signals, name)
}
