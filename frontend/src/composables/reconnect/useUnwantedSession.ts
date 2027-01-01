import type { TerminalService } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * Returns a function that ends a session which opened when its tab no longer wanted it, as
 * after the user closed that tab. Nothing is left open.
 *
 * @example const closeUnwanted = useUnwantedSession(service); await closeUnwanted(id)
 */
export function useUnwantedSession(
  service: TerminalService,
): (id: TerminalSessionId) => Promise<void> {
  const tabs = useTabStore()
  return async (id) => {
    // The backend announces every session, so it may have a tab of its own.
    const announced = tabs.tabs.find((tab) => tab.sessionId === id)
    if (announced) await tabs.close(service, announced.tabId)
    else await service.close(id)
  }
}
