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

// The header of the interface is the title bar. With the one of the system over it,
// the window had two.
func TestMainWindowHasNoTitleBarOfTheSystem(t *testing.T) {
	if options := mainWindowOptions(); !options.Frameless || options.Title != "Pegasus" {
		t.Errorf("frameless = %t, title = %q; want a frameless window named Pegasus", options.Frameless, options.Title)
	}
}

// Dictation looks for the engine beside the application or in /usr/lib/pegasus.
func TestPackageInstallsTheSpeechEngineWhereDictationLooks(t *testing.T) {
	packaged, err := os.ReadFile("../../build/linux/nfpm/nfpm.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if want := `dst: "/usr/lib/pegasus/whisper/"`; !strings.Contains(string(packaged), want) {
		t.Errorf("the package has no %s", want)
	}
}
