import type { Unsubscribe } from '../../terminal/terminalService'
import type { WindowCloseService } from '../windowCloseService'

/** Lets a test play the closing window with `requestClose`. */
export class FakeWindowCloseService implements WindowCloseService {
  confirmed = 0
  private listeners = new Set<(activeSessions: number) => void>()

  onCloseRequested(listener: (activeSessions: number) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  async confirmClose(): Promise<void> {
    this.confirmed++
  }

  requestClose(activeSessions: number): void {
    for (const listener of this.listeners) listener(activeSessions)
  }
}
