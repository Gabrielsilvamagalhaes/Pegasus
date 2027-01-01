import { type ComputedRef, computed, type Ref, ref, shallowRef } from 'vue'
import type { ApprovalService } from '../../services/approval/approvalService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import { useChatStore } from '../../stores/chat/useChatStore'
import { useChatAgentsStore } from '../../stores/chatagents/useChatAgentsStore'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import { useWaitingApprovals } from '../approval/useWaitingApprovals'
import type { Conversation } from '../chat/useConversation'
import { type AgentTeam, type AgentView, useAgentViews } from './useAgentViews'
import { type FrontEngine, useFrontEngine } from './useFrontEngine'
import { type RestingAgents, useRestingAgents } from './useRestingAgents'

/** The agents of the chat and what the user does with them. */
export interface AgentTeamActions {
  /** Null when the user did not turn on several agents. */
  team: ComputedRef<AgentTeam | null>
  /** What the agent in front answers with. */
  engine: FrontEngine
  /** What to say of agents that were cut off when Pegasus closed, or null. */
  resting: ComputedRef<RestingAgents | null>
  /** Why the agents could not go on, or null. */
  goOnFailure: Readonly<Ref<CallFailure | null>>
  /** The agent the user is asked about before it is closed, or null. */
  closing: Readonly<Ref<AgentView | null>>
  /** The agents that would lose what they do now. */
  working: ComputedRef<readonly ChatAgentNumber[]>
  open(): Promise<void>
  /** Brings back an agent the user closed. */
  reopen(number: ChatAgentNumber): Promise<void>
  select(number: ChatAgentNumber): Promise<void>
  /** Closes an agent, after a question when it still works. */
  close(view: AgentView): Promise<void>
  confirmClose(): Promise<void>
  keep(): void
  letGoOn(): Promise<void>
  /** Says no more of agents that were cut off. They wait on. */
  dismissResting(): void
}

/** What an agent does that would be lost with it. */
const busyStates: readonly AgentView['state'][] = ['working', 'waiting', 'asking']

/**
 * Follows the agents of the chat. Whatever brings another one to the front goes through
 * the conversation, which shows its chat and says what went wrong. `onClosed` hears of an
 * agent that is gone.
 *
 * @example const { team, open, select } = useAgentTeam(service, conversation, approvals)
 */
export function useAgentTeam(
  service: ChatAgentsService | null,
  conversation: Pick<Conversation, 'goTo'>,
  approvals: ApprovalService,
  onClosed: (number: ChatAgentNumber) => void = () => {},
): AgentTeamActions {
  const chats = useChatStore()
  const status = service ? useChatAgentsStore().statusOf(service) : shallowRef(null)
  const team = useAgentViews(status, useWaitingApprovals(approvals))
  const agentsStore = useChatAgentsStore()
  const goOnFailure = shallowRef<CallFailure | null>(null)
  const closing = shallowRef<AgentView | null>(null)
  const isChanging = ref(false)

  /** A second click must not open two agents, nor close the one beside. */
  async function once(change: (agents: ChatAgentsService) => Promise<void>): Promise<void> {
    if (!service || isChanging.value) return
    isChanging.value = true
    await change(service)
    isChanging.value = false
  }
  const end = (number: ChatAgentNumber) =>
    once(async (agents) => {
      if (!(await conversation.goTo(() => agents.close(number)))) return
      chats.forgetAgent(number)
      onClosed(number)
    })

  return {
    team,
    engine: useFrontEngine(service, status),
    resting: useRestingAgents(status),
    goOnFailure,
    closing,
    working: computed(() =>
      (team.value?.views ?? [])
        .filter(({ state }) => busyStates.includes(state))
        .map(({ number }) => number),
    ),
    open: () => once(async (agents) => void (await conversation.goTo(() => agents.open()))),
    reopen: (number) =>
      once(async (agents) => void (await conversation.goTo(() => agents.reopen(number)))),
    select: async (number) => {
      if (service) await conversation.goTo(() => service.select(number))
    },
    close: async (view) => {
      if (busyStates.includes(view.state)) closing.value = view
      else await end(view.number)
    },
    confirmClose: async () => {
      const view = closing.value
      closing.value = null
      if (view) await end(view.number)
    },
    keep: () => {
      closing.value = null
    },
    letGoOn: async () => {
      goOnFailure.value = null
      await service?.letGoOn().catch((error: unknown) => {
        goOnFailure.value = readCallFailure(error)
      })
    },
    dismissResting: () => {
      agentsStore.isRestDismissed = true
    },
  }
}
