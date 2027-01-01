package releasenotes_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/releasenotes"
)

func ExampleParse() {
	changes, err := releasenotes.Parse("## New\n\n- **Copy whole folders**: You approve it once.\n")
	fmt.Println(changes[0].Kind, changes[0].Title, err)
	// Output: new Copy whole folders <nil>
}
