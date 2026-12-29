package host_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func TestReadSystem(t *testing.T) {
	cases := map[string]struct {
		answer string
		want   host.System
	}{
		"ubuntu":              {"NAME=\"Ubuntu\"\nID=ubuntu\nID_LIKE=debian\nPEGASUS_KERNEL=Linux\n", "ubuntu"},
		"quoted":              {"ID=\"rocky\"\r\nID_LIKE=\"rhel centos fedora\"\r\n", "rocky"},
		"derived":             {"ID=linuxmint\nID_LIKE=\"ubuntu debian\"\n", "ubuntu"},
		"proxmox":             {"ID=debian\nPEGASUS_KERNEL=Linux\nPEGASUS_PVE=1\n", "proxmox"},
		"raspberry pi":        {"ID=debian\nPEGASUS_MODEL=Raspberry Pi 5 Model B Rev 1.0\n", "raspberrypi"},
		"another linux":       {"ID=void\nPEGASUS_KERNEL=Linux\n", host.OtherLinux},
		"freebsd":             {"PEGASUS_KERNEL=FreeBSD\nPEGASUS_MODEL=\n", "freebsd"},
		"unknown kernel":      {"PEGASUS_KERNEL=Plan9\n", ""},
		"startup file prints": {"Welcome!\nID=alpine\nPEGASUS_KERNEL=Linux\n", "alpine"},
		"nothing":             {"", ""},
	}
	for name, test := range cases {
		if got := host.ReadSystem(test.answer); got != test.want {
			t.Errorf("%s: ReadSystem() = %q, want %q", name, got, test.want)
		}
	}
}
