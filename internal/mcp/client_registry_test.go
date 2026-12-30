package mcp

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// FakeClientClock stands still until the test moves it. Asked has one signal for
// each wait that began.
type FakeClientClock struct {
	Asked chan time.Duration

	mutex  sync.Mutex
	passed time.Duration
	alarms map[chan time.Time]time.Duration
}

func newFakeClientClock() *FakeClientClock {
	return &FakeClientClock{Asked: make(chan time.Duration, 2*maxClients), alarms: map[chan time.Time]time.Duration{}}
}

var clockStart = time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)

func (f *FakeClientClock) Now() time.Time {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return clockStart.Add(f.passed)
}

func (f *FakeClientClock) After(wait time.Duration) <-chan time.Time {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	alarm := make(chan time.Time, 1)
	f.alarms[alarm] = f.passed + wait
	f.Asked <- wait
	return alarm
}

func (f *FakeClientClock) Advance(passed time.Duration) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.passed += passed
	for alarm, at := range f.alarms {
		if at <= f.passed {
			alarm <- clockStart.Add(f.passed)
			delete(f.alarms, alarm)
		}
	}
}

const helloMessage = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18",` +
	`"capabilities":{},"clientInfo":{"name":"raw","version":"1"}}}` + "\n"

func send(t *testing.T, connection net.Conn, message string) {
	t.Helper()
	if _, err := connection.Write([]byte(message)); err != nil {
		t.Fatal(err)
	}
}

func expectHungUp(t *testing.T, connection net.Conn) {
	t.Helper()
	_ = connection.SetReadDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.Copy(io.Discard, connection); errors.Is(err, context.DeadlineExceeded) || isTimeout(err) {
		t.Error("the connection is still open")
	}
}

func isTimeout(err error) bool {
	var failure net.Error
	return errors.As(err, &failure) && failure.Timeout()
}

func awaitHandshake(t *testing.T, socket string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for tryHandshake(t, socket) != nil {
		if time.Now().After(deadline) {
			t.Fatal("no agent could connect after the seats were freed")
		}
	}
}

// f3: 32 of them kept every agent out until the application restarted.
func TestConnectionsThatSayNothingLoseTheirSeats(t *testing.T) {
	clock, observer := newFakeClientClock(), newFakeClientObserver()
	server := serve(t, Setup{Clock: clock, Observers: []ClientObserver{observer}})
	silent := []net.Conn{}
	for number := range maxClients {
		silent = append(silent, dial(t, server.socket))
		if wait := receive(t, clock.Asked); wait != handshakeLimit {
			t.Fatalf("limit = %s, want %s", wait, handshakeLimit)
		}
		// None of these is a handshake, and none buys time.
		send(t, silent[number], []string{
			"", `{"jsonrpc":"2.0",`, `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n",
			`{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n", `{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n",
		}[number%5])
	}
	clock.Advance(handshakeLimit - time.Nanosecond)
	if err := tryHandshake(t, server.socket); err == nil || !strings.Contains(err.Error(), tooManyText) {
		t.Errorf("Connect() before the limit error = %v, want %q", err, tooManyText)
	}
	clock.Advance(time.Nanosecond)
	for _, connection := range silent {
		expectHungUp(t, connection)
	}
	if server.ClientCount() != 0 || len(observer.Connected)+len(observer.Disconnected) != 0 {
		t.Errorf("%d clients and %d announced, want none", server.ClientCount(), len(observer.Connected))
	}
	awaitHandshake(t, server.socket)
}

func TestAnAgentThatIntroducedItselfMayBeIdle(t *testing.T) {
	clock := newFakeClientClock()
	server := serve(t, Setup{Clock: clock, Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}})
	agent, raw := server.connect(t), dial(t, server.socket)
	send(t, raw, helloMessage)
	if _, err := bufio.NewReader(raw).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	clock.Advance(24 * time.Hour)
	if result := callListHosts(t, agent); result.IsError || server.ClientCount() != 2 {
		t.Errorf("list_hosts = %s with %d clients, want an answer and 2", received(t, result), server.ClientCount())
	}
}

func TestStoppingDoesNotWaitForAHandshake(t *testing.T) {
	clock := newFakeClientClock()
	server := serve(t, Setup{Clock: clock})
	dial(t, server.socket)
	receive(t, clock.Asked)
	if err := server.stop(); err != nil {
		t.Errorf("Serve() error = %v", err)
	}
}

