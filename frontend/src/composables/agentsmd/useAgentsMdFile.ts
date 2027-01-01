import { type ShallowRef, shallowRef, watch } from 'vue'
import type { AgentsMdService } from '../../services/agentsmd/agentsMdService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { useAgentsMdStore } from '../../stores/agentsmd/useAgentsMdStore'
import type { AgentsMdFile } from '../../types/agentsmd/agentsMdFile'
import type { HostId } from '../../types/hosts/host'

export interface ShownAgentsMd {
  /** Null until it was read, and while it cannot be. */
  file: ShallowRef<AgentsMdFile | null>
  /** Why it cannot be read. */
  failure: ShallowRef<CallFailure | null>
  refresh(): Promise<void>
}

/**
 * The AGENTS.md of a host as it is on this computer, to be shown and not edited. It is read
 * again when the editor closes.
 *
 * @example const { file, failure } = useAgentsMdFile(service, () => props.host.id)
 */
export function useAgentsMdFile(service: AgentsMdService, hostId: () => HostId): ShownAgentsMd {
  const store = useAgentsMdStore()
  const file = shallowRef<AgentsMdFile | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  let latest = 0

  async function refresh(): Promise<void> {
    const call = ++latest
    try {
      const found = await service.read(hostId())
      if (call !== latest) return
      file.value = found
      failure.value = null
    } catch (error) {
      if (call !== latest) return
      file.value = null
      failure.value = readCallFailure(error)
    }
  }

  watch(hostId, refresh, { immediate: true })
  watch(
    () => store.opened,
    (opened) => {
      if (!opened) void refresh()
    },
  )
  return { file, failure, refresh }
}
