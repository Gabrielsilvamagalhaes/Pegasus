import { type ComputedRef, computed, inject, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { chatAgentsServiceKey } from '../../services/chatagents/chatAgentsService'
import { useChatAgentsStore } from '../../stores/chatagents/useChatAgentsStore'
import type { ChatAgent } from '../../types/chatagents/chatAgent'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * The name of an agent of the chat, or empty: when there are not several, or when it is an
 * agent outside of the chat.
 *
 * @example const name = useChatAgentName((agent) => isRequestOfAgent(request, agent))
 */
export function useChatAgentName(isMeant: (agent: ChatAgent) => boolean): ComputedRef<string> {
  const { t } = useI18n()
  // Optional: a window built without the service names no agent and still works.
  const service = inject(chatAgentsServiceKey, null)
  const status = service ? useChatAgentsStore().statusOf(service) : shallowRef(null)
  return computed(() => {
    if (!status.value?.isSeveral) return ''
    const agent = status.value.agents.find(isMeant)
    return agent ? t('chatagents.name', { number: agent.number }) : ''
  })
}

/**
 * The name of the agent of the chat that works in a terminal, or empty as above.
 *
 * @example const name = useSessionAgentName(() => props.tab.sessionId)
 */
export function useSessionAgentName(sessionId: () => TerminalSessionId): ComputedRef<string> {
  return useChatAgentName(({ sessions }) => sessions.includes(sessionId()))
}
