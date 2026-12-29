import { defineStore } from 'pinia'
import { effectScope, type Ref, ref } from 'vue'
import { type Conversation, useConversation } from '../../composables/chat/useConversation'
import type { ChatService } from '../../services/chat/chatService'
import type { TabId } from '../../types/tabs/tab'

/** Where the agent works: the tab in front, whichever it is, one tab, or nowhere yet. */
export type ChatPlaceChoice = 'front' | 'none' | { tabId: TabId }

/** What of the chat outlives its panel. */
export interface ChatStore {
  /** What the user typed and did not send. */
  draft: Ref<string>
  choice: Ref<ChatPlaceChoice>
  /** Follows the chat for the first caller. Later ones share it. */
  conversationOf(service: ChatService): Conversation
}

/**
 * The open chat and what is typed in it. It lives as long as the window, so that closing
 * the panel loses neither a word nor an answer.
 *
 * @example const { chat, send } = useChatStore().conversationOf(service)
 */
export const useChatStore = defineStore('chat', (): ChatStore => {
  // Detached: the panel comes and goes.
  const scope = effectScope(true)
  let shared: Conversation | undefined
  return {
    draft: ref(''),
    choice: ref<ChatPlaceChoice>('front'),
    conversationOf: (service) => {
      shared ??= scope.run(() => useConversation(service))
      if (!shared) throw new Error('chat: stopped; expected a live window')
      return shared
    },
  }
})
