// Package database keeps the connections to databases that the user saved. The
// passwords are in the OS keyring. What speaks to a server is the package of its
// engine, such as package mysql.
package database

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

//go:embed migrations
var migrations embed.FS

// Migrations returns the scripts of the table this package owns.
//
//	database := sqlitedb.New(path, host.Migrations(), database.Migrations())
func Migrations() fs.FS { return migrations }

// ID identifies a saved connection.
//
//	var id database.ID = "K7Q2..."
type ID string

// Engine is the kind of database at the other end.
//
//	details.Engine = database.MySQL
type Engine string

// MySQL is the only engine so far.
const MySQL Engine = "mysql"

// Reach is the way to the database.
//
//	if details.Reach == database.ThroughServer { openTunnel(details.HostID) }
type Reach string

// The ways to a database.
const (
	// ThroughServer goes over the SSH connection of a saved host.
	ThroughServer Reach = "server"
	// Directly goes from this computer.
	Directly Reach = "direct"
)

// Encryption says how a direct connection is protected. One through a server is
// inside SSH.
//
//	details.Encryption = database.Verified
type Encryption string

// The kinds of protection.
const (
	// Verified is TLS with a certificate that this computer trusts.
	Verified Encryption = "verified"
	// OwnCertificate is TLS with a certificate that the file Details.Certificate vouches for.
	OwnCertificate Encryption = "own_certificate"
	// Unencrypted sends the data as it is.
	Unencrypted Encryption = "none"
)

// Details is what the user types about a connection, without the password.
//
//	details := database.Details{Name: "storefront", Engine: database.MySQL, Reach: database.Directly, ...}
type Details struct {
	Name   string `json:"name"`
	Engine Engine `json:"engine"`
	Reach  Reach  `json:"reach"`
	// HostID is empty for a direct connection, and for one whose host was deleted.
	HostID host.ID `json:"hostId"`
	// Address is where the database is, as seen from the server or from this computer.
	Address    string     `json:"address"`
	Port       int        `json:"port"`
	Encryption Encryption `json:"encryption"`
	// Certificate is the path of a PEM file, for OwnCertificate alone.
	Certificate string `json:"certificate"`
	User        string `json:"user"`
	// Database is empty for all that the user can see.
	Database string `json:"database"`
	ReadOnly bool   `json:"readOnly"`
	// AgentAllowed lets agents see the connection and read from it. They never write.
	AgentAllowed bool `json:"agentAllowed"`
	// AgentReadsFreely lets them read without a question, for a direct connection alone: one
	// through a server follows the policy of that server.
	AgentReadsFreely bool `json:"agentReadsFreely"`
}

// Connection is one saved connection. It holds no secret.
//
//	for _, saved := range connections { show(saved.Name) }
type Connection struct {
	ID ID `json:"id"`
	Details
	// HasPassword tells whether the keyring has the password.
	HasPassword bool `json:"hasPassword"`
}

// normalized drops what the chosen reach does not use, and the spaces around the rest.
func (d Details) normalized() Details {
	d.Name, d.Address = strings.TrimSpace(d.Name), strings.TrimSpace(d.Address)
	d.User, d.Database = strings.TrimSpace(d.User), strings.TrimSpace(d.Database)
	d.Certificate = strings.TrimSpace(d.Certificate)
	if d.Reach == ThroughServer {
		d.Encryption = Unencrypted
	} else {
		d.HostID = ""
	}
	if d.Encryption != OwnCertificate {
		d.Certificate = ""
	}
	d.AgentReadsFreely = d.AgentReadsFreely && d.AgentAllowed && d.Reach == Directly
	return d
}

// SameLogin tells whether a password saved for d may be sent to other: the same user
// on the same database, reached and protected the same way.
//
//	if !before.SameLogin(after) { forgetPassword() }
func (d Details) SameLogin(other Details) bool {
	d, other = d.normalized(), other.normalized()
	d.Name, d.Database, d.ReadOnly = other.Name, other.Database, other.ReadOnly
	d.AgentAllowed, d.AgentReadsFreely = other.AgentAllowed, other.AgentReadsFreely
	return d == other
}
