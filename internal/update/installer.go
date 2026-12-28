package update

import (
	"context"
	"errors"
	"fmt"
)

const (
	pkexecPath = "/usr/bin/pkexec"
	aptPath    = "/usr/bin/apt-get"
	// What pkexec exits with when it does not run the program. apt-get itself
	// fails with 100.
	exitDismissed     = 126
	exitNotAuthorized = 127
)

// Reasons why nothing was installed, besides an *AptError.
var (
	// ErrNoPkexec means that Pegasus cannot ask for the administrator password.
	ErrNoPkexec = errors.New("cannot ask for the administrator password: expected " + pkexecPath)
	// ErrPasswordDismissed means that the user closed the password question.
	ErrPasswordDismissed = errors.New("the password question was closed")
	// ErrNotAuthorized means that the system refused, or had nobody to ask.
	ErrNotAuthorized = errors.New("the system did not authorize the installation")
)

// AptError is a failure of apt itself.
//
//	if failed, isApt := errors.AsType[*update.AptError](err); isApt { show(failed.Output) }
type AptError struct {
	ExitCode int
	// Output is the end of what apt printed.
	Output string
}

// Error returns the exit code and the end of the output.
//
//	message := failed.Error()
func (a *AptError) Error() string {
	return fmt.Sprintf("apt-get ended with %d, expected 0: %s", a.ExitCode, a.Output)
}

// FailureCode returns "update.apt_failed".
//
//	failed.FailureCode()
func (*AptError) FailureCode() string { return "update.apt_failed" }

// FailureParams returns the end of the output for the translation.
//
//	failed.FailureParams() // {"output": "E: ..."}
func (a *AptError) FailureParams() map[string]string { return map[string]string{"output": a.Output} }

// Program is a command with everything it gets from Pegasus. No shell reads it.
//
//	program := update.Program{Path: "/usr/bin/pkexec", Args: []string{"/usr/bin/apt-get", "check"}}
type Program struct {
	Path string
	Args []string
	Env  []string
}

// ProgramExit is how a program ended.
//
//	if exit.Code != 0 { show(exit.Output) }
type ProgramExit struct {
	Code int
	// Output is the end of what it printed on stdout and stderr.
	Output string
}

// ProgramRunner is the access to the programs of the system.
//
//	installer := update.NewInstaller(update.ExecRunner{})
type ProgramRunner interface {
	// Exists tells whether there is a file at path.
	Exists(path string) bool
	// Run waits for program. It fails only when the program did not start or ctx
	// ended it.
	Run(ctx context.Context, program Program) (ProgramExit, error)
}

// Installer installs a package as the administrator, whose password the system
// asks for: Pegasus never sees it.
//
//	installer := update.NewInstaller(update.ExecRunner{})
//	err := installer.Install(ctx, path)
type Installer struct{ runner ProgramRunner }

// NewInstaller returns an installer that starts programs through runner.
//
//	installer := update.NewInstaller(update.ExecRunner{})
func NewInstaller(runner ProgramRunner) *Installer { return &Installer{runner: runner} }

// Ready returns ErrNoPkexec when the system has no way to ask for the password.
//
//	if err := installer.Ready(); err != nil { showCommand() }
func (i *Installer) Ready() error {
	if !i.runner.Exists(pkexecPath) {
		return ErrNoPkexec
	}
	return nil
}

// Install installs the .deb at path, an absolute path. The end of ctx closes the
// password question. It cannot stop apt, which belongs to root by then and must
// not stop halfway.
//
//	err := installer.Install(ctx, path)
func (i *Installer) Install(ctx context.Context, path string) error {
	if err := i.Ready(); err != nil {
		return err
	}
	exit, err := i.runner.Run(ctx, installation(path))
	if err != nil {
		return fmt.Errorf("install %s: %w", path, err)
	}
	switch exit.Code {
	case 0:
		return nil
	case exitDismissed:
		return ErrPasswordDismissed
	case exitNotAuthorized:
		return fmt.Errorf("%w: %s", ErrNotAuthorized, exit.Output)
	default:
		return &AptError{ExitCode: exit.Code, Output: exit.Output}
	}
}

func installation(path string) Program {
	return Program{
		Path: pkexecPath,
		Args: []string{
			// Without a desktop to ask, fail at once instead of asking on whatever
			// terminal Pegasus was started from.
			"--disable-internal-agent",
			aptPath, "install", "--yes", "--no-remove",
			// apt-get, unlike apt, gives up at once while another program installs.
			"-o", "DPkg::Lock::Timeout=60",
			// Nobody can answer dpkg here. The package has no configuration file, but
			// a dependency may: the version of the user stays.
			"-o", "Dpkg::Options::=--force-confold",
			path,
		},
		// pkexec refuses to run with a SHELL or a locale it does not trust, and
		// passes nothing else on. So apt prints English and debconf, without a
		// terminal or a display, takes its defaults.
		Env: []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C.UTF-8"},
	}
}
