package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// rootFiles is the part of files.Root this service uses.
type rootFiles interface {
	List(ctx context.Context, id session.ID, password vault.Secret, target string) (files.Listing, error)
	Open(ctx context.Context, id session.ID, password vault.Secret, target string) (files.OpenedFile, error)
	Save(
		ctx context.Context, id session.ID, password vault.Secret, target, text string, expected files.Version,
	) (files.Version, error)
	SaveNew(ctx context.Context, id session.ID, password vault.Secret, target, text string) (files.Version, error)
}

// sessionEntries finds the host and the login of a live session. sessionServers
// implements it.
type sessionEntries interface {
	entry(id session.ID) (session.Entry, error)
}

// rootAccess is what the calls that end in AsRoot need. Only a click of the user makes
// one: no agent reaches it, and no command of an agent gets to be root because of it.
type rootAccess struct {
	files     rootFiles
	sessions  sessionEntries
	passwords session.SudoPasswords
}

// withRoot gives the service the calls that end in AsRoot. Until then they must not be
// called.
func (f *FilesService) withRoot(access rootAccess) *FilesService {
	f.root = access
	return f
}

// do runs work with the password that the user typed. Without one it takes the saved
// password of the host, and without that either it finds out whether sudo asks.
func (r rootAccess) do(ctx context.Context, id session.ID, typed vault.Secret, work func(password vault.Secret) error) error {
	if typed != "" {
		if err := checkSudoPassword(typed); err != nil {
			return err
		}
		return work(typed)
	}
	saved, owner := r.savedPassword(ctx, id)
	err := work(saved)
	if saved != "" && errors.Is(err, sftpchannel.ErrSudoRefused) {
		r.passwords.NoteRefused(owner)
	}
	return err
}

// savedPassword returns nothing when the host has none or when it cannot be read: the
// user is asked then, as for a host without one.
func (r rootAccess) savedPassword(ctx context.Context, id session.ID) (vault.Secret, host.ID) {
	entry, err := r.sessions.entry(id)
	if err != nil || entry.HostID == "" {
		return "", ""
	}
	password, err := r.passwords.SudoPassword(ctx, entry.HostID, loginOf(entry))
	if err != nil {
		return "", entry.HostID
	}
	return password, entry.HostID
}

// asRoot runs one call on the files as root and gives its error a code. The log has no
// path: that is between the user and the server.
func asRoot[T any](
	ctx context.Context, access rootAccess, id session.ID, typed vault.Secret, call string,
	work func(password vault.Secret) (T, error),
) (T, error) {
	var result T
	err := access.do(ctx, id, typed, func(password vault.Secret) (err error) {
		result, err = work(password)
		return err
	})
	slog.Info("files_used_sudo", "session_id", id, "call", call, "ok", err == nil)
	return coded(result, err)
}

// ListFolderAsRoot reads a folder by sudo. password is what the user typed, or empty to
// use the saved one, or none where sudo asks for none. It fails with
// "files.sudo_password_needed" when the user has to type it, and with
// "files.sudo_refused" when it was wrong. No password is ever returned or logged.
//
//	listing, err := service.ListFolderAsRoot(ctx, id, "/etc/ssl/private", "")
func (f *FilesService) ListFolderAsRoot(
	ctx context.Context, id session.ID, path string, password vault.Secret,
) (files.Listing, error) {
	return asRoot(ctx, f.root, id, password, "list", func(password vault.Secret) (files.Listing, error) {
		return f.root.files.List(ctx, id, password, path)
	})
}

// OpenFileAsRoot reads a text file by sudo. For password see ListFolderAsRoot.
//
//	opened, err := service.OpenFileAsRoot(ctx, id, "/etc/sudoers", typed)
func (f *FilesService) OpenFileAsRoot(
	ctx context.Context, id session.ID, path string, password vault.Secret,
) (files.OpenedFile, error) {
	return asRoot(ctx, f.root, id, password, "open", func(password vault.Secret) (files.OpenedFile, error) {
		return f.root.files.Open(ctx, id, password, path)
	})
}

// SaveFileAsRoot replaces the text of a file by sudo, if it still is the version
// expected. Owner and permissions stay. For password see ListFolderAsRoot.
//
//	version, err := service.SaveFileAsRoot(ctx, id, path, text, opened.Version, typed)
func (f *FilesService) SaveFileAsRoot(
	ctx context.Context, id session.ID, path, text string, expected files.Version, password vault.Secret,
) (files.Version, error) {
	return asRoot(ctx, f.root, id, password, "save", func(password vault.Secret) (files.Version, error) {
		return f.root.files.Save(ctx, id, password, path, text, expected)
	})
}

// SaveNewFileAsRoot writes text to a file that does not exist yet by sudo, which makes it
// one of root. For password see ListFolderAsRoot.
//
//	version, err := service.SaveNewFileAsRoot(ctx, id, "/etc/nginx/conf.d/gzip.conf", text, typed)
func (f *FilesService) SaveNewFileAsRoot(
	ctx context.Context, id session.ID, path, text string, password vault.Secret,
) (files.Version, error) {
	return asRoot(ctx, f.root, id, password, "create", func(password vault.Secret) (files.Version, error) {
		return f.root.files.SaveNew(ctx, id, password, path, text)
	})
}

// composeRootAccess builds what the files of root need, with the same saved passwords as the
// commands of agents: one that sudo refused is then tried by neither.
func composeRootAccess(deps dependencies) rootAccess {
	return rootAccess{
		files:    files.NewRoot(sftpchannel.NewSessions(deps.registry)),
		sessions: sessionServers{registry: deps.registry}, passwords: deps.sudo.passwords,
	}
}
