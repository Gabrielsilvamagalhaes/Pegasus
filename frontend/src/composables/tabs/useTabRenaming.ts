import { useTabRenameStore } from '../../stores/tabs/useTabRenameStore'
import { narrowWindow, useSidebarStore } from '../../stores/window/useSidebarStore'
import type { TabId } from '../../types/tabs/tab'

/** Starts and ends the typing of a name. */
export interface TabRenaming {
  rename(tabId: TabId): void
  finish(): void
}

/**
 * Asks for the name of a tab in its row. A sidebar that does not show the row comes up.
 *
 * @example const { rename } = useTabRenaming(); rename(tabId)
 */
export function useTabRenaming(): TabRenaming {
  const naming = useTabRenameStore()
  const sidebar = useSidebarStore()
  return {
    rename: (tabId) => {
      sidebar.view = 'sessions'
      if (window.matchMedia(narrowWindow).matches) sidebar.isOver = true
      else sidebar.isHidden = false
      naming.renamed = tabId
    },
    finish: () => {
      naming.renamed = null
      // In a narrow window the row lies over the terminal, which comes back.
      sidebar.uncover()
    },
  }
}
