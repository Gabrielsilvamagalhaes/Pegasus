import type { CredentialService } from '../../services/credentials/credentialService'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useWaitingTabStore } from '../../stores/lasttabs/useWaitingTabStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab, TabId } from '../../types/tabs/tab'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import { hostPlace } from '../hosts/hostPlace'
import { useReconnect } from '../reconnect/useReconnect'

/**
 * Connects a tab of the last time in its own place. Nothing that ran in it starts again.
 * It is for the user alone: no request of the agent comes here. One on a server that is
 * not saved asks for its password first.
 *
 * @example const connect = useWaitingTabConnection(terminal, credentials); await connect(tab.tabId)
 */
export function useWaitingTabConnection(
  terminal: TerminalService,
  credentials: CredentialService,
): (tabId: TabId) => Promise<void> {
  const tabs = useTabStore()
  const hosts = useHostStore()
  const waiting = useWaitingTabStore()

  async function connectToHost(tab: SessionTab, last: NonNullable<SessionTab['waiting']>) {
    const { tabId, hostId } = tab
    const signal = waiting.begin(tabId)
    await useReconnect(terminal, () => tab).reconnect(
      () => credentials.openLastTab(hostId, initialTerminalSize, { tabId, ...last }, signal),
      hostPlace(hosts.hosts, hostId),
      signal,
    )
    waiting.finish(tabId)
  }

  return async (tabId) => {
    const tab = tabs.tabs.find((one) => one.tabId === tabId)
    if (!tab?.waiting || waiting.begun().includes(tabId)) return
    if (tab.hostId) await connectToHost(tab, tab.waiting)
    else waiting.askPassword(tabId)
  }
}
