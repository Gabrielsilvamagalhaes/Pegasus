import type { ChatFailure } from '../chat/chat'
import type { ChatAgentNumber } from '../chatagents/chatAgent'

/** How what the user waits for came to rest. OutcomeKind in internal/chat. */
export const chatOutcomeKinds = ['finished', 'failed', 'paused'] as const
export type ChatOutcomeKind = (typeof chatOutcomeKinds)[number]

/** An agent finished, could not, or all wait for the user. */
export interface ChatOutcome {
  kind: ChatOutcomeKind
  /** The one that ended, or the one in front when all are paused. */
  agent: ChatAgentNumber
  isOneOfSeveral: boolean
  /** The title of its chat. */
  title: string
  /** The host the user asked about, or empty. */
  hostName: string
  failure: ChatFailure | null
  /** Whether a notification told the user already. */
  isOnDesktop: boolean
}
