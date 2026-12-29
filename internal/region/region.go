// Package region finds where a server is hosted, as the user that is logged in. The
// provider tells it on the server itself or inside its own network. Where it does not, the
// country comes from the address of the server and a table inside the program. No service
// outside the server and its provider is asked, and nothing on the server changes.
//
//	found, err := region.Read(ctx, tunnel)
package region

import (
	"context"
	"net/netip"
	"regexp"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ipcountry"
)

// Server runs a command on the server and returns its standard output, whatever its exit
// code is, and tells the address it was reached at. session.Tunnel implements it.
//
//	var server region.Server = tunnel
type Server interface {
	Exec(ctx context.Context, command string) (string, error)
	// RemoteAddress is the zero Addr when there is none.
	RemoteAddress() netip.Addr
}

// Region is where a server is hosted. All of it is empty when that is not known.
//
//	show(found.City, found.Country, found.Provider, found.Code)
type Region struct {
	// City is a state where the provider names no city, and empty when only the country
	// is known.
	City string `json:"city"`
	// Country is a code of ISO 3166-1, such as "DE".
	Country string `json:"country"`
	// Provider is empty when it is not one that Pegasus knows.
	Provider string `json:"provider"`
	// Code is the region as the provider writes it, such as "fsn1". It may come without
	// a City and a Country.
	Code string `json:"code"`
	// IsEstimate means that Country comes from the address of the server.
	IsEstimate bool `json:"isEstimate"`
}

// codeShape keeps an error page of a proxy from passing for a region.
var codeShape = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{1,39}$`)

// Read asks the server, and its provider when the server does not know. It fails only with
// the error of the connection.
//
//	found, err := region.Read(ctx, tunnel)
func Read(ctx context.Context, server Server) (Region, error) {
	output, err := server.Exec(ctx, localQuestion)
	if err != nil {
		return Region{}, err
	}
	vendor, instance, _ := strings.Cut(output, instanceMark)
	if name, code := toldByCloudInit(instance); code != "" {
		return regionOf(name, code), nil
	}
	asked, isKnown := metadataServices[strings.TrimSpace(vendor)]
	if !isKnown {
		return estimate(server.RemoteAddress()), nil
	}
	answer, err := server.Exec(ctx, metadataQuestion(asked.address))
	if err != nil {
		return Region{}, err
	}
	if code := strings.TrimSpace(answer); codeShape.MatchString(code) {
		return regionOf(asked.cloud, code), nil
	}
	return estimate(server.RemoteAddress()), nil
}

func regionOf(name cloudName, code string) Region {
	known := clouds[name]
	if name == hetzner { // It tells the data center, such as "fsn1-dc14".
		code, _, _ = strings.Cut(code, "-")
	}
	found := known.places[strings.ToLower(code)]
	return Region{City: found.city, Country: found.country, Provider: known.title, Code: code}
}

func estimate(address netip.Addr) Region {
	country := ipcountry.Lookup(address)
	return Region{Country: country, IsEstimate: country != ""}
}
