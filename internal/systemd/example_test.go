package systemd_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemd"
)

func ExampleReadOverview() {
	overview, err := systemd.ReadOverview(context.Background(), serverWith(nginxUnit, workerUnit))
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, service := range overview.Services {
		fmt.Println(service.Unit, service.State, service.Origin)
	}
	// Output:
	// nginx.service running package
	// shop-worker.service failed created
}
