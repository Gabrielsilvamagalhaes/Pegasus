import type { InjectionKey } from 'vue'
import type { AlertLimits, ServerAlert, ServerLimits } from '../../types/serveralert/serverAlert'
import type { TerminalTarget } from '../../types/terminal/terminal'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Knows which connected servers are above their limits. Calls reject with an error that
 * `readCallFailure` understands.
 */
export interface ServerAlertService {
  list(): Promise<ServerAlert[]>
  limitsOf(server: TerminalTarget): Promise<ServerLimits>
  /** Saves the limits of every server without its own. */
  saveShared(limits: AlertLimits): Promise<void>
  /** Saves limits that count for this server only. */
  saveOwn(server: TerminalTarget, limits: AlertLimits): Promise<void>
  /** Has the server follow the limits of every server again. */
  useShared(server: TerminalTarget): Promise<void>
  /** Whether the desktop tells of an alert. */
  readNotices(): Promise<boolean>
  saveNotices(isEnabled: boolean): Promise<void>
  /** Told when the alerts or the limits are to be read again. */
  onChanged(listener: () => void): Unsubscribe
  /** Told of alerts that the window is to show, each once. */
  onRaised(listener: (alerts: ServerAlert[]) => void): Unsubscribe
}

/**
 * Injects the service of the server alerts.
 *
 * @example const service = inject(serverAlertServiceKey, null)
 */
export const serverAlertServiceKey: InjectionKey<ServerAlertService> = Symbol('ServerAlertService')
