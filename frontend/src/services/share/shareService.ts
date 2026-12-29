import type { InjectionKey } from 'vue'
import type { TabAccess } from '../../types/share/share'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * Which tabs of the user the agent can use. In which of them it works comes from the
 * `TakeoverService`, see `useSharedTab`. Calls reject with an error `readCallFailure`
 * understands.
 */
export interface ShareService {
  tabAccess(id: TerminalSessionId): Promise<TabAccess>
  /**
   * Keeps the tab from every agent, at once also from the one that works in it, or opens
   * it to them again. Only a gesture of the user may cause the call.
   */
  setPrivate(id: TerminalSessionId, isPrivate: boolean): Promise<void>
  /**
   * Says which session is on screen, or null for none. An agent that opens a session on
   * its host gets that one.
   */
  noteShownTab(id: TerminalSessionId | null): Promise<void>
}

/**
 * Injects the share service.
 *
 * @example const service = injectRequired(shareServiceKey)
 */
export const shareServiceKey: InjectionKey<ShareService> = Symbol('ShareService')
