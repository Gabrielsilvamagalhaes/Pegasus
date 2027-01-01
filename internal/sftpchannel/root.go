package sftpchannel

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// maxRootOutput is how much is read of a program that RunAsRoot runs.
const maxRootOutput = 64 << 10

// sftpServerFolders are where the systems keep the SFTP server of OpenSSH. Its path is in
// the configuration of sshd, which not every user may read.
const sftpServerFolders = "/usr/lib/openssh /usr/libexec/openssh /usr/lib/ssh /usr/libexec/ssh " +
	"/usr/libexec /usr/lib /usr/local/libexec /run/current-system/sw/libexec"

// OpenAsRoot starts an SFTP server as root, by sudo, on the connection of the session.
// sudo gets password on a channel of its own, out of the terminal, and nothing else may
// use sudo because of it: it keeps no ticket. Without a password it works only where sudo
// asks for none. It fails with ErrSudoPasswordNeeded, ErrSudoRefused, ErrSudoNotAllowed,
// a *SudoFailure or ErrNoSFTP.
//
//	client, err := channels.OpenAsRoot(ctx, entry.SessionID, typed)
//	defer client.Cut()
func (s Sessions) OpenAsRoot(ctx context.Context, id session.ID, password vault.Secret) (*Client, error) {
	missing := newRootMark()
	stream, err := s.startAsRoot(ctx, id, password, func(ready rootMark) string {
		return "for folder in " + sftpServerFolders + `; do if [ -x "$folder/sftp-server" ]; then ` +
			ready.print() + `; exec "$folder/sftp-server" 2>/dev/null; fi; done; ` + missing.print()
	}, missing)
	if err != nil {
		return nil, err
	}
	client, err := Start(ctx, stream)
	if err != nil {
		return nil, s.explain(ctx, id, err)
	}
	return client, nil
}

// RootAnswer is what a program that ran as root said.
//
//	if answer.Status != 0 { show(answer.Output) }
type RootAnswer struct {
	Status int
	// Output is what it wrote to its output and its error output.
	Output string
}

// RunAsRoot runs command as root, by sudo, with input as its standard input. It fails as
// OpenAsRoot does. A status other than 0 is no error.
//
//	answer, err := channels.RunAsRoot(ctx, id, typed, "visudo -c -f /dev/stdin", text)
func (s Sessions) RunAsRoot(
	ctx context.Context, id session.ID, password vault.Secret, command string, input []byte,
) (RootAnswer, error) {
	end := newRootMark()
	stream, err := s.startAsRoot(ctx, id, password, func(ready rootMark) string {
		// SSH has no way here to end the input and still read the output.
		return fmt.Sprintf("%s; head -c %d | %s 2>&1; status=$?; %s; echo $status",
			ready.print(), len(input), command, end.print())
	})
	if err != nil {
		return RootAnswer{}, err
	}
	defer func() { _ = stream.Close() }()
	defer context.AfterFunc(ctx, func() { _ = stream.Close() })()
	if _, err := stream.Write(input); err != nil {
		return RootAnswer{}, errors.Join(fmt.Errorf("send the input of a root command: %w", err), context.Cause(ctx))
	}
	return readRootAnswer(ctx, stream, end)
}

func readRootAnswer(ctx context.Context, stream io.Reader, end rootMark) (RootAnswer, error) {
	said, err := io.ReadAll(io.LimitReader(stream, maxRootOutput))
	if ctx.Err() != nil {
		return RootAnswer{}, context.Cause(ctx)
	}
	output, ending, isComplete := strings.Cut(string(said), end.text())
	status, parseErr := strconv.Atoi(strings.TrimSpace(ending))
	if !isComplete || parseErr != nil {
		return RootAnswer{}, fmt.Errorf("read a root command: expected its status after %d bytes: %w",
			len(said), errors.Join(err, parseErr, io.ErrUnexpectedEOF))
	}
	return RootAnswer{Status: status, Output: output}, nil
}

// startAsRoot returns once script printed its ready mark. Until then nothing but the
// password is sent, and that only after sudo asked: so what reads the password is sudo,
// and what reads the rest is the script. missing are marks that mean ErrNoSFTP.
func (s Sessions) startAsRoot(
	ctx context.Context, id session.ID, password vault.Secret, script func(ready rootMark) string, missing ...rootMark,
) (io.ReadWriteCloser, error) {
	tunnel, err := s.registry.Tunnel(id)
	if err != nil {
		return nil, err
	}
	ready, prompt := newRootMark(), newRootMark()
	command := sudoCommand(script(ready), prompt, password != "")
	stream, err := openStream(ctx, func() (io.ReadWriteCloser, error) { return tunnel.OpenCommand(ctx, command) })
	if err != nil {
		return nil, fmt.Errorf("start sudo in session %q: %w", id, err)
	}
	talk := sudoTalk{stream: newCuttableStream(stream), ready: ready, prompt: prompt, missing: missing}
	if err := talk.becomeWithin(ctx, password); err != nil {
		_ = talk.stream.Close()
		return nil, s.explainSudo(id, err)
	}
	return talk.stream, nil
}

// becomeWithin gives sudo no longer than ctx lasts.
func (s sudoTalk) becomeWithin(ctx context.Context, password vault.Secret) error {
	hurry := context.AfterFunc(ctx, func() { _ = s.stream.Close() })
	err := s.become(password)
	if !hurry() {
		return context.Cause(ctx)
	}
	return err
}

// explainSudo tells a connection that ended under sudo from what sudo said.
func (s Sessions) explainSudo(id session.ID, failure error) error {
	if _, err := s.registry.Tunnel(id); err != nil {
		return err
	}
	return failure
}

// sudoCommand runs script as root. -k has sudo neither use nor keep a ticket, so no
// command of an agent gets to be root thanks to this one.
func sudoCommand(script string, prompt rootMark, hasPassword bool) string {
	asking := "-n"
	if hasPassword {
		asking = "-S -p " + prompt.text()
	}
	// The login shell can be one that knows no 2>&1, such as csh. LC_ALL is for the
	// messages that sudoTalk reads.
	return "sh -c " + quoted("LC_ALL=C sudo -k "+asking+" sh -c "+quoted(script)+" 2>&1")
}

func quoted(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

// rootMark is a word that nobody else can print: it is new each time. It is in two halves
// because sudo repeats the command in some refusals, and that must not pass for the mark.
type rootMark struct{ start, end string }

func newRootMark() rootMark { return rootMark{start: "pegasus" + rand.Text(), end: rand.Text()} }

func (m rootMark) text() string { return m.start + m.end }

// print is the shell command that prints the mark.
func (m rootMark) print() string { return "printf %s%s " + m.start + " " + m.end }
