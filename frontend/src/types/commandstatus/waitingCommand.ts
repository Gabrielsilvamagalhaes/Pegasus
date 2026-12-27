import type { TerminalSessionId } from '../terminal/terminal'

/** Whether the command the agent runs in a session may be waiting for input. */
export interface WaitingCommand {
  sessionId: TerminalSessionId
  waiting: boolean
}
