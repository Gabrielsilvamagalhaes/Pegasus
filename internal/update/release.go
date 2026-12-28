package update

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	repository   = "Gabrielsilvamagalhaes/Pegasus"
	architecture = "amd64"
	digestPrefix = "sha256:"
	// MaxPackageSize is far above the size of a real package, about 10 MB, and
	// keeps a wrong answer from filling the disk.
	//
	//	if size > update.MaxPackageSize { return err }
	MaxPackageSize = 200 << 20
)

// ErrInvalidRelease means that GitHub describes a release that cannot be
// checked, so nothing of it is downloaded.
//
//	if errors.Is(err, update.ErrInvalidRelease) { explain(err) }
var ErrInvalidRelease = errors.New("unusable release")

// Release is a final version that GitHub offers, with what its package has to be.
//
//	release, err := github.Latest(ctx)
type Release struct {
	Version Version
	// Size is the size of the package in bytes.
	Size   int64
	digest [sha256.Size]byte
}

// publishedRelease is what Pegasus reads of the answer of GitHub.
type publishedRelease struct {
	TagName    string           `json:"tag_name"`
	Draft      bool             `json:"draft"`
	Prerelease bool             `json:"prerelease"`
	Assets     []publishedAsset `json:"assets"`
}

type publishedAsset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
	URL    string `json:"browser_download_url"`
}

// readRelease accepts only a final release that says what its package must be.
func readRelease(answer []byte) (Release, error) {
	var published publishedRelease
	if err := json.Unmarshal(answer, &published); err != nil {
		return Release{}, fmt.Errorf("%w: %w", ErrInvalidRelease, err)
	}
	version, err := parseReleaseTag(published.TagName)
	if err != nil {
		return Release{}, fmt.Errorf("%w: %w", ErrInvalidRelease, err)
	}
	if published.Draft || published.Prerelease {
		return Release{}, fmt.Errorf("%w: %s is a draft or a pre-release, expected a final release", ErrInvalidRelease, version)
	}
	for _, asset := range published.Assets {
		if asset.Name == (Release{Version: version}).FileName() {
			return releaseOf(version, asset)
		}
	}
	return Release{}, fmt.Errorf("%w: %s has no file %s", ErrInvalidRelease, version, Release{Version: version}.FileName())
}

func releaseOf(version Version, asset publishedAsset) (Release, error) {
	release := Release{Version: version, Size: asset.Size}
	if asset.Size <= 0 || asset.Size > MaxPackageSize {
		return Release{}, fmt.Errorf("%w: size %d of %s, expected 1 to %d", ErrInvalidRelease, asset.Size, asset.Name, MaxPackageSize)
	}
	// The address is known beforehand, so any other one is refused, whatever its host.
	if asset.URL != release.URL() {
		return Release{}, fmt.Errorf("%w: download address %q, expected %q", ErrInvalidRelease, asset.URL, release.URL())
	}
	digits, isSHA256 := strings.CutPrefix(asset.Digest, digestPrefix)
	digest, err := hex.DecodeString(digits)
	if !isSHA256 || err != nil || len(digest) != sha256.Size {
		return Release{}, fmt.Errorf("%w: digest %q of %s, expected sha256:<64 hex digits>", ErrInvalidRelease, asset.Digest, asset.Name)
	}
	release.digest = [sha256.Size]byte(digest)
	return release, nil
}

// FileName returns the name of the package.
//
//	name := release.FileName() // "pegasus_0.2.0_amd64.deb"
func (r Release) FileName() string { return packageName(r.Version) }

func packageName(version Version) string {
	return fmt.Sprintf("pegasus_%s_%s.deb", version, architecture)
}

// URL returns where the package is published.
//
//	address := release.URL()
func (r Release) URL() string {
	return fmt.Sprintf("https://github.com/%s/releases/download/v%s/%s", repository, r.Version, r.FileName())
}

// ManualCommand returns what the user can run in a terminal to install the
// release without Pegasus.
//
//	shown := release.ManualCommand()
func (r Release) ManualCommand() string {
	return fmt.Sprintf("curl -fLO %s && sudo apt install ./%s", r.URL(), r.FileName())
}
