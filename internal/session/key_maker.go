package session

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// openSSHFileNames are files of ~/.ssh that OpenSSH reads as something else.
var openSSHFileNames = []string{"authorized_keys", "config", "environment", "known_hosts", "rc"}

// KeyWish is the key that the user wants made.
//
//	wish := session.KeyWish{Name: "id_ed25519_web", Kind: ssh.ED25519Key, Comment: "ana@laptop"}
type KeyWish struct {
	// Name is the one of the private key file, in ~/.ssh.
	Name    string      `json:"name"`
	Kind    ssh.KeyKind `json:"kind"`
	Comment string      `json:"comment"`
	// Passphrase is empty for a file without protection.
	Passphrase vault.Secret `json:"passphrase"`
	// KeepPassphrase puts it in the keyring once a host is saved with the key.
	KeepPassphrase bool `json:"keepPassphrase"`
}

func (w KeyWish) validate() error {
	isFileName := w.Name != "" && !strings.HasPrefix(w.Name, ".") && !strings.HasPrefix(w.Name, "-") &&
		!strings.ContainsFunc(w.Name, func(r rune) bool { return r == '/' || r == '\\' || !unicode.IsPrint(r) })
	if !isFileName || strings.HasSuffix(w.Name, publicKeySuffix) || slices.Contains(openSSHFileNames, w.Name) {
		return &NewKeyError{"keyauth.name_invalid", w.Name, errors.New("expected the name of a new file in ~/.ssh")}
	}
	// The comment ends up in a command on the server, between single quotes.
	if strings.ContainsFunc(w.Comment, func(r rune) bool { return strings.ContainsRune(`'"\!`, r) || !unicode.IsPrint(r) }) {
		return &NewKeyError{"keyauth.comment_invalid", w.Comment, errors.New("expected no quote, backslash or exclamation mark")}
	}
	return nil
}

// NewKeyError is a key that could not be made. It holds no secret.
//
//	var failure *session.NewKeyError
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type NewKeyError struct {
	code  string
	value string
	cause error
}

// Error names the received value and the problem.
//
//	message := failure.Error()
func (e *NewKeyError) Error() string { return fmt.Sprintf("new key %q: %v", e.value, e.cause) }

// Unwrap returns the underlying problem.
//
//	errors.Is(failure, fs.ErrExist)
func (e *NewKeyError) Unwrap() error { return e.cause }

// FailureCode returns "keyauth.<code>".
//
//	failure.FailureCode() // "keyauth.file_taken"
func (e *NewKeyError) FailureCode() string { return e.code }

// FailureParams returns the received value for the translation.
//
//	failure.FailureParams() // {"value": "id_ed25519"}
func (e *NewKeyError) FailureParams() map[string]string { return map[string]string{"value": e.value} }

// MadeKey is a new key as the interface shows it. It holds nothing secret.
//
//	MadeKey{Path: "~/.ssh/id_ed25519_web", PublicLine: public}
type MadeKey struct {
	ssh.PublicLine
	Path string `json:"path"`
}

// KeyMaker makes keys in ~/.ssh. Until Pegasus ends it remembers the passphrase of
// each, so that nobody types it again to put the key on a server or to save the host.
//
//	made, err := session.NewKeyMaker(folder, secrets).Make(wish)
type KeyMaker struct {
	folder  KeyFolder
	secrets HostSecrets

	mu   sync.Mutex
	made map[string]rememberedKey
}

type rememberedKey struct {
	line       string
	passphrase vault.Secret
	keep       bool
}

// NewKeyMaker returns the KeyMaker that writes to folder, which is ~/.ssh.
//
//	maker := session.NewKeyMaker(session.NewDiskKeyFolder(openSSHFolder()), secrets)
func NewKeyMaker(folder KeyFolder, secrets HostSecrets) *KeyMaker {
	return &KeyMaker{folder: folder, secrets: secrets, made: map[string]rememberedKey{}}
}

// Make makes a key pair and writes both halves. It fails with a *NewKeyError.
//
//	made, err := maker.Make(wish) // made.Path is "~/.ssh/id_ed25519_web"
func (k *KeyMaker) Make(wish KeyWish) (MadeKey, error) {
	wish.Name, wish.Comment = strings.TrimSpace(wish.Name), strings.TrimSpace(wish.Comment)
	if err := wish.validate(); err != nil {
		return MadeKey{}, err
	}
	key, err := ssh.GenerateKey(wish.Kind, wish.Comment, []byte(wish.Passphrase))
	if err != nil {
		return MadeKey{}, &NewKeyError{"keyauth.not_made", wish.Name, err}
	}
	if err := k.folder.WriteNew(wish.Name, key.File, []byte(key.Public.Line+"\n")); err != nil {
		return MadeKey{}, unwrittenKey(wish.Name, err)
	}
	path := "~/.ssh/" + wish.Name
	k.mu.Lock()
	defer k.mu.Unlock()
	k.made[path] = rememberedKey{line: key.Public.Line, passphrase: wish.Passphrase, keep: wish.KeepPassphrase}
	slog.Info("key_made", "path", path, "algorithm", key.Public.Algorithm)
	return MadeKey{PublicLine: key.Public, Path: path}, nil
}

func unwrittenKey(name string, err error) error {
	if errors.Is(err, fs.ErrExist) {
		return &NewKeyError{"keyauth.file_taken", name, err}
	}
	return &NewKeyError{"keyauth.not_made", name, err}
}

// HostSaved puts the passphrase of a new key in the keyring, if the user asked to,
// now that a host logs in with it. Other keys are none of its business.
//
//	err := maker.HostSaved(ctx, saved.ID, authentication)
func (k *KeyMaker) HostSaved(ctx context.Context, id host.ID, login host.Authentication) error {
	key, isNew := k.remembered(login.KeyPath)
	if !isNew || !key.keep || key.passphrase == "" {
		return nil
	}
	if err := k.secrets.Save(ctx, id, host.PassphraseSecret, key.passphrase); err != nil {
		return fmt.Errorf("save the passphrase of %q: %w", login.KeyPath, err)
	}
	slog.Info("credential_saved", "host_id", id, "kind", host.PassphraseSecret)
	return nil
}

func (k *KeyMaker) remembered(path string) (rememberedKey, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	key, isNew := k.made[strings.TrimSpace(path)]
	return key, isNew
}
