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

/** A tab of the user that an agent could get. */
export interface OfferedTab {
  id: TerminalSessionId
  /** Whether a command runs in it. */
  isBusy: boolean
}

/** Who asks for a tab, and the tabs the user can choose from. */
export interface AttachQuestion {
  agent: ShareAgent
  tabs: OfferedTab[]
}
