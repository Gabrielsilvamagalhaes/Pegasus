import type { InjectionKey } from 'vue'
import type { ServerReading } from '../../types/monitoring/monitoring'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** Looks at the server of a session. */
export interface MonitoringService {
  /** Rejects with an error that `readCallFailure` understands. */
  readServer(id: TerminalSessionId): Promise<ServerReading>
}

/**
 * Injects the monitoring service.
 *
 * @example const service = inject(monitoringServiceKey, null)
 */
export const monitoringServiceKey: InjectionKey<MonitoringService> = Symbol('MonitoringService')
