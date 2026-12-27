import type { TerminalService } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { TabId } from '../../types/tabs/tab'
import type { PasswordLogin } from '../../types/terminal/terminal'

/**
 * Connects and gives the session a tab: a new one, or `replacing` to reuse a
 * tab. It shows nothing by itself. Rejects with why the connection failed.
 */
export type OpenSessionTab = (login: PasswordLogin, replacing?: TabId) => Promise<TabId>

/**
 * The one way a password becomes a tab. The password goes straight to the
 * service and is not kept.
 *
 * @example const tabId = await useOpenSessionTab(service)(login); useTabStore().activate(tabId)
 */
export function useOpenSessionTab(service: TerminalService): OpenSessionTab {
  const tabs = useTabStore()
  return async (login, replacing) => {
    const sessionId = await service.openWithPassword(login)
    const { address, port, user, hostId = '', label = '' } = login
    const session = { sessionId, hostId, label, address, port, user, opener: 'user' as const }
    if (replacing === undefined) return tabs.adopt(service, session)
    tabs.replaceSession(service, replacing, session)
    return replacing
  }
}
