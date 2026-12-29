package host

import (
	"slices"
	"strings"
)

// System is what the server of a host runs, as an ID that the interface has a logo
// for. It is empty when nobody asked the server yet.
//
//	var system host.System = "ubuntu"
type System string

// OtherLinux is a Linux without a logo of its own.
const OtherLinux System = "linux"

const (
	freeBSD  System = "freebsd"
	openSUSE System = "opensuse"
)

// SystemQuestion is the command whose output ReadSystem understands. It changes
// nothing on the server, and sh reads it whatever the login shell is.
const SystemQuestion = `sh -c 'cat /etc/os-release 2>/dev/null; ` +
	`echo "PEGASUS_KERNEL=$(uname -s)"; ` +
	`echo "PEGASUS_MODEL=$(tr -d "\000" </proc/device-tree/model 2>/dev/null)"; ` +
	`test -d /etc/pve && echo PEGASUS_PVE=1'`

// knownSystems has the names of os-release by the system they stand for.
var knownSystems = map[string]System{
	"ubuntu": "ubuntu", "debian": "debian", "alpine": "alpine", "arch": "arch", "fedora": "fedora",
	"rhel": "redhat", "rocky": "rocky", "almalinux": "almalinux", "nixos": "nixos",
	"raspbian": "raspberrypi", "opensuse": openSUSE, "opensuse-leap": openSUSE,
	"opensuse-tumbleweed": openSUSE, "sles": openSUSE, "suse": openSUSE, "freebsd": freeBSD,
}

// ReadSystem finds the system in the answer to SystemQuestion. It is empty for a server
// that said nothing about itself.
//
//	system := host.ReadSystem("ID=ubuntu\nPEGASUS_KERNEL=Linux\n") // "ubuntu"
func ReadSystem(answer string) System {
	said := readPairs(answer)
	switch {
	case said["PEGASUS_PVE"] != "":
		return "proxmox"
	case strings.HasPrefix(said["PEGASUS_MODEL"], "raspberry pi"):
		return "raspberrypi"
	}
	// ID_LIKE has the systems it comes from, the closest first.
	for _, id := range slices.Concat([]string{said["ID"]}, strings.Fields(said["ID_LIKE"])) {
		if system, isKnown := knownSystems[id]; isKnown {
			return system
		}
	}
	switch said["PEGASUS_KERNEL"] {
	case "linux":
		return OtherLinux
	case "freebsd":
		return freeBSD
	}
	return ""
}

// readPairs reads lines such as ID="ubuntu", with the values in lower case.
func readPairs(answer string) map[string]string {
	pairs := map[string]string{}
	for line := range strings.Lines(answer) {
		name, value, isPair := strings.Cut(strings.TrimSpace(line), "=")
		if isPair {
			pairs[name] = strings.ToLower(strings.Trim(value, `"'`))
		}
	}
	return pairs
}
