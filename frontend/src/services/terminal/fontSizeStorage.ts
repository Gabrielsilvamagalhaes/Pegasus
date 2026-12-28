import type { InjectionKey } from 'vue'
import { createStoredNumber, type StoredNumber } from '../window/storedNumber'

/** The terminal font size, in pixels, of someone who never changed it. */
export const defaultFontSize = 14

/** Where the chosen font size, in pixels, is kept between runs. */
export type FontSizeStorage = StoredNumber

const storageKey = 'pegasus.terminal.fontSize'

/**
 * Keeps the font size in the webview's local storage. It is no secret.
 *
 * @example createLocalFontSizeStorage(window.localStorage)
 */
export function createLocalFontSizeStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): FontSizeStorage {
  return createStoredNumber(storage, storageKey)
}

/**
 * Injects the font size storage.
 *
 * @example const storage = injectRequired(fontSizeStorageKey)
 */
export const fontSizeStorageKey: InjectionKey<FontSizeStorage> = Symbol('FontSizeStorage')
