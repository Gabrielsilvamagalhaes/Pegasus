import type { InjectionKey } from 'vue'

/** The terminal font size, in pixels, of someone who never changed it. */
export const defaultFontSize = 14

/** Where the chosen font size is kept between runs. */
export interface FontSizeStorage {
  /** Null when nothing was saved or what was saved is not a number. */
  load(): number | null
  save(pixels: number): void
}

const storageKey = 'pegasus.terminal.fontSize'

/**
 * Keeps the font size in the webview's local storage. It is no secret.
 *
 * @example createLocalFontSizeStorage(window.localStorage)
 */
export function createLocalFontSizeStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): FontSizeStorage {
  return {
    load: () => {
      const saved = Number.parseInt(storage.getItem(storageKey) ?? '', 10)
      return Number.isNaN(saved) ? null : saved
    },
    save: (pixels) => storage.setItem(storageKey, String(pixels)),
  }
}

/**
 * Injects the font size storage.
 *
 * @example const storage = injectRequired(fontSizeStorageKey)
 */
export const fontSizeStorageKey: InjectionKey<FontSizeStorage> = Symbol('FontSizeStorage')
