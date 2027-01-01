import { type ComputedRef, computed, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { ChatAgent, ChatAgentNumber, ChatAgentsStatus } from '../../types/chatagents/chatAgent'
import { useEngineText } from '../chat/useEngineText'

/** What the agents bar tells apart: what the agent does, or that it waits for the user. */
export type AgentViewState = ChatAgent['state'] | 'asking'

/** One agent in the words of the window. */
export interface AgentView {
  number: ChatAgentNumber
  name: string
  /** What it was asked first. */
  job: string
  state: AgentViewState
  stateText: string
  /** The model and the effort it answers with, or empty while the model is not known. */
  engineText: string
  isFront: boolean
}

/** The agents of a chat that has several. */
export interface AgentTeam {
  views: readonly AgentView[]
  front: AgentView | null
  isPaused: boolean
  /** The agents the user closed and can bring back. */
  closed: readonly ChatAgentNumber[]
  /** Null while there is room for one more. */
  limit: number | null
}

/**
 * The agents of the chat as the panel shows them, or null when the user did not turn on
 * several. An agent that waits for an approval in one of its terminals says so first.
 *
 * @example const team = useAgentViews(status, waiting)
 */
export function useAgentViews(
  status: Readonly<Ref<ChatAgentsStatus | null>>,
  waiting: Readonly<Ref<readonly ApprovalRequest[]>>,
): ComputedRef<AgentTeam | null> {
  const { t, locale } = useI18n()
  const engines = useChatEngineStore()
  const engineText = useEngineText()
  const nameOf = (number: ChatAgentNumber) => t('chatagents.name', { number })

  function stateOf({ state, sessions }: ChatAgent): AgentViewState {
    const isAsking = waiting.value.some(({ sessionId }) => sessions.includes(sessionId))
    return isAsking ? 'asking' : state
  }
  function toView(agent: ChatAgent): AgentView {
    const state = stateOf(agent)
    const names = new Intl.ListFormat(locale.value).format(agent.waitsFor.map(nameOf))
    return {
      number: agent.number,
      name: nameOf(agent.number),
      job: agent.title || t('chatagents.nothingAsked'),
      state,
      stateText: t(`chatagents.states.${state}`, { names }),
      engineText: engineText(engines.offered(agent.ownEngine ?? engines.engine)),
      isFront: agent.number === status.value?.front,
    }
  }
  return computed(() => {
    if (!status.value?.isSeveral) return null
    const { agents, isPaused, max, closed } = status.value
    const views = agents.map(toView)
    const front = views.find(({ isFront }) => isFront) ?? null
    return { views, front, isPaused, closed, limit: views.length < max ? null : max }
  })
}
