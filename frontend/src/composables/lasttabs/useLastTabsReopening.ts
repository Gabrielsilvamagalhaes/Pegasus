import type { HostService } from '../../services/hosts/hostService'
import { splitsRenamed } from '../../services/lasttabs/splitsRenamed'
import { splitsWithout } from '../../services/tabs/splitLayout'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { Host } from '../../types/hosts/host'
import type { LastTab, LastTabs } from '../../types/lasttabs/lastTab'
import type { TabId } from '../../types/tabs/tab'
import type { LiveSession } from '../../types/terminal/terminal'
import { hostPlace } from '../hosts/hostPlace'

/** Without the list the tabs come back as they were kept: null says so. */
async function readHosts(service: HostService): Promise<Host[] | null> {
  try {
    return await service.list()
  } catch (error) {
    console.info(JSON.stringify({ event: 'last_tabs_hosts_unread', reason: String(error) }))
    return null
  }
}

async function readSessions(service: TerminalService): Promise<LiveSession[]> {
  try {
    return await service.listSessions()
  } catch (error) {
    console.info(JSON.stringify({ event: 'last_tabs_sessions_unread', reason: String(error) }))
    return []
  }
}

/** The tabs as they come back: without those of a deleted host, which has no address. */
function tabsToReopen({ tabs }: LastTabs, hosts: Host[] | null): LastTab[] {
  if (!hosts) return tabs
  return tabs
    .filter(({ hostId }) => !hostId || hosts.some(({ id }) => id === hostId))
    .map((tab) => ({ ...tab, ...hostPlace(hosts, tab.hostId) }))
}

/** Puts the tabs in the list and returns the name each one has now. */
function useTabsInPlace(terminal: TerminalService) {
  const store = useTabStore()
  return (tabs: readonly LastTab[], sessions: readonly LiveSession[]): Map<TabId, TabId> =>
    new Map(
      tabs.map((tab) => {
        const running = sessions.find(({ sessionId }) => sessionId === tab.sessionId)
        const tabId = running ? store.adopt(terminal, running) : store.addWaiting(tab)
        if (tab.customName) store.rename(tabId, tab.customName)
        return [tab.tabId, tabId]
      }),
    )
}

/**
 * Brings the tabs of the last time back, without connecting any. The one that was on screen
 * is there again, unless the user already went somewhere. Resolves to
 * the names they had and have now.
 *
 * @example const names = await useLastTabsReopening(terminal, hosts)(storage.load())
 */
export function useLastTabsReopening(
  terminal: TerminalService,
  hostService: HostService,
): (last: LastTabs) => Promise<ReadonlyMap<TabId, TabId>> {
  const store = useTabStore()
  const putInPlace = useTabsInPlace(terminal)
  return async (last) => {
    const { selections } = store
    const [hosts, sessions] = await Promise.all([readHosts(hostService), readSessions(terminal)])
    const names = putInPlace(tabsToReopen(last, hosts), sessions)
    const gone = last.tabs.filter(({ tabId }) => !names.has(tabId))
    const splits = gone.reduce((left, { tabId }) => splitsWithout(left, tabId), last.splits)
    store.splits = splitsRenamed(splits, names)
    const shown = last.activeTabId && (names.get(last.activeTabId) ?? [...names.values()].at(-1))
    if (shown && store.selections === selections) store.activate(shown)
    return names
  }
}
