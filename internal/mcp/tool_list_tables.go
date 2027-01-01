package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
)

// The names of the tools that tell what a database is made of.
//
//	call.Tool == mcp.ListTablesName
const (
	ListTablesName    ToolName = "list_tables"
	DescribeTableName ToolName = "describe_table"
)

const chooseDatabaseNotice = "This connection is for no single database. Call list_tables again with one of these."

// DatabaseCatalog tells what a database is made of. An empty name stands for the database
// of the connection.
//
//	var catalog mcp.DatabaseCatalog = agentDatabases
type DatabaseCatalog interface {
	// ListTables returns the names of the databases instead when there is none to choose.
	ListTables(ctx context.Context, id database.ID, name string) (DatabaseTables, error)
	DescribeTable(ctx context.Context, id database.ID, ref mysql.TableRef) (mysql.Table, error)
}

// DatabaseTables is what a connection has: tables, or databases to choose from.
//
//	mcp.DatabaseTables{Database: "shop", Tables: tables}
type DatabaseTables struct {
	Database  string
	Tables    []mysql.TableSummary
	Databases []string
}

// ListTablesInput says where to look.
//
//	mcp.ListTablesInput{ConnectionID: saved.ID, Database: "shop"}
type ListTablesInput struct {
	ConnectionID database.ID `json:"connection_id" jsonschema:"a connection_id from list_databases"`
	Database     string      `json:"database,omitempty" jsonschema:"leave it out for the database of the connection"`
}

func (ListTablesInput) toolInput() {}

// AgentTable is one table or view.
//
//	mcp.AgentTable{Name: "orders", EstimatedRows: &rows}
type AgentTable struct {
	Name   string `json:"name"`
	IsView bool   `json:"is_view"`
	// EstimatedRows is nil where MySQL has no estimate.
	EstimatedRows *int64 `json:"estimated_rows,omitempty" jsonschema:"what MySQL estimates, which can be far off"`
}

// ListTablesOutput is the answer of list_tables.
//
//	mcp.ListTablesOutput{Database: "shop", Tables: tables}
type ListTablesOutput struct {
	Database  string       `json:"database,omitempty"`
	Tables    []AgentTable `json:"tables"`
	Databases []string     `json:"databases,omitempty" jsonschema:"the databases to choose from, when the connection is for no single one"`
	Notice    string       `json:"notice,omitempty" jsonschema:"what to know or do about this result"`
}

func (ListTablesOutput) toolOutput() {}

// NewListTablesTool returns the tool that lists the tables of a database. The user is not
// asked: it reads names and no row.
//
//	tools := []mcp.Tool{mcp.NewListTablesTool(databases)}
func NewListTablesTool(catalog DatabaseCatalog) Tool {
	text := toolText{
		name: ListTablesName,
		description: "Lists the tables and views of a MySQL database, with about how many rows each has. The user is not " +
			"asked: this reads no rows.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input ListTablesInput) (ListTablesOutput, error) {
		found, err := catalog.ListTables(ctx, input.ConnectionID, input.Database)
		if err != nil {
			return ListTablesOutput{}, databaseFailure(client, err)
		}
		output := ListTablesOutput{Database: found.Database, Tables: agentTables(found.Tables), Databases: found.Databases}
		if found.Database == "" {
			output.Notice = chooseDatabaseNotice
		}
		return output, nil
	})
}

func agentTables(found []mysql.TableSummary) []AgentTable {
	tables := make([]AgentTable, 0, len(found))
	for _, table := range found {
		next := AgentTable{Name: table.Name, IsView: table.IsView}
		if table.Rows >= 0 {
			next.EstimatedRows = &table.Rows
		}
		tables = append(tables, next)
	}
	return tables
}

// DescribeTableInput names a table.
//
//	mcp.DescribeTableInput{ConnectionID: saved.ID, Table: "orders"}
type DescribeTableInput struct {
	ConnectionID database.ID `json:"connection_id" jsonschema:"a connection_id from list_databases"`
	Database     string      `json:"database,omitempty" jsonschema:"leave it out for the database of the connection"`
	Table        string      `json:"table" jsonschema:"a name from list_tables"`
}

func (DescribeTableInput) toolInput() {}

// AgentColumn is one column of a table.
//
//	mcp.AgentColumn{Name: "id", Type: "int unsigned", IsPrimary: true}
type AgentColumn struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	IsNullable bool   `json:"is_nullable"`
	IsPrimary  bool   `json:"is_primary"`
	PointsTo   string `json:"points_to,omitempty" jsonschema:"the database, table and column of a foreign key"`
	Comment    string `json:"comment,omitempty"`
}

// AgentIndex is one index of a table.
//
//	mcp.AgentIndex{Name: "PRIMARY", Columns: []string{"id"}, IsUnique: true}
type AgentIndex struct {
	Name     string   `json:"name"`
	Columns  []string `json:"columns"`
	IsUnique bool     `json:"is_unique"`
}

// DescribeTableOutput is the answer of describe_table.
//
//	mcp.DescribeTableOutput{Columns: columns, Indexes: indexes}
type DescribeTableOutput struct {
	Columns []AgentColumn `json:"columns"`
	Indexes []AgentIndex  `json:"indexes"`
}

func (DescribeTableOutput) toolOutput() {}

// NewDescribeTableTool returns the tool that reads the structure of a table, again without
// a question to the user.
//
//	tools := []mcp.Tool{mcp.NewDescribeTableTool(databases)}
func NewDescribeTableTool(catalog DatabaseCatalog) Tool {
	text := toolText{
		name: DescribeTableName,
		description: "Tells the columns, keys and indexes of a MySQL table or view. Look here before you write a query: an " +
			"index keeps it from reading a whole table. The user is not asked: this reads no rows.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input DescribeTableInput) (DescribeTableOutput, error) {
		ref := mysql.TableRef{Database: input.Database, Name: input.Table}
		table, err := catalog.DescribeTable(ctx, input.ConnectionID, ref)
		if err != nil {
			return DescribeTableOutput{}, databaseFailure(client, err)
		}
		return describedTable(table), nil
	})
}

func describedTable(table mysql.Table) DescribeTableOutput {
	output := DescribeTableOutput{
		Columns: make([]AgentColumn, 0, len(table.Columns)), Indexes: make([]AgentIndex, 0, len(table.Indexes)),
	}
	for _, column := range table.Columns {
		next := AgentColumn{
			Name: column.Name, Type: column.Type, IsNullable: column.IsNullable, IsPrimary: column.IsPrimary,
			Comment: column.Comment,
		}
		if target := column.PointsTo; target != nil {
			next.PointsTo = target.Table.Database + "." + target.Table.Name + "." + target.Column
		}
		output.Columns = append(output.Columns, next)
	}
	for _, index := range table.Indexes {
		output.Indexes = append(output.Indexes, AgentIndex(index))
	}
	return output
}
