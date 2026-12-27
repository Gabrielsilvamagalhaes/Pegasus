// Package sqlitedb opens the application's SQLite database and applies the
// migrations of the packages that own its tables. It is the only package that
// imports the SQLite driver.
package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	// The pure-Go driver, so the application needs no cgo for its database.
	_ "modernc.org/sqlite"
)

// connectionOptions are applied by the driver to every new connection.
// Immediate transactions make a second writer wait instead of failing.
const connectionOptions = "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"

// Database is the application database. It is opened and migrated on first
// use, so a failure reaches the feature that needed it instead of stopping the
// application. It is safe for concurrent use.
//
//	database := sqlitedb.New(sqlitedb.DefaultPath(), host.Migrations())
type Database struct {
	path    string
	sources []fs.FS

	mutex  sync.Mutex
	handle *sql.DB
}

// New returns the database stored at path. Each source holds the files
// migrations/<4-digit issue>_<name>.sql of one package.
//
//	database := sqlitedb.New(filepath.Join(dir, "pegasus.db"), host.Migrations())
func New(path string, sources ...fs.FS) *Database {
	return &Database{path: path, sources: sources}
}

// Handle returns the migrated database. A failed opening is tried again on the
// next call.
//
//	handle, err := database.Handle(ctx)
func (d *Database) Handle(ctx context.Context) (*sql.DB, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.handle != nil {
		return d.handle, nil
	}
	handle, err := d.open(ctx)
	if err != nil {
		return nil, fmt.Errorf("open database %q: %w", d.path, err)
	}
	d.handle = handle
	return handle, nil
}

// Close closes the database if it was opened.
//
//	defer database.Close()
func (d *Database) Close() error {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.handle == nil {
		return nil
	}
	handle := d.handle
	d.handle = nil
	return handle.Close()
}

func (d *Database) open(ctx context.Context) (*sql.DB, error) {
	migrations, err := collectMigrations(d.sources)
	if err != nil {
		return nil, err
	}
	if err := createPrivateFile(d.path); err != nil {
		return nil, err
	}
	location := url.URL{Scheme: "file", Path: d.path, RawQuery: connectionOptions}
	handle, err := sql.Open("sqlite", location.String())
	if err != nil {
		return nil, err
	}
	if err := migrate(ctx, handle, migrations); err != nil {
		return nil, errors.Join(err, handle.Close())
	}
	return handle, nil
}

// createPrivateFile makes the database readable by its owner only: it lists
// the user's servers.
func createPrivateFile(path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("invalid database path %q: expected an absolute path", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	return file.Close()
}
