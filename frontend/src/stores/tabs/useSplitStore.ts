import { defineStore } from 'pinia'
import { type ComputedRef, computed, type Ref, ref, watch } from 'vue'
import {
  boxesOf,
  companionOf,
  placedBeside,
  splitsWithout,
  tabsIn,
  tabToThe,
  withColumn,
  withShare,
} from '../../services/tabs/splitLayout'
import {
  type AreaBox,
  mostPanes,
  newPaneId,
  type SplitBoxes,
  type SplitLayout,
  type SplitNode,
  type SplitPath,
  type SplitPlace,
  type SplitSide,
} from '../../types/tabs/split'
import type { TabId } from '../../types/tabs/tab'
import { useOpenFilesStore } from '../files/useOpenFilesStore'
import { useTabStore } from './useTabStore'

type OpenTabs = ReturnType<typeof useTabStore>

/** Which terminals show together, and where. */
interface SplitView {
  /** Too little room for more than one terminal at a time: see TerminalWorkspace.vue. */
  isNarrow: Ref<boolean>
  /** Whether the user enlarged the terminal in front, which hides those beside it. */
  isEnlarged: Ref<boolean>
  /** Whether a new pane asks what opens in it. It has the keyboard meanwhile. */
  isChoosing: ComputedRef<boolean>
  /** The tabs around the one in front, with `newPaneId` while the user chooses. */
  shown: ComputedRef<SplitLayout | null>
  /** Whether only one of several terminals is on screen. */
  isAlone: ComputedRef<boolean>
  /** What is on screen. */
  boxes: ComputedRef<SplitBoxes>
  isVisible(tabId: TabId): boolean
  /** Where a tab stands, on screen or not. Null when it takes the whole area. */
  boxOf(tabId: TabId): AreaBox | null
  /** All terminals, in the order of the list. Those of a split are together. */
  groups: ComputedRef<TabId[][]>
}

/** What the user does with the terminals side by side. */
interface SplitActions {
  canSplit: ComputedRef<boolean>
  /** Opens a new pane at the right of the terminal in front. */
  openNewPane(): void
  cancelNewPane(): void
  /** Shows a tab that the user asked for: in the new pane, if one waits for it. */
  arrive(tabId: TabId): void
  /** Whether a tab can go beside another one. */
  fits(tabId: TabId, beside: TabId): boolean
  /** Moves a tab beside another one and shows it. */
  place(tabId: TabId, at: SplitPlace): void
  /** Leaves a tab open by itself. The others stay on screen. */
  takeOut(tabId: TabId): void
  resize(path: SplitPath, share: number): void
  enlarge(tabId: TabId): void
  toggleEnlarged(): void
  /** Goes to the terminal at a side of the one in front. */
  goTo(side: SplitSide): void
}

export type SplitStore = SplitView & SplitActions

const noBoxes: SplitBoxes = { panes: new Map(), lines: [] }

function splitOf(tabs: OpenTabs, tabId: TabId | null): SplitNode | null {
  return tabs.splits.find((split) => tabId !== null && tabsIn(split).includes(tabId)) ?? null
}

/** Whether a new pane is open. It belongs to the tab that was in front when it opened. */
function useChoosing(tabs: OpenTabs) {
  const isChoosing = ref(false)
  // Sync: a tab that the user picks next must not land in the pane they left.
  watch(
    [() => tabs.activeTabId, () => tabs.selections],
    () => {
      isChoosing.value = false
    },
    { flush: 'sync' },
  )
  return isChoosing
}

/** It lasts while the user goes around the same split. */
function useEnlarged(tabs: OpenTabs) {
  const isEnlarged = ref(false)
  watch(
    () => tabs.activeTabId,
    (now, before) => {
      const split = splitOf(tabs, now)
      if (!split || !before || !tabsIn(split).includes(before)) isEnlarged.value = false
    },
    { flush: 'sync' },
  )
  return isEnlarged
}

function useShownLayout(tabs: OpenTabs, isChoosing: Ref<boolean>) {
  return computed<SplitLayout | null>(() => {
    const { activeTabId } = tabs
    if (activeTabId === null) return null
    const layout = splitOf(tabs, activeTabId) ?? activeTabId
    if (!isChoosing.value) return layout
    return withColumn(layout, newPaneId, activeTabId)
  })
}

function useGroups(tabs: OpenTabs, shown: ComputedRef<SplitLayout | null>) {
  return computed(() => {
    const listed = new Set<TabId>()
    const layouts = [...(shown.value ? [shown.value] : []), ...tabs.splits]
    const groupOf = (tabId: TabId) => {
      const layout = layouts.find((one) => tabsIn(one).includes(tabId))
      return layout ? tabsIn(layout) : [tabId]
    }
    const open = new Set(tabs.tabs.map(({ tabId }) => tabId))
    return tabs.order.flatMap((tabId) => {
      if (!open.has(tabId) || listed.has(tabId)) return []
      const group = groupOf(tabId)
      for (const member of group) listed.add(member)
      return [group]
    })
  })
}

