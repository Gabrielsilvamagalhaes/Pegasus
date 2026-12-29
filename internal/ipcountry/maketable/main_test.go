package main

import (
	"encoding/csv"
	"strings"
	"testing"
)

func TestTableHasARecordWhereTheCountryChanges(t *testing.T) {
	lines := "1.0.0.0,1.0.0.255,AU\n1.0.1.0,1.0.1.255,AU\n1.0.2.0,1.0.2.255,BR\n1.0.4.0,1.0.4.255,BR\n"
	ranges, err := rangesOf(csv.NewReader(strings.NewReader(lines)))
	if err != nil {
		t.Fatalf("rangesOf() error = %v", err)
	}
	got := string(tableOf(ranges, []string{unusedRange, "AU", "BR"}, keySizes["ipv4"]))
	want := "\x01\x00\x00\x00\x01" + "\x01\x00\x02\x00\x02" + "\x01\x00\x03\x00\x00" +
		"\x01\x00\x04\x00\x02" + "\x01\x00\x05\x00\x00"
	if got != want {
		t.Errorf("tableOf() = %x, want %x", got, want)
	}
}

func TestRangesOfRejectsWhatIsNoRange(t *testing.T) {
	for _, line := range []string{"1.0.0.0,AU\n", "one,1.0.0.255,AU\n", "1.0.0.0,1.0.0.255,Australia\n"} {
		if _, err := rangesOf(csv.NewReader(strings.NewReader(line))); err == nil {
			t.Errorf("rangesOf(%q) succeeded, want an error", line)
		}
	}
}
