import { type ComputedRef, computed } from 'vue'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'

const isSameServer = (a: SessionTab, b: SessionTab) =>
  a.address === b.address && a.port === b.port && a.user === b.user

/**
 * The live tab whose connection leads to the server in front: the tab in front, or the
 * newest other one of the same server once that one ended, as the shell of a container does
 * on "exit".
 *
 * @example const tab = useDockerTab()
 */
export function useDockerTab(): ComputedRef<SessionTab | null> {
  const store = useTabStore()
  return computed(() => {
    const front = store.activeTab
    if (!front?.endReason) return front
    return store.tabs.findLast((tab) => !tab.endReason && isSameServer(tab, front)) ?? null
  })
}
