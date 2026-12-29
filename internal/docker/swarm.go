package docker

import (
	"context"
	"encoding/json"
	"net"
	"slices"
	"strings"
)

// SwarmRole is the part of a server in a swarm.
//
//	if swarm.Role == docker.Manager { listNodes(swarm.Nodes) }
type SwarmRole string

// The roles of a server. Only a manager can list nodes and services.
const (
	NoSwarm SwarmRole = "none"
	Worker  SwarmRole = "worker"
	Manager SwarmRole = "manager"
)

// Node is one server of the swarm.
//
//	show(node.Name, node.Address, node.State)
type Node struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	// State is as Docker says it: "Ready" or "Down".
	State string `json:"state"`
	// Availability is "Active", "Pause" or "Drain".
	Availability string `json:"availability"`
	// ManagerStatus is "Leader", "Reachable" or "Unreachable", and empty for a worker.
	ManagerStatus string `json:"managerStatus"`
}

// SwarmService is one service of the swarm.
//
//	show(service.Name, service.Running, service.Wanted)
type SwarmService struct {
	Name  string `json:"name"`
	Image string `json:"image"`
	// IsGlobal tells a service that runs once on each node.
	IsGlobal bool `json:"isGlobal"`
	// Running and Wanted count its tasks, such as "1" and "2".
	Running string   `json:"running"`
	Wanted  string   `json:"wanted"`
	Ports   []string `json:"ports"`
}

// Swarm is what a server knows of its swarm.
//
//	if swarm.Role == docker.Worker { suggest(swarm.Managers) }
type Swarm struct {
	Role     SwarmRole      `json:"role"`
	Nodes    []Node         `json:"nodes"`
	Services []SwarmService `json:"services"`
	// Managers are the addresses of the managers, for a worker.
	Managers []string `json:"managers"`
}

// swarmInfo is the part of "docker info" about the swarm.
type swarmInfo struct {
	LocalNodeState   string
	ControlAvailable bool
	RemoteManagers   []struct{ Addr string }
}

const nodeAddresses = `ids=$(docker node ls --quiet) && docker node inspect --format `

// ReadSwarm reads the nodes and the services of the swarm.
//
//	swarm, err := docker.ReadSwarm(ctx, tunnel)
func ReadSwarm(ctx context.Context, server Server) (Swarm, error) {
	answers, err := ask(ctx, server,
		"docker info --format "+quote("{{json .Swarm}}"),
		"docker node ls --format "+rowFormat(".ID", ".Hostname", ".Status", ".Availability", ".ManagerStatus"),
		nodeAddresses+quote(`["{{.ID}}","{{.Status.Addr}}"]`)+" $ids",
		"docker service ls --format "+rowFormat(".Name", ".Image", ".Mode", ".Replicas", ".Ports"))
	if err != nil {
		return Swarm{}, err
	}
	swarm, err := swarmOf(answers[0])
	if err != nil || swarm.Role != Manager {
		return swarm, err
	}
	if swarm.Nodes, err = readNodes(answers[1], answers[2]); err != nil {
		return Swarm{}, err
	}
	swarm.Services, err = readSwarmServices(answers[3])
	return swarm, err
}

func swarmOf(given answer) (Swarm, error) {
	swarm := Swarm{Role: NoSwarm, Nodes: []Node{}, Services: []SwarmService{}, Managers: []string{}}
	if err := failureOf(given); err != nil {
		return swarm, err
	}
	var info swarmInfo
	if err := json.Unmarshal([]byte(lastLine(given.output)), &info); err != nil {
		return swarm, &Failure{Kind: Unreadable, Message: err.Error()}
	}
	swarm.Role = info.role()
	if swarm.Role == Worker {
		swarm.Managers = info.managers()
	}
	return swarm, nil
}

func (s swarmInfo) role() SwarmRole {
	switch {
	case s.LocalNodeState != "active":
		return NoSwarm
	case s.ControlAvailable:
		return Manager
	}
	return Worker
}

func (s swarmInfo) managers() []string {
	addresses := make([]string, 0, len(s.RemoteManagers))
	for _, manager := range s.RemoteManagers {
		addresses = append(addresses, hostOf(manager.Addr))
	}
	slices.Sort(addresses)
	return addresses
}

// hostOf drops the port, which is the one of the swarm.
func hostOf(address string) string {
	name, _, err := net.SplitHostPort(address)
	if err != nil {
		return address
	}
	return name
}

func readNodes(listed, inspected answer) ([]Node, error) {
	rows, err := rowsOf(listed, 5)
	if err != nil {
		return nil, err
	}
	addresses := map[string]string{}
	// A node without an address is still worth a row.
	if located, err := rowsOf(inspected, 2); err == nil {
		for _, row := range located {
			addresses[row[0]] = row[1]
		}
	}
	nodes := make([]Node, 0, len(rows))
	for _, row := range rows {
		nodes = append(nodes, Node{
			Name: row[1], Address: addresses[row[0]], State: row[2], Availability: row[3], ManagerStatus: row[4],
		})
	}
	return nodes, nil
}

func readSwarmServices(given answer) ([]SwarmService, error) {
	rows, err := rowsOf(given, 5)
	if err != nil {
		return nil, err
	}
	services := make([]SwarmService, 0, len(rows))
	for _, row := range rows {
		// Such as "1/2 (max 1 per node)".
		count, _, _ := strings.Cut(row[3], " ")
		running, wanted, _ := strings.Cut(count, "/")
		services = append(services, SwarmService{
			Name: row[0], Image: row[1], IsGlobal: strings.HasPrefix(row[2], "global"),
			Running: running, Wanted: wanted, Ports: publishedPorts(row[4]),
		})
	}
	return services, nil
}
