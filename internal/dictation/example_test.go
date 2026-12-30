package dictation_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/dictation"
)

func ExampleFindWhisper() {
	whisper := dictation.FindWhisper("/home/me/no-engine/bin/pegasus")
	fmt.Println(whisper.IsInstalled())
	// Output: false
}
