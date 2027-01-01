import { defineStore } from 'pinia'
import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { companionOf, splitsWithout, tabsIn } from '../../services/tabs/splitLayout'
import type { TerminalService, Unsubscribe } from '../../services/terminal/terminalService'
import type { LastTab } from '../../types/lasttabs/lastTab'
import type { SplitNode } from '../../types/tabs/split'
import type { SessionTab, TabId } from '../../types/tabs/tab'
import type { ViewId } from '../../types/tabs/viewTab'
import type { LiveSession, TerminalSessionId } from '../../types/terminal/terminal'

/** Which tab is on screen. No active tab means the connection form is. */
export interface TabSelectionState {
  activeTabId: Ref<TabId | null>
  /** Counts the times the user or the screen picked what to show. */
  selections: Ref<number>
  /** Whether another layer hides the terminals, which then take no input. */
  covered: Ref<boolean>
  /** The view in front of the terminals, null for none: see useViewTabStore.ts. */
  activeViewId: Ref<ViewId | null>
  activate(tabId: TabId): void
  showNewConnection(): void
  /** Shows a view over the terminal, which stays the active tab under it. */
  showView(viewId: ViewId): void
  /** Uncovers what is under the view. */
  leaveView(): void
}

/** The open tabs and what changes them. */
export interface TabStore extends TabSelectionState {
  tabs: ShallowRef<SessionTab[]>
  activeTab: ComputedRef<SessionTab | null>
  /** The tabs that show side by side: see useSplitStore.ts, which changes them. */
  splits: ShallowRef<SplitNode[]>
  /** Returns the tab of the session, opening one if it has none. Shows nothing new. */
  adopt(service: TerminalService, session: LiveSession): TabId
  /** Adds a tab of the last time, which waits to be connected. Shows nothing new. */
  addWaiting(last: LastTab): TabId
  /** Puts another session in a tab, as a reconnection does. */
  replaceSession(service: TerminalService, tabId: TabId, session: LiveSession): void
  /** Removes the tab and ends its session. */
  close(service: TerminalService, tabId: TabId): Promise<void>
  /**
   * Removes a tab whose session the backend ended, without a gesture of the
   * user. If it was on screen, the connection form takes its place.
   */
  withdraw(tabId: TabId): void
}

type Tabs = ShallowRef<SessionTab[]>

/** The tabs and how they stand on screen. */
interface TabPlaces extends TabSelectionState {
  tabs: Tabs
  splits: ShallowRef<SplitNode[]>
}

/** Keeps each tab's `endReason` in step with its session. */
function useEndWatchers(tabs: Tabs) {
  const watchers = new Map<TerminalSessionId, Unsubscribe>()
  function stop(id: TerminalSessionId): void {
    watchers.get(id)?.()
    watchers.delete(id)
  }
  function start(service: TerminalService, id: TerminalSessionId): void {
    const unsubscribe = service.onEnded(id, (endReason) => {
      stop(id)
      tabs.value = tabs.value.map((tab) => (tab.sessionId === id ? { ...tab, endReason } : tab))
    })
    watchers.set(id, unsubscribe)
  }
  return { start, stop }
}

function useTabSelection(): TabSelectionState {
  const activeTabId = ref<TabId | null>(null)
  const activeViewId = ref<ViewId | null>(null)
  const selections = ref(0)
  function show(tabId: TabId | null): void {
    activeTabId.value = tabId
    activeViewId.value = null
    selections.value++
  }
  return {
    activeTabId,
    selections,
    covered: ref(false),
    activate: show,
    activeViewId,
    showNewConnection: () => show(null),
    showView: (viewId) => {
      activeViewId.value = viewId
      selections.value++
    },
    leaveView: () => {
      activeViewId.value = null
    },
  }
}

/** The tab beside a removed one on screen or in the list, so closing does not jump to the form. */
function neighbourOf({ tabs, splits }: TabPlaces, tabId: TabId): TabId | null {
  const split = splits.value.find((layout) => tabsIn(layout).includes(tabId))
  if (split) return companionOf(split, tabId)
  const index = tabs.value.findIndex((tab) => tab.tabId === tabId)
  return (tabs.value[index + 1] ?? tabs.value[index - 1])?.tabId ?? null
}

function removeTab(places: TabPlaces, tabId: TabId): SessionTab | null {
  const { tabs, splits, activeTabId } = places
  const removed = tabs.value.find((tab) => tab.tabId === tabId)
  if (!removed) return null
  const next = neighbourOf(places, tabId)
  tabs.value = tabs.value.filter((tab) => tab !== removed)
  splits.value = splitsWithout(splits.value, tabId)
  if (activeTabId.value === tabId) activeTabId.value = next
  return removed
}

