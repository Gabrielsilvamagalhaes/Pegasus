import type { TerminalSessionId } from '../terminal/terminal'

/** Who types in a terminal that an agent opened. */
export type TerminalController = 'agent' | 'user'

/**
 * Why the user cannot hand a terminal back right now, empty when they can. Each
 * one has a text under `takeover.blocked`.
 */
export type HandBackBlock =
  '' | 'command_running' | 'other_prompt' | 'line_waiting' | 'prompt_unknown' | 'prompt_outdated'

/** Who controls one terminal. */
export interface TerminalControl {
  sessionId: TerminalSessionId
  controller: TerminalController
  /** The agent disconnected, so there is nobody to hand the terminal back to. */
  agentGone: boolean
  blocked: HandBackBlock
}
