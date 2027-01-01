import type { InjectionKey } from 'vue'
import { readStoredObject } from '../window/storedObject'

/** Where it is kept between runs whether lost connections come back by themselves. */
export interface AutoReconnectStorage {
  /** True for someone who never changed it. */
  load(): boolean
  save(isOn: boolean): void
}

const storageKey = 'pegasus.reconnect'

/**
 * Keeps the choice in the webview's local storage. It is no secret.
 *
 * @example createLocalAutoReconnectStorage(window.localStorage)
 */
export function createLocalAutoReconnectStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): AutoReconnectStorage {
  return {
    load: () => readStoredObject(storage, storageKey).isAutomatic !== false,
    save: (isOn) => storage.setItem(storageKey, JSON.stringify({ isAutomatic: isOn })),
  }
}

/**
 * Injects the storage of that choice.
 *
 * @example const storage = injectRequired(autoReconnectStorageKey)
 */
export const autoReconnectStorageKey: InjectionKey<AutoReconnectStorage> =
  Symbol('AutoReconnectStorage')
