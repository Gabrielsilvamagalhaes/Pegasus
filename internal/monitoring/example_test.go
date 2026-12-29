package monitoring_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/monitoring"
)

func ExampleRead() {
	reading, err := monitoring.Read(context.Background(), &FakeLinuxServer{Output: debian})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(reading.System.Name, reading.CPU.Cores, reading.Filesystems[0].MountedOn)
	// Output: Debian GNU/Linux 12 (bookworm) 2 /
}
