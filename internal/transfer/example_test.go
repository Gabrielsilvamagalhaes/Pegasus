package transfer_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer/transfertest"
)

func ExampleOpen() {
	local := transfertest.NewFakeFiles(map[string]string{"/tmp/report": "abc"})
	request := transfer.Request{Direction: transfer.Upload, LocalPath: "/tmp/report", RemotePath: "/srv/report"}
	plan, err := transfer.Open(context.Background(), request, local, transfertest.NewFakeFiles(nil))
	if err != nil {
		return
	}
	defer func() { _ = plan.Close() }()
	written, err := plan.Run(context.Background())
	fmt.Println(written, err)
	// Output: 3 <nil>
}
