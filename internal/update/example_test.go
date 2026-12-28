package update_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

func ExampleParseVersion() {
	candidate, _ := update.ParseVersion("0.1.0-rc.2")
	final, _ := update.ParseVersion("0.1.0")
	fmt.Println(candidate, "is older than", final, candidate.Compare(final) < 0)
	// Output: 0.1.0-rc.2 is older than 0.1.0 true
}

func ExampleNewBuild() {
	installed := update.NewBuild("0.1.0", update.InstalledPath)
	fmt.Printf("%q %t\n", installed.Version(), installed.IsUpdatable())
	development := update.NewBuild("", "/home/me/pegasus/bin/pegasus")
	fmt.Printf("%q %t\n", development.Version(), development.IsUpdatable())
	// Output:
	// "0.1.0" true
	// "" false
}
