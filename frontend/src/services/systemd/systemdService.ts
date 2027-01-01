import type { InjectionKey } from 'vue'
import type { SystemdChange, SystemdOutcome, SystemdOverview } from '../../types/systemd/systemd'
import type { TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'

/**
 * The services of the server of a session, which systemd runs. Every call rejects with an
 * error that `readCallFailure` understands.
 */
export interface SystemdService {
  overview(id: TerminalSessionId): Promise<SystemdOverview>
  /**
   * Settles once systemd did it and, after a start, once the service had some seconds to
   * fail. Rejects with "systemd.needs_password" where sudo wants one that is not saved.
   */
  change(id: TerminalSessionId, change: SystemdChange): Promise<SystemdOutcome>
  /** Opens the log of a service as a session, which no agent can use at first. */
  followLogs(
    id: TerminalSessionId,
    unit: string,
    name: string,
    size: TerminalSize,
  ): Promise<TerminalSessionId>
}

/**
 * Injects the service of systemd.
 *
 * @example const service = inject(systemdServiceKey, null)
 */
export const systemdServiceKey: InjectionKey<SystemdService> = Symbol('SystemdService')
