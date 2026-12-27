package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// ListHostsName is the name of the list_hosts tool.
//
//	call.Tool == mcp.ListHostsName
const ListHostsName ToolName = "list_hosts"

// AgentHostLister lists the hosts whose "allow agent" switch is on.
// *host.Repository implements it.
//
//	var hosts mcp.AgentHostLister = host.NewRepository(database)
type AgentHostLister interface {
	ListAgentAllowed(ctx context.Context) ([]host.Host, error)
}

// ListHostsInput is empty: the tool takes no arguments.
//
//	call.Input.(mcp.ListHostsInput)
type ListHostsInput struct{}

func (ListHostsInput) toolInput() {}

// AgentHost is what the agent learns about a host. The spec (issue #1) names
// only name and tags, so the address and the login user stay out: the agent
// picks a host by ID and Pegasus does the connecting.
//
//	mcp.AgentHost{ID: saved.ID, Name: saved.Name, Tags: saved.Tags}
type AgentHost struct {
	ID   host.ID    `json:"id" jsonschema:"identifies the host in other tools"`
	Name string     `json:"name"`
	Tags []host.Tag `json:"tags"`
}

// ListHostsOutput is the answer of list_hosts, ordered by name.
//
//	mcp.ListHostsOutput{Hosts: []mcp.AgentHost{}}
type ListHostsOutput struct {
	Hosts []AgentHost `json:"hosts"`
}

func (ListHostsOutput) toolOutput() {}

// NewListHostsTool returns the tool that tells the agent which hosts it may
// use. The switch is read on every call, so turning it off takes effect at once.
//
//	tools := []mcp.Tool{mcp.NewListHostsTool(hosts)}
func NewListHostsTool(hosts AgentHostLister) Tool {
	text := toolText{
		name: ListHostsName,
		description: "Lists the hosts the user allows the agent to use, with their names and tags. " +
			"A host that is missing was not enabled for the agent in Pegasus.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, _ ClientID, _ ListHostsInput) (ListHostsOutput, error) {
		allowed, err := hosts.ListAgentAllowed(ctx)
		if err != nil {
			return ListHostsOutput{}, err
		}
		return ListHostsOutput{Hosts: agentHosts(allowed)}, nil
	})
}

func agentHosts(allowed []host.Host) []AgentHost {
	visible := make([]AgentHost, 0, len(allowed))
	for _, saved := range allowed {
		// Never nil: the agent always receives a list.
		tags := append([]host.Tag{}, saved.Tags...)
		visible = append(visible, AgentHost{ID: saved.ID, Name: saved.Name, Tags: tags})
	}
	return visible
}
