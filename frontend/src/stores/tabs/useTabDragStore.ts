import { defineStore } from 'pinia'
import { type Ref, ref, shallowRef } from 'vue'
import type { SplitPlace } from '../../types/tabs/split'
import type { ListKey } from '../../types/tabs/tabList'

/** What the user took hold of: a row of the list, or the heading over one terminal. */
export type DragHandle = 'row' | 'heading'

/** A tab under the pointer, which is at `x` and `y` of the window. */
export interface DraggedTab {
  key: ListKey
  handle: DragHandle
  x: number
  y: number
}

/** The tab the user is dragging, from useTabDrag.ts to what it can be dropped on and back. */
export interface TabDragStore {
  dragged: Ref<DraggedTab | null>
  /** Where it would go beside a terminal if the user let go of it now: see TabDropZone.vue. */
  place: Ref<SplitPlace | null>
  /** Whether it is over the sidebar, and so over no terminal: see useListLanding.ts. */
  isOverSidebar: Ref<boolean>
  /** The entry of the list it would land before. Null when it would stay where it is. */
  landing: Ref<number | null>
}

/**
 * The drag of a tab, over the list or over the terminals. Only one runs at a time.
 *
 * @example const drag = useTabDragStore(); if (drag.dragged) showWhereItGoes()
 */
export const useTabDragStore = defineStore(
  'tabDrag',
  (): TabDragStore => ({
    dragged: shallowRef<DraggedTab | null>(null),
    place: shallowRef<SplitPlace | null>(null),
    isOverSidebar: ref(false),
    landing: ref<number | null>(null),
  }),
)
