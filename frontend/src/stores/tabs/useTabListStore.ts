import { defineStore } from 'pinia'
import { type ComputedRef, computed } from 'vue'
import { movedInOrder } from '../../services/tabs/tabOrder'
import { newPaneId } from '../../types/tabs/split'
import type { ListEntry, ListKey } from '../../types/tabs/tabList'
import { useSplitStore } from './useSplitStore'
import { useTabStore } from './useTabStore'
import { useViewTabStore } from './useViewTabStore'

/** The list of tabs: terminals and views in one order, which only the user changes. */
export interface TabListStore {
  entries: ComputedRef<ListEntry[]>
  /** The place in `entries` of the one with this tab, -1 for none. */
  indexOf(key: ListKey): number
  /** Moves what has this tab, a whole split too, to before the entry at `index`. */
  moveTo(key: ListKey, index: number): void
  /** Takes a tab out of its split, to before the entry at `index`. */
  takeOutTo(key: ListKey, index: number): void
  canStep(key: ListKey, step: 1 | -1): boolean
  /** Moves what has this tab one place down or up. */
  moveBy(key: ListKey, step: 1 | -1): void
}

/** The tabs in an entry. The pane that waits for a choice is no tab yet. */
function keysIn(entry: ListEntry): ListKey[] {
  return entry.kind === 'view' ? [entry.key] : entry.tabIds.filter((tabId) => tabId !== newPaneId)
}

function useListEntries(): ComputedRef<ListEntry[]> {
  const tabs = useTabStore()
  const split = useSplitStore()
  const viewTabs = useViewTabStore()
  return computed(() => {
    const listed = new Set<ListKey>()
    return tabs.order.flatMap((key): ListEntry[] => {
      const view = viewTabs.views.find(({ viewId }) => viewId === key)
      if (view) return [{ kind: 'view', key, view }]
      const tabIds = split.groups.find((group) => group.includes(key))
      if (!tabIds || listed.has(key)) return []
      for (const tabId of tabIds) listed.add(tabId)
      return [{ kind: 'terminals', key: tabIds[0] ?? key, tabIds }]
    })
  })
}

/**
 * The tabs as the sidebar lists them.
 *
 * @example const list = useTabListStore(); list.moveBy(tabId, -1)
 */
export const useTabListStore = defineStore('tabList', (): TabListStore => {
  const tabs = useTabStore()
  const split = useSplitStore()
  const entries = useListEntries()
  const indexOf = (key: ListKey) => entries.value.findIndex((entry) => keysIn(entry).includes(key))
  function moveTo(key: ListKey, index: number): void {
    const moving = entries.value[indexOf(key)]
    if (moving) tabs.order = movedInOrder(entries.value.map(keysIn), keysIn(moving), index)
  }
  function canStep(key: ListKey, step: 1 | -1): boolean {
    const index = indexOf(key)
    return index >= 0 && entries.value[index + step] !== undefined
  }
  return {
    entries,
    indexOf,
    moveTo,
    takeOutTo: (key, index) => {
      const order = movedInOrder(entries.value.map(keysIn), [key], index)
      split.takeOut(key)
      tabs.order = order
    },
    canStep,
    moveBy: (key, step) => {
      // Down is to before the entry after the next one.
      if (canStep(key, step)) moveTo(key, indexOf(key) + (step > 0 ? 2 : -1))
    },
  }
})
