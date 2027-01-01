import { type Ref, watch } from 'vue'
import { useWaitingTabStore } from '../../stores/lasttabs/useWaitingTabStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { TabId } from '../../types/tabs/tab'
import { useWaitingState } from './useWaitingState'

/**
 * Connects the waiting tabs that come on screen, and no other. One that failed is tried
 * again only when the user asks. Closing a tab gives up on its connection.
 *
 * @example useShownTabsConnecting(useWaitingTabConnection(terminal, credentials), isReady)
 */
export function useShownTabsConnecting(
  connect: (tabId: TabId) => Promise<void>,
  isReady: Readonly<Ref<boolean>>,
): void {
  const tabs = useTabStore()
  const split = useSplitStore()
  const waiting = useWaitingTabStore()
  const stateOf = useWaitingState()
  watch(
    () => (isReady.value ? [...split.boxes.panes.keys()] : []),
    (shown, before) => {
      for (const tabId of shown) {
        if (!before?.includes(tabId) && stateOf(tabId) === 'idle') void connect(tabId)
      }
    },
    { immediate: true },
  )
  watch(
    () => tabs.tabs,
    (open) => {
      const isOpen = (tabId: TabId) => open.some((tab) => tab.tabId === tabId)
      for (const tabId of waiting.begun()) if (!isOpen(tabId)) waiting.halt(tabId)
    },
  )
}
