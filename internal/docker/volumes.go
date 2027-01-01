package docker

import (
	"context"
	"slices"
)

// Volume is one volume of the server.
//
//	show(volume.Name, volume.Size, volume.UsedBy)
type Volume struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
	// Folder is where it is on the server.
	Folder string `json:"folder"`
	// Project is the one of Docker Compose that made it, empty for none.
	Project string `json:"project"`
	// Created is when it was made, as RFC 3339, and empty when Docker did not say.
	Created string `json:"created"`
	// Size is in bytes, and unknownSize when Docker took too long or cannot tell.
	Size int64 `json:"size"`
	// UsedBy has the names of the containers with it, stopped ones included.
	UsedBy []string `json:"usedBy"`
}

const (
	unknownSize = -1
	// volumeDates has the date of each volume, which docker volume ls does not know. One can
	// go between the two commands, and then the others are still printed.
	volumeDates = `ids=$(docker volume ls --quiet) && test -n "$ids" && docker volume inspect --format `
	// volumeSizes gets few seconds: Docker measures every file for it.
	volumeSizes = "timeout 4 docker system df --verbose --format " +
		`'{{range .Volumes}}[{{json .Name}},{{json .Size}}]{{println}}{{end}}'`
)

func listVolumes() string {
	return "docker volume ls --format " + rowFormat(".Name", ".Driver", ".Mountpoint", projectLabel)
}

func listVolumeDates() string {
	return volumeDates + rowFormat(".Name", ".CreatedAt") + " $ids"
}

// ReadVolumes reads the volumes and the containers that have them.
//
//	volumes, err := docker.ReadVolumes(ctx, tunnel)
func ReadVolumes(ctx context.Context, server Server) ([]Volume, error) {
	answers, err := ask(ctx, server, listVolumes(), listContainers(), listVolumeDates(), volumeSizes)
	if err != nil {
		return nil, err
	}
	rows, err := rowsOf(answers[0], 4)
	if err != nil {
		return nil, err
	}
	containers, err := readContainers(answers[1])
	if err != nil {
		return nil, err
	}
	volumes := make([]Volume, 0, len(rows))
	dates, sizes := byName(answers[2]), byName(answers[3])
	for _, row := range rows {
		volume := volumeOf(row, dates[row[0]], sizes[row[0]])
		volume.UsedBy = usersOf(volume.Name, containers)
		volumes = append(volumes, volume)
	}
	return volumes, nil
}

// volumeOf reads a row of listVolumes. Who uses it is still to come.
func volumeOf(row []string, created, size string) Volume {
	bytes, isKnown := parseSize(size)
	if !isKnown {
		bytes = unknownSize
	}
	return Volume{Name: row[0], Driver: row[1], Folder: row[2], Project: row[3], Created: created, Size: bytes}
}

// byName reads rows of a name and a value. It leaves out what it cannot read, whatever the
// exit code: these facts are missing in the list then, and the list is still there.
func byName(given answer) map[string]string {
	values := map[string]string{}
	rows, err := readRows(given.output, 2)
	if err != nil {
		return values
	}
	for _, row := range rows {
		values[row[0]] = row[1]
	}
	return values
}

func usersOf(volume string, containers []Container) []string {
	names := []string{}
	for _, container := range containers {
		if slices.Contains(container.Volumes, volume) {
			names = append(names, container.Name)
		}
	}
	return names
}
