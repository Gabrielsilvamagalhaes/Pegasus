// Package serveralert tells when a connected server uses more CPU, memory or storage than
// the limit the user set.
//
//	watcher := serveralert.NewWatcher(fleet, serveralert.NewLimitBook(ctx, database), time.Now)
//	defer watcher.Close()
package serveralert

import (
	"fmt"
	"net"
	"strconv"
)

// Metric is what a limit is about.
//
//	if alert.Metric == serveralert.Storage { show(alert.MountedOn) }
type Metric string

// What can have a limit.
const (
	CPU     Metric = "cpu"
	Memory  Metric = "memory"
	Storage Metric = "storage"
)

// Limit is a share in percent. Above it there is an alert, unless it is off.
//
//	limit := serveralert.Limit{IsOn: true, Percent: 90}
type Limit struct {
	IsOn    bool `json:"isOn"`
	Percent int  `json:"percent"`
}

func (l Limit) isPassedBy(share float64) bool { return l.IsOn && share > float64(l.Percent) }

// Limits are those of one server. The one of storage counts for each filesystem.
//
//	limits := serveralert.DefaultLimits()
//	limits.Storage.Percent = 95
type Limits struct {
	CPU     Limit `json:"cpu"`
	Memory  Limit `json:"memory"`
	Storage Limit `json:"storage"`
}

// DefaultLimits are those of a user who chose none.
//
//	limits := serveralert.DefaultLimits()
func DefaultLimits() Limits {
	usual := Limit{IsOn: true, Percent: 90}
	return Limits{CPU: usual, Memory: usual, Storage: usual}
}

func (l Limits) check() error {
	for _, limit := range []Limit{l.CPU, l.Memory, l.Storage} {
		if limit.Percent < 1 || limit.Percent > 99 {
			return fmt.Errorf("invalid limit %d: expected a percentage from 1 to 99", limit.Percent)
		}
	}
	return nil
}

// ServerLimits are the limits that count for a server.
//
//	if limits.IsOwn { explain("only on this server") }
type ServerLimits struct {
	Limits
	// IsOwn is set when the server does not follow the limits of every server.
	IsOwn bool `json:"isOwn"`
}

// Server is an account on a machine, as the tabs tell servers apart.
//
//	server := serveralert.Server{User: "deploy", Address: "203.0.113.7", Port: 22}
type Server struct {
	User    string `json:"user"`
	Address string `json:"address"`
	Port    int    `json:"port"`
}

// String is how the server is called without a name. It is never empty.
//
//	name := cmp.Or(label, server.String()) // "deploy@203.0.113.7:22"
func (s Server) String() string {
	return s.User + "@" + net.JoinHostPort(s.Address, strconv.Itoa(s.Port))
}
