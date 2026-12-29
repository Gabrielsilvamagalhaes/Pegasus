import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'

/** The dialogs that more than one place opens. */
export interface PanelStore {
  isSearchOpen: Ref<boolean>
}

/**
 * What is open over the window, for all that opens it.
 *
 * @example usePanelStore().isSearchOpen = true
 */
export const usePanelStore = defineStore('panels', (): PanelStore => ({ isSearchOpen: ref(false) }))
