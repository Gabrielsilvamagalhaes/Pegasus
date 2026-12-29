package chat_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

func ExampleReadStreamLine() {
	line := `{"type":"assistant","message":{"content":[{"type":"text","text":"The disk is full."}]}}`
	for _, event := range chat.ReadStreamLine([]byte(line)) {
		fmt.Println(event.Kind, event.Text)
	}
	// Output: said The disk is full.
}
