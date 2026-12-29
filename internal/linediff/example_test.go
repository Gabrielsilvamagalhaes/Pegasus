package linediff_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
)

func ExampleCompare() {
	diff := linediff.Compare("listen 80;\n", "listen 443;\n")
	fmt.Printf("+%d -%d\n", diff.Added, diff.Removed)
	for _, line := range diff.Hunks[0].Lines {
		fmt.Println(line.Kind, line.Text)
	}
	// Output:
	// +1 -1
	// removed listen 80;
	// added listen 443;
}
