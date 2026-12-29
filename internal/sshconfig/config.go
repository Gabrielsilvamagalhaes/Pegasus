// Package sshconfig reads the hosts of an OpenSSH client configuration, such as
// ~/.ssh/config. It honours HostName, User, Port and IdentityFile, follows
// Include, and reports the proxy of a host, which Pegasus cannot use. It never
// opens a key file.
package sshconfig

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	// maxIncludeDepth is the limit of OpenSSH.
	maxIncludeDepth = 16
	// maxFiles stops files that include each other in ever more ways.
	maxFiles = 256
	// maxFileSize is far above any configuration.
	maxFileSize = 4 << 20
)

// ErrNoConfig means that the user has no such file.
//
//	if errors.Is(err, sshconfig.ErrNoConfig) { /* nothing to import */ }
var ErrNoConfig = errors.New("no SSH config file")

// Files is the part of the file system a configuration is read from. DiskFiles
// implements it.
//
//	var files sshconfig.Files = sshconfig.DiskFiles{}
type Files interface {
	ReadFile(path string) ([]byte, error)
	// Glob returns the files that match a pattern, in the order of their names.
	Glob(pattern string) ([]string, error)
}

// DiskFiles reads the files of this computer.
//
//	config := sshconfig.New(path, sshconfig.DiskFiles{}, account)
type DiskFiles struct{}

// ReadFile returns the content of a regular file of at most 4 MiB. A pipe or a
// device would block or never end.
//
//	content, err := sshconfig.DiskFiles{}.ReadFile("/home/ana/.ssh/config")
func (DiskFiles) ReadFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFileSize {
		return nil, fmt.Errorf("read %q: expected a regular file of at most 4 MiB", path)
	}
	return os.ReadFile(path)
}

// Glob implements Files.
//
//	paths, err := sshconfig.DiskFiles{}.Glob("/home/ana/.ssh/config.d/*")
func (DiskFiles) Glob(pattern string) ([]string, error) { return filepath.Glob(pattern) }

// Config is the client configuration of one user.
//
//	config := sshconfig.New("/home/ana/.ssh/config", sshconfig.DiskFiles{}, account)
type Config struct {
	path    string
	files   Files
	account Account
}

// New returns the configuration in the file at path, which is read by Entries.
//
//	entries, err := sshconfig.New(path, sshconfig.DiskFiles{}, account).Entries(ctx)
func New(path string, files Files, account Account) *Config {
	return &Config{path: path, files: files, account: account}
}

// Path returns where the configuration is.
//
//	config.Path() // "/home/ana/.ssh/config"
func (c *Config) Path() string { return c.path }

// Entries reads the file and returns its hosts, in the order they are first
// named. It fails with ErrNoConfig when there is no file.
//
//	entries, err := config.Entries(ctx)
func (c *Config) Entries(ctx context.Context) ([]Entry, error) {
	reading := &reading{config: c}
	err := reading.read(ctx, c.path, nil, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %q", ErrNoConfig, c.path)
	}
	if err != nil {
		return nil, fmt.Errorf("read the SSH config: %w", err)
	}
	entries := []Entry{}
	for _, alias := range reading.aliases {
		entries = append(entries, c.account.entryOf(alias, reading.directives))
	}
	return entries, nil
}

// directive is one line that says something about the hosts in its scope.
type directive struct {
	scope   scope
	keyword string
	value   string
}

// reading collects the lines of a configuration and of what it includes.
type reading struct {
	config     *Config
	files      int
	aliases    []string
	directives []directive
}

func (r *reading) read(ctx context.Context, path string, inherited scope, depth int) error {
	content, err := r.open(ctx, path)
	if err != nil {
		return err
	}
	current := inherited
	for line := range strings.Lines(string(content)) {
		keyword, arguments := splitLine(line)
		if len(arguments) == 0 {
			continue
		}
		if keyword == "include" {
			err = errors.Join(err, r.include(ctx, arguments, current, depth+1))
			continue
		}
		current = r.take(keyword, arguments, inherited, current)
	}
	return err
}

func (r *reading) open(ctx context.Context, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.files++
	return r.config.files.ReadFile(path)
}

// take notes what a line says and returns the scope of the next one.
func (r *reading) take(keyword string, arguments []string, inherited, current scope) scope {
	switch keyword {
	case "host":
		return r.startHost(inherited, arguments)
	case "match":
		return matchScope(inherited, arguments)
	default:
		r.directives = append(r.directives, directive{current, keyword, arguments[0]})
		return current
	}
}

func (r *reading) startHost(inherited scope, patterns condition) scope {
	for _, alias := range patterns.aliases() {
		if !slices.Contains(r.aliases, alias) && inherited.appliesTo(alias) {
			r.aliases = append(r.aliases, alias)
		}
	}
	return inherited.under(patterns)
}

// matchScope knows "Match all" alone. Other criteria depend on the connection or
// run a program, so what stands below them is left out.
func matchScope(inherited scope, criteria []string) scope {
	if len(criteria) == 1 && strings.EqualFold(criteria[0], "all") {
		return inherited
	}
	return inherited.under(nil)
}

// include reads the files the patterns name. One that cannot be read is skipped,
// so that it does not hide the hosts of the others; only the end of ctx stops.
func (r *reading) include(ctx context.Context, patterns []string, current scope, depth int) error {
	for _, pattern := range patterns {
		paths, err := r.config.files.Glob(r.includePath(pattern))
		if err != nil {
			slog.Warn("ssh_config_include_invalid", "pattern", pattern, "error", err.Error())
		}
		for _, path := range paths {
			if depth > maxIncludeDepth || r.files >= maxFiles {
				slog.Warn("ssh_config_include_limit", "path", path)
				return nil
			}
			if err := r.read(ctx, path, current, depth); err != nil {
				slog.Warn("ssh_config_include_unreadable", "path", path, "error", err.Error())
			}
		}
	}
	return ctx.Err()
}

// includePath completes a relative path with the folder of the configuration.
func (r *reading) includePath(pattern string) string {
	pattern = r.config.account.expandHome(pattern)
	if filepath.IsAbs(pattern) {
		return pattern
	}
	return filepath.Join(filepath.Dir(r.config.path), pattern)
}
