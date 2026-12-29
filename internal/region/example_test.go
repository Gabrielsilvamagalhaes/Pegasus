package region_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/region"
)

func ExampleRead() {
	server := &FakeHostedServer{Local: "Hetzner" + mark, Metadata: "nbg1-dc3"}
	found, err := region.Read(context.Background(), server)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(found.City, found.Country, found.Provider, found.Code)
	// Output: Nuremberg DE Hetzner nbg1
}
