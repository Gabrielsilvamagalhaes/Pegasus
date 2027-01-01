import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { LostTab, ShownLoss } from '../../types/reconnect/lostTab'
import type { TabId } from '../../types/tabs/tab'

/** The tabs with a lost connection that Pegasus takes care of. */
export interface LostTabStore {
  lost: Ref<Record<TabId, LostTab>>
  isOnline: Ref<boolean>
  /** The next try of each tab that is trying, or null while it is at it. */
  nextTries: Ref<Record<TabId, number | null>>
  /** The clock of the countdowns. */
  now: Ref<number>
  /** What the tab shows, or null when its connection is not lost or nobody cares for it. */
  shownOf(tabId: TabId): ShownLoss | null
  secondsLeft(tabId: TabId): number
}

/** Without these the tab may still come back by itself. */
const overPhases: readonly ShownLoss[] = ['refused', 'silent', 'stopped']

/**
 * Tells whether nothing more happens until the user says so.
 *
 * @example const isMarked = isOver(store.shownOf(tab.tabId))
 */
export function isOver(shown: ShownLoss | null): boolean {
  return shown !== null && overPhases.includes(shown)
}

/**
 * What `useAutoReconnect` is doing, for whoever shows a part of it.
 *
 * @example const shown = computed(() => useLostTabStore().shownOf(tab.tabId))
 */
export const useLostTabStore = defineStore('lostTab', (): LostTabStore => {
  const lost = ref<Record<TabId, LostTab>>({})
  const isOnline = ref(true)
  const nextTries = ref<Record<TabId, number | null>>({})
  const now = ref(0)
  return {
    lost,
    isOnline,
    nextTries,
    now,
    shownOf: (tabId) => {
      const phase = lost.value[tabId]?.phase
      if (phase !== 'trying') return phase ?? null
      if (!isOnline.value) return 'offline'
      return nextTries.value[tabId] ? 'waiting' : 'connecting'
    },
    secondsLeft: (tabId) =>
      Math.max(1, Math.ceil(((nextTries.value[tabId] ?? 0) - now.value) / 1000)),
  }
})
