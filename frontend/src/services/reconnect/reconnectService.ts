import type { InjectionKey } from 'vue'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What is known of why a connection was lost. */
export interface ReconnectService {
  /**
   * Whether the session was lost because the server stopped answering
   * keepalive probes. Reading it in a render or computed follows changes.
   */
  wasUnanswered(id: TerminalSessionId): boolean
}

/**
 * Injects the reconnect service.
 *
 * @example const service = injectRequired(reconnectServiceKey)
 */
export const reconnectServiceKey: InjectionKey<ReconnectService> = Symbol('ReconnectService')
