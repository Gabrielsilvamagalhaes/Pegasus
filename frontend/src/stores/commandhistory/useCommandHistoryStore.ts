import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { CommandHistoryService } from '../../services/commandhistory/commandHistoryService'
import type { SuggestedCommands } from '../../types/commandhistory/suggestedCommands'
import type { HostId } from '../../types/hosts/host'

/** The commands of each host that the window knows, which its tabs share. */
export interface CommandHistoryState {
  commands: Ref<Record<HostId, SuggestedCommands>>
  /** Empty until they are loaded. */
  commandsOf(id: HostId): SuggestedCommands
  load(service: CommandHistoryService, id: HostId): Promise<void>
  /** Knows the command only once the backend kept it. */
  remember(service: CommandHistoryService, id: HostId, command: string): Promise<void>
}

const noCommands: SuggestedCommands = { added: [], ran: [] }

/**
 * The commands that the user ran on each saved host or added to it. Actions take the
 * service, so nothing here reaches the backend on its own.
 *
 * @example await useCommandHistoryStore().load(service, tab.hostId)
 */
export const useCommandHistoryStore = defineStore('commandHistory', (): CommandHistoryState => {
  const commands = ref<Record<HostId, SuggestedCommands>>({})
  const commandsOf = (id: HostId) => commands.value[id] ?? noCommands
  return {
    commands,
    commandsOf,
    load: async (service, id) => {
      commands.value[id] = await service.list(id)
    },
    remember: async (service, id, command) => {
      if (!(await service.remember(id, command))) return
      const { added, ran } = commandsOf(id)
      if (added.includes(command)) return
      commands.value[id] = { added, ran: [command, ...ran.filter((known) => known !== command)] }
    },
  }
})
