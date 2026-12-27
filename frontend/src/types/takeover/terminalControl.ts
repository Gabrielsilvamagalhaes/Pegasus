import type { TerminalSessionId } from '../terminal/terminal'

/** Who types in a terminal that an agent opened, or that the user shares with one. */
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
  /**
   * Nobody is there to hand the terminal back to: the agent disconnected, or the user
   * stopped sharing the terminal.
   */
  agentGone: boolean
  blocked: HandBackBlock
}
