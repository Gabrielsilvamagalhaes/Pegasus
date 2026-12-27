package mcp

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// FakeLateGate fails with Err, or panics without one, after the tool answered.
type FakeLateGate struct{ Err error }

func (f FakeLateGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	if _, err := next(ctx, call); err != nil {
		return nil, err
	}
	if f.Err == nil {
		panic("gate broke at /home/someone")
	}
	return nil, f.Err
}

// Reading a plain failure, the agent would do again what was already done.
func TestAGateThatFailsAfterTheToolSaysThatTheCallWasCarriedOut(t *testing.T) {
	withheld := &AgentError{Message: "the result is withheld"}
	for name, tc := range map[string]struct {
		gate Gate
		tool *FakeAgentHostLister
		want string
	}{
		"panic":              {FakeLateGate{}, &FakeAgentHostLister{}, ResultLostText},
		"error":              {FakeLateGate{Err: errors.New("disk full")}, &FakeAgentHostLister{}, ResultLostText},
		"refusal on purpose": {FakeLateGate{Err: withheld}, &FakeAgentHostLister{}, withheld.Message},
		"the tool failed":    {FakeLateGate{}, &FakeAgentHostLister{Err: errors.New("disk full")}, InternalErrorText},
	} {
		t.Run(name, func(t *testing.T) {
			journal := []string{}
			gates := []Gate{&FakeGate{Name: "audit", Journal: &journal}, tc.gate}
			agent := serve(t, Setup{Tools: []Tool{NewListHostsTool(tc.tool)}, Gates: gates}).connect(t)
			expectRefusal(t, callListHosts(t, agent), tc.want)
			if !slices.Equal(journal, []string{"audit list_hosts", "audit done"}) {
				t.Errorf("the outer gate saw %q, want the whole call", journal)
			}
		})
	}
}

func TestANilAgentErrorIsAnInternalError(t *testing.T) {
	missing := (*AgentError)(nil)
	tool := NewListHostsTool(&FakeAgentHostLister{Err: missing})
	agent := serve(t, Setup{Tools: []Tool{tool}}).connect(t)
	for range 2 { // the second call proves that the server survived
		expectRefusal(t, callListHosts(t, agent), InternalErrorText)
	}
	gate := &FakeGate{Name: "nil", Refusal: missing, Journal: &[]string{}}
	agent = serve(t, Setup{Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}, Gates: []Gate{gate}}).connect(t)
	expectRefusal(t, callListHosts(t, agent), InternalErrorText)
}

// FakePanickingObserver panics whenever an agent comes or goes.
type FakePanickingObserver struct{}

func (FakePanickingObserver) ClientConnected(ClientID) { panic("observer broke") }

func (FakePanickingObserver) ClientDisconnected(ClientID) { panic("observer broke") }

func TestAnObserverThatPanicsStopsNobodyElse(t *testing.T) {
	observer := newFakeClientObserver()
	server := serve(t, Setup{
		Tools:     []Tool{NewListHostsTool(&FakeAgentHostLister{})},
		Observers: []ClientObserver{FakePanickingObserver{}, observer},
	})
	for range 2 {
		agent := server.connect(t)
		connected := receive(t, observer.Connected)
		if result := callListHosts(t, agent); result.IsError {
			t.Errorf("list_hosts = %s, want the agent to be served", received(t, result))
		}
		_ = agent.Close()
		if gone := receive(t, observer.Disconnected); gone != connected {
			t.Errorf("%q left, want %q", gone, connected)
		}
	}
}

func TestTheGatesSeeTheCallsThatReachNoTool(t *testing.T) {
	journal := []string{}
	gate := &FakeGate{Name: "audit", Journal: &journal}
	agent := serve(t, Setup{Tools: []Tool{NewCloseSessionTool(nil)}, Gates: []Gate{gate}}).connect(t)
	result, err := agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
		Name: string(CloseSessionName), Arguments: map[string]int{"session_id": 7},
	})
	if err != nil || !strings.Contains(failureText(t, result), "session_id") {
		t.Errorf("CallTool() = %+v, %v; want what is wrong with the arguments", result, err)
	}
	_, err = agent.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: "launch_rockets"})
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Errorf("CallTool() error = %v, want an unknown tool", err)
	}
	want := []string{"audit close_session", "audit done", "audit launch_rockets", "audit done"}
	if !slices.Equal(journal, want) {
		t.Fatalf("the gate saw %q, want %q", journal, want)
	}
	refused, isRefused := gate.Calls[0].Input.(RefusedInput)
	if !isRefused || string(refused.Arguments) != `{"session_id":7}` || gate.Calls[0].Client == "" {
		t.Errorf("the gate saw %+v, want the refused arguments and the client", gate.Calls[0])
	}
}

func TestAGateAnswersACallThatReachesNoTool(t *testing.T) {
	blocked := &AgentError{Message: "the user stopped the agent"}
	gate := &FakeGate{Name: "panic", Refusal: blocked, Journal: &[]string{}}
	agent := serve(t, Setup{Gates: []Gate{gate}}).connect(t)
	result, err := agent.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: strings.Repeat("x", 500)})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	expectRefusal(t, result, blocked.Message)
	if name := gate.Calls[0].Tool; len(name) != maxRefusedName {
		t.Errorf("the gate saw a name of %d bytes, want it cut at %d", len(name), maxRefusedName)
	}
}
