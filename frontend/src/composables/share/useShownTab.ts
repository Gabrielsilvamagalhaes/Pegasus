import { watch } from 'vue'
import type { ShareService } from '../../services/share/shareService'
import { useTabStore } from '../../stores/tabs/useTabStore'

/**
 * Tells the backend which tab is on screen, now and at every change: an agent that opens a
 * session on a host gets the tab that the user looks at.
 *
 * @example useShownTab(injectRequired(shareServiceKey))
 */
export function useShownTab(service: ShareService): void {
  const tabs = useTabStore()
  watch(
    () => (tabs.activeTab?.waiting ? null : (tabs.activeTab?.sessionId ?? null)),
    (id) => {
      service.noteShownTab(id).catch((error) => {
        console.info(JSON.stringify({ event: 'shown_tab_unnoted', reason: String(error) }))
      })
    },
    { immediate: true },
  )
}
