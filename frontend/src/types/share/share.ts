import type { TerminalSessionId } from '../terminal/terminal'

/** Identifies one connected agent, as the audit log shows it. */
export type ShareAgentId = string

/** A connected agent that a tab can be shared with. */
export interface ShareAgent {
  id: ShareAgentId
  /** Milliseconds since 1970. */
  connectedAt: number
  /** How many live sessions it has. */
  sessions: number
}

/** The tabs an agent could get by one request, and the one the user chose. */
export interface TabChoice {
  tabs: TerminalSessionId[]
  /** Empty until the user chose. */
  chosen: TerminalSessionId
}
