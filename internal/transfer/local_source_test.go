package transfer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsStillAtFollowsNoLink(t *testing.T) {
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	file, link := filepath.Join(directory, "a"), filepath.Join(directory, "link")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	opened, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if !isStillAt(file, opened) || isStillAt(link, opened) {
		t.Errorf("isStillAt() = %t for the file and %t for a link to it", isStillAt(file, opened), isStillAt(link, opened))
	}
}
