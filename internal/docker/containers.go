package docker

import (
	"context"
	"slices"
	"strings"
)

// Condition is what matters of the state of a container.
//
//	if container.Condition == docker.Running { offerShell() }
type Condition string

// The conditions of a container.
const (
	Running Condition = "running"
	Stopped Condition = "stopped"
	// Failing is a container that keeps restarting, is dead, or says that it is not well.
	Failing Condition = "failing"
)

// Container is one container of the server.
//
//	for _, container := range overview.Containers { show(container.Name, container.Ports) }
type Container struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Image     string    `json:"image"`
	Condition Condition `json:"condition"`
	// IsUp tells a container that has a process, also a failing one.
	IsUp bool `json:"isUp"`
	// Status is what Docker says, such as "Up 6 days" or "Exited (0) 3 hours ago".
	Status string `json:"status"`
	// Ports are the ones open on the server, such as "127.0.0.1:8080 → 8080/tcp".
	Ports []string `json:"ports"`
	// Published are the TCP ones of Ports, each by itself.
	Published []PublishedPort `json:"published"`
	Networks  []string        `json:"networks"`
	// Volumes are names of volumes and folders of the server.
	Volumes []string `json:"volumes"`
	// Project is the one of Docker Compose, empty for none, and Folder where it is.
	Project string `json:"project"`
	Folder  string `json:"folder"`
}

// Overview is what the panel starts with.
//
//	show(overview.Engine, overview.Compose, len(overview.Containers))
type Overview struct {
	// Engine is the version of the engine.
	Engine string `json:"engine"`
	// Compose is the version of Docker Compose, empty without it.
	Compose string `json:"compose"`
	// User is who Docker runs as, empty for the one that is logged in. ReadOverview leaves
	// it to who chose the server.
	User       User        `json:"user"`
	Containers []Container `json:"containers"`
}

const (
	projectLabel = `.Label "com.docker.compose.project"`
	folderLabel  = `.Label "com.docker.compose.project.working_dir"`
)

// containerFields are read by containerOf.
var containerFields = []string{
	".ID", ".Names", ".Image", ".State", ".Status", ".Ports", ".Networks", ".Mounts", projectLabel, folderLabel,
}

func listContainers() string {
	return "docker ps --all --no-trunc --format " + rowFormat(containerFields...)
}

// ReadOverview reads the versions and the containers.
//
//	overview, err := docker.ReadOverview(ctx, tunnel)
func ReadOverview(ctx context.Context, server Server) (Overview, error) {
	answers, err := ask(ctx, server,
		"docker version --format "+quote("{{.Server.Version}}"), "docker compose version --short", listContainers())
	if err != nil {
		return Overview{}, err
	}
	if err := failureOf(answers[0]); err != nil {
		return Overview{}, err
	}
	containers, err := readContainers(answers[2])
	if err != nil {
		return Overview{}, err
	}
	overview := Overview{Engine: lastLine(answers[0].output), Containers: containers}
	if answers[1].exit == 0 {
		overview.Compose = strings.TrimPrefix(lastLine(answers[1].output), "v")
	}
	return overview, nil
}

func readContainers(given answer) ([]Container, error) {
	rows, err := rowsOf(given, len(containerFields))
	if err != nil {
		return nil, err
	}
	containers := make([]Container, 0, len(rows))
	for _, row := range rows {
		containers = append(containers, containerOf(row))
	}
	slices.SortFunc(containers, func(a, b Container) int { return strings.Compare(a.Name, b.Name) })
	return containers, nil
}

func containerOf(row []string) Container {
	state, status := row[3], row[4]
	// A service of a swarm pins the digest, which says nothing to a person.
	image, _, _ := strings.Cut(row[2], "@")
	ports := publishedPorts(row[5])
	return Container{
		ID: row[0], Name: row[1], Image: image, Status: status,
		Condition: conditionOf(state, status), IsUp: isUp(state),
		Ports: ports, Published: tcpPorts(ports), Networks: splitNames(row[6]), Volumes: splitNames(row[7]),
		Project: row[8], Folder: row[9],
	}
}

func isUp(state string) bool {
	return state == "running" || state == "restarting" || state == "paused"
}

func conditionOf(state, status string) Condition {
	switch {
	case state == "restarting", state == "dead", state == "running" && strings.Contains(status, "(unhealthy)"):
		return Failing
	case isUp(state):
		return Running
	}
	return Stopped
}

// lastLine passes over the warnings that docker prints first.
func lastLine(output string) string {
	return strings.TrimSpace(output[strings.LastIndex(output, "\n")+1:])
}
