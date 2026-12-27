package app

import (
	"bytes"
	"testing"
)

func TestWailsLoggerDropsCallArguments(t *testing.T) {
	var output bytes.Buffer
	// The message and level Wails uses for call arguments.
	newWailsLogger(&output).Debug("Binding call complete:", "args", `[{"password":"s3cret"}]`)
	if output.Len() != 0 {
		t.Errorf("debug message was logged: %s", output.String())
	}
}
