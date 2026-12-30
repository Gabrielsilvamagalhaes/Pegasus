import {
  type ChatAgent,
  type ChatAgentNumber,
  type ChatAgentsStatus,
  chatAgentStates,
} from '../../types/chatagents/chatAgent'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import { readChatSnapshot, type SentChatSnapshot } from '../chat/wailsChatService'
import type { ChatAgentsService } from './chatAgentsService'

/** As the backend sends them: an empty list of Go is null. */
export type SentChatAgent = Omit<ChatAgent, 'state' | 'waitsFor' | 'sessions'> & {
  state: string
  waitsFor: ChatAgentNumber[] | null
  sessions: TerminalSessionId[] | null
}
export type SentChatAgentsStatus = Omit<ChatAgentsStatus, 'agents'> & {
  agents: SentChatAgent[] | null
}

/** The functions Wails generates for ChatAgentsService in internal/app. */
export interface ChatAgentsBindings {
  ChatAgents(): PromiseLike<SentChatAgentsStatus>
  SetSeveralChatAgents(isSeveral: boolean): PromiseLike<void>
  OpenChatAgent(): PromiseLike<SentChatSnapshot>
  SelectChatAgent(number: ChatAgentNumber): PromiseLike<SentChatSnapshot>
  CloseChatAgent(number: ChatAgentNumber): PromiseLike<SentChatSnapshot>
  LetChatAgentsGoOn(): PromiseLike<void>
}

/** The events after which the agents can be other ones. */
export type ChatAgentsEvent = 'chat:agents-changed' | 'terminal:ended'

/** The part of the Wails event API this service uses. */
export interface ChatAgentsEventSource {
  On(name: ChatAgentsEvent, listener: () => void): () => void
}

function readAgent(sent: SentChatAgent): ChatAgent {
  return {
    ...sent,
    // One this version does not know promises the least.
    state: chatAgentStates.find((state) => state === sent.state) ?? 'ready',
    waitsFor: sent.waitsFor ?? [],
    sessions: sent.sessions ?? [],
  }
}

/**
 * Creates the ChatAgentsService that talks to the Go backend. A session that ends by
 * itself is only told as `terminal:ended`.
 *
 * @example createWailsChatAgentsService(chatAgentsBindings, Events)
 */
export function createWailsChatAgentsService(
  bindings: ChatAgentsBindings,
  events: ChatAgentsEventSource,
): ChatAgentsService {
  return {
    status: async () => {
      const sent = await bindings.ChatAgents()
      return { ...sent, agents: (sent.agents ?? []).map(readAgent) }
    },
    onChanged: (listener) => {
      const names: ChatAgentsEvent[] = ['chat:agents-changed', 'terminal:ended']
      const subscriptions = names.map((name) => events.On(name, () => listener()))
      return () => {
        for (const unsubscribe of subscriptions) unsubscribe()
      }
    },
    setSeveral: async (isSeveral) => bindings.SetSeveralChatAgents(isSeveral),
    open: async () => readChatSnapshot(await bindings.OpenChatAgent()),
    select: async (number) => readChatSnapshot(await bindings.SelectChatAgent(number)),
    close: async (number) => readChatSnapshot(await bindings.CloseChatAgent(number)),
    letGoOn: async () => bindings.LetChatAgentsGoOn(),
  }
}
