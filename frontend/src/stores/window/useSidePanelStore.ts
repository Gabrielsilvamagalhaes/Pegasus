import { defineStore } from 'pinia'
import { computed, type Ref, ref, type WritableComputedRef } from 'vue'

/** The panels that share the place beside the terminal. */
export type SidePanel = 'chat' | 'docker' | 'services'

/** Which panel has the place beside the terminal. */
export interface SidePanelStore {
  /** Null when the terminal has all the room. */
  shown: Ref<SidePanel | null>
}

/**
 * The place beside the terminal, where one panel fits: opening one closes the other.
 *
 * @example useSidePanelStore().shown // 'docker'
 */
export const useSidePanelStore = defineStore(
  'sidePanel',
  (): SidePanelStore => ({ shown: ref(null) }),
)

/**
 * Whether one panel has the place. Setting it to true takes the place from the others, and
 * to false leaves the one of another panel alone. It is a part of the store of that panel.
 *
 * @example const isOpen = sidePanelOpen('docker')
 */
export function sidePanelOpen(panel: SidePanel): WritableComputedRef<boolean> {
  const place = useSidePanelStore()
  return computed({
    get: () => place.shown === panel,
    set: (isOpen) => {
      if (isOpen) place.shown = panel
      else if (place.shown === panel) place.shown = null
    },
  })
}
