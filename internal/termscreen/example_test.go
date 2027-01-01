package termscreen_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/termscreen"
)

func ExampleNew() {
	screen := termscreen.New(40, 5)
	defer screen.Close()
	if err := screen.Write([]byte("\x1b[?1049h\x1b[2;3Hone\x1b[3;3H\x1b[7mtwo\x1b[0m")); err != nil {
		fmt.Println(err)
		return
	}
	picture, err := screen.Look()
	fmt.Println(picture.RowText(2), picture.Marked(), err)
	// Output:   one [two] <nil>
}
