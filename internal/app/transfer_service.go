package app

import (
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// newTransferGate builds the gate of upload_file, download_file and edit_file (issues #24, #36, #91).
// The frontend calls nothing of it: the user answers through the approvals.
func newTransferGate(deps dependencies, approver mcp.Approver) mcp.Gate {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	rules := transfer.NewPathRules(home, ownDirectories()...)
	return mcp.NewTransferGate(deps.agentSessions, transfer.NewSessionRemotes(deps.registry),
		transfer.NewLocalDisk(rules), approver, mcp.TransferHistory{Changes: deps.agentHistory, Logins: deps.registry}, deps.folderCopies)
}

// ownDirectories are what Pegasus keeps on this computer: the database, the
// socket of the agent bridge, settings and caches.
func ownDirectories() []string {
	kept := []string{filepath.Dir(agentsocket.DefaultPath())}
	if database := sqlitedb.DefaultPath(); database != "" {
		kept = append(kept, filepath.Dir(database))
	}
	for _, base := range []func() (string, error){os.UserConfigDir, os.UserCacheDir} {
		if directory, err := base(); err == nil {
			kept = append(kept, filepath.Join(directory, "pegasus"))
		}
	}
	return kept
}
