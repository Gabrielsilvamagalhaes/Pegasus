import type { InjectionKey } from 'vue'
import type { Unsubscribe } from '../terminal/terminalService'

/** Whether the computer has a network at all, as far as the system knows. */
export interface NetworkStatus {
  isOnline(): boolean
  /** Told when that changes. */
  onChange(listener: (isOnline: boolean) => void): Unsubscribe
}

/**
 * Reads it from the webview.
 *
 * @example const network = createBrowserNetworkStatus(window); if (!network.isOnline()) wait()
 */
export function createBrowserNetworkStatus(
  view: Pick<Window, 'navigator' | 'addEventListener' | 'removeEventListener'>,
): NetworkStatus {
  return {
    isOnline: () => view.navigator.onLine,
    onChange: (listener) => {
      const [onOnline, onOffline] = [() => listener(true), () => listener(false)]
      view.addEventListener('online', onOnline)
      view.addEventListener('offline', onOffline)
      return () => {
        view.removeEventListener('online', onOnline)
        view.removeEventListener('offline', onOffline)
      }
    },
  }
}

/**
 * Injects the status of the network.
 *
 * @example const network = injectRequired(networkStatusKey)
 */
export const networkStatusKey: InjectionKey<NetworkStatus> = Symbol('NetworkStatus')
