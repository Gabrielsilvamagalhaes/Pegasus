// Package update brings a newer release of Pegasus from GitHub to the system:
// it asks for the latest one, downloads its .deb, checks it and hands it to apt,
// for which the system asks the user for the administrator password.
package update

// InstalledPath is where the .deb puts the application. Only a process that runs
// from there is replaced by an update.
//
//	err := syscall.Exec(update.InstalledPath, []string{update.InstalledPath}, os.Environ())
const InstalledPath = "/usr/bin/pegasus"

// Build is the Pegasus that runs now.
//
//	build := update.NewBuild(version, executable)
type Build struct {
	version    Version
	hasVersion bool
	executable string
}

// NewBuild returns the build with the version set at link time, which is empty
// or no version at all in a development build, that runs from executable.
//
//	build := update.NewBuild("0.1.0", "/usr/bin/pegasus")
func NewBuild(version, executable string) Build {
	parsed, err := ParseVersion(version)
	return Build{version: parsed, hasVersion: err == nil, executable: executable}
}

// Version returns the version to show, or "" for a development build.
//
//	shown := build.Version() // "0.1.0"
func (b Build) Version() string {
	if !b.hasVersion {
		return ""
	}
	return b.version.String()
}

// IsUpdatable tells whether a release can take the place of this build. It
// cannot for a build without a version, nor for one that no package installed.
//
//	if !build.IsUpdatable() { return }
func (b Build) IsUpdatable() bool { return b.hasVersion && b.executable == InstalledPath }
