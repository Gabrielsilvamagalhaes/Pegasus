import { defineStore } from 'pinia'
import { type Ref, ref, watch } from 'vue'
import { createPanelWidth, type PanelWidth } from '../window/panelWidth'
import { useChatPanelStore } from '../window/useChatPanelStore'

/**
 * How wide the Docker panel is at first, and how narrow and wide it can get, in pixels. Any
 * narrower and the names of its five views do not fit.
 */
export const dockerWidths = { usual: 400, narrowest: 336, widest: 760 } as const

/** Whether the Docker panel is on screen and how wide the user made it. */
export interface DockerPanelStore extends PanelWidth {
  isOpen: Ref<boolean>
  toggle(): void
  close(): void
}

/**
 * The panel of Docker beside the terminal, in the place of the chat: opening one closes
 * the other.
 *
 * @example useDockerPanelStore().toggle()
 */
export const useDockerPanelStore = defineStore('dockerPanel', (): DockerPanelStore => {
  const isOpen = ref(false)
  const chat = useChatPanelStore()
  watch(
    () => chat.isOpen,
    (isChatOpen) => {
      if (isChatOpen) isOpen.value = false
    },
    { flush: 'sync' },
  )
  return {
    ...createPanelWidth(dockerWidths),
    isOpen,
    toggle: () => {
      isOpen.value = !isOpen.value
      if (isOpen.value && chat.isOpen) chat.toggle()
    },
    close: () => {
      isOpen.value = false
    },
  }
})
