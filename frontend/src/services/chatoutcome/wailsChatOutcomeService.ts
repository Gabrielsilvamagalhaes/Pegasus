import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import { type ChatOutcome, chatOutcomeKinds } from '../../types/chatoutcome/chatOutcome'
import { readChatFailure, type SentChatFailure } from '../chat/wailsChatService'
import type { ChatOutcomeService } from './chatOutcomeService'

/** An outcome as Go sends it: the generated types are wider than ours. */
export type SentChatOutcome = Omit<ChatOutcome, 'kind' | 'failure'> & {
  kind: string
  failure: SentChatFailure | null
}

/** The functions of ChatOutcomeService in internal/app. */
export interface ChatOutcomeBindings {
  ChatNotices(): PromiseLike<boolean>
  SetChatNotices(isEnabled: boolean): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface ChatOutcomeEventSource {
  On(name: 'chat:outcome', listener: (event: { data: SentChatOutcome }) => void): () => void
  On(
    name: 'chat:wanted',
    listener: (event: { data: { agent: ChatAgentNumber } }) => void,
  ): () => void
}

function readOutcome(sent: SentChatOutcome): ChatOutcome {
  return {
    ...sent,
    // One this version does not know still leads to the chat.
    kind: chatOutcomeKinds.find((kind) => kind === sent.kind) ?? 'finished',
    failure: readChatFailure(sent.failure),
  }
}

/**
 * Creates the ChatOutcomeService that talks to the Go backend.
 *
 * @example createWailsChatOutcomeService(chatOutcomeBindings, Events)
 */
export function createWailsChatOutcomeService(
  bindings: ChatOutcomeBindings,
  events: ChatOutcomeEventSource,
): ChatOutcomeService {
  return {
    readNotices: async () => bindings.ChatNotices(),
    saveNotices: async (isEnabled) => bindings.SetChatNotices(isEnabled),
    onOutcome: (listener) => events.On('chat:outcome', ({ data }) => listener(readOutcome(data))),
    onWanted: (listener) => events.On('chat:wanted', ({ data }) => listener(data.agent)),
  }
}
