package ipcountry_test

import (
	"fmt"
	"net/netip"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ipcountry"
)

func TestLookup(t *testing.T) {
	cases := map[string]string{
		"200.160.2.3":        "BR",
		"88.198.0.1":         "DE",
		"::ffff:200.160.2.3": "BR",
		"2804:14c::1":        "BR",
		"0.0.0.0":            "",
		"10.0.0.12":          "",
		"100.64.0.1":         "",
		"127.0.0.1":          "",
		"192.168.1.10":       "",
		"255.255.255.255":    "",
		"::1":                "",
		"fd00::1":            "",
		"fe80::1":            "",
	}
	for address, want := range cases {
		if got := ipcountry.Lookup(netip.MustParseAddr(address)); got != want {
			t.Errorf("Lookup(%s) = %q, want %q", address, got, want)
		}
	}
	if got := ipcountry.Lookup(netip.Addr{}); got != "" {
		t.Errorf("Lookup() of no address = %q, want none", got)
	}
}

func ExampleLookup() {
	fmt.Println(ipcountry.Lookup(netip.MustParseAddr("200.160.2.3")))
	// Output: BR
}
