import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { CommandHistoryService } from '../../services/commandhistory/commandHistoryService'
import { useCommandHistoryStore } from '../../stores/commandhistory/useCommandHistoryStore'
import type { SuggestedCommands } from '../../types/commandhistory/suggestedCommands'
import type { HostId } from '../../types/hosts/host'

/** The suggestions of a host, to change in its settings. Changes tell whether they worked. */
export interface SuggestedCommandChanges {
  commands: ComputedRef<SuggestedCommands>
  /** Why the last change, or reading them, did not work. */
  failure: ShallowRef<CallFailure | null>
  add(command: string): Promise<boolean>
  /** The result is one that the user added, also when `old` only ran. */
  replace(old: string, command: string): Promise<boolean>
  remove(command: string): Promise<boolean>
  /** Forgets the ones that ran. */
  forget(): Promise<boolean>
}

/**
 * Reads and changes the suggested commands of a saved host. Its open terminals follow.
 *
 * @example const { commands, add } = useSuggestedCommands(service, host.id)
 */
export function useSuggestedCommands(
  service: CommandHistoryService,
  id: HostId,
): SuggestedCommandChanges {
  const store = useCommandHistoryStore()
  const failure = shallowRef<CallFailure | null>(null)
  async function settle(call: () => Promise<void>): Promise<boolean> {
    failure.value = null
    try {
      await call()
      await store.load(service, id)
      return true
    } catch (error) {
      failure.value = readCallFailure(error)
      return false
    }
  }
  void settle(async () => {})
  return {
    commands: computed(() => store.commandsOf(id)),
    failure,
    add: (command) => settle(() => service.add(id, command)),
    replace: (old, command) => settle(() => service.replace(id, old, command)),
    remove: (command) => settle(() => service.remove(id, command)),
    forget: () => settle(() => service.forget(id)),
  }
}
