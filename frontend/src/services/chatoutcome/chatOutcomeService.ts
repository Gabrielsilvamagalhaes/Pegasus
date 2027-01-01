import type { InjectionKey } from 'vue'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import type { ChatOutcome } from '../../types/chatoutcome/chatOutcome'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Tells that an agent of the chat is done with what the user asked.
 *
 * @example const stop = service.onOutcome(({ agent }) => markUnread(agent))
 */
export interface ChatOutcomeService {
  /** Whether the desktop tells of it while the user looks elsewhere. */
  readNotices(): Promise<boolean>
  saveNotices(isEnabled: boolean): Promise<void>
  onOutcome(listener: (outcome: ChatOutcome) => void): Unsubscribe
  /** The user clicked the notification about this agent and wants its chat. */
  onWanted(listener: (agent: ChatAgentNumber) => void): Unsubscribe
}

/**
 * Injects the service of the outcomes.
 *
 * @example const service = inject(chatOutcomeServiceKey, null)
 */
export const chatOutcomeServiceKey: InjectionKey<ChatOutcomeService> = Symbol('ChatOutcomeService')
