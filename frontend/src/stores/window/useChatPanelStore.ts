import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import { createPanelWidth, type PanelWidth } from './panelWidth'
import { sidePanelOpen } from './useSidePanelStore'

/** How wide the chat is at first, and how narrow and wide it can get, in pixels. */
export const chatWidths = { usual: 332, narrowest: 280, widest: 760 } as const

/** Whether the chat is on screen and how wide the user made it. */
export interface ChatPanelStore extends PanelWidth {
  isOpen: Ref<boolean>
  /** The user opened it to write. Whoever has the field takes this and the focus. */
  isFieldWanted: Ref<boolean>
  /** The keys of the dictation were pressed. Whoever has the microphone takes this. */
  isDictationWanted: Ref<boolean>
  toggle(): void
  /** Opens it, or goes to its field when it is open. */
  show(): void
  /** Opens it to speak, or ends what is being said. */
  dictate(): void
}

/** A microphone that turns on long after the keys were pressed would surprise. */
const patience = 3000

/**
 * The panel of the chat beside the terminal.
 *
 * @example const chat = useChatPanelStore(); chat.toggle()
 */
export const useChatPanelStore = defineStore('chatPanel', (): ChatPanelStore => {
  const isOpen = sidePanelOpen('chat')
  const isFieldWanted = ref(false)
  const isDictationWanted = ref(false)
  let forgetting: ReturnType<typeof setTimeout> | undefined
  const setOpen = (open: boolean) => {
    isOpen.value = open
    isFieldWanted.value = open
  }
  return {
    isOpen,
    ...createPanelWidth(chatWidths),
    isFieldWanted,
    isDictationWanted,
    toggle: () => setOpen(!isOpen.value),
    show: () => setOpen(true),
    dictate: () => {
      // An open chat keeps the focus where it is, also while it listens.
      if (!isOpen.value) setOpen(true)
      isDictationWanted.value = true
      clearTimeout(forgetting)
      forgetting = setTimeout(() => {
        isDictationWanted.value = false
      }, patience)
    },
  }
})
