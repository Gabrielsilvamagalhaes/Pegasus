import type { Unsubscribe } from '../../terminal/terminalService'
import type { NetworkStatus } from '../networkStatus'

/** A test turns the network off and on with `turn`. */
export class FakeNetworkStatus implements NetworkStatus {
  private online = true
  private listeners = new Set<(isOnline: boolean) => void>()

  isOnline(): boolean {
    return this.online
  }

  onChange(listener: (isOnline: boolean) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  turn(isOnline: boolean): void {
    this.online = isOnline
    for (const listener of this.listeners) listener(isOnline)
  }
}
