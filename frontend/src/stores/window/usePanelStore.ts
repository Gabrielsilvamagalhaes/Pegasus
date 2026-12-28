import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'

/** What can open under the header. */
export type HeaderPanel = 'approvals' | 'audit'

/** The panel under the header and the dialogs that more than one place opens. */
export interface PanelStore {
  /** One at a time: they take their room from the terminal. */
  headerPanel: Ref<HeaderPanel | null>
  isClaudeCodeOpen: Ref<boolean>
  toggleHeaderPanel(panel: HeaderPanel): void
  showHeaderPanel(panel: HeaderPanel): void
}

/**
 * What is open around the terminal, for the button of each and for the search.
 *
 * @example const panels = usePanelStore(); panels.toggleHeaderPanel('audit')
 */
export const usePanelStore = defineStore('panels', (): PanelStore => {
  const headerPanel = ref<HeaderPanel | null>(null)
  return {
    headerPanel,
    isClaudeCodeOpen: ref(false),
    toggleHeaderPanel: (panel) => {
      headerPanel.value = headerPanel.value === panel ? null : panel
    },
    showHeaderPanel: (panel) => {
      headerPanel.value = panel
    },
  }
})
