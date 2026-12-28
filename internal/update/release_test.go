package update

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// releaseWith is the release of version whose package is content.
func releaseWith(t *testing.T, version, content string) Release {
	t.Helper()
	parsed, err := ParseVersion(version)
	if err != nil {
		t.Fatal(err)
	}
	return Release{Version: parsed, Size: int64(len(content)), digest: sha256.Sum256([]byte(content))}
}

// publish returns how GitHub describes release.
func publish(release Release) publishedRelease {
	return publishedRelease{TagName: "v" + release.Version.String(), Assets: []publishedAsset{
		{Name: "SHA256SUMS", Size: 3, URL: "https://example.test/x"},
		{Name: release.FileName(), Size: release.Size, Digest: fmt.Sprintf("sha256:%x", release.digest), URL: release.URL()},
	}}
}

func encoded(t *testing.T, published publishedRelease) []byte {
	t.Helper()
	answer, err := json.Marshal(published)
	if err != nil {
		t.Fatal(err)
	}
	return answer
}

func TestAReleaseIsReadFromTheAnswerOfGitHub(t *testing.T) {
	want := releaseWith(t, "0.2.0", "package")
	got, err := readRelease(encoded(t, publish(want)))
	if err != nil || got != want {
		t.Fatalf("readRelease() = %+v, %v, want %+v", got, err, want)
	}
	if got.FileName() != "pegasus_0.2.0_amd64.deb" ||
		got.URL() != "https://github.com/Gabrielsilvamagalhaes/Pegasus/releases/download/v0.2.0/pegasus_0.2.0_amd64.deb" {
		t.Errorf("FileName() = %q, URL() = %q", got.FileName(), got.URL())
	}
	if want := "curl -fLO " + got.URL() + " && sudo apt install ./pegasus_0.2.0_amd64.deb"; got.ManualCommand() != want {
		t.Errorf("ManualCommand() = %q, want %q", got.ManualCommand(), want)
	}
}

func TestAReleaseThatCannotBeCheckedIsRefused(t *testing.T) {
	address := func(url string) func(*publishedRelease) {
		return func(published *publishedRelease) { published.Assets[1].URL = url }
	}
	digest := func(text string) func(*publishedRelease) {
		return func(published *publishedRelease) { published.Assets[1].Digest = text }
	}
	size := func(bytes int64) func(*publishedRelease) {
		return func(published *publishedRelease) { published.Assets[1].Size = bytes }
	}
	const path = "/Gabrielsilvamagalhaes/Pegasus/releases/download/v0.2.0/pegasus_0.2.0_amd64.deb"
	for name, spoil := range map[string]func(*publishedRelease){
		"candidate tag":    func(published *publishedRelease) { published.TagName = "v0.2.0-rc.1" },
		"pre-release":      func(published *publishedRelease) { published.Prerelease = true },
		"draft":            func(published *publishedRelease) { published.Draft = true },
		"other version":    func(published *publishedRelease) { published.TagName = "v0.3.0" },
		"no package":       func(published *publishedRelease) { published.Assets = published.Assets[:1] },
		"no digest":        digest(""),
		"other digest":     digest("sha512:" + strings.Repeat("0", 64)),
		"short digest":     digest("sha256:abcd"),
		"no hex":           digest("sha256:" + strings.Repeat("z", 64)),
		"empty":            size(0),
		"negative":         size(-1),
		"huge":             size(MaxPackageSize + 1),
		"http":             address("http://github.com" + path),
		"other host":       address("https://github.com.example.test" + path),
		"user in address":  address("https://github.com@example.test" + path),
		"other port":       address("https://github.com:8443" + path),
		"other repository": address(strings.Replace("https://github.com"+path, "/Pegasus/", "/Other/", 1)),
	} {
		t.Run(name, func(t *testing.T) {
			published := publish(releaseWith(t, "0.2.0", "package"))
			spoil(&published)
			if got, err := readRelease(encoded(t, published)); !errors.Is(err, ErrInvalidRelease) {
				t.Errorf("readRelease() = %+v, %v, want ErrInvalidRelease", got, err)
			}
		})
	}
	if _, err := readRelease([]byte("<html>")); !errors.Is(err, ErrInvalidRelease) {
		t.Errorf("readRelease() of a web page: error = %v, want ErrInvalidRelease", err)
	}
}