/** Closing a session that already ended is not an error, so this is unexpected. */
async function endSession(service: TerminalService, id: TerminalSessionId): Promise<void> {
  try {
    await service.close(id)
  } catch (error) {
    console.info(JSON.stringify({ event: 'session_close_failed', reason: String(error) }))
  }
}

/** A tab of the last time that was never connected has no session to end. */
async function endSessionOf(service: TerminalService, tab: SessionTab): Promise<void> {
  if (!tab.waiting) await endSession(service, tab.sessionId)
}

type EndWatchers = ReturnType<typeof useEndWatchers>

function tabNames(): () => TabId {
  let created = 0
  return () => `tab-${++created}`
}

function tabAdopter(tabs: Tabs, watchers: EndWatchers, nextName: () => TabId): TabStore['adopt'] {
  return (service, session) => {
    const existing = tabs.value.find((tab) => tab.sessionId === session.sessionId)
    if (existing) return existing.tabId
    const tabId = nextName()
    tabs.value = [...tabs.value, { ...session, tabId, endReason: null }]
    watchers.start(service, session.sessionId)
    return tabId
  }
}

function waitingTabAdder(tabs: Tabs, nextName: () => TabId): TabStore['addWaiting'] {
  return ({ hostId, label, address, port, user, directory, isPrivate }) => {
    const tabId = nextName()
    const place = { hostId, label, address, port, user, opener: 'user' as const }
    const waiting = { directory, isPrivate }
    const sessionId = `waiting-${tabId}`
    tabs.value = [...tabs.value, { ...place, tabId, sessionId, endReason: 'not_opened', waiting }]
    return tabId
  }
}

function tabCloser(places: TabPlaces, watchers: EndWatchers): TabStore['close'] {
  return async (service, tabId) => {
    const removed = removeTab(places, tabId)
    if (!removed) return
    watchers.stop(removed.sessionId)
    await endSessionOf(service, removed)
  }
}

/**
 * No other tab takes the place of the one on screen: its terminal would get the
 * focus, and what the user is typing would go to another shell (issue #12).
 */
function tabWithdrawer(places: TabPlaces, watchers: EndWatchers): TabStore['withdraw'] {
  return (tabId) => {
    if (places.activeTabId.value === tabId) places.activeTabId.value = null
    const removed = removeTab(places, tabId)
    if (removed) watchers.stop(removed.sessionId)
  }
}

/** The new session may already have a tab of its own, from the backend event. */
function mergeDuplicate(places: TabPlaces, tabId: TabId, id: TerminalSessionId): void {
  const { tabs, splits, activeTabId } = places
  const duplicate = tabs.value.find((tab) => tab.sessionId === id && tab.tabId !== tabId)
  if (!duplicate) return
  if (activeTabId.value === duplicate.tabId) activeTabId.value = tabId
  tabs.value = tabs.value.filter((tab) => tab !== duplicate)
  splits.value = splitsWithout(splits.value, duplicate.tabId)
}

function tabReplacer(places: TabPlaces, watchers: EndWatchers): TabStore['replaceSession'] {
  const { tabs } = places
  return (service, tabId, session) => {
    const old = tabs.value.find((tab) => tab.tabId === tabId)
    if (!old || old.sessionId === session.sessionId) return
    const known = tabs.value.find((tab) => tab.sessionId === session.sessionId)
    mergeDuplicate(places, tabId, session.sessionId)
    const next = { ...session, tabId, endReason: known?.endReason ?? null }
    tabs.value = tabs.value.map((tab) => (tab.tabId === tabId ? next : tab))
    watchers.stop(old.sessionId)
    if (!known) watchers.start(service, session.sessionId)
    void endSessionOf(service, old)
  }
}

/**
 * The tabs of the window, one per session. Actions take the service, so
 * nothing here reaches the backend on its own.
 *
 * @example const tabs = useTabStore(); tabs.activate(tabs.adopt(service, session))
 */
export const useTabStore = defineStore('tabs', (): TabStore => {
  const tabs = shallowRef<SessionTab[]>([])
  const splits = shallowRef<SplitNode[]>([])
  const selection = useTabSelection()
  const places: TabPlaces = { tabs, splits, ...selection }
  const watchers = useEndWatchers(tabs)
  const nextName = tabNames()
  const activeTab = computed(
    () => tabs.value.find((tab) => tab.tabId === selection.activeTabId.value) ?? null,
  )
  return {
    tabs,
    activeTab,
    splits,
    ...selection,
    adopt: tabAdopter(tabs, watchers, nextName),
    addWaiting: waitingTabAdder(tabs, nextName),
    replaceSession: tabReplacer(places, watchers),
    close: tabCloser(places, watchers),
    withdraw: tabWithdrawer(places, watchers),
  }
})
