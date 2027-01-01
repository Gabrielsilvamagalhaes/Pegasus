package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
)

// ListDatabasesName is the name of the list_databases tool.
//
//	call.Tool == mcp.ListDatabasesName
const ListDatabasesName ToolName = "list_databases"

// DatabaseLister lists the connections whose "allow agent" switch is on.
//
//	var connections mcp.DatabaseLister = agentDatabases
type DatabaseLister interface {
	AllowedConnections(ctx context.Context) ([]database.Connection, error)
}

// ListDatabasesInput is empty: the tool takes no arguments.
//
//	call.Input.(mcp.ListDatabasesInput)
type ListDatabasesInput struct{}

func (ListDatabasesInput) toolInput() {}

// AgentConnection is what the agent learns about a connection. Where the database is and
// who logs in stay out, as for a host.
//
//	mcp.AgentConnection{ID: saved.ID, Name: saved.Name, Engine: saved.Engine}
type AgentConnection struct {
	ID       database.ID     `json:"connection_id" jsonschema:"identifies the connection in other tools"`
	Name     string          `json:"name"`
	Engine   database.Engine `json:"engine"`
	Database string          `json:"database,omitempty" jsonschema:"the database it is for; without one, list_tables tells which there are"`
}

// ListDatabasesOutput is the answer of list_databases, ordered by name.
//
//	mcp.ListDatabasesOutput{Connections: []mcp.AgentConnection{}}
type ListDatabasesOutput struct {
	Connections []AgentConnection `json:"connections"`
}

func (ListDatabasesOutput) toolOutput() {}

// NewListDatabasesTool returns the tool that tells the agent which databases it may read.
// The switch is read on every call, so turning it off takes effect at once.
//
//	tools := []mcp.Tool{mcp.NewListDatabasesTool(databases)}
func NewListDatabasesTool(connections DatabaseLister) Tool {
	text := toolText{
		name: ListDatabasesName,
		description: "Lists the MySQL connections the user allows the agent to read from. One that is missing was not " +
			"enabled for the agent in Pegasus, in the settings of the connection in Databases.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, _ ClientID, _ ListDatabasesInput) (ListDatabasesOutput, error) {
		allowed, err := connections.AllowedConnections(ctx)
		if err != nil {
			return ListDatabasesOutput{}, err
		}
		// Never nil: the agent always receives a list.
		listed := make([]AgentConnection, 0, len(allowed))
		for _, saved := range allowed {
			listed = append(listed, AgentConnection{
				ID: saved.ID, Name: saved.Name, Engine: saved.Engine, Database: saved.Database,
			})
		}
		return ListDatabasesOutput{Connections: listed}, nil
	})
}
