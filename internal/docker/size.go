package docker

import (
	"regexp"
	"strconv"
)

// writtenSize is how Docker writes a size: in steps of 1000 for a disk, of 1024 for memory.
var writtenSize = regexp.MustCompile(`^(\d+(?:\.\d+)?)([kKMGTP]?)(i?)B$`)

var sizeSteps = map[string]int{"": 0, "k": 1, "K": 1, "M": 2, "G": 3, "T": 4, "P": 5}

// parseSize reads a size such as "3.146MB" or "64MiB" in bytes. It is false for what is no
// size, such as the "N/A" of a volume that Docker cannot measure.
func parseSize(text string) (int64, bool) {
	parts := writtenSize.FindStringSubmatch(text)
	if parts == nil {
		return 0, false
	}
	amount, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return 0, false
	}
	base := 1000.0
	if parts[3] != "" {
		base = 1024
	}
	for range sizeSteps[parts[2]] {
		amount *= base
	}
	return int64(amount), true
}
