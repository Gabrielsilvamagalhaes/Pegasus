import type { InjectionKey } from 'vue'
import { createStoredNumber, type StoredNumber } from './storedNumber'

/** Where the width of the panel of services, in pixels, is kept between runs. */
export type SystemdWidthStorage = StoredNumber

/**
 * Keeps the width of the panel of services in the webview's local storage.
 *
 * @example createLocalSystemdWidthStorage(window.localStorage)
 */
export function createLocalSystemdWidthStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): SystemdWidthStorage {
  return createStoredNumber(storage, 'pegasus.services.width')
}

/**
 * Injects the storage of the width of the panel of services.
 *
 * @example const storage = inject(systemdWidthStorageKey, null)
 */
export const systemdWidthStorageKey: InjectionKey<SystemdWidthStorage> =
  Symbol('SystemdWidthStorage')
