package speechmodel_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/speechmodel"
)

func ExampleCatalog() {
	for _, model := range speechmodel.Catalog() {
		fmt.Printf("%s, %s: %d MB, sha256 %x\n", model.Name, model.Version, model.Size/1_000_000, model.Digest[:4])
	}
	// Output: Whisper large-v3-turbo, q5_0: 574 MB, sha256 39422170
}
