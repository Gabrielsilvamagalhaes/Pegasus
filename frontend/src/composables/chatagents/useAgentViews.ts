import { type ComputedRef, computed, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import { useChatOutcomeStore } from '../../stores/chatoutcome/useChatOutcomeStore'
import type { ApprovalRequest } from '../../types/approval/approval'
import type { ChatAgent, ChatAgentNumber, ChatAgentsStatus } from '../../types/chatagents/chatAgent'
import { useEngineText } from '../chat/useEngineText'
import { isRequestOfAgent } from './isRequestOfAgent'
import { useAgentNames } from './useAgentNames'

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
  /** What it finished and the user has not looked at, or null. */
  news: 'answer' | 'failure' | null
}

/** The agents of a chat that has several. */
export interface AgentTeam {
  views: readonly AgentView[]
  front: AgentView | null
  isPaused: boolean
  /** The agents that came back with the chat, until the user writes. */
  cameBack: readonly ChatAgentNumber[]
  /** The agents the user closed and can bring back. */
  closed: readonly ChatAgentNumber[]
  /** Null while there is room for one more. */
  limit: number | null
}

/**
 * The agents of the chat as the panel shows them, or null when the user did not turn on
 * several. An agent that waits for an approval says so first.
 *
 * @example const team = useAgentViews(status, waiting)
 */
export function useAgentViews(
  status: Readonly<Ref<ChatAgentsStatus | null>>,
  waiting: Readonly<Ref<readonly ApprovalRequest[]>>,
): ComputedRef<AgentTeam | null> {
  const { t } = useI18n()
  const outcomes = useChatOutcomeStore()
  const engines = useChatEngineStore()
  const engineText = useEngineText()
  const namesOf = useAgentNames()

  function stateOf(agent: ChatAgent): AgentViewState {
    const isAsking = waiting.value.some((request) => isRequestOfAgent(request, agent))
    return isAsking ? 'asking' : agent.state
  }
  /** An agent that works again says so, and has news once it is done. */
  function newsOf({ number, state }: ChatAgent): AgentView['news'] {
    if (!outcomes.unread.has(number)) return null
    if (state === 'done') return 'answer'
    return state === 'failed' ? 'failure' : null
  }
  function toView(agent: ChatAgent): AgentView {
    const state = stateOf(agent)
    const news = newsOf(agent)
    const names = namesOf(agent.waitsFor)
    return {
      number: agent.number,
      name: namesOf([agent.number]),
      job: agent.title || t('chatagents.nothingAsked'),
      state,
      stateText: news ? t('chatoutcome.answer') : t(`chatagents.states.${state}`, { names }),
      news,
      engineText: engineText(engines.offered(agent.ownEngine ?? engines.engine)),
      isFront: agent.number === status.value?.front,
    }
  }
  return computed(() => {
    if (!status.value?.isSeveral) return null
    const { agents, isPaused, max, closed, cameBack } = status.value
    const views = agents.map(toView)
    const front = views.find(({ isFront }) => isFront) ?? null
    return { views, front, isPaused, closed, cameBack, limit: views.length < max ? null : max }
  })
}
