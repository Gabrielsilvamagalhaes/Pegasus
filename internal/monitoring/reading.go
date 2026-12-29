// Package monitoring reads what a Linux server has and uses of CPU, memory and storage,
// as the user that is logged in. It changes nothing there.
//
//	reading, err := monitoring.Read(ctx, tunnel)
package monitoring

import "context"

// Server runs a command on the server and returns its standard output, whatever its exit
// code is. session.Tunnel implements it.
//
//	var server monitoring.Server = tunnel
type Server interface {
	Exec(ctx context.Context, command string) (string, error)
}

// Reading is one look at a server.
//
//	show(reading.System.Name, reading.CPU.Cores, reading.Memory.Total)
type Reading struct {
	System System `json:"system"`
	CPU    CPU    `json:"cpu"`
	Memory Memory `json:"memory"`
	// Filesystems are empty when StorageFailure says why.
	Filesystems []Filesystem `json:"filesystems"`
	// StorageFailure is what the server said in place of its filesystems.
	StorageFailure string `json:"storageFailure"`
}

// System says what runs on the server.
//
//	show(system.Name, system.Kernel, system.Architecture)
type System struct {
	// Name is the one of the distribution, such as "Debian GNU/Linux 12 (bookworm)".
	Name         string `json:"name"`
	Kernel       string `json:"kernel"`
	Architecture string `json:"architecture"`
	// Uptime is in seconds.
	Uptime int64 `json:"uptime"`
}

// CPU counts time since the server started, so how busy it is takes two readings.
//
//	share := float64(now.Busy-before.Busy) / float64(now.Total-before.Total)
type CPU struct {
	// Model is empty when the server does not tell.
	Model string `json:"model"`
	Cores int    `json:"cores"`
	// Busy and Total are in ticks of the kernel, over all cores.
	Busy  int64 `json:"busy"`
	Total int64 `json:"total"`
	// Load is the average over 1, 5 and 15 minutes, as the kernel writes it.
	Load []string `json:"load"`
}

// Memory is in bytes.
//
//	used := memory.Total - memory.Available
type Memory struct {
	Total     int64 `json:"total"`
	Available int64 `json:"available"`
	SwapTotal int64 `json:"swapTotal"`
	SwapFree  int64 `json:"swapFree"`
}

// Filesystem is one that keeps files, in bytes. Used and Free do not add up to Size where
// a part is kept for root.
//
//	show(filesystem.MountedOn, filesystem.Used, filesystem.Size)
type Filesystem struct {
	MountedOn string `json:"mountedOn"`
	Device    string `json:"device"`
	// Type is empty when the df of the server does not tell.
	Type string `json:"type"`
	Size int64  `json:"size"`
	Used int64  `json:"used"`
	Free int64  `json:"free"`
}

const (
	sectionMark = "pegasus-section:"

	sectionSystem  = "system"
	sectionRelease = "release"
	sectionUptime  = "uptime"
	sectionLoad    = "load"
	sectionTicks   = "ticks"
	sectionModel   = "model"
	sectionMemory  = "memory"
	sectionStorage = "storage"
)

// question is written for sh and has no single quote inside, whatever the login shell is.
// -l leaves out network filesystems, whose server can keep df waiting for ever. BusyBox
// knows neither -l nor, in some builds, -T.
const question = `sh -c '
echo ` + sectionMark + sectionSystem + `; uname -srm
echo ` + sectionMark + sectionRelease + `; cat /etc/os-release
echo ` + sectionMark + sectionUptime + `; cat /proc/uptime
echo ` + sectionMark + sectionLoad + `; cat /proc/loadavg
echo ` + sectionMark + sectionTicks + `; grep "^cpu" /proc/stat
echo ` + sectionMark + sectionModel + `; grep -m 1 "^model name" /proc/cpuinfo || LC_ALL=C lscpu | grep -m 1 "Model name"
echo ` + sectionMark + sectionMemory + `; cat /proc/meminfo
echo ` + sectionMark + sectionStorage + `; export LC_ALL=C
if df -l / >/dev/null 2>&1; then df -PkTl 2>&1; elif df -PkT / >/dev/null 2>&1; then df -PkT 2>&1; else df -Pk 2>&1; fi
' 2>/dev/null`

// Read asks the server once. It fails with a *Failure for a server that is not Linux or
// that hides what it uses, and with the error of the connection otherwise.
//
//	reading, err := monitoring.Read(ctx, tunnel)
func Read(ctx context.Context, server Server) (Reading, error) {
	output, err := server.Exec(ctx, question)
	if err != nil {
		return Reading{}, err
	}
	return readingOf(sectionsOf(output))
}

func readingOf(sections map[string]string) (Reading, error) {
	system, err := systemOf(sections)
	if err != nil {
		return Reading{}, err
	}
	cpu, err := cpuOf(sections)
	if err != nil {
		return Reading{}, err
	}
	memory, err := memoryOf(sections[sectionMemory])
	if err != nil {
		return Reading{}, err
	}
	filesystems, failure := storageOf(sections[sectionStorage])
	return Reading{
		System: system, CPU: cpu, Memory: memory, Filesystems: filesystems, StorageFailure: failure,
	}, nil
}
