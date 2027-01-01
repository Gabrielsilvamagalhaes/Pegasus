package files

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// RootChannels works as root on the server of a session, by sudo. sftpchannel.Sessions
// implements it.
//
//	var channels files.RootChannels = sftpchannel.NewSessions(registry)
type RootChannels interface {
	OpenAsRoot(ctx context.Context, id session.ID, password vault.Secret) (*sftpchannel.Client, error)
	RunAsRoot(
		ctx context.Context, id session.ID, password vault.Secret, command string, input []byte,
	) (sftpchannel.RootAnswer, error)
}

// Root reads and saves the files that are closed to the user of a session. Each call runs
// sudo of its own, which is over with the call: nothing stays open as root.
//
// The password is the one that sudo asks for, or empty to find out whether it asks. The
// failures of sudo are "files.sudo_password_needed", "files.sudo_refused",
// "files.sudo_not_allowed" and "files.sudo_unavailable".
//
//	root := files.NewRoot(sftpchannel.NewSessions(registry))
//	opened, err := root.Open(ctx, id, typed, "/etc/sudoers")
type Root struct{ channels RootChannels }

// NewRoot returns a Root over channels.
//
//	root := files.NewRoot(sftpchannel.NewSessions(registry))
func NewRoot(channels RootChannels) Root { return Root{channels: channels} }

// passwordChannels are the channels of root for one password.
type passwordChannels struct {
	channels RootChannels
	password vault.Secret
}

func (p passwordChannels) Open(ctx context.Context, id session.ID) (*sftpchannel.Client, error) {
	return p.channels.OpenAsRoot(ctx, id, p.password)
}

// browser is for one call. Whoever calls it closes it.
func (r Root) browser(id session.ID, password vault.Secret) *Browser {
	browser := NewBrowser(passwordChannels{r.channels, password})
	browser.manner = manner{isRoot: true, checkSudoers: func(ctx context.Context, text []byte) (sftpchannel.RootAnswer, error) {
		return r.channels.RunAsRoot(ctx, id, password, sudoersCheck, text)
	}}
	return browser
}

// List reads a folder as Browser.List does.
//
//	listing, err := root.List(ctx, id, typed, "/etc/ssl/private")
func (r Root) List(ctx context.Context, id session.ID, password vault.Secret, target string) (Listing, error) {
	browser := r.browser(id, password)
	defer browser.Close()
	return browser.List(ctx, id, target)
}

// Open reads a text file as Browser.Open does.
//
//	opened, err := root.Open(ctx, id, typed, "/etc/sudoers")
func (r Root) Open(ctx context.Context, id session.ID, password vault.Secret, target string) (OpenedFile, error) {
	browser := r.browser(id, password)
	defer browser.Close()
	return browser.Open(ctx, id, target)
}

// Save replaces the text of a file as Browser.Save does, but writes it into the file
// itself. So the owner, the permissions, the access list and the label of SELinux stay.
//
// A sudoers file is checked first, with "files.sudoers_mistake" for an answer, and is
// replaced in one step: half of one would leave the server without sudo.
//
//	version, err := root.Save(ctx, id, typed, "/etc/nginx/nginx.conf", text, opened.Version)
func (r Root) Save(
	ctx context.Context, id session.ID, password vault.Secret, target, text string, expected Version,
) (Version, error) {
	browser := r.browser(id, password)
	defer browser.Close()
	return browser.Save(ctx, id, target, text, expected)
}

// SaveNew writes a new file as Browser.SaveNew does. Folders on the way to it that are
// missing are created.
//
//	version, err := root.SaveNew(ctx, id, typed, "/etc/nginx/conf.d/gzip.conf", text)
func (r Root) SaveNew(
	ctx context.Context, id session.ID, password vault.Secret, target, text string,
) (Version, error) {
	browser := r.browser(id, password)
	defer browser.Close()
	return browser.SaveNew(ctx, id, target, text)
}

// manner is how files are written. Without values it is as the user of the session.
type manner struct {
	isRoot       bool
	checkSudoers func(ctx context.Context, text []byte) (sftpchannel.RootAnswer, error)
}

var sudoersPath = regexp.MustCompile(`(^|/)etc/sudoers(\.d/.+)?$`)

// writesInside tells whether the text goes into the file and not beside it.
func (m manner) writesInside(path string) bool { return m.isRoot && !sudoersPath.MatchString(path) }

// sudoersCheck reads the text from the standard input. sudo-rs knows no "-" for that.
// Some servers leave the folder of visudo out of the PATH that sudo sets.
const (
	sudoersCheck = "PATH=$PATH:/usr/sbin:/usr/local/sbin:/sbin visudo -c -f " + sudoersInput
	sudoersInput = "/dev/stdin"
	// notFoundStatus is what a shell ends with for a program that is not there.
	notFoundStatus = 127
)

// checkText fails when the text of a sudoers file would leave nobody with sudo.
func (m manner) checkText(ctx context.Context, saved *replacement) error {
	if !m.isRoot || !sudoersPath.MatchString(saved.path) {
		return nil
	}
	answer, err := m.checkSudoers(ctx, saved.text)
	if err != nil {
		return explainChannel(errors.Join(err, context.Cause(ctx)))
	}
	switch answer.Status {
	case 0:
		return nil
	case notFoundStatus:
		return explainChannel(&sftpchannel.SudoFailure{Reason: strings.TrimSpace(answer.Output)})
	default:
		return sudoersMistake(saved.asked, answer.Output)
	}
}

// mistakeLine finds the line in "stdin:9:5: syntax error" and in the older ">>> stdin:
// syntax error near line 9 <<<". Other files that the text includes have a path there.
var mistakeLine = regexp.MustCompile(`stdin:(?:(\d+):| .* near line (\d+))`)

func sudoersMistake(path, output string) error {
	said := strings.TrimSpace(strings.ToValidUTF8(output, "?"))
	line := ""
	if found := mistakeLine.FindStringSubmatch(said); found != nil {
		line = found[1] + found[2]
	}
	output = strings.ReplaceAll(said, sudoersInput, path)
	return failed("sudoers_mistake", path, ErrSudoersMistake).with("line", line).with("output", output)
}
