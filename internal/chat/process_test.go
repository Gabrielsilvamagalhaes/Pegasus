package chat

import (
	"slices"
	"strings"
	"testing"
)

func TestLineSplitterHandsOnWholeLinesAndDropsTheLongOnes(t *testing.T) {
	var lines []string
	splitter := &lineSplitter{limit: 5, onLine: func(line []byte) { lines = append(lines, string(line)) }}
	for _, chunk := range []string{"on", "e\n\ntwo\nthr", "ee and more", " still\nfour\nlast"} {
		if n, err := splitter.Write([]byte(chunk)); n != len(chunk) || err != nil {
			t.Fatalf("Write() = %d, %v", n, err)
		}
	}
	if want := []string{"one", "two", "four"}; !slices.Equal(lines, want) {
		t.Errorf("lines = %q, want %q", lines, want)
	}
}

func TestFirstBytesDropsTheRest(t *testing.T) {
	kept := &firstBytes{limit: 4}
	for range 3 {
		if n, err := kept.Write([]byte("abc")); n != 3 || err != nil {
			t.Fatalf("Write() = %d, %v", n, err)
		}
	}
	if got := kept.String(); got != "abca" {
		t.Errorf("String() = %q", got)
	}
}

func TestStartProcessFailsWithoutAProgram(t *testing.T) {
	_, err := startProcess(processSpec{path: "/nowhere/claude", patience: defaultPatience})
	if err == nil || !strings.Contains(err.Error(), "/nowhere/claude") {
		t.Errorf("startProcess() error = %v", err)
	}
}
