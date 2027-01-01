import { defineStore } from 'pinia'
import { computed, effectScope, type Ref, reactive, ref, watch } from 'vue'
import { type Conversation, useConversation } from '../../composables/chat/useConversation'
import type { ChatService } from '../../services/chat/chatService'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import type { TabId } from '../../types/tabs/tab'

/**
 * Where the agent works: the tab in front, whichever it is, one tab, or nowhere yet. `gone`
 * is nowhere too, as its tab did not come back when Pegasus started.
 */
export type ChatPlaceChoice = 'front' | 'none' | 'gone' | { tabId: TabId }

/** What of the chat outlives its panel. `draft` and `choice` are of the agent in front. */
export interface ChatStore {
  /** What the user typed and did not send. */
  draft: Ref<string>
  choice: Ref<ChatPlaceChoice>
  /** What was chosen for each agent. Without an entry it is the tab in front. */
  choices: ReadonlyMap<ChatAgentNumber, ChatPlaceChoice>
  choose(agent: ChatAgentNumber, choice: ChatPlaceChoice): void
  /** The agent whose chat is the open one. */
  front: Readonly<Ref<ChatAgentNumber>>
  /** Empties the draft of an agent, which may no longer be in front, once it was sent. */
  clearDraft(agent: ChatAgentNumber, sent: string): void
  /** Puts a text that was not read before what is typed for an agent. */
  putBackDraft(agent: ChatAgentNumber, text: string): void
  /** Forgets what was typed and chosen for an agent that is closed. */
  forgetAgent(agent: ChatAgentNumber): void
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
  const front = ref<ChatAgentNumber>(1)
  const drafts = reactive(new Map<ChatAgentNumber, string>())
  const choices = reactive(new Map<ChatAgentNumber, ChatPlaceChoice>())

  function follow(service: ChatService): Conversation {
    const conversation = useConversation(service)
    const noteFront = (agent = front.value) => {
      front.value = agent
    }
    watch(() => conversation.chat.value?.agent, noteFront, { flush: 'sync', immediate: true })
    return conversation
  }
  return {
    front,
    draft: computed({
      get: () => drafts.get(front.value) ?? '',
      set: (text) => void drafts.set(front.value, text),
    }),
    choice: computed({
      get: () => choices.get(front.value) ?? 'front',
      set: (choice) => void choices.set(front.value, choice),
    }),
    choices,
    choose: (agent, choice) => void choices.set(agent, choice),
    clearDraft: (agent, sent) => {
      // What was typed since then stays.
      if (drafts.get(agent) === sent) drafts.delete(agent)
    },
    putBackDraft: (agent, text) => {
      const typed = drafts.get(agent) ?? ''
      drafts.set(agent, [text, typed].filter((part) => part.trim() !== '').join('\n'))
    },
    forgetAgent: (agent) => {
      drafts.delete(agent)
      choices.delete(agent)
    },
    conversationOf: (service) => {
      shared ??= scope.run(() => follow(service))
      if (!shared) throw new Error('chat: stopped; expected a live window')
      return shared
    },
  }
})
