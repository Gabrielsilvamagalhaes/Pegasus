import type { TerminalService } from '../../services/terminal/terminalService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useTabClosingStore } from '../../stores/files/useTabClosingStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { TabId } from '../../types/tabs/tab'

/**
 * Returns what a button that closes a tab calls. With a text that is not saved it asks
 * first, through UnsavedTabDialog.
 *
 * @example const closeTab = useTabClosing(service); closeTab(tab.tabId)
 */
export function useTabClosing(service: TerminalService): (tabId: TabId) => void {
  const tabs = useTabStore()
  const files = useOpenFilesStore()
  const closing = useTabClosingStore()
  return (tabId) => {
    if (files.unsavedIn(tabId).length) closing.asked = tabId
    else void tabs.close(service, tabId)
  }
}
