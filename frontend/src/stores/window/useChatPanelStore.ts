import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { ChatWidthStorage } from '../../services/window/chatWidthStorage'

/** How wide the chat is at first, and how narrow and wide it can get, in pixels. */
export const chatWidths = { usual: 332, narrowest: 280, widest: 760 } as const

/** Whether the chat is on screen and how wide the user made it. */
export interface ChatPanelStore {
  isOpen: Ref<boolean>
  width: Ref<number>
  toggle(): void
  load(storage: ChatWidthStorage): void
  /** Takes a new width, within the limits, without remembering it: for a drag. */
  resize(pixels: number): void
  /** Remembers the width it has. */
  keep(storage: ChatWidthStorage): void
}

/**
 * The panel of the chat beside the terminal.
 *
 * @example const chat = useChatPanelStore(); chat.toggle()
 */
export const useChatPanelStore = defineStore('chatPanel', (): ChatPanelStore => {
  const isOpen = ref(false)
  const width = ref<number>(chatWidths.usual)
  const resize = (pixels: number) => {
    const { narrowest, widest } = chatWidths
    width.value = Math.round(Math.min(widest, Math.max(narrowest, pixels)))
  }
  return {
    isOpen,
    width,
    resize,
    toggle: () => {
      isOpen.value = !isOpen.value
    },
    load: (storage) => resize(storage.load() ?? chatWidths.usual),
    keep: (storage) => storage.save(width.value),
  }
})
