package attachment_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
)

func ExampleFromBytes() {
	content, err := attachment.FromBytes("app.log", []byte("started\n"))
	fmt.Println(content.Kind, content.Size, err)
	_, err = attachment.FromBytes("id_ed25519", []byte("…"))
	fmt.Println(err)
	// Output:
	// text 8 <nil>
	// looks like a key or a password file
}
