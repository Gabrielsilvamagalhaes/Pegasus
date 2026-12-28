package app

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// The dock showed a gear and "org.wails.pegasus": it finds the name and the icon of
// a window only in a .desktop file that is called like the application ID.
func TestPackageInstallsTheDesktopFileOfTheApplicationID(t *testing.T) {
	id := applicationOptions(fstest.MapFS{}, &mainWindowRaiser{}).Linux.ApplicationID
	packaged, err := os.ReadFile("../../build/linux/nfpm/nfpm.yaml")
	if err != nil {
		t.Fatal(err)
	}
	want := `"/usr/share/applications/` + id + `.desktop"`
	if id == "" || !strings.Contains(string(packaged), want) {
		t.Errorf("the package installs no %s, the .desktop file of application ID %q", want, id)
	}
}
