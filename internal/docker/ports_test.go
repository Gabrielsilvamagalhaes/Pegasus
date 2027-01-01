package docker

import (
	"reflect"
	"testing"
)

func TestTCPPortsHaveAnAddressOfTheServer(t *testing.T) {
	for listed, want := range map[string][]PublishedPort{
		"0.0.0.0:443->443/tcp, [::]:443->443/tcp, 9000/tcp": {{"443 → 443/tcp", "127.0.0.1", 443}},
		"127.0.0.1:3000->3000/tcp":                          {{"127.0.0.1:3000 → 3000/tcp", "127.0.0.1", 3000}},
		"10.0.4.12:8080->80/tcp, [::1]:81->80/tcp": {
			{"10.0.4.12:8080 → 80/tcp", "10.0.4.12", 8080}, {"[::1]:81 → 80/tcp", "::1", 81},
		},
		"0.0.0.0:9000-9001->9000-9001/tcp": {{"9000 → 9000/tcp", "127.0.0.1", 9000}, {"9001 → 9001/tcp", "127.0.0.1", 9001}},
		"0.0.0.0:53->53/udp":               {},
		"0.0.0.0:1000-2000->1000-2000/tcp": {},
		"what->ever/tcp":                   {},
		"":                                 {},
	} {
		if got := tcpPorts(publishedPorts(listed)); !reflect.DeepEqual(got, want) {
			t.Errorf("tcpPorts(%q) = %+v, want %+v", listed, got, want)
		}
	}
}
