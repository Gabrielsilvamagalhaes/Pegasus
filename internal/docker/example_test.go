package docker_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
)

func ExampleReadOverview() {
	server := serverThatSays("29.10.2", "2.32.4", webRow)
	overview, err := docker.ReadOverview(context.Background(), server)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, container := range overview.Containers {
		fmt.Println(overview.Engine, container.Name, container.Condition, container.Ports[0])
	}
	// Output: 29.10.2 web running 127.0.0.1:8080 → 80/tcp
}

func ExampleCommandAs() {
	command, err := docker.CommandAs("ops", "docker ps")
	fmt.Println(command, err)
	// Output: cd / && sudo -n -H -u ops docker ps <nil>
}
