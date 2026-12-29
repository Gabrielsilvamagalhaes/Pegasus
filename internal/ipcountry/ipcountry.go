// Package ipcountry tells in which country an IP address is used, from tables inside the
// program. It asks no service, so the address of a server stays on this computer.
//
// The tables are made from IP to Country Lite by DB-IP (https://db-ip.com), under CC BY 4.0.
// Its license asks for a link to DB-IP wherever a result shows. The data changes monthly:
// run go generate to take the current one.
package ipcountry

import (
	_ "embed" // The tables.
	"net/netip"
	"sort"
)

//go:generate go run ./maketable

// A table has one record for each range, in order: the first address of the range, then
// the number of its country in countryCodes. A range ends where the next one starts. Of an
// IPv6 address it has the first half, which is what a network is given.
//
//go:embed ipv4.table
var ipv4Table string

//go:embed ipv6.table
var ipv6Table string

// countryCodes has two letters for each country. The first two are spaces, for the ranges
// that nobody uses.
//
//go:embed countries.txt
var countryCodes string

const (
	ipv6KeySize = 8
	codeSize    = 2
	noCountry   = 0
)

// Lookup returns the code of the country in ISO 3166-1, such as "BR". It is empty for an
// address that is private or that the tables do not know.
//
//	ipcountry.Lookup(netip.MustParseAddr("200.160.2.3")) // "BR"
func Lookup(address netip.Addr) string {
	address = address.Unmap()
	if !address.IsGlobalUnicast() || address.IsPrivate() {
		return ""
	}
	if address.Is4() {
		key := address.As4()
		return countryIn(ipv4Table, string(key[:]))
	}
	key := address.As16()
	return countryIn(ipv6Table, string(key[:ipv6KeySize]))
}

// countryIn finds the last range that starts at key or before it.
func countryIn(table, key string) string {
	size := len(key) + 1
	after := sort.Search(len(table)/size, func(index int) bool {
		return table[index*size:index*size+len(key)] > key
	})
	if after == 0 {
		return ""
	}
	number := int(table[after*size-1])
	if number == noCountry {
		return ""
	}
	return countryCodes[number*codeSize : (number+1)*codeSize]
}
