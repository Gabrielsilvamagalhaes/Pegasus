import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'

/** Below this the sidebar lies over the terminal instead of beside it. */
export const narrowWindow = '(max-width: 760px)'

/** What the sidebar shows. */
export type SidebarView = 'sessions' | 'files' | 'databases'

/** Whether the sidebar is on screen, apart for a wide and for a narrow window. */
export interface SidebarStore {
  view: Ref<SidebarView>
  /** The user hid it in a wide window. */
  isHidden: Ref<boolean>
  /** The user called it over the terminal in a narrow one. */
  isOver: Ref<boolean>
  toggle(isNarrow: boolean): void
  /** Uncovers the terminal. Does nothing in a wide window, where it covers none. */
  uncover(): void
}

/**
 * The sidebar of the window. The two states stay apart so that a window that is made
 * narrow and wide again shows what it showed before.
 *
 * @example useSidebarStore().toggle(window.matchMedia(narrowWindow).matches)
 */
export const useSidebarStore = defineStore('sidebar', (): SidebarStore => {
  const isHidden = ref(false)
  const isOver = ref(false)
  return {
    view: ref<SidebarView>('sessions'),
    isHidden,
    isOver,
    toggle: (isNarrow) => {
      const side = isNarrow ? isOver : isHidden
      side.value = !side.value
    },
    uncover: () => {
      isOver.value = false
    },
  }
})
