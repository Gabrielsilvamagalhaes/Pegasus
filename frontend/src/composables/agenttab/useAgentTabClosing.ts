import { onScopeDispose } from 'vue'
import type { AgentTabService } from '../../services/agenttab/agentTabService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'

/**
 * Closes a tab when the agent closes the session it shows. A session that ends
 * in any other way keeps its tab, so that the user can still read it. So does one with
 * a file that is not saved.
 *
 * @example useAgentTabClosing(injectRequired(agentTabServiceKey), () => props.tab)
 */
export function useAgentTabClosing(agentTabs: AgentTabService, tab: () => SessionTab): void {
  const tabs = useTabStore()
  const files = useOpenFilesStore()
  const stopListening = agentTabs.onClosedByAgent((id) => {
    // Read now: a reconnection may have put another session in the tab.
    if (tab().sessionId !== id) return
    // A text the user did not save stays, in the tab of the ended session.
    if (!files.unsavedIn(tab().tabId).length) tabs.withdraw(tab().tabId)
  })
  onScopeDispose(stopListening)
}
