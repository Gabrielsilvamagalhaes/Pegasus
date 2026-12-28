package update

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	// finalVersion takes the place of the candidate number, so that a final
	// version sorts after all of its release candidates.
	finalVersion = math.MaxInt
	// bareCandidate is "-rc" without a number, which sorts before "-rc.0".
	bareCandidate = -1
)

const candidateMark = "-rc"

// versionForm limits each number to nine digits, which always fit an int.
var versionForm = regexp.MustCompile(
	`^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(-rc(?:\.(0|[1-9][0-9]{0,8}))?)?$`)

// Version is a version of Pegasus, final or a release candidate.
//
//	version, err := update.ParseVersion("0.2.0")
type Version struct {
	major, minor, patch int
	candidate           int
}

// ParseVersion reads the versions that the release workflow accepts: 0.2.0,
// 0.2.0-rc and 0.2.0-rc.1.
//
//	version, err := update.ParseVersion("0.2.0-rc.1")
func ParseVersion(text string) (Version, error) {
	parts := versionForm.FindStringSubmatch(text)
	if parts == nil {
		return Version{}, fmt.Errorf("invalid version %q: expected 1.2.3 or 1.2.3-rc.1", text)
	}
	version := Version{major: number(parts[1]), minor: number(parts[2]), patch: number(parts[3])}
	switch {
	case parts[4] == "":
		version.candidate = finalVersion
	case parts[5] == "":
		version.candidate = bareCandidate
	default:
		version.candidate = number(parts[5])
	}
	return version, nil
}

// parseReleaseTag takes the tag of a final version alone, which is all that
// Pegasus offers.
func parseReleaseTag(tag string) (Version, error) {
	text, isTag := strings.CutPrefix(tag, "v")
	version, err := ParseVersion(text)
	if !isTag || err != nil || version.candidate != finalVersion {
		return Version{}, fmt.Errorf("invalid release tag %q: expected v1.2.3", tag)
	}
	return version, nil
}

// number reads digits that versionForm already matched.
func number(digits string) int {
	value, _ := strconv.Atoi(digits)
	return value
}

// Compare returns -1, 0 or 1 when v is older than other, the same or newer.
//
//	isNewer := latest.Compare(running) > 0
func (v Version) Compare(other Version) int {
	return cmp.Or(
		cmp.Compare(v.major, other.major), cmp.Compare(v.minor, other.minor),
		cmp.Compare(v.patch, other.patch), cmp.Compare(v.candidate, other.candidate),
	)
}

// String returns the version as ParseVersion reads it.
//
//	shown := version.String() // "0.2.0"
func (v Version) String() string {
	text := fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
	switch v.candidate {
	case finalVersion:
		return text
	case bareCandidate:
		return text + candidateMark
	default:
		return fmt.Sprintf("%s%s.%d", text, candidateMark, v.candidate)
	}
}
