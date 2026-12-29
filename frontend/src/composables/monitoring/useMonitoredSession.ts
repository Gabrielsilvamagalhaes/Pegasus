import { type ComputedRef, computed } from 'vue'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import type { ServerPlace } from '../../types/tabs/viewTab'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import { isSameServer } from './connectedServers'

/** Over which session a server can be read. */
export interface MonitoredSession {
  /** Null while no tab of the server is live. */
  sessionId: ComputedRef<TerminalSessionId | null>
  /** A tab of the server whose session ended, from which the user can connect again. */
  endedTab: ComputedRef<SessionTab | null>
}

/**
 * Finds the oldest live tab of a server, so that opening another one changes nothing.
 *
 * @example const { sessionId } = useMonitoredSession(() => props.server)
 */
export function useMonitoredSession(server: () => ServerPlace): MonitoredSession {
  const store = useTabStore()
  const own = computed(() => store.tabs.filter((tab) => isSameServer(tab, server())))
  return {
    sessionId: computed(() => own.value.find((tab) => !tab.endReason)?.sessionId ?? null),
    endedTab: computed(() => own.value.find((tab) => tab.endReason) ?? null),
  }
}
