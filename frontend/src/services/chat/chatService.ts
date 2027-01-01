import type { InjectionKey } from 'vue'
import type {
  ChatChange,
  ChatId,
  ChatMessage,
  ChatSnapshot,
  ChatSummary,
  ChatWaitingId,
  ClaudeSignIn,
} from '../../types/chat/chat'
import type { ChatModel } from '../../types/chat/chatEngine'
import type { ChatSkill } from '../../types/chat/chatSkill'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * The chat with the agent. One chat is open at a time. Every call rejects with an error
 * that `readCallFailure` understands.
 */
export interface ChatService {
  current(): Promise<ChatSnapshot>
  onChanged(listener: (change: ChatChange) => void): Unsubscribe
  /** Runs `claude`, so ask on demand. */
  signIn(): Promise<ClaudeSignIn>
  /** The models the user can choose, the default first. Runs `claude` too. */
  models(): Promise<ChatModel[]>
  /** What a message can begin with. Runs `claude` too. */
  skills(): Promise<ChatSkill[]>
  /**
   * Resolves once the message is on its way, or waits for an agent that works. Nothing was
   * sent when it rejects.
   */
  send(message: ChatMessage): Promise<void>
  /** Takes a message back that waits. Rejects when the agent read it meanwhile. */
  takeBack(id: ChatWaitingId): Promise<void>
  /** Interrupts the agent, so that it reads a message that waits at once. */
  sendNow(id: ChatWaitingId): Promise<void>
  /** Asks for the end of the answer. The end itself comes as a change. */
  stop(): Promise<void>
  /** Leaves the open chat, which ends its answer, and returns an empty one. */
  startNew(): Promise<ChatSnapshot>
  /** The latest first. */
  earlier(): Promise<ChatSummary[]>
  open(id: ChatId): Promise<ChatSnapshot>
  /** Opens it also when that ends the work of an agent, for which `open` fails. */
  openInstead(id: ChatId): Promise<ChatSnapshot>
  /** Deletes a chat for good and returns the open one. */
  remove(id: ChatId): Promise<ChatSnapshot>
}

/**
 * Injects the chat service.
 *
 * @example const service = inject(chatServiceKey, null)
 */
export const chatServiceKey: InjectionKey<ChatService> = Symbol('ChatService')
