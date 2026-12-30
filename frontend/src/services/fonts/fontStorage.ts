import type { InjectionKey } from 'vue'
import { type ChosenFont, fontFamilies } from '../../types/fonts/font'
import { readStoredObject } from '../window/storedObject'

/** What someone has who never chose. */
export const defaultFont: ChosenFont = { family: 'JetBrains Mono', isInWholeWindow: false }

/** Where the font is kept between runs. */
export interface FontStorage {
  /** The default stands in for what was never saved or cannot be read. */
  load(): ChosenFont
  save(font: ChosenFont): void
}

const storageKey = 'pegasus.font'

/**
 * Keeps the font in the webview's local storage.
 *
 * @example createLocalFontStorage(window.localStorage)
 */
export function createLocalFontStorage(storage: Pick<Storage, 'getItem' | 'setItem'>): FontStorage {
  return {
    load: () => {
      const { family, isInWholeWindow } = readStoredObject(storage, storageKey)
      return {
        family: fontFamilies.find((known) => known === family) ?? defaultFont.family,
        isInWholeWindow: isInWholeWindow === true,
      }
    },
    save: (font) => storage.setItem(storageKey, JSON.stringify(font)),
  }
}

/**
 * Injects the storage of the font.
 *
 * @example const storage = injectRequired(fontStorageKey)
 */
export const fontStorageKey: InjectionKey<FontStorage> = Symbol('FontStorage')
