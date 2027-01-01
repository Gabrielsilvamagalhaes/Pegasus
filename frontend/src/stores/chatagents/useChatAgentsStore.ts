import { defineStore } from 'pinia'
import { effectScope, ref, type ShallowRef, shallowRef } from 'vue'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import type { ChatAgentsStatus } from '../../types/chatagents/chatAgent'

/** The agents of the chat, or null until the backend answered. */
export type FollowedChatAgents = Readonly<ShallowRef<ChatAgentsStatus | null>>

function followStatus(service: ChatAgentsService): FollowedChatAgents {
  const status = shallowRef<ChatAgentsStatus | null>(null)
  let lastAsked = 0

  /** Answers can overtake each other: only the one to the last question counts. */
  async function ask(): Promise<void> {
    lastAsked += 1
    const asked = lastAsked
    try {
      const answer = await service.status()
      if (asked === lastAsked) status.value = answer
    } catch (error) {
      console.info(JSON.stringify({ event: 'chat_agents_unread', reason: String(error) }))
    }
  }
  service.onChanged(() => void ask())
  void ask()
  return status
}

/**
 * The agents of the chat. The panel, the tabs and the settings show them, and share what
 * one of them asked the backend.
 *
 * @example const status = useChatAgentsStore().statusOf(service)
 */
export const useChatAgentsStore = defineStore('chatAgents', () => {
  // Detached: it outlives the component that asks first.
  const scope = effectScope(true)
  let shared: FollowedChatAgents | undefined
  function statusOf(service: ChatAgentsService): FollowedChatAgents {
    shared ??= scope.run(() => followStatus(service))
    if (!shared) throw new Error('chat agents: stopped; expected a live window')
    return shared
  }
  /** Whether the user does not want to hear now of agents that were cut off. */
  const isRestDismissed = ref(false)
  return { statusOf, isRestDismissed }
})
