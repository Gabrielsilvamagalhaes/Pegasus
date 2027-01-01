import { type ComputedRef, computed } from 'vue'
import { isOver, useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import { useReconnectStore } from '../../stores/reconnect/useReconnectStore'
import type { SessionTab } from '../../types/tabs/tab'

/**
 * Tells whether an ended tab is getting a new session, by itself or because the user asked.
 *
 * @example const comesBack = useComingBack(() => tabs.activeTab)
 */
export function useComingBack(tab: () => SessionTab | null): ComputedRef<boolean> {
  const byHand = useReconnectStore()
  const losses = useLostTabStore()
  return computed(() => {
    const ended = tab()
    if (!ended?.endReason) return false
    if (byHand.attempts.get(ended.tabId)?.connecting) return true
    const shown = losses.shownOf(ended.tabId)
    return shown !== null && !isOver(shown)
  })
}
