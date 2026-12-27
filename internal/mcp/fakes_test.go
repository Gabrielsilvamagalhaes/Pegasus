package mcp

import (
	"context"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeAgentHostLister returns Hosts or fails with Err.
type FakeAgentHostLister struct {
	Hosts []host.Host
	Err   error
}

func (f *FakeAgentHostLister) ListAgentAllowed(context.Context) ([]host.Host, error) {
	return f.Hosts, f.Err
}

// FakeGate records the calls it sees as "<Name> <tool>" in a journal shared
// between gates, and refuses them with Refusal when it is set.
type FakeGate struct {
	Name    string
	Refusal error
	Journal *[]string
	Calls   []ToolCall
}

func (f *FakeGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	*f.Journal = append(*f.Journal, f.Name+" "+string(call.Tool))
	f.Calls = append(f.Calls, call)
	if f.Refusal != nil {
		return nil, f.Refusal
	}
	output, err := next(ctx, call)
	*f.Journal = append(*f.Journal, f.Name+" done")
	return output, err
}

// FakeClientObserver publishes who came and who went.
type FakeClientObserver struct {
	Connected    chan ClientID
	Disconnected chan ClientID
}

func newFakeClientObserver() *FakeClientObserver {
	return &FakeClientObserver{Connected: make(chan ClientID, 4), Disconnected: make(chan ClientID, 4)}
}

func (f *FakeClientObserver) ClientConnected(client ClientID) { f.Connected <- client }

func (f *FakeClientObserver) ClientDisconnected(client ClientID) { f.Disconnected <- client }

type waitInput struct {
	Label string `json:"label"`
}

func (waitInput) toolInput() {}

type waitOutput struct{}

func (waitOutput) toolOutput() {}

// FakeWaitingTool answers only when its call is cancelled.
type FakeWaitingTool struct {
	Started  chan ClientID
	Returned sync.WaitGroup
}

func (f *FakeWaitingTool) tool() Tool {
	f.Returned.Add(1)
	return newTool(toolText{name: "wait"}, func(ctx context.Context, client ClientID, _ waitInput) (waitOutput, error) {
		defer f.Returned.Done()
		f.Started <- client
		<-ctx.Done()
		return waitOutput{}, ctx.Err()
	})
}
