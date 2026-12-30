import type { InjectionKey } from 'vue'
import type { TrayState } from '../../types/tray/trayState'
import type { Unsubscribe } from '../terminal/terminalService'

/** Pegasus in the system tray. Calls reject with an error `readCallFailure` understands. */
export interface TrayService {
  state(): Promise<TrayState>
  /** Saves whether closing the window leaves Pegasus running. */
  setKeepsRunning(keepsRunning: boolean): Promise<void>
  /** Told when the user picked the requests that wait in the menu of the icon. */
  onRequestsWanted(listener: () => void): Unsubscribe
}

/**
 * Injects the tray service.
 *
 * @example const tray = inject(trayServiceKey, null)
 */
export const trayServiceKey: InjectionKey<TrayService> = Symbol('TrayService')
