import type { InjectionKey } from 'vue'
import type { AgentClient, AgentClientId } from '../../types/agentclients/agentClient'
import type { AttachQuestion } from '../../types/share/share'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * How the user shares their own tabs with an agent. Which tabs are shared comes
 * from the `TakeoverService`, see `useSharedTab`. Only a gesture of the user may
 * cause a call that changes something. Calls reject with an error `readCallFailure`
 * understands.
 */
export interface ShareService {
  /** The connected agents. Rejects with the reason when the tab cannot be shared. */
  listAgents(id: TerminalSessionId): Promise<AgentClient[]>
  /** The user stays in control of the terminal. */
  share(id: TerminalSessionId, agent: AgentClientId): Promise<void>
  /** Takes the tab from its agent at once, and leaves it open. */
  stop(id: TerminalSessionId): Promise<void>
  /**
   * What the request of an agent that is shown in `anchor` is about. The approval then
   * names the tab: `ApprovalService.approveTab`.
   */
  offeredTabs(anchor: TerminalSessionId): Promise<AttachQuestion>
}

/**
 * Injects the share service.
 *
 * @example const service = injectRequired(shareServiceKey)
 */
export const shareServiceKey: InjectionKey<ShareService> = Symbol('ShareService')
