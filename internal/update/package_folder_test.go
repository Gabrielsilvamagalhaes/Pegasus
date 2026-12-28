package update

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func ignoreProgress(int64) {}

func modeOf(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func namesIn(t *testing.T, path string) []string {
	t.Helper()
	entries, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestASavedPackageIsCheckedAndPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus", "updates")
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	folder, release := NewPackageFolder(path), releaseWith(t, "0.2.0", "package")
	var heard []int64
	onReceived := func(received int64) { heard = append(heard, received) }
	if err := folder.Save(release, iotest.OneByteReader(strings.NewReader("package")), onReceived); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if !slices.Equal(heard, []int64{1, 2, 3, 4, 5, 6, 7}) {
		t.Errorf("progress = %v", heard)
	}
	got, err := folder.Verify(release)
	if err != nil || got != filepath.Join(path, "pegasus_0.2.0_amd64.deb") {
		t.Fatalf("Verify() = %q, %v", got, err)
	}
	if modeOf(t, path) != 0o700 || modeOf(t, got) != 0o600 {
		t.Errorf("modes = %o and %o, want 700 and 600", modeOf(t, path), modeOf(t, got))
	}
}

func TestAWrongPackageLeavesNothingBehind(t *testing.T) {
	broken := errors.New("connection lost")
	for name, test := range map[string]struct {
		body io.Reader
		want error
	}{
		"other content": {strings.NewReader("Package"), ErrPackageMismatch},
		"too short":     {strings.NewReader("pack"), ErrPackageMismatch},
		"too long":      {strings.NewReader("package and more"), ErrPackageMismatch},
		"lost":          {io.MultiReader(strings.NewReader("pack"), iotest.ErrReader(broken)), broken},
	} {
		path := t.TempDir()
		folder, release := NewPackageFolder(path), releaseWith(t, "0.2.0", "package")
		if err := folder.Save(release, test.body, ignoreProgress); !errors.Is(err, test.want) {
			t.Errorf("%s: Save() error = %v, want %v", name, err, test.want)
		}
		if left := namesIn(t, path); len(left) != 0 {
			t.Errorf("%s: left %v", name, left)
		}
	}
}

func TestADownloadThatWasInterruptedIsReplaced(t *testing.T) {
	path := t.TempDir()
	release := releaseWith(t, "0.2.0", "package")
	if err := os.WriteFile(filepath.Join(path, release.FileName()+partialSuffix), []byte("pa"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := NewPackageFolder(path).Save(release, strings.NewReader("package"), ignoreProgress); err != nil {
		t.Errorf("Save() error = %v", err)
	}
}

func TestVerifyNoticesAPackageThatChanged(t *testing.T) {
	path := t.TempDir()
	folder, release := NewPackageFolder(path), releaseWith(t, "0.2.0", "package")
	file := filepath.Join(path, release.FileName())
	if _, err := folder.Verify(release); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Verify() of nothing: error = %v, want ErrNotExist", err)
	}
	if err := os.WriteFile(file, []byte("PACKAGE"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := folder.Verify(release); !errors.Is(err, ErrPackageMismatch) {
		t.Errorf("Verify() of other content: error = %v, want ErrPackageMismatch", err)
	}
	genuine := filepath.Join(path, "elsewhere")
	if errors.Join(os.Remove(file), os.WriteFile(genuine, []byte("package"), 0o600), os.Symlink("elsewhere", file)) != nil {
		t.Fatal("the link was not made")
	}
	if got, err := folder.Verify(release); err == nil {
		t.Errorf("Verify() of a link = %q, want an error", got)
	}
}

func TestPruneRemovesOnlyPackagesOfPegasus(t *testing.T) {
	path := t.TempDir()
	for _, name := range []string{
		"pegasus_0.1.0_amd64.deb", "pegasus_0.2.0_amd64.deb", "pegasus_0.2.0_amd64.deb.part", "pegasus_x_amd64.deb", "notes.txt",
	} {
		if err := os.WriteFile(filepath.Join(path, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	kept := releaseWith(t, "0.2.0", "").Version
	if err := NewPackageFolder(path).Prune(func(version Version) bool { return version == kept }); err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if left, want := namesIn(t, path), []string{"notes.txt", "pegasus_0.2.0_amd64.deb", "pegasus_x_amd64.deb"}; !slices.Equal(left, want) {
		t.Errorf("left %v, want %v", left, want)
	}
}

func TestAPackageFolderNeedsAnAbsolutePath(t *testing.T) {
	folder, release := NewPackageFolder(""), releaseWith(t, "0.2.0", "x")
	_, verifying := folder.Verify(release)
	saving := folder.Save(release, strings.NewReader("x"), ignoreProgress)
	if verifying == nil || saving == nil || folder.Prune(func(Version) bool { return true }) == nil {
		t.Error("a folder without a path was used")
	}
}

func TestPackagesAreInTheCacheOfTheUser(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/cache")
	if got := DefaultPackagePath(); got != "/cache/pegasus/updates" {
		t.Errorf("DefaultPackagePath() = %q", got)
	}
}
