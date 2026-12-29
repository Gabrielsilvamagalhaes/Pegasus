import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { CommandHistoryService } from '../../services/commandhistory/commandHistoryService'
import { useCommandHistoryStore } from '../../stores/commandhistory/useCommandHistoryStore'
import type { HostId } from '../../types/hosts/host'

/** What the settings of a host tell about its commands. */
export interface KeptCommands {
  count: ComputedRef<number>
  /** Why they could not be read or forgotten. */
  failure: ShallowRef<CallFailure | null>
  /** Open terminals of the host stop suggesting them too. */
  forget(): Promise<void>
}

/**
 * Counts the commands kept of a saved host, and forgets them.
 *
 * @example const { count, forget } = useKeptCommands(service, host.id)
 */
export function useKeptCommands(service: CommandHistoryService, id: HostId): KeptCommands {
  const store = useCommandHistoryStore()
  const failure = shallowRef<CallFailure | null>(null)
  async function settle(call: () => Promise<void>): Promise<void> {
    failure.value = null
    try {
      await call()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  void settle(() => store.load(service, id))
  return {
    count: computed(() => store.commandsOf(id).length),
    failure,
    forget: () => settle(() => store.forget(service, id)),
  }
}
