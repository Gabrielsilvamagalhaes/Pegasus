package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"syscall"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// Conditions that callers branch on with errors.Is.
var (
	// ErrChanged means that the file is not the version that was opened. Nothing was
	// written.
	ErrChanged = errors.New("the file changed on the server")
	// ErrNotWritable means that the user of the session may not write the file. Nothing
	// was written.
	ErrNotWritable = errors.New("no permission to write the file")
	// ErrNotText means that the content is not UTF-8, or has NUL bytes.
	ErrNotText = errors.New("the file is not text")
	// ErrTooLarge means that the file has more than MaxTextBytes.
	ErrTooLarge = errors.New("the file is too large to open")
	// ErrNotAFile means that the path is a folder, a device or something else without
	// a content of its own.
	ErrNotAFile = errors.New("not a regular file")
	// ErrExists means that something already has the name.
	ErrExists = errors.New("the name is taken")
	// ErrNotEmpty means that the folder has a content, which nobody agreed to delete.
	ErrNotEmpty = errors.New("the folder is not empty")
	// ErrInvalidName means that no file can have the name.
	ErrInvalidName = errors.New("invalid name")
	// ErrUncertain means that the connection ended while the written file was put in
	// place, so it may be there or not.
	ErrUncertain = errors.New("the file may or may not be saved")
	// ErrHalfWritten means that writing into the file stopped midway.
	ErrHalfWritten = errors.New("the file may be written in part")

	// ErrSudoersMistake means that sudo would not work anymore with the text. Nothing was
	// written.
	ErrSudoersMistake = errors.New("the sudoers file has a mistake")

	errNoAnswer = errors.New("the server did not answer in time")
)

// Failure is an error the user can act on, with the code the interface translates and
// the values of its message. Paths in the values are as the server gave them.
//
//	var failure *files.Failure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type Failure struct {
	code   string
	params map[string]string
	cause  error
}

// Error names what went wrong and the values.
//
//	message := failure.Error() // `the name is taken: map[path:/srv/a]`
func (f *Failure) Error() string { return fmt.Sprintf("%v: %q", f.cause, f.params) }

// Unwrap returns the condition behind the failure.
//
//	errors.Is(failure, files.ErrExists)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode returns "files.<code>".
//
//	failure.FailureCode() // "files.exists"
func (f *Failure) FailureCode() string { return f.code }

// FailureParams returns the values of the translation.
//
//	failure.FailureParams() // {"path": "/srv/a"}
func (f *Failure) FailureParams() map[string]string { return f.params }

func failed(code, path string, cause error) *Failure {
	return &Failure{code: "files." + code, params: map[string]string{"path": path}, cause: cause}
}

func (f *Failure) with(name, value string) *Failure {
	f.params[name] = value
	return f
}

func tooLarge(path string, size int64) error {
	return failed("too_large", path, ErrTooLarge).with("size", strconv.FormatInt(size, 10))
}

// changed carries the version that the server has now, for a user who decides to replace
// that one.
func changed(path string, now Version) error {
	return failed("changed", path, ErrChanged).with("version", string(now))
}

// sudoAnswers are the codes of a sudo that did not run.
var sudoAnswers = []struct {
	condition error
	code      string
}{
	{sftpchannel.ErrSudoPasswordNeeded, "sudo_password_needed"},
	{sftpchannel.ErrSudoRefused, "sudo_refused"},
	{sftpchannel.ErrSudoNotAllowed, "sudo_not_allowed"},
}

// explainChannel is for a channel that did not open.
func explainChannel(err error) error {
	for _, answer := range sudoAnswers {
		if errors.Is(err, answer.condition) {
			return failed(answer.code, "", err)
		}
	}
	if failure, is := errors.AsType[*sftpchannel.SudoFailure](err); is {
		return failed("sudo_unavailable", "", err).with("reason", failure.Reason)
	}
	switch {
	case errors.Is(err, session.ErrUnknownSession):
		return failed("session_over", "", err)
	case errors.Is(err, errNoAnswer):
		return failed("no_answer", "", err)
	case errors.Is(err, sftpchannel.ErrNoSFTP):
		return failed("no_sftp", "", err)
	default:
		return failed("no_channel", "", err)
	}
}

// explain gives err a code, unless it has one. What ended the work comes first: the
// errors that follow from it say less.
func explain(ctx context.Context, server *sftpchannel.Client, path string, err error) error {
	var known *Failure
	switch {
	case errors.As(err, &known):
		return err
	case errors.Is(context.Cause(ctx), errNoAnswer):
		return failed("no_answer", path, err)
	case server.IsOver() && ctx.Err() == nil:
		return failed("connection_lost", path, err)
	default:
		explained := explainAnswer(path, err)
		if errors.As(explained, &known) && known.code == codeNoPermission {
			return known.with("owner", nearestOwner(server, path))
		}
		return explained
	}
}

// answers are the codes of what a server or this computer says no with. The first one
// that matches counts.
var answers = []struct {
	condition error
	code      string
}{
	{transfer.ErrCommit, "uncertain"},
	{transfer.ErrPartLeft, "part_left"},
	{transfer.ErrChanged, "changed_meanwhile"},
	{transfer.ErrOwner, "owner"},
	{transfer.ErrDirectory, "not_a_file"},
	{transfer.ErrSymlink, "not_a_file"},
	{fs.ErrNotExist, "not_found"},
	{fs.ErrPermission, "no_permission"}, // as in codeNoPermission
	{fs.ErrExist, "exists"},
}

const codeNoPermission = "files.no_permission"

func explainAnswer(path string, err error) error {
	for _, answer := range answers {
		if errors.Is(err, answer.condition) {
			return failed(answer.code, path, err)
		}
	}
	return failed("refused", path, err)
}

// isAnswer tells an error that the server sent from one that leaves open what it did.
func isAnswer(server *sftpchannel.Client, err error) bool {
	return !server.IsOver() && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}

// localFailure is about a file of this computer.
type localFailure struct {
	path  string
	cause error
}

func (l *localFailure) Error() string { return fmt.Sprintf("on this computer: %v", l.cause) }
func (l *localFailure) Unwrap() error { return l.cause }

// explainLocal says why in the words of the operating system.
func (l *localFailure) explain() error {
	reason := l.cause.Error()
	var number syscall.Errno
	if errors.As(l.cause, &number) {
		reason = number.Error()
	}
	return failed("local", l.path, l).with("reason", reason)
}
