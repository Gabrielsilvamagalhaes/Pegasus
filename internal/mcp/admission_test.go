package mcp

import (
	"context"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

func dial(t *testing.T, socket string) net.Conn {
	t.Helper()
	connection, err := agentsocket.Dial(context.Background(), socket)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return connection
}

func tryHandshake(t *testing.T, socket string) error {
	t.Helper()
	connection := dial(t, socket)
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-agent", Version: "1"}, nil)
	agent, err := client.Connect(context.Background(),
		&mcpsdk.IOTransport{Reader: connection, Writer: connection}, nil)
	if err == nil {
		_ = agent.Close()
	}
	return err
}

func TestRunningOutOfFileDescriptorsDoesNotEndTheBridge(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	listener, err := agentsocket.Listen(context.Background(), socket)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	server := NewServer(Setup{})
	go func() { served <- server.Serve(ctx, &FakeExhaustedListener{Listener: listener, Failures: 3}) }()
	if err := tryHandshake(t, socket); err != nil {
		t.Errorf("Connect() after the failures = %v, want an agent served", err)
	}
	cancel()
	if err := receive(t, served); err != nil {
		t.Errorf("Serve() error = %v", err)
	}
}

func TestStoppingDoesNotWaitForTheListenerToRecover(t *testing.T) {
	listener, err := agentsocket.Listen(context.Background(), filepath.Join(t.TempDir(), "p", "mcp.sock"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	exhausted := &FakeExhaustedListener{Listener: listener, Failures: 1 << 30}
	go func() { served <- NewServer(Setup{}).Serve(ctx, exhausted) }()
	cancel()
	if err := receive(t, served); err != nil {
		t.Errorf("Serve() error = %v, want nil when stopped", err)
	}
}

func fillSeats(t *testing.T, server runningServer, observer *FakeClientObserver) []net.Conn {
	t.Helper()
	seated := []net.Conn{}
	for range maxClients {
		seated = append(seated, dial(t, server.socket))
		receive(t, observer.Connected)
	}
	return seated
}

func TestAnAgentTooManyIsToldSo(t *testing.T) {
	observer := newFakeClientObserver()
	server := serve(t, Setup{Observers: []ClientObserver{observer}})
	seated := fillSeats(t, server, observer)
	if err := tryHandshake(t, server.socket); err == nil || !strings.Contains(err.Error(), tooManyText) {
		t.Errorf("Connect() error = %v, want %q", err, tooManyText)
	}
	if got := server.ClientCount(); got != maxClients || len(observer.Connected) != 0 {
		t.Errorf("ClientCount() = %d, want %d and no client announced", got, maxClients)
	}
	_ = seated[0].Close()
	receive(t, observer.Disconnected)
	// The seat is free a moment after the observers heard.
	deadline := time.Now().Add(10 * time.Second)
	for tryHandshake(t, server.socket) != nil {
		if time.Now().After(deadline) {
			t.Fatal("no agent could connect after a seat was freed")
		}
	}
}

func TestAgentsBeyondTheRefusalsAreHungUpOn(t *testing.T) {
	observer := newFakeClientObserver()
	server := serve(t, Setup{Observers: []ClientObserver{observer}})
	fillSeats(t, server, observer)
	for range maxRefusals {
		server.refusals <- struct{}{}
	}
	surplus := dial(t, server.socket)
	_ = surplus.SetReadDeadline(time.Now().Add(refusalTimeout / 2))
	if n, err := surplus.Read(make([]byte, 1)); n != 0 || err == nil || strings.Contains(err.Error(), "timeout") {
		t.Errorf("Read() = %d, %v; want the connection closed at once", n, err)
	}
}
