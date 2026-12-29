package files_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
)

func ExamplePick_Name() {
	fmt.Println(files.Pick{Path: "/home/u/Downloads/app.conf"}.Name())
	// Output: app.conf
}
