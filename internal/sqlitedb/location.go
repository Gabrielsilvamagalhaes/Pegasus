package sqlitedb

import (
	"os"
	"path/filepath"
)

// DefaultPath returns where the database lives: pegasus/pegasus.db in the XDG
// data directory, which is ~/.local/share when XDG_DATA_HOME is unset or
// relative. It returns "" when the user has no home directory, which Handle
// then reports.
//
//	database := sqlitedb.New(sqlitedb.DefaultPath())
func DefaultPath() string {
	base := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "pegasus", "pegasus.db")
}
