import { nextTick } from 'vue'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** Below this the chat lies over the terminal: the width in ChatFrame.vue. */
export const coveringChat = '(max-width: 1000px)'

/** What leads from the chat to the terminal a line is about. */
export interface SessionReveal {
  /** Whether the session still has a tab. */
  canReveal(id: TerminalSessionId): boolean
  /** Shows the tab and leaves the focus where it was, on what was pressed. */
  reveal(id: TerminalSessionId): Promise<void>
}

/**
 * Brings the tab of a session to the front from the chat. A terminal that comes to the
 * front takes the keys, and one with a request has buttons that approve it: neither may
 * get an Enter that was meant for the chat, so the focus comes back.
 *
 * @example const { reveal } = useSessionReveal(); void reveal(item.sessionId)
 */
export function useSessionReveal(target: Window = window): SessionReveal {
  const tabs = useTabStore()
  const panel = useChatPanelStore()
  const tabOf = (id: TerminalSessionId) => tabs.tabs.find(({ sessionId }) => sessionId === id)
  return {
    canReveal: (id) => tabOf(id) !== undefined,
    reveal: async (id) => {
      const tab = tabOf(id)
      if (!tab) return
      const pressed = target.document.activeElement
      tabs.activate(tab.tabId)
      // The button in the header takes the focus when the chat closes: see ChatToggle.vue.
      if (target.matchMedia(coveringChat).matches) panel.isOpen = false
      await nextTick()
      if (panel.isOpen && pressed instanceof HTMLElement) pressed.focus()
    },
  }
}
