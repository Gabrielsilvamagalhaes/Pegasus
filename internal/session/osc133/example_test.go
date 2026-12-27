package osc133_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

func ExampleParser_Parse() {
	parser := &osc133.Parser{}
	for _, piece := range parser.Parse([]byte("\x1b]133;C\x07hello\r\n\x1b]133;D;0\x07")) {
		if piece.Marker != nil {
			fmt.Printf("marker %c\n", piece.Marker.Kind)
			continue
		}
		fmt.Printf("text %q\n", piece.Raw)
	}
	// Output:
	// marker C
	// text "hello\r\n"
	// marker D
}
