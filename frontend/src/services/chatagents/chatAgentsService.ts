import type { InjectionKey } from 'vue'
import type { ChatSnapshot } from '../../types/chat/chat'
import type { ChatEngine } from '../../types/chat/chatEngine'
import type { ChatAgentNumber, ChatAgentsStatus } from '../../types/chatagents/chatAgent'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * The agents of the chat when the user has several. Those that return a chat bring it to
 * the front. Every call rejects with an error that `readCallFailure` understands.
 */
export interface ChatAgentsService {
  status(): Promise<ChatAgentsStatus>
  /** Tells that `status` would answer something else. */
  onChanged(listener: () => void): Unsubscribe
  /** Turns the experiment on or off. Off closes every agent but the one in front. */
  setSeveral(isSeveral: boolean): Promise<void>
  /** Lets agents open others, or keeps that to the user. */
  setOpening(canOpen: boolean): Promise<void>
  /** Gives one agent a model and an effort of its own. */
  chooseEngine(number: ChatAgentNumber, engine: ChatEngine): Promise<void>
  open(): Promise<ChatSnapshot>
  /** Brings back an agent the user closed, with its chat. */
  reopen(number: ChatAgentNumber): Promise<ChatSnapshot>
  select(number: ChatAgentNumber): Promise<ChatSnapshot>
  /** Ends an agent, also in the middle of its work. */
  close(number: ChatAgentNumber): Promise<ChatSnapshot>
  /**
   * Delivers what the agents wrote to each other after they were paused, and lets those go
   * on that were cut off when Pegasus closed.
   */
  letGoOn(): Promise<void>
  /** Whether the chat and its agents come back when Pegasus starts. */
  reopensChat(): Promise<boolean>
  setReopensChat(isOn: boolean): Promise<void>
}

/**
 * Injects the service of the agents in the chat.
 *
 * @example const service = inject(chatAgentsServiceKey, null)
 */
export const chatAgentsServiceKey: InjectionKey<ChatAgentsService> = Symbol('ChatAgentsService')
