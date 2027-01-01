package docker

import (
	"context"
	"strconv"
	"strings"
)

// ContainerUsage is what one container uses now.
//
//	show(usage.CPU*100, usage.Memory, usage.Limit)
type ContainerUsage struct {
	ID string `json:"id"`
	// CPU is a share of all the cores of the server, from 0 to 1.
	CPU float64 `json:"cpu"`
	// Memory is in bytes.
	Memory int64 `json:"memory"`
	// Limit is how much memory it may use, in bytes, and 0 when only the server limits it.
	Limit int64 `json:"limit"`
}

// Usage is what the containers of a server use now, and what they share.
//
//	show(usage.Cores, usage.Memory, usage.Containers)
type Usage struct {
	Cores int `json:"cores"`
	// Memory is what the server has, in bytes.
	Memory int64 `json:"memory"`
	// CountsMemory is false on a server whose kernel does not count it by container, as on a
	// Raspberry Pi. The containers then have none.
	CountsMemory bool `json:"countsMemory"`
	// Containers has the ones that run.
	Containers []ContainerUsage `json:"containers"`
}

const (
	usageOfContainers = "docker stats --no-stream --no-trunc --format "
	// wholeMemory is the part of the memory of the server from which a limit is none: Docker
	// gives the server itself as the limit then, rounded to four digits.
	wholeMemory = 0.999
)

// ReadUsage measures what the running containers use. Docker takes about 2 seconds for it.
//
//	usage, err := docker.ReadUsage(ctx, tunnel)
func ReadUsage(ctx context.Context, server Server) (Usage, error) {
	answers, err := ask(ctx, server,
		"docker info --format "+rowFormat("print .NCPU", "print .MemTotal", "print .MemoryLimit"),
		usageOfContainers+rowFormat(".ID", ".CPUPerc", ".MemUsage"))
	if err != nil {
		return Usage{}, err
	}
	usage, err := serverOf(answers[0])
	if err != nil {
		return Usage{}, err
	}
	rows, err := rowsOf(answers[1], 3)
	if err != nil {
		return Usage{}, err
	}
	for _, row := range rows {
		if measured, isRunning := usage.containerIn(row); isRunning {
			usage.Containers = append(usage.Containers, measured)
		}
	}
	return usage, nil
}

// serverOf reads what the containers share.
func serverOf(info answer) (Usage, error) {
	rows, err := rowsOf(info, 3)
	if err != nil {
		return Usage{}, err
	}
	unreadable := &Failure{Kind: Unreadable, Message: info.output}
	if len(rows) != 1 {
		return Usage{}, unreadable
	}
	cores, coresErr := strconv.Atoi(rows[0][0])
	memory, memoryErr := strconv.ParseInt(rows[0][1], 10, 64)
	if coresErr != nil || memoryErr != nil || cores < 1 || memory < 1 {
		return Usage{}, unreadable
	}
	return Usage{
		Cores: cores, Memory: memory, CountsMemory: rows[0][2] == "true", Containers: []ContainerUsage{},
	}, nil
}

// containerIn reads a row of docker stats. It is false for a container that ended while
// Docker measured, which has dashes or no memory at all.
func (u Usage) containerIn(row []string) (ContainerUsage, bool) {
	// Docker counts a busy core as 100%, so that four of them are 400%.
	ofOneCore, err := strconv.ParseFloat(strings.TrimSuffix(row[1], "%"), 64)
	if err != nil {
		return ContainerUsage{}, false
	}
	measured := ContainerUsage{ID: row[0], CPU: ofOneCore / 100 / float64(u.Cores)}
	if !u.CountsMemory {
		return measured, true
	}
	used, most, _ := strings.Cut(row[2], " / ")
	memory, isMemory := parseSize(used)
	limit, isLimit := parseSize(most)
	if !isMemory || !isLimit || limit == 0 {
		return ContainerUsage{}, false
	}
	measured.Memory = memory
	if float64(limit) < float64(u.Memory)*wholeMemory {
		measured.Limit = limit
	}
	return measured, true
}