function useSplitView(tabs: OpenTabs, isChoosing: Ref<boolean>): SplitView {
  const files = useOpenFilesStore()
  const isNarrow = ref(false)
  const isEnlarged = useEnlarged(tabs)
  const shown = useShownLayout(tabs, isChoosing)
  const members = computed(() => (shown.value ? tabsIn(shown.value) : []))
  // An editor needs the height, so its terminal has the area for itself meanwhile.
  const hasFile = computed(() => members.value.some((tabId) => files.filesOf(tabId).length > 0))
  const isAlone = computed(
    () => members.value.length > 1 && (isNarrow.value || isEnlarged.value || hasFile.value),
  )
  const boxes = computed(() => {
    const front = isChoosing.value ? newPaneId : tabs.activeTabId
    const layout = isAlone.value ? front : shown.value
    return layout ? boxesOf(layout) : noBoxes
  })
  return {
    isNarrow,
    isEnlarged,
    isChoosing: computed(() => isChoosing.value),
    shown,
    isAlone,
    boxes,
    isVisible: (tabId) => boxes.value.panes.has(tabId),
    // A hidden tab keeps its size, or its programs would redraw each time it shows.
    boxOf: (tabId) => {
      if (isNarrow.value) return null
      if (members.value.includes(tabId)) {
        return isAlone.value || members.value.length === 1
          ? null
          : (boxes.value.panes.get(tabId) ?? null)
      }
      const split = splitOf(tabs, tabId)
      return split && (boxesOf(split).panes.get(tabId) ?? null)
    },
    groups: useGroups(tabs, shown),
  }
}

function fitsBeside(tabs: OpenTabs, tabId: TabId, beside: TabId): boolean {
  if (tabId === beside) return false
  const split = splitOf(tabs, beside)
  const members = split ? tabsIn(split) : [beside]
  return members.includes(tabId) || members.length < mostPanes
}

/** Takes a tab from where it is to the split of another one. `join` says where in it. */
function moveBeside(
  tabs: OpenTabs,
  tabId: TabId,
  beside: TabId,
  join: (layout: SplitLayout) => SplitLayout,
): void {
  const others = splitsWithout(tabs.splits, tabId)
  const target = others.find((split) => tabsIn(split).includes(beside)) ?? beside
  const joined = join(target)
  const kept = others.filter((split) => split !== target)
  tabs.splits = typeof joined === 'string' ? kept : [...kept, joined]
}

function useTabPlacing(
  tabs: OpenTabs,
  isEnlarged: Ref<boolean>,
): Pick<SplitActions, 'fits' | 'place' | 'takeOut'> {
  return {
    fits: (tabId, beside) => fitsBeside(tabs, tabId, beside),
    place: (tabId, at) => {
      if (!fitsBeside(tabs, tabId, at.tabId)) return
      moveBeside(tabs, tabId, at.tabId, (layout) => placedBeside(layout, tabId, at))
      tabs.activate(tabId)
      isEnlarged.value = false
    },
    takeOut: (tabId) => {
      const split = splitOf(tabs, tabId)
      const next = split && tabs.activeTabId === tabId ? companionOf(split, tabId) : null
      tabs.splits = splitsWithout(tabs.splits, tabId)
      if (next) tabs.activate(next)
    },
  }
}

function useNewPane(
  tabs: OpenTabs,
  isChoosing: Ref<boolean>,
  view: SplitView,
): Pick<SplitActions, 'canSplit' | 'openNewPane' | 'cancelNewPane' | 'arrive'> {
  const canSplit = computed(
    () =>
      view.shown.value !== null && !isChoosing.value && tabsIn(view.shown.value).length < mostPanes,
  )
  return {
    canSplit,
    openNewPane: () => {
      if (!canSplit.value || tabs.covered) return
      view.isEnlarged.value = false
      isChoosing.value = true
    },
    cancelNewPane: () => {
      isChoosing.value = false
    },
    arrive: (tabId) => {
      const beside = isChoosing.value ? tabs.activeTabId : null
      if (beside && fitsBeside(tabs, tabId, beside)) {
        moveBeside(tabs, tabId, beside, (layout) => withColumn(layout, tabId, beside))
      }
      tabs.activate(tabId)
    },
  }
}

function useSplitActions(tabs: OpenTabs, isChoosing: Ref<boolean>, view: SplitView): SplitActions {
  const frontSplit = () => splitOf(tabs, tabs.activeTabId)
  return {
    ...useTabPlacing(tabs, view.isEnlarged),
    ...useNewPane(tabs, isChoosing, view),
    resize: (path, share) => {
      const split = frontSplit()
      tabs.splits = tabs.splits.map((one) => (one === split ? withShare(one, path, share) : one))
    },
    enlarge: (tabId) => {
      tabs.activate(tabId)
      view.isEnlarged.value = frontSplit() !== null
    },
    toggleEnlarged: () => {
      view.isEnlarged.value = frontSplit() !== null && !view.isEnlarged.value
    },
    goTo: (side) => {
      const split = frontSplit()
      const next = split && tabs.activeTabId && tabToThe(side, split, tabs.activeTabId)
      if (next) tabs.activate(next)
    },
  }
}

/**
 * The terminals side by side. The splits themselves are in useTabStore.ts, which has to
 * know them when a tab goes away. Only the user changes a split: a tab that the agent
 * opens never joins one.
 *
 * @example const split = useSplitStore(); split.place(tabId, { tabId: other, side: 'down' })
 */
export const useSplitStore = defineStore('split', (): SplitStore => {
  const tabs = useTabStore()
  const isChoosing = useChoosing(tabs)
  const view = useSplitView(tabs, isChoosing)
  return { ...view, ...useSplitActions(tabs, isChoosing, view) }
})
