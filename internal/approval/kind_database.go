package approval

import "github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"

// DatabaseKind is a query that reads from a database. Its text is the exact SQL, and
// Request.Database says where it runs. No answer to it is kept. It needs no terminal:
// SessionID is empty.
const DatabaseKind Kind = "database"

// DatabaseTarget is the connection a query is for, as the user is shown it.
//
//	approval.DatabaseTarget{ID: saved.ID, Name: "storefront", Place: "db-primary", Database: "shop", User: "app"}
type DatabaseTarget struct {
	ID   database.ID
	Name string
	// Place is the name of the server it goes through, or its address.
	Place string
	// Database is empty when the query names them itself.
	Database string
	User     string
}
