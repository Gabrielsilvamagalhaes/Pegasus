import type { InjectionKey } from 'vue'
import {
  type HexColor,
  type Theme,
  type ThemeId,
  terminalColorNames,
  windowColorNames,
} from '../../types/themes/theme'
import { readStoredObject } from '../window/storedObject'
import { pegasusThemeId } from './builtInThemes'
import { hexColorOf } from './hexColor'

/** The theme in use and those that the user made. */
export interface SavedThemes {
  chosen: ThemeId
  own: readonly Theme[]
}

/** Where the themes are kept between runs. */
export interface ThemeStorage {
  /** Leaves out what cannot be read. */
  load(): SavedThemes
  save(themes: SavedThemes): void
}

const storageKey = 'pegasus.themes'

/** Null when a color is missing: half a theme could hide a text. */
function readColors<Name extends string>(
  saved: unknown,
  names: readonly Name[],
): Record<Name, HexColor> | null {
  if (typeof saved !== 'object' || saved === null) return null
  const found: Record<string, unknown> = { ...saved }
  const colors = names.map((name) => [name, hexColorOf(found[name])] as const)
  if (colors.some(([, color]) => color === null)) return null
  return Object.fromEntries(colors) as Record<Name, HexColor>
}

function readTheme(saved: unknown): Theme | null {
  if (typeof saved !== 'object' || saved === null) return null
  const { id, name, window, terminal, material }: Record<string, unknown> = { ...saved }
  const windowColors = readColors(window, windowColorNames)
  const terminalColors = readColors(terminal, terminalColorNames)
  if (typeof id !== 'string' || typeof name !== 'string') return null
  if (!windowColors || !terminalColors) return null
  const theme: Theme = { id, name, window: windowColors, terminal: terminalColors }
  return material === 'glass' ? { ...theme, material } : theme
}

/**
 * Keeps the themes in the webview's local storage. They are no secret.
 *
 * @example createLocalThemeStorage(window.localStorage)
 */
export function createLocalThemeStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): ThemeStorage {
  return {
    load: () => {
      const { chosen, own } = readStoredObject(storage, storageKey)
      return {
        chosen: typeof chosen === 'string' ? chosen : pegasusThemeId,
        own: (Array.isArray(own) ? own : []).map(readTheme).filter((theme) => theme !== null),
      }
    },
    save: (themes) => storage.setItem(storageKey, JSON.stringify(themes)),
  }
}

/**
 * Injects the storage of the themes.
 *
 * @example const storage = injectRequired(themeStorageKey)
 */
export const themeStorageKey: InjectionKey<ThemeStorage> = Symbol('ThemeStorage')
