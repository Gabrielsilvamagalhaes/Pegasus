import { defineStore } from 'pinia'
import { type Ref, shallowRef } from 'vue'
import type { SplitPlace } from '../../types/tabs/split'
import type { TabId } from '../../types/tabs/tab'

/** A tab under the pointer, which is at `x` and `y` of the window. */
export interface DraggedTab {
  tabId: TabId
  x: number
  y: number
}

/** The tab the user is dragging, from useTabDrag.ts to TabDropZone.vue and back. */
export interface TabDragStore {
  dragged: Ref<DraggedTab | null>
  /** Where it would go if the user let go of it now. */
  place: Ref<SplitPlace | null>
}

/**
 * The drag of a tab over the terminals. Only one runs at a time.
 *
 * @example const drag = useTabDragStore(); if (drag.dragged) showWhereItGoes()
 */
export const useTabDragStore = defineStore(
  'tabDrag',
  (): TabDragStore => ({
    dragged: shallowRef<DraggedTab | null>(null),
    place: shallowRef<SplitPlace | null>(null),
  }),
)
