package chat

import (
	"strings"
	"testing"
)

func TestTitleOf(t *testing.T) {
	for text, want := range map[string]string{
		"  The disk\tis full.\nWhat now?":                                        "The disk is full.",
		"Why does the backup of the database take longer every night this month": "Why does the backup of the database take longer every night…",
		strings.Repeat("é", 70):                                                  strings.Repeat("é", 60) + "…",
	} {
		if got := titleOf(text); got != want {
			t.Errorf("titleOf(%q) = %q, want %q", text, got, want)
		}
	}
}
