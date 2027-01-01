import { defineStore } from 'pinia'
import type { Ref } from 'vue'
import { createPanelWidth, type PanelWidth } from '../window/panelWidth'
import { sidePanelOpen } from '../window/useSidePanelStore'

/** How wide the panel of services is at first, and how narrow and wide it can get, in pixels. */
export const systemdWidths = { usual: 400, narrowest: 320, widest: 760 } as const

/** Whether the panel of services is on screen and how wide the user made it. */
export interface SystemdPanelStore extends PanelWidth {
  isOpen: Ref<boolean>
  toggle(): void
  close(): void
}

/**
 * The panel of the services of a server beside the terminal, in the place of the chat and of Docker: opening
 * one closes the others.
 *
 * @example useSystemdPanelStore().toggle()
 */
export const useSystemdPanelStore = defineStore('systemdPanel', (): SystemdPanelStore => {
  const isOpen = sidePanelOpen('services')
  return {
    ...createPanelWidth(systemdWidths),
    isOpen,
    toggle: () => {
      isOpen.value = !isOpen.value
    },
    close: () => {
      isOpen.value = false
    },
  }
})
