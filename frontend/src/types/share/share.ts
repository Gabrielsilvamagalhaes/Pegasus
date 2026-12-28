import type { AgentClient } from '../agentclients/agentClient'
import type { TerminalSessionId } from '../terminal/terminal'

/** A tab of the user that an agent could get. */
export interface OfferedTab {
  id: TerminalSessionId
  /** Whether a command runs in it. */
  isBusy: boolean
}

/** Who asks for a tab, and the tabs the user can choose from. */
export interface AttachQuestion {
  agent: AgentClient
  tabs: OfferedTab[]
}
