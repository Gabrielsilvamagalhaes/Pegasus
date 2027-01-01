import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'
import type {
  PasswordLogin,
  TerminalSessionId,
  TerminalSize,
  TerminalTarget,
} from '../../types/terminal/terminal'

/** The tab of a lost session, for the one that takes its place. */
export interface LostTerminal {
  sessionId: TerminalSessionId
  size: TerminalSize
  /** Where its shell was, or empty when that is not known. */
  directory: string
}

/**
 * What is known of why a connection was lost, and the way back. Every call rejects with an
 * error `readCallFailure` understands.
 */
export interface ReconnectService {
  /**
   * Whether the session was lost because the server stopped answering
   * keepalive probes. Reading it in a render or computed follows changes.
   */
  wasUnanswered(id: TerminalSessionId): boolean
  /**
   * Opens a session on a saved host in place of the lost one. It asks the user nothing:
   * without a saved credential it rejects with `reconnect.credential_needed`, to be called
   * again with the `secret` that they typed.
   */
  reconnectHost(id: HostId, lost: LostTerminal, secret?: string): Promise<TerminalSessionId>
  /** The same for a user who asked for it: a question comes through CredentialService. */
  askAndReconnectHost(id: HostId, lost: LostTerminal): Promise<TerminalSessionId>
  /** The same for a server that is not saved. */
  reconnectTyped(login: PasswordLogin, lost: LostTerminal): Promise<TerminalSessionId>
  /** Rejects while nothing answers there. It logs in to nothing. */
  checkServer(server: Pick<TerminalTarget, 'address' | 'port'>): Promise<void>
}

/**
 * Injects the reconnect service.
 *
 * @example const service = injectRequired(reconnectServiceKey)
 */
export const reconnectServiceKey: InjectionKey<ReconnectService> = Symbol('ReconnectService')
