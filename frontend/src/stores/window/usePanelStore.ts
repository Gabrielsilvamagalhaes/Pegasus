import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'

/** The dialogs that more than one place opens. */
export interface PanelStore {
  isClaudeCodeOpen: Ref<boolean>
}

/**
 * What is open around the terminal, for the button of each and for the search.
 *
 * @example usePanelStore().isClaudeCodeOpen = true
 */
export const usePanelStore = defineStore(
  'panels',
  (): PanelStore => ({ isClaudeCodeOpen: ref(false) }),
)
