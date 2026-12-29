import { defineStore } from 'pinia'
import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { TerminalService, Unsubscribe } from '../../services/terminal/terminalService'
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
  /** Returns the tab of the session, opening one if it has none. Shows nothing new. */
  adopt(service: TerminalService, session: LiveSession): TabId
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

/** The tab next to a removed one, so closing does not jump to the form. */
function neighbourOf(tabs: readonly SessionTab[], removed: number): TabId | null {
  return (tabs[removed] ?? tabs[removed - 1])?.tabId ?? null
}

function removeTab(tabs: Tabs, selection: TabSelectionState, tabId: TabId): SessionTab | null {
  const index = tabs.value.findIndex((tab) => tab.tabId === tabId)
  const removed = tabs.value[index]
  if (!removed) return null
  tabs.value = tabs.value.filter((tab) => tab !== removed)
  if (selection.activeTabId.value === tabId) {
    selection.activeTabId.value = neighbourOf(tabs.value, index)
  }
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

type EndWatchers = ReturnType<typeof useEndWatchers>

function tabAdopter(tabs: Tabs, watchers: EndWatchers): TabStore['adopt'] {
  let created = 0
  return (service, session) => {
    const existing = tabs.value.find((tab) => tab.sessionId === session.sessionId)
    if (existing) return existing.tabId
    const tabId = `tab-${++created}`
    tabs.value = [...tabs.value, { ...session, tabId, endReason: null }]
    watchers.start(service, session.sessionId)
    return tabId
  }
}

function tabCloser(
  tabs: Tabs,
  selection: TabSelectionState,
  watchers: EndWatchers,
): TabStore['close'] {
  return async (service, tabId) => {
    const removed = removeTab(tabs, selection, tabId)
    if (!removed) return
    watchers.stop(removed.sessionId)
    await endSession(service, removed.sessionId)
  }
}

/**
 * No other tab takes the place of the one on screen: its terminal would get the
 * focus, and what the user is typing would go to another shell (issue #12).
 */
function tabWithdrawer(
  tabs: Tabs,
  selection: TabSelectionState,
  watchers: EndWatchers,
): TabStore['withdraw'] {
  return (tabId) => {
    if (selection.activeTabId.value === tabId) selection.activeTabId.value = null
    const removed = removeTab(tabs, selection, tabId)
    if (removed) watchers.stop(removed.sessionId)
  }
}

/** The new session may already have a tab of its own, from the backend event. */
function mergeDuplicate(
  tabs: Tabs,
  selection: TabSelectionState,
  tabId: TabId,
  id: TerminalSessionId,
): void {
  const duplicate = tabs.value.find((tab) => tab.sessionId === id && tab.tabId !== tabId)
  if (!duplicate) return
  if (selection.activeTabId.value === duplicate.tabId) selection.activeTabId.value = tabId
  tabs.value = tabs.value.filter((tab) => tab !== duplicate)
}

function tabReplacer(
  tabs: Tabs,
  selection: TabSelectionState,
  watchers: EndWatchers,
): TabStore['replaceSession'] {
  return (service, tabId, session) => {
    const old = tabs.value.find((tab) => tab.tabId === tabId)
    if (!old || old.sessionId === session.sessionId) return
    const known = tabs.value.find((tab) => tab.sessionId === session.sessionId)
    mergeDuplicate(tabs, selection, tabId, session.sessionId)
    const next = { ...session, tabId, endReason: known?.endReason ?? null }
    tabs.value = tabs.value.map((tab) => (tab.tabId === tabId ? next : tab))
    watchers.stop(old.sessionId)
    if (!known) watchers.start(service, session.sessionId)
    void endSession(service, old.sessionId)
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
  const selection = useTabSelection()
  const watchers = useEndWatchers(tabs)
  const activeTab = computed(
    () => tabs.value.find((tab) => tab.tabId === selection.activeTabId.value) ?? null,
  )
  return {
    tabs,
    activeTab,
    ...selection,
    adopt: tabAdopter(tabs, watchers),
    replaceSession: tabReplacer(tabs, selection, watchers),
    close: tabCloser(tabs, selection, watchers),
    withdraw: tabWithdrawer(tabs, selection, watchers),
  }
})
