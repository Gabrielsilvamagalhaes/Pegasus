package app

import (
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// composeAgentChanges builds the history that the transfer gate writes and the service
// that lets the user undo it (issue #91). It needs the registry and the hosts.
func composeAgentChanges(deps *dependencies, database agentchange.Database, secrets vault.SecretStore, emit func(string, ...any) bool) {
	browser := files.NewBrowser(sftpchannel.NewSessions(deps.registry))
	deps.agentHistory = agentchange.NewHistory(database, secrets, browser)
	news := newPacedNews(agentChangesPace, func() { emit(agentChangesChanged) })
	deps.agentHistory.OnChanged(news.note)
	deps.agentChanges = NewAgentChangesService(deps.agentHistory, deps.registry, deps.hosts)
	deps.agentChanges.atEnd = func() {
		news.close()
		browser.Close()
	}
	deps.folderCopies = newAnnouncedFolderCopies(emit)
}
