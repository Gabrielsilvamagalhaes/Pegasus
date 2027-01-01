package docker

import "testing"

func TestParseSize(t *testing.T) {
	cases := map[string]struct {
		want    int64
		isKnown bool
	}{
		"0B": {0, true}, "512B": {512, true}, "3.146MB": {3146000, true}, "1.5kB": {1500, true}, "2KB": {2000, true},
		"64MiB": {64 << 20, true}, "1.5GiB": {3 << 29, true}, "2TB": {2e12, true}, "1KiB": {1024, true},
		"N/A": {}, "--": {}, "": {}, "12": {}, "4 parsecs": {}, "-3MB": {}, "1e400MB": {},
	}
	for text, test := range cases {
		if got, isKnown := parseSize(text); got != test.want || isKnown != test.isKnown {
			t.Errorf("parseSize(%q) = %d, %t; want %d, %t", text, got, isKnown, test.want, test.isKnown)
		}
	}
}
