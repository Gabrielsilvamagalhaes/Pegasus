import type { InjectionKey } from 'vue'

/** Where it is kept whether Pegasus opens with its animation. */
export interface OpeningStorage {
  /** On for who never chose. */
  load(): boolean
  save(isOn: boolean): void
}

/** Read by bootOpening.ts, which can import nothing. */
const storageKey = 'pegasus.opening'

/**
 * Keeps the choice in the webview's local storage.
 *
 * @example createLocalOpeningStorage(window.localStorage)
 */
export function createLocalOpeningStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): OpeningStorage {
  return {
    load: () => storage.getItem(storageKey) !== 'off',
    save: (isOn) => storage.setItem(storageKey, isOn ? 'on' : 'off'),
  }
}

/**
 * Injects the storage of the choice.
 *
 * @example const storage = injectRequired(openingStorageKey)
 */
export const openingStorageKey: InjectionKey<OpeningStorage> = Symbol('OpeningStorage')
