package commandhistory_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/commandhistory"
)

func ExampleMayHoldSecret() {
	fmt.Println(commandhistory.MayHoldSecret("docker compose up -d"))
	fmt.Println(commandhistory.MayHoldSecret("mysql -uroot -phunter2"))
	// Output:
	// false
	// true
}
