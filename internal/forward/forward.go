// Package forward owns the local port forwards of the saved hosts: how they are
// stored and how they run. A running forward listens on 127.0.0.1 and carries
// each connection through the SSH connection of a live session.
//
// A forward belongs to a host, not to a tab. Started while the host has several
// sessions, it is carried by the oldest one, and it stops when that session
// ends even if others stay open. Starting it again uses the oldest one left.
//
// Nothing here is reachable through MCP.
package forward

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the table this package owns, for
// sqlitedb.New. It refers to the table of package host.
//
//	database := sqlitedb.New(path, host.Migrations(), forward.Migrations())
func Migrations() fs.FS { return migrationFiles }

// ID identifies a saved forward. The repository creates it.
//
//	var id forward.ID = saved.ID
type ID string

// Details is what the user says about a forward.
//
//	details := forward.Details{Label: "db", LocalPort: 15432, RemoteHost: "127.0.0.1", RemotePort: 5432}
type Details struct {
	Label     string `json:"label"`
	LocalPort int    `json:"localPort"`
	// RemoteHost is resolved by the server: "127.0.0.1" is the server itself.
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
}

// Forward is a saved forward of one host.
//
//	saved, err := repository.Create(ctx, hostID, details)
type Forward struct {
	ID     ID      `json:"id"`
	HostID host.ID `json:"hostId"`
	Details
}

// remote is where the server connects to.
func (d Details) remote() ssh.Endpoint {
	return ssh.Endpoint{Address: d.RemoteHost, Port: d.RemotePort}
}

func (d Details) normalized() Details {
	d.Label = strings.TrimSpace(d.Label)
	d.RemoteHost = strings.TrimSpace(d.RemoteHost)
	return d
}
