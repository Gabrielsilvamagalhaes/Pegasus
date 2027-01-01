import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { TabId } from '../../types/tabs/tab'

/** What is known of the tabs of the last time that are not connected yet. */
export interface WaitingTabStore {
  /** Whether the tab of a typed server asks for its password, which nothing keeps. */
  asksPassword(tabId: TabId): boolean
  askPassword(tabId: TabId): void
  stopAsking(tabId: TabId): void
  /** The signal for a connection that begins. */
  begin(tabId: TabId): AbortSignal
  /** Gives up on the connection of the tab, if it has one. */
  halt(tabId: TabId): void
  finish(tabId: TabId): void
  /** The tabs with a connection that `halt` can stop. */
  begun(): TabId[]
}

/**
 * The state of the waiting tabs beyond `useReconnectStore`, which has their attempts. No
 * action takes a password.
 *
 * @example useWaitingTabStore().halt(tab.tabId)
 */
export const useWaitingTabStore = defineStore('waitingTabs', (): WaitingTabStore => {
  const asking = ref(new Set<TabId>())
  const stops = new Map<TabId, AbortController>()
  return {
    asksPassword: (tabId) => asking.value.has(tabId),
    askPassword: (tabId) => {
      asking.value.add(tabId)
    },
    stopAsking: (tabId) => {
      asking.value.delete(tabId)
    },
    begin: (tabId) => {
      const stop = new AbortController()
      stops.set(tabId, stop)
      return stop.signal
    },
    halt: (tabId) => stops.get(tabId)?.abort(),
    finish: (tabId) => {
      stops.delete(tabId)
    },
    begun: () => [...stops.keys()],
  }
})
