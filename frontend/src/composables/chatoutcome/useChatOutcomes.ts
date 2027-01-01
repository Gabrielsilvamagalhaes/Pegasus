import { onScopeDispose, shallowRef, watch } from 'vue'
import type { ChatService } from '../../services/chat/chatService'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import type { ChatOutcomeService } from '../../services/chatoutcome/chatOutcomeService'
import { useChatStore } from '../../stores/chat/useChatStore'
import { useChatAgentsStore } from '../../stores/chatagents/useChatAgentsStore'
import { useChatOutcomeStore } from '../../stores/chatoutcome/useChatOutcomeStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'

/** The services an outcome comes from and leads to. */
export interface ChatOutcomeServices {
  outcomes: ChatOutcomeService
  chat: ChatService
  /** Null in a window without the experiment. */
  agents: ChatAgentsService | null
}

/** Leads to what the agents finished. */
export interface ChatOutcomes {
  /** Opens the chat of an agent, and brings that agent to the front. */
  show(agent: ChatAgentNumber): Promise<void>
}

/**
 * Notes what the agents finish while the user does not see it. A chat that is open counts
 * as seen, and is read by opening it.
 *
 * @example const { show } = useChatOutcomes({ outcomes, chat, agents })
 */
export function useChatOutcomes({ outcomes, chat, agents }: ChatOutcomeServices): ChatOutcomes {
  const store = useChatOutcomeStore()
  const panel = useChatPanelStore()
  const chats = useChatStore()
  const conversation = chats.conversationOf(chat)
  const status = agents ? useChatAgentsStore().statusOf(agents) : shallowRef(null)
  const isSeen = (agent: ChatAgentNumber) => panel.isOpen && chats.front === agent

  async function show(agent: ChatAgentNumber): Promise<void> {
    const isOpenAgent = status.value?.agents.some(({ number }) => number === agent)
    if (agents && isOpenAgent && chats.front !== agent) {
      await conversation.goTo(() => agents.select(agent))
    }
    panel.show()
  }

  onScopeDispose(
    outcomes.onOutcome((outcome) => {
      // The open chat has the question about a pause, whichever agent is in front.
      if (isSeen(outcome.agent) || (panel.isOpen && outcome.kind === 'paused')) return
      store.add(outcome)
      if (!panel.isOpen && !outcome.isOnDesktop) store.tell(outcome)
    }),
  )
  onScopeDispose(outcomes.onWanted((agent) => void show(agent)))
  watch(
    () => (panel.isOpen ? chats.front : null),
    (agent) => {
      if (agent === null) return
      store.dismiss()
      store.read(agent)
    },
  )
  watch(status, (now) => {
    if (!now) return
    // One that came back with an earlier chat took the number of another agent.
    const stayed = now.agents.filter(({ number }) => !now.cameBack.includes(number))
    store.keepOnly(stayed.map(({ number }) => number))
  })
  return { show }
}