// Whichever comes first, a client is announced as gone exactly if it was as there.
func TestAHandshakeAtTheLastMomentIsDecidedOnce(t *testing.T) {
	for range 200 {
		clock, server, hungUp := newFakeClientClock(), NewServer(Setup{}), make(chan struct{}, 1)
		server.setup.Clock = clock
		arriving := server.awaitArrival("one", Door{}, func() { hungUp <- struct{}{} })
		both := sync.WaitGroup{}
		both.Go(func() { clock.Advance(handshakeLimit) })
		isClient := arriving.arrive()
		both.Wait()
		if count := server.ClientCount(); (count == 1) != isClient {
			t.Fatalf("%d clients after arrive() = %t", count, isClient)
		}
		arriving.leave()
		if server.ClientCount() != 0 || (len(hungUp) == 1) == isClient {
			t.Fatalf("arrive() = %t, hung up %d times and %d clients left", isClient, len(hungUp), server.ClientCount())
		}
	}
}

// At the same time the handshake nearly always wins, so each order is also forced.
func TestAHandshakeAfterTheLimitMakesNoClient(t *testing.T) {
	clock, observer, hungUp := newFakeClientClock(), newFakeClientObserver(), make(chan struct{}, 2)
	server := NewServer(Setup{Clock: clock, Observers: []ClientObserver{observer}})
	arriving := server.awaitArrival("late", Door{}, func() { hungUp <- struct{}{} })
	clock.Advance(handshakeLimit)
	receive(t, hungUp)
	if arriving.arrive() || server.ClientCount() != 0 {
		t.Errorf("%d clients after the limit, want the handshake refused", server.ClientCount())
	}
	arriving.leave()
	if announced := len(observer.Connected) + len(observer.Disconnected); announced != 0 || len(hungUp) != 0 {
		t.Errorf("announced %d times and hung up %d times more, want neither", announced, len(hungUp))
	}
}

func TestTheLimitAfterAHandshakeHangsUpOnNobody(t *testing.T) {
	clock, server, hungUp := newFakeClientClock(), NewServer(Setup{}), make(chan struct{}, 1)
	server.setup.Clock = clock
	arriving := server.awaitArrival("early", Door{}, func() { hungUp <- struct{}{} })
	if !arriving.arrive() {
		t.Error("arrive() = false before the limit")
	}
	clock.Advance(handshakeLimit)
	if arriving.leave(); len(hungUp) != 0 || server.ClientCount() != 0 {
		t.Errorf("hung up %d times with %d clients left, want neither", len(hungUp), server.ClientCount())
	}
}

func TestClientsAreListedInTheOrderTheyCame(t *testing.T) {
	clock, observer := newFakeClientClock(), newFakeClientObserver()
	server := serve(t, Setup{Clock: clock, Observers: []ClientObserver{observer}})
	first := server.connect(t)
	firstID := receive(t, observer.Connected)
	clock.Advance(time.Minute)
	server.connect(t)
	secondID := receive(t, observer.Connected)
	want := []ConnectedClient{{ID: firstID, Since: clockStart}, {ID: secondID, Since: clockStart.Add(time.Minute)}}
	if got := server.Clients(); !slices.Equal(got, want) {
		t.Errorf("Clients() = %+v, want %+v", got, want)
	}
	_ = first.Close()
	receive(t, observer.Disconnected)
	if got := server.Clients(); !slices.Equal(got, want[1:]) {
		t.Errorf("Clients() = %+v, want %+v", got, want[1:])
	}
}

// What an agent says about itself must not make it another client.
func TestAnAgentCannotChooseItsClientID(t *testing.T) {
	observer := newFakeClientObserver()
	gate := &FakeGate{Journal: &[]string{}}
	server := serve(t, Setup{
		Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}, Gates: []Gate{gate}, Observers: []ClientObserver{observer},
	})
	server.connect(t)
	victim := receive(t, observer.Connected)
	connection := dial(t, server.socket)
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: string(victim), Version: "1"}, nil)
	agent, err := client.Connect(t.Context(), &mcpsdk.IOTransport{Reader: connection, Writer: connection}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = agent.Close() })
	impostor := receive(t, observer.Connected)
	_, err = agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
		Name: string(ListHostsName), Meta: mcpsdk.Meta{"client_id": string(victim), "clientId": string(victim)},
	})
	if err != nil || impostor == victim || gate.Calls[0].Client != impostor {
		t.Errorf("the call came from %q, %v; want %q", gate.Calls[0].Client, err, impostor)
	}
}
