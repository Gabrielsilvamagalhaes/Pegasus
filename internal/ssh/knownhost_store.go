package ssh

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const (
	selectKnownKey = `SELECT public_key FROM known_host_keys WHERE address = ? AND port = ?`
	insertKnownKey = `INSERT INTO known_host_keys (address, port, public_key) VALUES (?, ?, ?)
		ON CONFLICT (address, port) DO NOTHING`
	deleteKnownKey = `DELETE FROM known_host_keys WHERE address = ? AND port = ?`
)

// Migrations returns the schema of the table this package owns, for
// sqlitedb.New.
//
//	database := sqlitedb.New(path, ssh.Migrations())
func Migrations() fs.FS { return migrationFiles }

// KnownHostDatabase gives access to the migrated database.
// *sqlitedb.Database implements it.
//
//	var database ssh.KnownHostDatabase = sqlitedb.New(path, ssh.Migrations())
type KnownHostDatabase interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// KnownHostStore stores the confirmed host key of each endpoint in SQLite.
//
//	known := ssh.NewKnownHostStore(database)
type KnownHostStore struct {
	database KnownHostDatabase
}

// NewKnownHostStore returns the store over database.
//
//	known := ssh.NewKnownHostStore(sqlitedb.New(path, ssh.Migrations()))
func NewKnownHostStore(database KnownHostDatabase) *KnownHostStore {
	return &KnownHostStore{database: database}
}

// Find returns the key stored for endpoint. It fails with ErrUnknownHostKey
// when there is none and with ErrHostKeyUnreadable when the entry is corrupt.
//
//	key, err := known.Find(ctx, endpoint)
func (s *KnownHostStore) Find(ctx context.Context, endpoint Endpoint) (HostKey, error) {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return HostKey{}, knownHostFailure("read", endpoint, err)
	}
	var marshaled []byte
	err = handle.QueryRowContext(ctx, selectKnownKey, canonicalAddress(endpoint), endpoint.Port).Scan(&marshaled)
	if errors.Is(err, sql.ErrNoRows) {
		return HostKey{}, fmt.Errorf("%w for %s", ErrUnknownHostKey, endpoint)
	}
	if err != nil {
		return HostKey{}, knownHostFailure("read", endpoint, err)
	}
	key, err := gossh.ParsePublicKey(marshaled)
	if err != nil {
		return HostKey{}, unreadableHostKey(endpoint, err)
	}
	return newHostKey(key), nil
}

// AddIfUnknown stores key for endpoint. A key that is already there stays:
// replacing one takes a Forget, which only the user asks for.
//
//	err := known.AddIfUnknown(ctx, endpoint, key)
func (s *KnownHostStore) AddIfUnknown(ctx context.Context, endpoint Endpoint, key HostKey) error {
	return s.change(ctx, "store", endpoint, func(handle *sql.DB) (sql.Result, error) {
		return handle.ExecContext(ctx, insertKnownKey, canonicalAddress(endpoint), endpoint.Port, key.Marshaled)
	})
}

// Forget removes the key stored for endpoint, so the next connection asks the
// user again. Forgetting an unknown endpoint is not an error.
//
//	err := known.Forget(ctx, endpoint)
func (s *KnownHostStore) Forget(ctx context.Context, endpoint Endpoint) error {
	return s.change(ctx, "forget", endpoint, func(handle *sql.DB) (sql.Result, error) {
		return handle.ExecContext(ctx, deleteKnownKey, canonicalAddress(endpoint), endpoint.Port)
	})
}

func (s *KnownHostStore) change(
	ctx context.Context, action string, endpoint Endpoint, execute func(*sql.DB) (sql.Result, error),
) error {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return knownHostFailure(action, endpoint, err)
	}
	if _, err := execute(handle); err != nil {
		return knownHostFailure(action, endpoint, err)
	}
	return nil
}

// canonicalAddress makes the spellings of one address share a key: host names
// compare without case and may end in the dot of the DNS root, and an IP
// address has several IPv6 forms, one of them for IPv4.
func canonicalAddress(endpoint Endpoint) string {
	if ip, err := netip.ParseAddr(endpoint.Address); err == nil {
		return ip.Unmap().String()
	}
	return strings.ToLower(strings.TrimSuffix(endpoint.Address, "."))
}

func unreadableHostKey(endpoint Endpoint, err error) error {
	return &HostKeyFailure{
		code:   "hostkey.unreadable",
		params: map[string]string{"endpoint": endpoint.String()},
		cause:  fmt.Errorf("%w: %s: expected a key in SSH wire format: %w", ErrHostKeyUnreadable, endpoint, err),
	}
}

func knownHostFailure(action string, endpoint Endpoint, err error) error {
	return &HostKeyFailure{
		code:  "hostkey.storage",
		cause: fmt.Errorf("%w: %s the key of %s: %w", ErrHostKeyStorage, action, endpoint, err),
	}
}
