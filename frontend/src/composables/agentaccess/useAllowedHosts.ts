import { type ShallowRef, shallowRef, watch } from 'vue'
import type { AgentAccessService } from '../../services/agentaccess/agentAccessService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { HostId } from '../../types/hosts/host'

/**
 * The saved hosts the agent may work on, read again when the hosts change and when the
 * editor closes, which saves the switch after the host.
 *
 * @example const allowed = useAllowedHosts(service); allowed.value.has(host.id)
 */
export function useAllowedHosts(
  service: AgentAccessService,
): Readonly<ShallowRef<ReadonlySet<HostId>>> {
  const store = useHostStore()
  const allowed = shallowRef<ReadonlySet<HostId>>(new Set())
  let lastAsked = 0

  /** Answers can overtake each other: only those to the last question count. */
  async function ask(ids: readonly HostId[]): Promise<void> {
    lastAsked += 1
    const asked = lastAsked
    try {
      const answers = await Promise.all(ids.map((id) => service.isAllowed(id)))
      if (asked === lastAsked) allowed.value = new Set(ids.filter((_, index) => answers[index]))
    } catch (error) {
      console.info(JSON.stringify({ event: 'allowed_hosts_unread', reason: String(error) }))
    }
  }

  watch(
    () => [store.hosts, store.editing],
    () => void ask(store.hosts.map((host) => host.id)),
    { immediate: true },
  )
  return allowed
}
