// Package host owns the saved hosts and their tags: what they are, what a
// valid one looks like and how they are stored. It holds no secret.
package host

import (
	"embed"
	"io/fs"
	"slices"
	"strings"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// DefaultPort is the SSH port a new host starts with.
const DefaultPort = 22

// Migrations returns the schema of the tables this package owns, for
// sqlitedb.New.
//
//	database := sqlitedb.New(path, host.Migrations())
func Migrations() fs.FS { return migrationFiles }

// ID identifies a saved host. The repository creates it.
//
//	var id host.ID = saved.ID
type ID string

// Tag is a free label used to find hosts.
//
//	tags := []host.Tag{"production", "db"}
type Tag string

// Details is what the user says about a host.
//
//	details := host.Details{Name: "web-1", Address: "203.0.113.7", Port: host.DefaultPort, User: "deploy"}
type Details struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Port    int    `json:"port"`
	User    string `json:"user"`
	Tags    []Tag  `json:"tags"`
}

// Host is a saved host.
//
//	saved, err := repository.Create(ctx, details)
type Host struct {
	ID ID `json:"id"`
	Details
}

// normalized trims what was typed and drops empty and repeated tags, which
// compare without case.
func (d Details) normalized() Details {
	d.Name = strings.TrimSpace(d.Name)
	d.Address = strings.TrimSpace(d.Address)
	d.User = strings.TrimSpace(d.User)
	tags := []Tag{}
	for _, typed := range d.Tags {
		tag := Tag(strings.TrimSpace(string(typed)))
		same := func(kept Tag) bool { return strings.EqualFold(string(kept), string(tag)) }
		if tag != "" && !slices.ContainsFunc(tags, same) {
			tags = append(tags, tag)
		}
	}
	d.Tags = tags
	return d
}
