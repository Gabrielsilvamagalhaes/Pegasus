package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// runningServer is a real server on a real socket in a temporary directory.
type runningServer struct {
	*Server
	socket string
	stop   func() error
}

func serve(t *testing.T, setup Setup) runningServer {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	return serveAt(t, socket, setup)
}

func serveAt(t *testing.T, socket string, setup Setup) runningServer {
	t.Helper()
	listener, err := agentsocket.Listen(context.Background(), socket)
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := NewServer(setup)
	ctx, cancel := context.WithCancel(context.Background())
	served, ended := make(chan error, 1), make(chan struct{})
	go func() {
		defer close(ended)
		served <- server.Serve(ctx, listener)
	}()
	// A call that still waits writes its audit entry as it ends, in a folder that the test
	// removes: f96d789 and others failed in CI with "directory not empty".
	t.Cleanup(func() {
		cancel()
		<-ended
	})
	return runningServer{Server: server, socket: socket, stop: func() error {
		cancel()
		return receive(t, served)
	}}
}

func receive[T any](t *testing.T, from <-chan T) T {
	t.Helper()
	select {
	case got := <-from:
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("nothing arrived within 10s")
		panic("unreachable")
	}
}

func (r runningServer) connect(t *testing.T) *mcpsdk.ClientSession {
	t.Helper()
	connection, err := agentsocket.Dial(context.Background(), r.socket)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	return handshake(t, &mcpsdk.IOTransport{Reader: connection, Writer: connection})
}

func handshake(t *testing.T, transport mcpsdk.Transport) *mcpsdk.ClientSession {
	t.Helper()
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-agent", Version: "1"}, nil)
	agent, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	t.Cleanup(func() { _ = agent.Close() })
	return agent
}

func callListHosts(t *testing.T, agent *mcpsdk.ClientSession) *mcpsdk.CallToolResult {
	t.Helper()
	result, err := agent.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: string(ListHostsName)})
	if err != nil {
		t.Fatalf("CallTool(list_hosts) error = %v", err)
	}
	return result
}

// received is everything the agent gets, as text.
func received(t *testing.T, result *mcpsdk.CallToolResult) string {
	t.Helper()
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestEveryCallGoesThroughTheGatesInOrder(t *testing.T) {
	journal := []string{}
	outer, inner := &FakeGate{Name: "outer", Journal: &journal}, &FakeGate{Name: "inner", Journal: &journal}
	server := serve(t, Setup{Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}, Gates: []Gate{outer, inner}})
	if result := callListHosts(t, server.connect(t)); result.IsError {
		t.Fatalf("list_hosts failed: %s", received(t, result))
	}
	want := []string{"outer list_hosts", "inner list_hosts", "inner done", "outer done"}
	if !slices.Equal(journal, want) {
		t.Errorf("gates ran as %q, want %q", journal, want)
	}
	seen := outer.Calls[0]
	if _, ok := seen.Input.(ListHostsInput); !ok || seen.Client == "" {
		t.Errorf("gate saw %+v, want the decoded input and the client", seen)
	}
}

func TestAGateRefusesACallBeforeTheTool(t *testing.T) {
	journal := []string{}
	refusing := &FakeGate{Name: "panic", Refusal: &AgentError{Message: "the user stopped the agent"}, Journal: &journal}
	tool := FakeWaitingTool{Started: make(chan ClientID, 1)}
	server := serve(t, Setup{Tools: []Tool{tool.tool()}, Gates: []Gate{refusing}})
	result, err := server.connect(t).CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name: "wait", Arguments: map[string]string{"label": "x"},
	})
	if err != nil || !result.IsError || !strings.Contains(received(t, result), "the user stopped the agent") {
		t.Errorf("CallTool() = %+v, %v; want the refusal", result, err)
	}
	if len(tool.Started) != 0 {
		t.Error("the tool ran in spite of the refusal")
	}
}

// ForeignOutputGate answers with the output of another tool.
type ForeignOutputGate struct{}

func (ForeignOutputGate) Pass(context.Context, ToolCall, ToolHandler) (ToolOutput, error) {
	return waitOutput{}, nil
}

func TestAGateCannotAnswerWithTheWrongType(t *testing.T) {
	server := serve(t, Setup{
		Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}, Gates: []Gate{ForeignOutputGate{}},
	})
	if result := callListHosts(t, server.connect(t)); !failedInternally(t, result) {
		t.Errorf("list_hosts = %s, want the internal error", received(t, result))
	}
}

func TestClientsAreCountedAndIdentified(t *testing.T) {
	observer := newFakeClientObserver()
	server := serve(t, Setup{Observers: []ClientObserver{observer}})
	first := server.connect(t)
	firstID := receive(t, observer.Connected)
	server.connect(t)
	secondID := receive(t, observer.Connected)
	if server.ClientCount() != 2 || firstID == secondID || firstID == "" {
		t.Errorf("%d clients %q and %q, want 2 with distinct IDs", server.ClientCount(), firstID, secondID)
	}
	_ = first.Close()
	if gone := receive(t, observer.Disconnected); gone != firstID || server.ClientCount() != 1 {
		t.Errorf("%q left and %d remain, want %q and 1", gone, server.ClientCount(), firstID)
	}
	if err := server.stop(); err != nil {
		t.Errorf("Serve() error = %v, want nil when stopped", err)
	}
	if gone := receive(t, observer.Disconnected); gone != secondID || server.ClientCount() != 0 {
		t.Errorf("%q left and %d remain, want %q and 0", gone, server.ClientCount(), secondID)
	}
}

// startWaiting leaves a call of the waiting tool in progress. The messages are
// written by hand, because closing an SDK client waits for its calls instead of
// abandoning them.
func startWaiting(t *testing.T, observers ...ClientObserver) (*FakeWaitingTool, runningServer, net.Conn) {
	t.Helper()
	const messages = helloMessage +
		`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"wait","arguments":{"label":"x"}}}` + "\n"
	tool := &FakeWaitingTool{Started: make(chan ClientID, 1)}
	server := serve(t, Setup{Tools: []Tool{tool.tool()}, Observers: observers})
	agent, err := agentsocket.Dial(context.Background(), server.socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = agent.Close() })
	if _, err := agent.Write([]byte(messages)); err != nil {
		t.Fatal(err)
	}
	receive(t, tool.Started)
	return tool, server, agent
}

func TestStoppingCancelsCallsInProgress(t *testing.T) {
	tool, server, _ := startWaiting(t)
	if err := server.stop(); err != nil {
		t.Errorf("Serve() error = %v", err)
	}
	tool.Returned.Wait() // Serve returns after the call, so this cannot block
	if _, err := agentsocket.Dial(context.Background(), server.socket); !errors.Is(err, agentsocket.ErrNotRunning) {
		t.Errorf("Dial() after stopping = %v, want ErrNotRunning", err)
	}
}

func TestDisconnectingCancelsCallsInProgress(t *testing.T) {
	observer := newFakeClientObserver()
	tool, _, agent := startWaiting(t, observer)
	_ = agent.Close()
	receive(t, observer.Disconnected)
	tool.Returned.Wait()
}

func TestServeReportsAListenerThatFails(t *testing.T) {
	listener, err := agentsocket.Listen(context.Background(), filepath.Join(t.TempDir(), "p", "mcp.sock"))
	if err != nil {
		t.Fatal(err)
	}
	_ = listener.Close()
	if err := NewServer(Setup{}).Serve(context.Background(), listener); !errors.Is(err, net.ErrClosed) {
		t.Errorf("Serve() error = %v, want net.ErrClosed", err)
	}
}
