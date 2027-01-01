import { onScopeDispose } from 'vue'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'

/**
 * Gives a tab to every session the backend has or opens, so that one opened
 * without the screen shows up too. It never changes the tab on screen.
 *
 * @example useSessionSync(injectRequired(terminalServiceKey))
 */
export function useSessionSync(service: TerminalService): void {
  const tabs = useTabStore()
  onScopeDispose(
    service.onOpened((session) => {
      // Whoever reconnects puts it there: a tab of its own would take its first output.
      const isAwaited = tabs.tabs.some(({ sessionId }) => sessionId === session.replaces)
      if (!isAwaited) tabs.adopt(service, session)
    }),
  )
  service
    .listSessions()
    .then((sessions) => {
      for (const session of sessions) tabs.adopt(service, session)
    })
    .catch((error) => {
      console.info(JSON.stringify({ event: 'session_list_failed', reason: String(error) }))
    })
}
