package session

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// maxKeyFileSize is far above any private key and stops a wrong path from
// filling memory.
const maxKeyFileSize = 1 << 20

var errNotKeyFile = errors.New("not a regular file of at most 1 MiB")

// KeyFiles reads private key files. DiskKeyFiles implements it.
//
//	var files session.KeyFiles = session.NewDiskKeyFiles()
type KeyFiles interface {
	// ReadKey returns the content of the file at path, which may start with ~/.
	ReadKey(path string) ([]byte, error)
}

// DiskKeyFiles reads key files where the user keeps them. It keeps no copy.
//
//	content, err := session.NewDiskKeyFiles().ReadKey("~/.ssh/id_ed25519")
type DiskKeyFiles struct {
	// home is what ~ stands for.
	home string
}

// NewDiskKeyFiles returns the DiskKeyFiles of the current user.
//
//	files := session.NewDiskKeyFiles()
func NewDiskKeyFiles() DiskKeyFiles {
	home, err := os.UserHomeDir()
	if err != nil {
		slog.Warn("home_directory_unknown", "error", err.Error())
	}
	return DiskKeyFiles{home: home}
}

// ReadKey implements KeyFiles. Only regular files are opened: a pipe or a
// device would block or never end.
func (d DiskKeyFiles) ReadKey(path string) ([]byte, error) {
	if rest, ok := strings.CutPrefix(path, "~/"); ok && d.home != "" {
		path = filepath.Join(d.home, rest)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxKeyFileSize {
		return nil, errNotKeyFile
	}
	return readLimited(path)
}

func readLimited(path string) (content []byte, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return io.ReadAll(io.LimitReader(file, maxKeyFileSize))
}

// KeyError is why the private key of a host could not be used. It names the
// path, never the content of the file or the passphrase.
//
//	var failure *session.KeyError
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type KeyError struct {
	code  string
	path  string
	cause error
}

// Error names the path and the problem.
//
//	message := failure.Error() // `private key "/keys/id": file does not exist`
func (e *KeyError) Error() string { return fmt.Sprintf("private key %q: %v", e.path, e.cause) }

// Unwrap returns the underlying problem.
//
//	errors.Is(failure, fs.ErrNotExist)
func (e *KeyError) Unwrap() error { return e.cause }

// FailureCode returns "keyauth.<code>".
//
//	failure.FailureCode() // "keyauth.missing"
func (e *KeyError) FailureCode() string { return e.code }

// FailureParams returns the path for the translation.
//
//	failure.FailureParams() // {"path": "/keys/id"}
func (e *KeyError) FailureParams() map[string]string {
	return map[string]string{"path": e.path}
}

func readFailure(path string, err error) *KeyError {
	code := "keyauth.unreadable"
	if errors.Is(err, fs.ErrNotExist) {
		code = "keyauth.missing"
	}
	return &KeyError{code: code, path: path, cause: err}
}

func parseFailure(path string, err error) *KeyError {
	code := "keyauth.format"
	switch {
	case errors.Is(err, ssh.ErrWrongPassphrase):
		code = "keyauth.passphrase"
	case errors.Is(err, ssh.ErrKeyUnsupported):
		code = "keyauth.unsupported"
	}
	return &KeyError{code: code, path: path, cause: err}
}

// HostAuthentications says how each host authenticates. *host.Repository
// implements it.
//
//	var methods session.HostAuthentications = host.NewRepository(database)
type HostAuthentications interface {
	Authentication(ctx context.Context, id host.ID) (host.Authentication, error)
}

// HostKeys authenticates the hosts set to use a key, in a file or in ssh-agent, and
// leaves the others to its fallback.
//
//	keys := session.NewHostKeys(hosts, session.NewDiskKeyFiles(), held, secrets, prompter, passwords)
type HostKeys struct {
	methods  HostAuthentications
	files    KeyFiles
	held     UserAgent
	secrets  HostSecrets
	prompter CredentialPrompter
	fallback HostSources
}

// NewHostKeys returns the HostSources that wraps fallback.
//
//	sessions := session.NewHostSessions(hosts, registry, session.NewHostKeys(hosts, files, held, secrets, prompter, passwords))
func NewHostKeys(
	methods HostAuthentications, files KeyFiles, held UserAgent,
	secrets HostSecrets, prompter CredentialPrompter, fallback HostSources,
) *HostKeys {
	return &HostKeys{
		methods: methods, files: files, held: held, secrets: secrets, prompter: prompter, fallback: fallback,
	}
}

// SourceOf implements HostSources.
//
//	source := keys.SourceOf(saved, session.OpenerUser)
func (k *HostKeys) SourceOf(saved host.Host, opener Opener) HostSource {
	question := CredentialQuestion{
		HostID: saved.ID, Label: saved.Name, Address: saved.Address, Port: saved.Port, User: saved.User,
		Kind: host.PassphraseSecret, Opener: opener,
	}
	return &hostKey{HostKeys: k, question: question, fallback: k.fallback.SourceOf(saved, opener)}
}

// hostKey is the source of one connection. The method is read on the first
// attempt, because SourceOf cannot block.
type hostKey struct {
	*HostKeys
	question CredentialQuestion
	fallback HostSource
	// authentication is zero until the first attempt.
	authentication host.Authentication
	// offered is what ssh-agent had for the server.
	offered ssh.HeldKeys
}

// Credential implements CredentialSource. The key is opened before the server
// is dialed, so a wrong passphrase costs no attempt there.
func (h *hostKey) Credential(ctx context.Context, request CredentialRequest) (ssh.Credential, error) {
	if h.authentication.Method == "" {
		read, err := h.methods.Authentication(ctx, h.question.HostID)
		if err != nil {
			return nil, err
		}
		h.authentication = read
	}
	switch h.authentication.Method {
	case host.KeyAuth:
		return h.fileKey(ctx, request)
	case host.UserAgentAuth:
		return h.heldKeys(ctx, request)
	default:
		return h.fallback.Credential(ctx, request)
	}
}

func (h *hostKey) heldKeys(ctx context.Context, request CredentialRequest) (ssh.Credential, error) {
	if request.Rejection != nil {
		return nil, heldKeysRefused(h.authentication, h.offered, request.Rejection)
	}
	offered, err := heldKeysOf(ctx, h.held, h.authentication)
	if err != nil {
		return nil, err
	}
	h.offered = offered
	return offered, nil
}

func (h *hostKey) fileKey(ctx context.Context, request CredentialRequest) (ssh.Credential, error) {
	if request.Rejection != nil {
		return nil, &KeyError{code: "keyauth.rejected", path: h.authentication.KeyPath, cause: request.Rejection}
	}
	h.question.Attempt = request.Attempt
	return h.open(ctx)
}

// Accepted implements HostSource. A passphrase is saved as soon as it opens the
// key, so only the fallback has something left to do.
func (h *hostKey) Accepted(ctx context.Context) {
	if h.authentication.Method == host.PasswordAuth {
		h.fallback.Accepted(ctx)
	}
}

// open reads the file anew on every connection.
func (h *hostKey) open(ctx context.Context) (ssh.Credential, error) {
	path := h.authentication.KeyPath
	content, err := h.files.ReadKey(path)
	if err != nil {
		return nil, readFailure(path, err)
	}
	key, err := ssh.ParsePrivateKey(content, nil)
	if errors.Is(err, ssh.ErrPassphraseRequired) {
		return h.unlock(ctx, content)
	}
	if err != nil {
		return nil, parseFailure(path, err)
	}
	return key, nil
}

// unlock tries the saved passphrase and asks the user once when it is missing
// or no longer opens the key.
func (h *hostKey) unlock(ctx context.Context, content []byte) (ssh.Credential, error) {
	saved, err := h.secrets.Read(ctx, h.question.HostID, h.question.Kind)
	if err != nil {
		h.noteUnread(err)
		return h.ask(ctx, content)
	}
	key, err := ssh.ParsePrivateKey(content, []byte(saved))
	if errors.Is(err, ssh.ErrWrongPassphrase) {
		h.question.Reason, h.question.Saved = ReasonRejected, true
		return h.ask(ctx, content)
	}
	if err != nil {
		return nil, parseFailure(h.authentication.KeyPath, err)
	}
	return key, nil
}

func (h *hostKey) noteUnread(err error) {
	if errors.Is(err, vault.ErrNotFound) {
		h.question.Reason = ReasonMissing
		return
	}
	h.question.Reason, h.question.Saved = ReasonUnreadable, true
	slog.Warn("saved_credential_unreadable", "host_id", h.question.HostID, "error", err.Error())
}

func (h *hostKey) ask(ctx context.Context, content []byte) (ssh.Credential, error) {
	answer, err := h.prompter.AskCredential(ctx, h.question)
	if err != nil {
		return nil, err
	}
	key, err := ssh.ParsePrivateKey(content, []byte(answer.Secret))
	// An empty answer is a wrong passphrase, not a missing one.
	if errors.Is(err, ssh.ErrPassphraseRequired) {
		err = ssh.ErrWrongPassphrase
	}
	if err != nil {
		return nil, parseFailure(h.authentication.KeyPath, err)
	}
	if answer.Save {
		h.save(ctx, answer.Secret)
	}
	return key, nil
}

// save keeps a passphrase that opened the key. A failure does not stop the
// connection.
func (h *hostKey) save(ctx context.Context, passphrase vault.Secret) {
	if err := h.secrets.Save(ctx, h.question.HostID, h.question.Kind, passphrase); err != nil {
		slog.Warn("credential_not_saved", "host_id", h.question.HostID, "error", err.Error())
		h.prompter.CredentialNotSaved(h.question, err)
		return
	}
	slog.Info("credential_saved", "host_id", h.question.HostID, "kind", h.question.Kind)
}
