package region_test

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/region"
)

// FakeHostedServer prints Local when asked about itself and Metadata when made to ask its
// provider. It was reached at Address.
type FakeHostedServer struct {
	Local, Metadata string
	Address         string
	Err             error
	Asked           []string
}

func (f *FakeHostedServer) Exec(_ context.Context, command string) (string, error) {
	f.Asked = append(f.Asked, command)
	if strings.Contains(command, "169.254.169.254") {
		return f.Metadata, f.Err
	}
	return f.Local, f.Err
}

func (f *FakeHostedServer) RemoteAddress() netip.Addr {
	address, _ := netip.ParseAddr(f.Address)
	return address
}

const mark = "\npegasus-instance:\n"

func cloudInit(v1 string) string { return "QEMU" + mark + `{"ds": {"x": [1]}, "v1": ` + v1 + `}` }

func TestRead(t *testing.T) {
	brazil := region.Region{Country: "BR", IsEstimate: true}
	cases := map[string]struct {
		server FakeHostedServer
		want   region.Region
	}{
		"told by cloud-init": {
			FakeHostedServer{Local: cloudInit(`{"cloud_name": "aws", "region": "sa-east-1", "availability_zone": "sa-east-1a"}`)},
			region.Region{City: "São Paulo", Country: "BR", Provider: "AWS", Code: "sa-east-1"},
		},
		"told as a zone": {
			FakeHostedServer{Local: cloudInit(`{"cloud_name": "digitalocean", "region": null, "availability_zone": "nyc3"}`)},
			region.Region{City: "New York", Country: "US", Provider: "DigitalOcean", Code: "nyc3"},
		},
		"a region without a name": {
			FakeHostedServer{Local: cloudInit(`{"cloud_name": "openstack", "region": "br-ne1"}`), Address: "200.160.2.3"},
			region.Region{Code: "br-ne1"},
		},
		"told by the metadata service": {
			FakeHostedServer{Local: "Hetzner" + mark + `{"v1": {"cloud_name": "hetzner", "region": null}}`, Metadata: "fsn1-dc14\n"},
			region.Region{City: "Falkenstein", Country: "DE", Provider: "Hetzner", Code: "fsn1"},
		},
		"told in capitals": {
			FakeHostedServer{Local: "Vultr" + mark, Metadata: "SAO"},
			region.Region{City: "São Paulo", Country: "BR", Provider: "Vultr", Code: "SAO"},
		},
		"no answer of the metadata service": {
			FakeHostedServer{Local: "Hetzner" + mark, Metadata: "<html>no</html>", Address: "200.160.2.3"}, brazil,
		},
		"a zone that says nothing": {
			FakeHostedServer{Local: cloudInit(`{"cloud_name": "openstack", "availability_zone": "nova"}`), Address: "200.160.2.3"}, brazil,
		},
		"an ordinary server":  {FakeHostedServer{Local: "QEMU" + mark, Address: "200.160.2.3"}, brazil},
		"nothing printed":     {FakeHostedServer{Address: "200.160.2.3"}, brazil},
		"a private network":   {FakeHostedServer{Local: mark, Address: "10.0.0.12"}, region.Region{}},
		"an unknown address":  {FakeHostedServer{Local: mark}, region.Region{}},
		"a file that was cut": {FakeHostedServer{Local: "QEMU" + mark + `{"v1": {"region": "sa`}, region.Region{}},
	}
	for name, test := range cases {
		got, err := region.Read(t.Context(), &test.server)
		if err != nil || got != test.want {
			t.Errorf("%s: Read() = %+v, %v; want %+v", name, got, err, test.want)
		}
	}
}

func TestReadAsksTheProviderOnlyWhereOneAnswers(t *testing.T) {
	ordinary := &FakeHostedServer{Local: "QEMU" + mark}
	hosted := &FakeHostedServer{Local: "DigitalOcean" + mark, Metadata: "fra1"}
	for want, server := range map[int]*FakeHostedServer{1: ordinary, 2: hosted} {
		if _, err := region.Read(t.Context(), server); err != nil || len(server.Asked) != want {
			t.Errorf("Read() asked %q, %v; want %d questions", server.Asked, err, want)
		}
		for _, asked := range server.Asked {
			if strings.Contains(asked, "sudo") || strings.Count(asked, "'") != 2 {
				t.Errorf("asked %q, want no sudo and no quote inside the script", asked)
			}
		}
	}
}

func TestReadFailsWithTheConnection(t *testing.T) {
	lost := errors.New("lost")
	if _, err := region.Read(t.Context(), &FakeHostedServer{Err: lost}); !errors.Is(err, lost) {
		t.Errorf("Read() error = %v, want %v", err, lost)
	}
}
