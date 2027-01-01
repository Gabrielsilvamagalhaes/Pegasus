import { type FailedLogin, readFailedLogin } from '../../services/reconnect/loginOutcome'
import type { LostTerminal, ReconnectService } from '../../services/reconnect/reconnectService'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import { useTerminalSizeStore } from '../../stores/terminal/useTerminalSizeStore'
import type { SessionTab } from '../../types/tabs/tab'
import type { LiveSession, TerminalSessionId } from '../../types/terminal/terminal'
import { sessionFor } from './useReconnect'
import { useUnwantedSession } from './useUnwantedSession'

/**
 * Where the credential comes from: `saved` bothers nobody, `ask` is for a user who pressed
 * a button, and a secret is what they typed.
 */
export type LoginWay = 'saved' | 'ask' | { secret: string }

/** How one try ended. */
export type LoginOutcome = { kind: 'connected' } | FailedLogin

/** Logs in again for one tab. It never rejects. */
export type LostTabLogin = (tab: SessionTab, way: LoginWay) => Promise<LoginOutcome>

/** The call that opens the session, or null for one that only the user can make. */
function useSessionCall(service: ReconnectService) {
  const credentials = useCredentialStore()
  return async (
    tab: SessionTab,
    lost: LostTerminal,
    way: LoginWay,
  ): Promise<TerminalSessionId | null> => {
    const { hostId, address, port, user, label } = tab
    const secret = typeof way === 'string' ? undefined : way.secret
    if (!hostId) {
      if (secret === undefined) return service.checkServer({ address, port }).then(() => null)
      const login = { address, port, user, label, password: secret, size: lost.size }
      return service.reconnectTyped(login, lost)
    }
    if (way !== 'ask') return service.reconnectHost(hostId, lost, secret)
    // Leaving the host earlier must not dismiss the question asked now.
    credentials.returnToHost(hostId)
    return service.askAndReconnectHost(hostId, lost)
  }
}

/** The host may have been edited since: the backend connects to what it is now. */
function useCurrentTarget() {
  const hosts = useHostStore()
  return (tab: SessionTab): Partial<LiveSession> => {
    const saved = hosts.hosts.find((host) => host.id === tab.hostId)
    if (!saved) return {}
    const { name: label, address, port, user } = saved
    return { label, address, port, user }
  }
}

/** Puts the session in its tab, which goes on with the same terminal. */
function usePlacing(terminal: TerminalService) {
  const tabs = useTabStore()
  const losses = useLostTabStore()
  const closeUnwanted = useUnwantedSession(terminal)
  const currentTarget = useCurrentTarget()
  return async (tab: SessionTab, sessionId: TerminalSessionId): Promise<void> => {
    const lost = losses.lost[tab.tabId]
    // The user may have closed the tab, or stopped it, while it connected.
    if (!lost || lost.sessionId !== tab.sessionId || lost.phase === 'stopped') {
      await closeUnwanted(sessionId)
      return
    }
    const session = { ...sessionFor(tab, sessionId), ...currentTarget(tab) }
    const moments = { lostAt: lost.lostAt, backAt: Date.now() }
    tabs.replaceSession(terminal, tab.tabId, session, moments)
  }
}

/**
 * Logs in to the server of a tab whose connection was lost, and gives the tab the new
 * session: in the folder of the lost one, and with the size the terminals have now.
 *
 * @example const outcome = await useLostTabLogin(terminal, reconnects)(tab, 'saved')
 */
export function useLostTabLogin(
  terminal: TerminalService,
  service: ReconnectService,
): LostTabLogin {
  const directories = useSessionDirectoryStore()
  const sizes = useTerminalSizeStore()
  const openSession = useSessionCall(service)
  const place = usePlacing(terminal)
  return async (tab, way) => {
    const { sessionId } = tab
    const lost = { sessionId, size: sizes.latest, directory: directories.directoryOf(sessionId) }
    try {
      const opened = await openSession(tab, lost, way)
      if (opened === null) return { kind: 'needs_secret', secretKind: 'password' }
      await place(tab, opened)
      return { kind: 'connected' }
    } catch (error) {
      return readFailedLogin(error)
    }
  }
}
