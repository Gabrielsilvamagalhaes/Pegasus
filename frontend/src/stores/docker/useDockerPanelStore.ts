import { defineStore } from 'pinia'
import { type Ref, ref, watch } from 'vue'
import { useChatPanelStore } from '../window/useChatPanelStore'

/** Whether the Docker panel is on screen. */
export interface DockerPanelStore {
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
