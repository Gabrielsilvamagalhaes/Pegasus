import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { CommandHistoryService } from '../../services/commandhistory/commandHistoryService'
import type { HostId } from '../../types/hosts/host'

/** The commands of each host that the window knows, which its tabs share. */
export interface CommandHistoryState {
  commands: Ref<Record<HostId, readonly string[]>>
  /** The latest first. Empty until they are loaded. */
  commandsOf(id: HostId): readonly string[]
  load(service: CommandHistoryService, id: HostId): Promise<void>
  /** Knows the command only once the backend kept it. */
  remember(service: CommandHistoryService, id: HostId, command: string): Promise<void>
  forget(service: CommandHistoryService, id: HostId): Promise<void>
}

/**
 * The commands that the user ran on each saved host. Actions take the service, so nothing
 * here reaches the backend on its own.
 *
 * @example await useCommandHistoryStore().load(service, tab.hostId)
 */
export const useCommandHistoryStore = defineStore('commandHistory', (): CommandHistoryState => {
  const commands = ref<Record<HostId, readonly string[]>>({})
  const commandsOf = (id: HostId) => commands.value[id] ?? []
  return {
    commands,
    commandsOf,
    load: async (service, id) => {
      commands.value[id] = await service.list(id)
    },
    remember: async (service, id, command) => {
      if (!(await service.remember(id, command))) return
      commands.value[id] = [command, ...commandsOf(id).filter((known) => known !== command)]
    },
    forget: async (service, id) => {
      await service.forget(id)
      commands.value[id] = []
    },
  }
})
