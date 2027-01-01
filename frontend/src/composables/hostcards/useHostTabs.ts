import { type ComputedRef, computed } from 'vue'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { HostId } from '../../types/hosts/host'
import type { SessionTab } from '../../types/tabs/tab'

/** The open terminals of a host, and the way to them. */
export interface HostTabs {
  tabs: ComputedRef<SessionTab[]>
  /** Shows the one opened last, if there is one. */
  showLast(): void
}

/** One of the agent is not theirs, and the shell of a container is not the host's. */
function isOwnTerminal({ endReason, opener, program }: SessionTab): boolean {
  return endReason === null && opener === 'user' && !program
}

/**
 * Finds the terminals that the user has open on a host.
 *
 * @example const { tabs, showLast } = useHostTabs(() => props.host.id)
 */
export function useHostTabs(hostId: () => HostId): HostTabs {
  const store = useTabStore()
  const tabs = computed(() =>
    store.tabs.filter((tab) => tab.hostId === hostId() && isOwnTerminal(tab)),
  )
  return {
    tabs,
    showLast: () => {
      const last = tabs.value.at(-1)
      if (last) store.activate(last.tabId)
    },
  }
}
