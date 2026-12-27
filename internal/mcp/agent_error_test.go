package mcp

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func failureText(t *testing.T, result *mcpsdk.CallToolResult) string {
	t.Helper()
	if !result.IsError || len(result.Content) != 1 || result.StructuredContent != nil {
		t.Fatalf("result = %s, want one failure text", received(t, result))
	}
	text, ok := result.Content[0].(*mcpsdk.TextContent)
	if !ok {
		t.Fatalf("content = %T, want text", result.Content[0])
	}
	return text.Text
}

func failedInternally(t *testing.T, result *mcpsdk.CallToolResult) bool {
	t.Helper()
	return failureText(t, result) == InternalErrorText
}

func TestTheAgentReadsOnlyWhatWasWrittenForIt(t *testing.T) {
	denied := &AgentError{Message: "host is not enabled for the agent"}
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"internal", errors.New("open /home/someone/pegasus.db"), InternalErrorText},
		{"for the agent", denied, denied.Message},
		{"for the agent, wrapped in details", fmt.Errorf("open /home/someone: %w", denied), denied.Message},
	}
	for _, tc := range cases {
		tool := NewListHostsTool(&FakeAgentHostLister{Err: tc.err})
		result := callListHosts(t, serve(t, Setup{Tools: []Tool{tool}}).connect(t))
		if got := failureText(t, result); got != tc.want {
			t.Errorf("%s: the agent reads %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestAPanicFailsTheCallAndNotTheApplication(t *testing.T) {
	healthy, broken := NewListHostsTool(&FakeAgentHostLister{}), NewListHostsTool(FakePanickingHostLister{})
	cases := []struct {
		name  string
		tool  Tool
		gates []Gate
	}{
		{"tool", broken, nil},
		{"gate", healthy, []Gate{FakePanickingGate{}}},
	}
	for _, tc := range cases {
		journal := []string{}
		recording := &FakeGate{Name: "audit", Journal: &journal}
		gates := append([]Gate{recording}, tc.gates...)
		agent := serve(t, Setup{Tools: []Tool{tc.tool}, Gates: gates}).connect(t)
		for range 2 { // the second call proves that the agent is still served
			if result := callListHosts(t, agent); !failedInternally(t, result) {
				t.Errorf("%s: result = %s, want the internal error", tc.name, received(t, result))
			}
		}
		want := []string{"audit list_hosts", "audit done", "audit list_hosts", "audit done"}
		if !slices.Equal(journal, want) {
			t.Errorf("%s: outer gate saw %q, want %q", tc.name, journal, want)
		}
	}
}
