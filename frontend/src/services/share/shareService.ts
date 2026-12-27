import type { InjectionKey } from 'vue'
import type { ShareAgent, ShareAgentId, TabChoice } from '../../types/share/share'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * How the user shares their own tabs with an agent. Which tabs are shared comes
 * from the `TakeoverService`, see `useSharedTab`. Only a gesture of the user may
 * cause a call that changes something. Calls reject with an error `readCallFailure`
 * understands.
 */
export interface ShareService {
  /** The connected agents. Rejects with the reason when the tab cannot be shared. */
  listAgents(id: TerminalSessionId): Promise<ShareAgent[]>
  /** The user stays in control of the terminal. */
  share(id: TerminalSessionId, agent: ShareAgentId): Promise<void>
  /** Takes the tab from its agent at once, and leaves it open. */
  stop(id: TerminalSessionId): Promise<void>
  /** What to choose from in the request of an agent that is shown in `anchor`. */
  offeredTabs(anchor: TerminalSessionId): Promise<TabChoice>
  /** Has that request be about another tab. It shares nothing. */
  chooseTab(anchor: TerminalSessionId, chosen: TerminalSessionId): Promise<void>
}

/**
 * Injects the share service.
 *
 * @example const service = injectRequired(shareServiceKey)
 */
export const shareServiceKey: InjectionKey<ShareService> = Symbol('ShareService')
