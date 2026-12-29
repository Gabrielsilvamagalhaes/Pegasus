package monitoring

import (
	"strconv"
	"strings"
)

const bytesPerKilobyte = 1024

// sectionsOf splits the answer at its marks. What a login shell prints first is in none.
func sectionsOf(output string) map[string]string {
	sections := map[string]string{}
	name := ""
	for line := range strings.Lines(output) {
		if marked, isMark := strings.CutPrefix(strings.TrimSpace(line), sectionMark); isMark {
			name = marked
			continue
		}
		if name != "" {
			sections[name] += line
		}
	}
	return sections
}

func systemOf(sections map[string]string) (System, error) {
	names := strings.Fields(sections[sectionSystem])
	if len(names) < 3 {
		return System{}, &Failure{Kind: Unreadable, Said: "uname"}
	}
	if names[0] != "Linux" {
		return System{}, &Failure{Kind: NotLinux, Said: names[0]}
	}
	system := System{Name: distributionOf(sections[sectionRelease]), Kernel: names[1], Architecture: names[2]}
	if seconds, _, isThere := strings.Cut(sections[sectionUptime], "."); isThere {
		system.Uptime, _ = strconv.ParseInt(seconds, 10, 64)
	}
	return system, nil
}

func distributionOf(release string) string {
	for line := range strings.Lines(release) {
		if name, isName := strings.CutPrefix(strings.TrimSpace(line), "PRETTY_NAME="); isName {
			return strings.Trim(name, `"'`)
		}
	}
	return "Linux"
}

func cpuOf(sections map[string]string) (CPU, error) {
	cpu := CPU{Load: []string{}}
	for line := range strings.Lines(sections[sectionTicks]) {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] != "cpu" {
			cpu.Cores++
			continue
		}
		cpu.Busy, cpu.Total = ticksOf(fields)
	}
	if cpu.Cores == 0 || cpu.Total == 0 {
		return CPU{}, &Failure{Kind: Unreadable, Said: "/proc/stat"}
	}
	if _, model, isThere := strings.Cut(sections[sectionModel], ":"); isThere {
		cpu.Model = strings.TrimSpace(model)
	}
	if averages := strings.Fields(sections[sectionLoad]); len(averages) >= 3 {
		cpu.Load = averages[:3]
	}
	return cpu, nil
}

// ticksOf reads "cpu user nice system idle iowait irq softirq steal guest guest_nice". The
// kernel counts the last two in user and nice already.
func ticksOf(fields []string) (busy, total int64) {
	const idle, iowait, steal = 4, 5, 8
	for index := 1; index < len(fields) && index <= steal; index++ {
		ticks, _ := strconv.ParseInt(fields[index], 10, 64)
		total += ticks
		if index != idle && index != iowait {
			busy += ticks
		}
	}
	return busy, total
}

func memoryOf(section string) (Memory, error) {
	sizes := map[string]int64{}
	for line := range strings.Lines(section) {
		name, size, _ := strings.Cut(line, ":")
		kilobytes, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(size), " kB"), 10, 64)
		sizes[name] = kilobytes * bytesPerKilobyte
	}
	if sizes["MemTotal"] == 0 {
		return Memory{}, &Failure{Kind: Unreadable, Said: "/proc/meminfo"}
	}
	available, isTold := sizes["MemAvailable"]
	if !isTold { // Before Linux 3.14.
		available = sizes["MemFree"] + sizes["Buffers"] + sizes["Cached"]
	}
	return Memory{
		Total: sizes["MemTotal"], Available: available, SwapTotal: sizes["SwapTotal"], SwapFree: sizes["SwapFree"],
	}, nil
}
