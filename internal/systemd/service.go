package systemd

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// UnitName names a service the way systemd does, with its ending.
//
//	unit := systemd.UnitName("nginx.service")
type UnitName string

// unitName is the only thing from outside that gets into a command. A name has no space and
// no quote: systemd writes those as \x20 and \x27.
var unitName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:@\\-]{0,246}\.service$`)

// Validate fails for what cannot be the name of a service.
//
//	err := systemd.UnitName("nginx").Validate() // expects the ending
func (u UnitName) Validate() error {
	if !unitName.MatchString(string(u)) {
		return &Failure{Kind: InvalidUnit, Message: string(u)}
	}
	return nil
}

// State is what a service does now, in the words a user needs.
//
//	if service.State == systemd.Failed { showLastLines(service) }
type State string

// The states of a service.
const (
	Running State = "running"
	// Done is a service that did its work once and ended well, which systemd calls active.
	Done    State = "done"
	Stopped State = "stopped"
	Failed  State = "failed"
	// Retrying is a service that keeps failing and that systemd starts again each time.
	Retrying State = "retrying"
	// Working is a service on its way from one state to another.
	Working State = "working"
)

// Startup says whether a service starts with the server.
//
//	if service.Startup == systemd.StartsWithServer { show("Starts with the server") }
type Startup string

// The ways of starting.
const (
	StartsWithServer Startup = "yes"
	StartsByHand     Startup = "no"
	// StartsWhenNeeded is a service that only another unit starts.
	StartsWhenNeeded Startup = "needed"
)

// Origin says who brought a service to the server.
//
//	if service.Origin == systemd.CreatedHere { showFirst(service) }
type Origin string

// The origins.
const (
	// CreatedHere is a service whose file somebody wrote on the server.
	CreatedHere Origin = "created"
	FromPackage Origin = "package"
	// PartOfSystem is a service that the server itself needs.
	PartOfSystem Origin = "system"
)

// Risk says what can go wrong when a service ends.
//
//	if service.Risk == systemd.CutsSSH { warn() }
type Risk string

// The risks.
const (
	NoRisk Risk = ""
	// CutsSSH is the service that Pegasus and everybody else logs in through.
	CutsSSH Risk = "ssh"
	// CutsNetwork is a service that the connection may go over.
	CutsNetwork Risk = "network"
	// HurtsSystem is any other service that the server itself needs.
	HurtsSystem Risk = "system"
)

// Service is one service of a server.
//
//	fmt.Println(service.Unit, service.State)
type Service struct {
	Unit        UnitName `json:"unit"`
	Description string   `json:"description"`
	State       State    `json:"state"`
	// SecondsAgo is how long it is in this state. It is -1 when systemd does not know.
	SecondsAgo int64 `json:"secondsAgo"`
	// MemoryBytes is 0 when systemd does not count it.
	MemoryBytes uint64 `json:"memoryBytes"`
	// Process is the name of the main process.
	Process string `json:"process"`
	// Tries counts the starts by systemd itself since the last one by hand.
	Tries int `json:"tries"`
	// Result is how the last run ended in the words of systemd, such as "exit-code", and
	// ExitStatus is the number that its main process ended with.
	Result     string  `json:"result"`
	ExitStatus int     `json:"exitStatus"`
	Startup    Startup `json:"startup"`
	// File is where the service is described. It is empty for one without a file.
	File      string `json:"file"`
	Origin    Origin `json:"origin"`
	Risk      Risk   `json:"risk"`
	CanReload bool   `json:"canReload"`
	// LastLines end its log. Only a service that failed has them, where the user may read.
	LastLines []string `json:"lastLines"`
}

// serviceOf leaves out what is no service of this server: a name that others mention
// without a file, and a service that was masked, which cannot start.
func serviceOf(properties map[string]string, now time.Time) (service Service, isShown bool) {
	if properties["LoadState"] != "loaded" {
		return Service{}, false
	}
	unit := UnitName(properties["Id"])
	origin := originOf(unit, properties["FragmentPath"])
	return Service{
		Unit: unit, Description: properties["Description"],
		State: stateOf(properties), SecondsAgo: secondsSince(properties["StateChangeTimestamp"], now),
		MemoryBytes: memoryOf(properties["MemoryCurrent"]), Tries: numberOf(properties["NRestarts"]),
		Result: properties["Result"], ExitStatus: numberOf(properties["ExecMainStatus"]),
		Startup: startupOf(properties["UnitFileState"]), File: properties["FragmentPath"],
		Origin: origin, Risk: riskOf(unit, origin), CanReload: properties["CanReload"] == "yes",
	}, true
}

// stateOf takes what it does not know for a service on its way, as new states of systemd
// have been.
func stateOf(properties map[string]string) State {
	switch properties["ActiveState"] {
	case "active", "reloading", "refreshing":
		if properties["SubState"] == "exited" {
			return Done
		}
		return Running
	case "inactive":
		return Stopped
	case "failed":
		return Failed
	}
	if strings.HasPrefix(properties["SubState"], "auto-restart") {
		return Retrying
	}
	return Working
}

func startupOf(fileState string) Startup {
	switch fileState {
	case "enabled", "enabled-runtime":
		return StartsWithServer
	case "disabled":
		return StartsByHand
	}
	return StartsWhenNeeded
}

// ssh.service is the name in Debian and sshd.service the one elsewhere. Each connection
// can also have a service of its own, started by a socket.
var (
	sshService     = regexp.MustCompile(`^(sshd?|dropbear)(@.*)?\.service$`)
	networkService = regexp.MustCompile(`^(systemd-networkd|NetworkManager|networking|network|netplan-.*|wpa_supplicant(@.*)?|` +
		`dhcpcd(@.*)?|ifup@.*|wicked|connman|tailscaled|zerotier-one|wg-quick@.*|openvpn.*|ufw|firewalld|nftables|iptables)\.service$`)
	systemService = regexp.MustCompile(`^(systemd-.*|dbus|dbus-broker|dbus-org\..*|polkit|(serial-|console-|container-)?getty.*|` +
		`user(-runtime-dir)?@.*|initrd-.*|emergency|rescue|debug-shell|autovt@.*|kmod.*|modprobe@.*|udisks2|upower|accounts-daemon)\.service$`)
)

// originOf looks at where the file is. Packages put theirs under /usr or /lib and leave
// /etc to the owner of the server, except for snap.
func originOf(unit UnitName, file string) Origin {
	isSnap := strings.HasPrefix(string(unit), "snap.") || strings.HasPrefix(string(unit), "snap-")
	switch {
	case systemService.MatchString(string(unit)), strings.HasPrefix(file, "/run/systemd/generator"):
		return PartOfSystem
	case !isSnap && (strings.HasPrefix(file, "/etc/systemd/") || strings.HasPrefix(file, "/usr/local/") ||
		strings.HasPrefix(file, "/run/systemd/")):
		return CreatedHere
	}
	return FromPackage
}

func riskOf(unit UnitName, origin Origin) Risk {
	switch {
	case sshService.MatchString(string(unit)):
		return CutsSSH
	case networkService.MatchString(string(unit)):
		return CutsNetwork
	case origin == PartOfSystem:
		return HurtsSystem
	}
	return NoRisk
}

// memoryOf is 0 for "[not set]" and for the largest number, which older versions print
// for the same.
func memoryOf(value string) uint64 {
	bytes, err := strconv.ParseUint(value, 10, 63)
	if err != nil {
		return 0
	}
	return bytes
}

func numberOf(value string) int {
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return number
}

// timestampLayout is how systemd prints a time.
const timestampLayout = "Mon 2006-01-02 15:04:05 MST"

func secondsSince(timestamp string, now time.Time) int64 {
	since, err := time.Parse(timestampLayout, timestamp)
	if err != nil {
		return -1
	}
	return max(0, int64(now.Sub(since).Seconds()))
}

func clockOf(lines []string) (time.Time, error) {
	seconds, err := strconv.ParseInt(strings.TrimSpace(strings.Join(lines, "")), 10, 64)
	if err != nil {
		return time.Time{}, &Failure{Kind: Unreadable}
	}
	return time.Unix(seconds, 0), nil
}
