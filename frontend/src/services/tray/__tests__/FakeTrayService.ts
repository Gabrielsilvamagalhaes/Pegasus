import type { TrayState } from '../../../types/tray/trayState'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { TrayService } from '../trayService'

/** A tray in memory. `error` rejects a change. */
export class FakeTrayService implements TrayService {
  current: TrayState = { isAvailable: true, keepsRunning: true }
  error: Error | null = null
  private listeners = new Set<() => void>()

  async state(): Promise<TrayState> {
    return { ...this.current }
  }

  async setKeepsRunning(keepsRunning: boolean): Promise<void> {
    if (this.error) throw this.error
    this.current = { ...this.current, keepsRunning }
  }

  onRequestsWanted(listener: () => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** The user picks the requests that wait in the menu of the icon. */
  wantRequests(): void {
    for (const listener of this.listeners) listener()
  }
}
