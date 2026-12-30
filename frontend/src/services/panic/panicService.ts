import type { InjectionKey } from 'vue'
import type { PanicStatus } from '../../types/panic/panic'
import type { Unsubscribe } from '../terminal/terminalService'

/** The panic button. Calls reject with an error `readCallFailure` understands. */
export interface PanicService {
  status(): Promise<PanicStatus>
  /** Stops the agent. It stays blocked even when this rejects because saving failed. */
  block(): Promise<void>
  unblock(): Promise<void>
  /** Sends Ctrl+C to the tabs the agent opened and returns how many got it. */
  interruptAgentSessions(): Promise<number>
  /** Told after every block and unblock, also those from the system tray. */
  onChanged(listener: () => void): Unsubscribe
  /** Told when the user wants to allow the agent again from the system tray. */
  onAllowWanted(listener: () => void): Unsubscribe
}

/**
 * Injects the panic service.
 *
 * @example const service = inject(panicServiceKey, null)
 */
export const panicServiceKey: InjectionKey<PanicService> = Symbol('PanicService')
