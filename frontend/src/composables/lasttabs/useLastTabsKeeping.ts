import { type Ref, watchEffect } from 'vue'
import { comesBack } from '../../services/lasttabs/comesBack'
import type { LastTabsStorage } from '../../services/lasttabs/lastTabsStorage'
import { splitsWithout } from '../../services/tabs/splitLayout'
import { useLastTabsStore } from '../../stores/lasttabs/useLastTabsStore'
import { useTabAccessStore } from '../../stores/share/useTabAccessStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import type { LastTab, LastTabState, LastTabs } from '../../types/lasttabs/lastTab'
import type { SessionTab, TabId } from '../../types/tabs/tab'

/**
 * What is known of each tab. A session that ended, or that has just begun, says nothing of
 * its folder or its privacy: then the tab keeps what it had.
 */
function useTabStates(): (tab: SessionTab) => LastTabState {
  const directories = useSessionDirectoryStore()
  const accesses = useTabAccessStore()
  const known = new Map<TabId, LastTabState>()
  function privacyOf({ sessionId }: SessionTab, before: boolean): boolean {
    const access = accesses.accessOf(sessionId)
    return access === 'out_of_reach' ? before : access === 'private'
  }
  return (tab) => {
    const before = tab.waiting ?? known.get(tab.tabId)
    const state = {
      directory: directories.directoryOf(tab.sessionId) || (before?.directory ?? ''),
      isPrivate: privacyOf(tab, before?.isPrivate ?? false),
    }
    known.set(tab.tabId, state)
    return state
  }
}

function useOpenTabs(): () => LastTabs {
  const store = useTabStore()
  const stateOf = useTabStates()
  const toLastTab = (tab: SessionTab): LastTab => {
    const { tabId, sessionId, hostId, label, customName, address, port, user } = tab
    return { tabId, sessionId, hostId, label, customName, address, port, user, ...stateOf(tab) }
  }
  return () => {
    const listed = store.order.flatMap((key) => store.tabs.filter(({ tabId }) => tabId === key))
    const kept = listed.filter(comesBack)
    const others = store.tabs.filter((tab) => !comesBack(tab))
    const isFrontKept = kept.some(({ tabId }) => tabId === store.activeTabId)
    const front = isFrontKept ? store.activeTabId : (kept.at(-1)?.tabId ?? null)
    return {
      tabs: kept.map(toLastTab),
      splits: others.reduce((left, { tabId }) => splitsWithout(left, tabId), [...store.splits]),
      activeTabId: store.activeTabId === null ? null : front,
    }
  }
}

/**
 * Keeps the open tabs for the next time at every change, so that they come back also when
 * Pegasus did not get to close. With the option off nothing is kept.
 *
 * @example useLastTabsKeeping(storage, isReady)
 */
export function useLastTabsKeeping(
  storage: LastTabsStorage,
  isReady: Readonly<Ref<boolean>>,
): void {
  const choice = useLastTabsStore()
  const openTabs = useOpenTabs()
  watchEffect(() => {
    if (!isReady.value) return
    storage.save(choice.isOn ? openTabs() : { tabs: [], splits: [], activeTabId: null })
  })
}
