import type { TerminalSessionId } from '../terminal/terminal'

/** Who types in a terminal that an agent opened. */
export type TerminalController = 'agent' | 'user'

/** Who controls one terminal. */
export interface TerminalControl {
  sessionId: TerminalSessionId
  controller: TerminalController
  /** The agent disconnected, so there is nobody to hand the terminal back to. */
  agentGone: boolean
}
