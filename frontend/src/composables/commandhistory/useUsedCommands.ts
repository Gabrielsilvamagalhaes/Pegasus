import { readCallFailure } from '../../services/callFailure'
import type { CommandHistoryService } from '../../services/commandhistory/commandHistoryService'
import type { UsedCommands } from '../../services/terminal/suggestions/drawSuggestion'
import { useCommandHistoryStore } from '../../stores/commandhistory/useCommandHistoryStore'
import type { HostId } from '../../types/hosts/host'

/** A terminal without suggestions works as well, so this only goes to the log. */
function logHistoryFailure(error: unknown): void {
  const { code } = readCallFailure(error)
  console.info(JSON.stringify({ event: 'command_history_failed', code }))
}

/**
 * The commands that a terminal of a saved host suggests and adds to. A server that is not
 * saved has none, as there is nothing to keep them by.
 *
 * @example const commands = useUsedCommands(service, tab.hostId)
 */
export function useUsedCommands(
  service: CommandHistoryService | null,
  hostId: HostId,
): UsedCommands | undefined {
  const store = useCommandHistoryStore()
  if (!service || !hostId) return undefined
  store.load(service, hostId).catch(logHistoryFailure)
  return {
    bestFirst: () => {
      const { added, ran } = store.commandsOf(hostId)
      return [...added, ...ran]
    },
    onRun: (command) => {
      store.remember(service, hostId, command).catch(logHistoryFailure)
    },
  }
}
