import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import { createPanelWidth, type PanelWidth } from './panelWidth'

/** How wide the chat is at first, and how narrow and wide it can get, in pixels. */
export const chatWidths = { usual: 332, narrowest: 280, widest: 760 } as const

/** Whether the chat is on screen and how wide the user made it. */
export interface ChatPanelStore extends PanelWidth {
  isOpen: Ref<boolean>
  /** The user opened it to write. Whoever has the field takes this and the focus. */
  isFieldWanted: Ref<boolean>
  toggle(): void
  /** Opens it, or goes to its field when it is open. */
  show(): void
}

/**
 * The panel of the chat beside the terminal.
 *
 * @example const chat = useChatPanelStore(); chat.toggle()
 */
export const useChatPanelStore = defineStore('chatPanel', (): ChatPanelStore => {
  const isOpen = ref(false)
  const isFieldWanted = ref(false)
  const setOpen = (open: boolean) => {
    isOpen.value = open
    isFieldWanted.value = open
  }
  return {
    isOpen,
    ...createPanelWidth(chatWidths),
    isFieldWanted,
    toggle: () => setOpen(!isOpen.value),
    show: () => setOpen(true),
  }
})
